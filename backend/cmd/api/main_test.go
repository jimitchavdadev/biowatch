package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestBioWatchLiveIntegration(t *testing.T) {
	ctx := context.Background()
	db, err := pgxpool.New(ctx, "postgresql://biowatch:biowatch_dev_secret@localhost:5506/biowatch")
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	defer db.Close()
	if err := seedIfEmpty(ctx, db); err != nil {
		t.Fatalf("seed: %v", err)
	}

	srv := &Server{db: db}
	handler := srv.routes()

	// 1. Dashboard returns seeded devices
	req := httptest.NewRequest(http.MethodGet, "/api/dashboard", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("expected 200 dashboard, got %d", rec.Code)
	}
	var dash struct {
		Devices []struct {
			ID string `json:"id"`
		} `json:"devices"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &dash)
	if len(dash.Devices) == 0 {
		t.Fatal("expected seeded devices")
	}

	// 2. Critical telemetry triggers alert & auto work order
	body, _ := json.Marshal(map[string]any{
		"deviceId":     dash.Devices[0].ID,
		"temperatureC": 55.0,
		"vibrationMmS": 6.5,
		"powerWatts":   1200,
		"pressureKpa":  101.3,
	})
	tReq := httptest.NewRequest(http.MethodPost, "/api/telemetry", bytes.NewReader(body))
	tRec := httptest.NewRecorder()
	handler.ServeHTTP(tRec, tReq)
	if tRec.Code != 201 {
		t.Fatalf("expected 201 telemetry, got %d: %s", tRec.Code, tRec.Body.String())
	}
	var tRes struct {
		AlertTriggered bool   `json:"alertTriggered"`
		Severity       string `json:"severity"`
	}
	_ = json.Unmarshal(tRec.Body.Bytes(), &tRes)
	if !tRes.AlertTriggered || tRes.Severity != "CRITICAL" {
		t.Fatalf("expected CRITICAL alert, got %+v", tRes)
	}
}
