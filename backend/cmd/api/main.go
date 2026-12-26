package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jimitchavdadev/biowatch/internal/server"
	"github.com/nats-io/nats.go"
)

func main() {
	ctx := context.Background()
	dbURL := envOr("DATABASE_URL", "postgresql://biowatch:biowatch_dev_secret@localhost:5506/biowatch")
	db, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer db.Close()

	if err := server.SeedIfEmpty(ctx, db); err != nil {
		log.Fatalf("seed: %v", err)
	}

	var nc *nats.Conn
	if natsConn, err := nats.Connect(envOr("NATS_URL", "nats://localhost:4226")); err == nil {
		nc = natsConn
		defer nc.Close()
	} else {
		log.Printf("warning: NATS unavailable, alerts will not publish to NATS: %v", err)
	}

	srv := server.New(db, nc, envOr("CORS_ORIGIN", "http://localhost:4106"))
	port := envOr("API_PORT", "8106")
	httpSrv := &http.Server{
		Addr:              ":" + port,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("BioWatch API listening on http://localhost:%s/api", port)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}

func envOr(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
