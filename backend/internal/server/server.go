package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	telemetryCounter = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "biowatch_telemetry_ingested_total",
		Help: "Total medical device telemetry points ingested",
	})
	alertCounter = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "biowatch_alerts_triggered_total",
		Help: "Total equipment threshold alerts triggered",
	}, []string{"severity"})
	uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

func init() {
	prometheus.MustRegister(telemetryCounter, alertCounter)
}

// Server wraps database, NATS, and CORS configuration for BioWatch HTTP handlers.
type Server struct {
	db            *pgxpool.Pool
	nc            *nats.Conn
	allowedOrigin string
}

// New constructs a Server instance.
func New(db *pgxpool.Pool, nc *nats.Conn, allowedOrigin string) *Server {
	if strings.TrimSpace(allowedOrigin) == "" {
		allowedOrigin = "http://localhost:4106"
	}
	return &Server{db: db, nc: nc, allowedOrigin: allowedOrigin}
}

// Routes returns the un-wrapped ServeMux for direct httptest testing.
func (s *Server) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/dashboard", s.handleDashboard)
	mux.HandleFunc("/api/devices", s.handleDevices)
	mux.HandleFunc("/api/telemetry", s.handleIngestTelemetry)
	mux.HandleFunc("/api/alerts/", s.handleAlertAction)
	mux.HandleFunc("/api/work-orders", s.handleCreateWorkOrder)
	mux.HandleFunc("/api/work-orders/", s.handleUpdateWorkOrder)
	mux.HandleFunc("/api/service-history", s.handleRecordService)
	return mux
}

// Handler returns the HTTP handler wrapped with CORS and security headers.
func (s *Server) Handler() http.Handler {
	return s.withMiddleware(s.Routes())
}

func (s *Server) withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && s.isOriginAllowed(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		} else if s.allowedOrigin == "*" {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) isOriginAllowed(origin string) bool {
	if s.allowedOrigin == "*" {
		return true
	}
	for _, allowed := range strings.Split(s.allowedOrigin, ",") {
		if strings.TrimSpace(allowed) == origin {
			return true
		}
	}
	return false
}

func isValidUUID(v string) bool {
	return uuidPattern.MatchString(strings.TrimSpace(v))
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func decodeJSON(r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func queryMaps(ctx context.Context, db *pgxpool.Pool, sql string) ([]map[string]any, error) {
	rows, err := db.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	fields := rows.FieldDescriptions()
	out := make([]map[string]any, 0)
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return nil, err
		}
		m := make(map[string]any, len(fields))
		for i, f := range fields {
			if rawUUID, ok := vals[i].([16]byte); ok {
				m[string(f.Name)] = fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
					rawUUID[0:4], rawUUID[4:6], rawUUID[6:8], rawUUID[8:10], rawUUID[10:16])
			} else {
				m[string(f.Name)] = vals[i]
			}
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
