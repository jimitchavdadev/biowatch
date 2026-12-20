package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jimitchavdadev/biowatch/internal/reliability"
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
)

func init() {
	prometheus.MustRegister(telemetryCounter, alertCounter)
}

type Server struct {
	db *pgxpool.Pool
	nc *nats.Conn
}

func main() {
	ctx := context.Background()
	dbURL := envOr("DATABASE_URL", "postgresql://biowatch:biowatch_dev_secret@localhost:5506/biowatch")
	db, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer db.Close()

	if err := seedIfEmpty(ctx, db); err != nil {
		log.Fatalf("seed: %v", err)
	}

	var nc *nats.Conn
	if natsConn, err := nats.Connect(envOr("NATS_URL", "nats://localhost:4226")); err == nil {
		nc = natsConn
		defer nc.Close()
	}

	srv := &Server{db: db, nc: nc}
	mux := srv.routes()
	port := envOr("API_PORT", "8106")
	log.Printf("BioWatch API listening on http://localhost:%s/api", port)
	log.Fatal(http.ListenAndServe(":"+port, withCORS(mux)))
}

func (s *Server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/dashboard", s.handleDashboard)
	mux.HandleFunc("/api/devices", s.handleCreateDevice)
	mux.HandleFunc("/api/telemetry", s.handleIngestTelemetry)
	mux.HandleFunc("/api/work-orders", s.handleCreateWorkOrder)
	mux.HandleFunc("/api/work-orders/", s.handleUpdateWorkOrder)
	mux.HandleFunc("/api/service-history", s.handleRecordService)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := s.db.Ping(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "degraded"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "biowatch-api",
		"nats":    s.nc != nil && s.nc.IsConnected(),
	})
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	rows, err := s.db.Query(ctx, `SELECT id, serial_number, name, category, department, criticality, status, max_temp_c, max_vibration, pm_interval_days, last_pm_at FROM devices ORDER BY criticality, name`)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var devices []map[string]any
	online := 0
	pmDueCount := 0
	now := time.Now()
	for rows.Next() {
		var id, serial, name, cat, dept, crit, status string
		var maxT, maxV float64
		var pmDays int
		var lastPM time.Time
		if err := rows.Scan(&id, &serial, &name, &cat, &dept, &crit, &status, &maxT, &maxV, &pmDays, &lastPM); err != nil {
			continue
		}
		if status == "ONLINE" {
			online++
		}
		pmDue := reliability.IsPreventiveMaintenanceDue(lastPM, pmDays, now)
		if pmDue {
			pmDueCount++
		}
		devices = append(devices, map[string]any{
			"id": id, "serialNumber": serial, "name": name, "category": cat, "department": dept,
			"criticality": crit, "status": status, "maxTempC": maxT, "maxVibration": maxV,
			"pmIntervalDays": pmDays, "lastPmAt": lastPM, "pmDue": pmDue,
		})
	}

	alerts := queryMaps(ctx, s.db, `SELECT a.id, a.device_id, d.name AS device_name, a.severity, a.message, a.acknowledged, a.created_at FROM alerts a JOIN devices d ON d.id = a.device_id ORDER BY a.created_at DESC LIMIT 15`)
	workOrders := queryMaps(ctx, s.db, `SELECT w.id, w.device_id, d.name AS device_name, w.title, w.priority, w.assigned_to, w.status, w.created_at FROM work_orders w JOIN devices d ON d.id = w.device_id ORDER BY w.created_at DESC LIMIT 15`)
	services := queryMaps(ctx, s.db, `SELECT sh.id, sh.device_id, d.name AS device_name, sh.service_type, sh.technician, sh.notes, sh.downtime_minutes, sh.performed_at FROM service_history sh JOIN devices d ON d.id = sh.device_id ORDER BY sh.performed_at DESC LIMIT 15`)
	telemetry := queryMaps(ctx, s.db, `SELECT t.recorded_at, t.device_id, d.name AS device_name, t.temperature_c, t.vibration_mm_s, t.power_watts, t.pressure_kpa FROM device_telemetry t JOIN devices d ON d.id = t.device_id ORDER BY t.recorded_at DESC LIMIT 20`)

	var totalDowntime int
	_ = s.db.QueryRow(ctx, `SELECT COALESCE(SUM(downtime_minutes), 0) FROM service_history`).Scan(&totalDowntime)

	writeJSON(w, 200, map[string]any{
		"summary": map[string]any{
			"totalDevices":        len(devices),
			"onlineDevices":       online,
			"availabilityPercent": reliability.ComputeAvailabilityPercent(len(devices), online),
			"pmDueCount":          pmDueCount,
			"openWorkOrders":      countOpen(workOrders),
			"totalDowntimeMins":   totalDowntime,
		},
		"devices":        devices,
		"alerts":         alerts,
		"workOrders":     workOrders,
		"serviceHistory": services,
		"telemetry":      telemetry,
	})
}

func (s *Server) handleCreateDevice(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "Method not allowed"})
		return
	}
	var req struct {
		SerialNumber   string  `json:"serialNumber"`
		Name           string  `json:"name"`
		Category       string  `json:"category"`
		Department     string  `json:"department"`
		Criticality    string  `json:"criticality"`
		MaxTempC       float64 `json:"maxTempC"`
		MaxVibration   float64 `json:"maxVibration"`
		PmIntervalDays int     `json:"pmIntervalDays"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SerialNumber == "" || req.Name == "" {
		writeJSON(w, 400, map[string]string{"error": "Invalid device payload"})
		return
	}
	if req.MaxTempC <= 0 {
		req.MaxTempC = 42
	}
	if req.MaxVibration <= 0 {
		req.MaxVibration = 4.5
	}
	if req.PmIntervalDays <= 0 {
		req.PmIntervalDays = 90
	}
	var id string
	err := s.db.QueryRow(r.Context(),
		`INSERT INTO devices (serial_number, name, category, department, criticality, max_temp_c, max_vibration, pm_interval_days)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		req.SerialNumber, req.Name, req.Category, req.Department, req.Criticality, req.MaxTempC, req.MaxVibration, req.PmIntervalDays,
	).Scan(&id)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, map[string]any{"id": id, "serialNumber": req.SerialNumber, "name": req.Name})
}

func (s *Server) handleIngestTelemetry(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "Method not allowed"})
		return
	}
	var req struct {
		DeviceID     string  `json:"deviceId"`
		TemperatureC float64 `json:"temperatureC"`
		VibrationMmS float64 `json:"vibrationMmS"`
		PowerWatts   float64 `json:"powerWatts"`
		PressureKpa  float64 `json:"pressureKpa"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.DeviceID == "" {
		writeJSON(w, 400, map[string]string{"error": "Invalid telemetry payload"})
		return
	}

	var devName string
	var maxT, maxV float64
	err := s.db.QueryRow(r.Context(), `SELECT name, max_temp_c, max_vibration FROM devices WHERE id = $1`, req.DeviceID).Scan(&devName, &maxT, &maxV)
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "Device not found"})
		return
	}

	_, err = s.db.Exec(r.Context(),
		`INSERT INTO device_telemetry (device_id, temperature_c, vibration_mm_s, power_watts, pressure_kpa) VALUES ($1,$2,$3,$4,$5)`,
		req.DeviceID, req.TemperatureC, req.VibrationMmS, req.PowerWatts, req.PressureKpa,
	)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	telemetryCounter.Inc()

	eval := reliability.EvaluateTelemetry(req.TemperatureC, maxT, req.VibrationMmS, maxV)
	var alertID string
	if eval.Alert {
		alertCounter.WithLabelValues(eval.Severity).Inc()
		_ = s.db.QueryRow(r.Context(),
			`INSERT INTO alerts (device_id, severity, message) VALUES ($1,$2,$3) RETURNING id`,
			req.DeviceID, eval.Severity, eval.Message,
		).Scan(&alertID)

		if eval.Severity == "CRITICAL" {
			_, _ = s.db.Exec(r.Context(), `UPDATE devices SET status = 'MAINTENANCE' WHERE id = $1`, req.DeviceID)
			_, _ = s.db.Exec(r.Context(),
				`INSERT INTO work_orders (device_id, title, priority, assigned_to) VALUES ($1,$2,'HIGH','Biomed On-Call')`,
				req.DeviceID, "Auto-escalated: "+eval.Message,
			)
		}
		if s.nc != nil && s.nc.IsConnected() {
			b, _ := json.Marshal(map[string]any{"device": devName, "severity": eval.Severity, "message": eval.Message})
			_ = s.nc.Publish("biowatch.alerts", b)
		}
	}

	writeJSON(w, 201, map[string]any{"ingested": true, "alertTriggered": eval.Alert, "severity": eval.Severity, "alertId": alertID})
}

func (s *Server) handleCreateWorkOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "Method not allowed"})
		return
	}
	var req struct {
		DeviceID   string `json:"deviceId"`
		Title      string `json:"title"`
		Priority   string `json:"priority"`
		AssignedTo string `json:"assignedTo"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.DeviceID == "" || req.Title == "" {
		writeJSON(w, 400, map[string]string{"error": "Invalid work order"})
		return
	}
	var id string
	err := s.db.QueryRow(r.Context(),
		`INSERT INTO work_orders (device_id, title, priority, assigned_to) VALUES ($1,$2,$3,$4) RETURNING id`,
		req.DeviceID, req.Title, req.Priority, req.AssignedTo,
	).Scan(&id)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, map[string]any{"id": id, "status": "OPEN"})
}

func (s *Server) handleUpdateWorkOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		writeJSON(w, 405, map[string]string{"error": "Method not allowed"})
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/work-orders/")
	id = strings.TrimSuffix(id, "/status")
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || (req.Status != "IN_PROGRESS" && req.Status != "COMPLETED") {
		writeJSON(w, 400, map[string]string{"error": "Invalid status"})
		return
	}
	var devID string
	err := s.db.QueryRow(r.Context(), `UPDATE work_orders SET status = $1, completed_at = CASE WHEN $1 = 'COMPLETED' THEN NOW() ELSE completed_at END WHERE id = $2 RETURNING device_id`, req.Status, id).Scan(&devID)
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "Work order not found"})
		return
	}
	if req.Status == "COMPLETED" {
		_, _ = s.db.Exec(r.Context(), `UPDATE devices SET status = 'ONLINE' WHERE id = $1`, devID)
	}
	writeJSON(w, 200, map[string]any{"id": id, "status": req.Status})
}

func (s *Server) handleRecordService(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "Method not allowed"})
		return
	}
	var req struct {
		DeviceID        string `json:"deviceId"`
		ServiceType     string `json:"serviceType"`
		Technician      string `json:"technician"`
		Notes           string `json:"notes"`
		DowntimeMinutes int    `json:"downtimeMinutes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.DeviceID == "" {
		writeJSON(w, 400, map[string]string{"error": "Invalid service record"})
		return
	}
	var id string
	err := s.db.QueryRow(r.Context(),
		`INSERT INTO service_history (device_id, service_type, technician, notes, downtime_minutes) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		req.DeviceID, req.ServiceType, req.Technician, req.Notes, req.DowntimeMinutes,
	).Scan(&id)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if req.ServiceType == "PREVENTIVE" {
		_, _ = s.db.Exec(r.Context(), `UPDATE devices SET last_pm_at = NOW(), status = 'ONLINE' WHERE id = $1`, req.DeviceID)
	}
	writeJSON(w, 201, map[string]any{"id": id})
}

func seedIfEmpty(ctx context.Context, db *pgxpool.Pool) error {
	var cnt int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM devices`).Scan(&cnt); err != nil {
		return err
	}
	if cnt > 0 {
		return nil
	}
	_, err := db.Exec(ctx, `
		INSERT INTO devices (serial_number, name, category, department, criticality, status, max_temp_c, max_vibration, pm_interval_days, last_pm_at) VALUES
		('MRI-3T-001', 'Siemens Magnetom Vida 3T', 'Imaging', 'Radiology', 'HIGH', 'ONLINE', 38.0, 2.5, 90, NOW() - INTERVAL '95 days'),
		('VENT-ICU-04', 'Drager Evita V800 Ventilator', 'Life Support', 'ICU-A', 'HIGH', 'ONLINE', 40.0, 3.0, 60, NOW() - INTERVAL '20 days'),
		('DIAL-REN-02', 'Fresenius 5008S Dialysis', 'Renal', 'Nephrology', 'MEDIUM', 'ONLINE', 41.0, 4.0, 90, NOW() - INTERVAL '45 days')
	`)
	return err
}

func queryMaps(ctx context.Context, db *pgxpool.Pool, sql string) []map[string]any {
	rows, err := db.Query(ctx, sql)
	if err != nil {
		return []map[string]any{}
	}
	defer rows.Close()
	fields := rows.FieldDescriptions()
	out := make([]map[string]any, 0)
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			continue
		}
		m := make(map[string]any, len(fields))
		for i, f := range fields {
			m[string(f.Name)] = vals[i]
		}
		out = append(out, m)
	}
	return out
}

func countOpen(wos []map[string]any) int {
	c := 0
	for _, w := range wos {
		if w["status"] != "COMPLETED" {
			c++
		}
	}
	return c
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func envOr(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
