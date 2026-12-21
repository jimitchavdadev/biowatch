package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
)

func setupTestServer(t *testing.T) (*Server, *pgxpool.Pool, string) {
	t.Helper()
	ctx := context.Background()
	db, err := pgxpool.New(ctx, "postgresql://biowatch:biowatch_dev_secret@localhost:5506/biowatch")
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	if err := SeedIfEmpty(ctx, db); err != nil {
		t.Fatalf("seed: %v", err)
	}
	nc, _ := nats.Connect("nats://localhost:4226")
	srv := New(db, nc, "http://localhost:4106")

	serial := "TEST-DEV-" + time.Now().Format("150405.000000")
	var devID string
	err = db.QueryRow(ctx,
		`INSERT INTO devices (serial_number, name, category, department, criticality, max_temp_c, max_vibration, pm_interval_days)
		 VALUES ($1,'Test Infusion Pump','Infusion','ICU-Test','HIGH',40.0,3.0,30) RETURNING id`,
		serial,
	).Scan(&devID)
	if err != nil {
		t.Fatalf("insert test device: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM devices WHERE id = $1`, devID)
		if nc != nil {
			nc.Close()
		}
		db.Close()
	})
	return srv, db, devID
}

func doReq(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestBioWatchEndpointsAndValidation(t *testing.T) {
	srv, _, devID := setupTestServer(t)
	h := srv.Handler()

	// Health & metrics
	if rec := doReq(t, h, http.MethodGet, "/api/health", nil); rec.Code != 200 {
		t.Fatalf("health expected 200, got %d", rec.Code)
	}
	if rec := doReq(t, h, http.MethodGet, "/metrics", nil); rec.Code != 200 || !strings.Contains(rec.Body.String(), "biowatch_") {
		t.Fatalf("metrics expected prometheus output, got %d", rec.Code)
	}

	// GET /api/devices + POST /api/devices validation + conflict
	if rec := doReq(t, h, http.MethodGet, "/api/devices", nil); rec.Code != 200 {
		t.Fatalf("GET /api/devices expected 200, got %d", rec.Code)
	}
	if rec := doReq(t, h, http.MethodPost, "/api/devices", map[string]any{
		"serialNumber": "BAD", "name": "Bad", "category": "Cat", "department": "Dept", "criticality": "EXTREME",
	}); rec.Code != 400 || strings.Contains(rec.Body.String(), "SQLSTATE") {
		t.Fatalf("expected clean 400 on invalid criticality, got %d: %s", rec.Code, rec.Body.String())
	}

	// Create and cleanup duplicate device
	dupSerial := "DUP-" + time.Now().Format("150405.000000")
	rec := doReq(t, h, http.MethodPost, "/api/devices", map[string]any{
		"serialNumber": dupSerial, "name": "Dup Device", "category": "Lab", "department": "Pathology", "criticality": "LOW",
	})
	if rec.Code != 201 {
		t.Fatalf("expected 201 device create, got %d: %s", rec.Code, rec.Body.String())
	}
	var created struct{ ID string `json:"id"` }
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	t.Cleanup(func() { _, _ = srv.db.Exec(context.Background(), `DELETE FROM devices WHERE id = $1`, created.ID) })

	if dup := doReq(t, h, http.MethodPost, "/api/devices", map[string]any{
		"serialNumber": dupSerial, "name": "Dup2", "category": "Lab", "department": "Pathology", "criticality": "LOW",
	}); dup.Code != 409 {
		t.Fatalf("expected 409 conflict on duplicate serial, got %d", dup.Code)
	}

	// Telemetry bounds rejection
	if bad := doReq(t, h, http.MethodPost, "/api/telemetry", map[string]any{
		"deviceId": devID, "temperatureC": 999, "vibrationMmS": -1, "powerWatts": 10, "pressureKpa": 10,
	}); bad.Code != 400 {
		t.Fatalf("expected 400 on out-of-bounds telemetry, got %d", bad.Code)
	}

	// NATS alert subscription + critical telemetry escalation deduplication
	var sub *nats.Subscription
	var msgCh = make(chan *nats.Msg, 2)
	if srv.nc != nil && srv.nc.IsConnected() {
		var err error
		sub, err = srv.nc.ChanSubscribe("biowatch.alerts", msgCh)
		if err == nil {
			defer func() { _ = sub.Unsubscribe() }()
			_ = srv.nc.Flush()
		}
	}

	t1 := doReq(t, h, http.MethodPost, "/api/telemetry", map[string]any{
		"deviceId": devID, "temperatureC": 52.0, "vibrationMmS": 5.0, "powerWatts": 600, "pressureKpa": 101,
	})
	if t1.Code != 201 {
		t.Fatalf("expected 201 telemetry, got %d: %s", t1.Code, t1.Body.String())
	}
	var tRes struct {
		AlertTriggered   bool   `json:"alertTriggered"`
		Severity         string `json:"severity"`
		AlertID          string `json:"alertId"`
		WorkOrderCreated bool   `json:"workOrderCreated"`
	}
	_ = json.Unmarshal(t1.Body.Bytes(), &tRes)
	if !tRes.AlertTriggered || tRes.Severity != "CRITICAL" || !tRes.WorkOrderCreated {
		t.Fatalf("unexpected telemetry result: %+v", tRes)
	}

	if sub != nil {
		select {
		case msg := <-msgCh:
			if !strings.Contains(string(msg.Data), "CRITICAL") {
				t.Fatalf("expected CRITICAL NATS message, got %s", string(msg.Data))
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for NATS alert message")
		}
	}

	// Second critical reading should NOT spawn a duplicate auto-escalated work order
	t2 := doReq(t, h, http.MethodPost, "/api/telemetry", map[string]any{
		"deviceId": devID, "temperatureC": 54.0, "vibrationMmS": 5.2, "powerWatts": 620, "pressureKpa": 101,
	})
	var t2Res struct{ WorkOrderCreated bool `json:"workOrderCreated"` }
	_ = json.Unmarshal(t2.Body.Bytes(), &t2Res)
	if t2Res.WorkOrderCreated {
		t.Fatal("expected auto-escalated work order deduplication on repeated critical readings")
	}

	// Acknowledge alert
	if ack := doReq(t, h, http.MethodPatch, "/api/alerts/"+tRes.AlertID+"/ack", nil); ack.Code != 200 {
		t.Fatalf("expected 200 alert ack, got %d: %s", ack.Code, ack.Body.String())
	}

	// Verify dashboard returns valid UUID strings for alerts and work orders
	dashRec := doReq(t, h, http.MethodGet, "/api/dashboard", nil)
	if dashRec.Code != 200 {
		t.Fatalf("expected 200 dashboard, got %d", dashRec.Code)
	}
	var dashBody struct {
		Alerts     []struct{ ID string `json:"id"` } `json:"alerts"`
		WorkOrders []struct{ ID string `json:"id"` } `json:"workOrders"`
	}
	_ = json.Unmarshal(dashRec.Body.Bytes(), &dashBody)
	if len(dashBody.Alerts) == 0 || !isValidUUID(dashBody.Alerts[0].ID) {
		t.Fatalf("expected valid UUID in dashboard alerts, got %+v", dashBody.Alerts)
	}
	if len(dashBody.WorkOrders) == 0 || !isValidUUID(dashBody.WorkOrders[0].ID) {
		t.Fatalf("expected valid UUID in dashboard workOrders, got %+v", dashBody.WorkOrders)
	}

	// Negative downtime rejected
	if badSvc := doReq(t, h, http.MethodPost, "/api/service-history", map[string]any{
		"deviceId": devID, "serviceType": "PREVENTIVE", "technician": "Tech", "notes": "PM", "downtimeMinutes": -10,
	}); badSvc.Code != 400 {
		t.Fatalf("expected 400 negative downtime, got %d", badSvc.Code)
	}

	// Manual work order creation & transition
	wo := doReq(t, h, http.MethodPost, "/api/work-orders", map[string]any{
		"deviceId": devID, "title": "Replace coolant valve", "priority": "NORMAL", "assignedTo": "A. Patel",
	})
	if wo.Code != 201 {
		t.Fatalf("expected 201 work order, got %d", wo.Code)
	}
	var woRes struct{ ID string `json:"id"` }
	_ = json.Unmarshal(wo.Body.Bytes(), &woRes)
	if patch := doReq(t, h, http.MethodPatch, "/api/work-orders/"+woRes.ID+"/status", map[string]any{"status": "IN_PROGRESS"}); patch.Code != 200 {
		t.Fatalf("expected 200 IN_PROGRESS, got %d", patch.Code)
	}
	if patch := doReq(t, h, http.MethodPatch, "/api/work-orders/"+woRes.ID+"/status", map[string]any{"status": "COMPLETED"}); patch.Code != 200 {
		t.Fatalf("expected 200 COMPLETED, got %d", patch.Code)
	}
}
