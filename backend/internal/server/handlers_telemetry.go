package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jimitchavdadev/biowatch/internal/reliability"
)

func (s *Server) handleIngestTelemetry(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}
	var req struct {
		DeviceID     string  `json:"deviceId"`
		TemperatureC float64 `json:"temperatureC"`
		VibrationMmS float64 `json:"vibrationMmS"`
		PowerWatts   float64 `json:"powerWatts"`
		PressureKpa  float64 `json:"pressureKpa"`
	}
	if err := decodeJSON(r, &req); err != nil || !isValidUUID(req.DeviceID) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid telemetry payload or deviceId"})
		return
	}
	if !isFinite(req.TemperatureC) || req.TemperatureC < -50 || req.TemperatureC > 200 ||
		!isFinite(req.VibrationMmS) || req.VibrationMmS < 0 || req.VibrationMmS > 100 ||
		!isFinite(req.PowerWatts) || req.PowerWatts < 0 || req.PowerWatts > 100000 ||
		!isFinite(req.PressureKpa) || req.PressureKpa < 0 || req.PressureKpa > 5000 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Telemetry readings out of valid physical bounds"})
		return
	}

	ctx := r.Context()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to start transaction"})
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var devName string
	var maxT, maxV float64
	if err := tx.QueryRow(ctx, `SELECT name, max_temp_c, max_vibration FROM devices WHERE id = $1`, req.DeviceID).Scan(&devName, &maxT, &maxV); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Device not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to look up device"})
		return
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO device_telemetry (device_id, temperature_c, vibration_mm_s, power_watts, pressure_kpa) VALUES ($1,$2,$3,$4,$5)`,
		req.DeviceID, req.TemperatureC, req.VibrationMmS, req.PowerWatts, req.PressureKpa,
	); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to store telemetry"})
		return
	}

	eval := reliability.EvaluateTelemetry(req.TemperatureC, maxT, req.VibrationMmS, maxV)
	var alertID string
	var workOrderCreated bool
	if eval.Alert {
		if err := tx.QueryRow(ctx, `INSERT INTO alerts (device_id, severity, message) VALUES ($1,$2,$3) RETURNING id`,
			req.DeviceID, eval.Severity, eval.Message).Scan(&alertID); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to create alert"})
			return
		}
		if eval.Severity == "CRITICAL" {
			if _, err := tx.Exec(ctx, `UPDATE devices SET status = 'MAINTENANCE' WHERE id = $1`, req.DeviceID); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to update device status"})
				return
			}
			var openCrit int
			if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM work_orders WHERE device_id = $1 AND priority = 'HIGH' AND status <> 'COMPLETED' AND title LIKE 'Auto-escalated:%'`, req.DeviceID).Scan(&openCrit); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to check open work orders"})
				return
			}
			if openCrit == 0 {
				if _, err := tx.Exec(ctx, `INSERT INTO work_orders (device_id, title, priority, assigned_to) VALUES ($1,$2,'HIGH','Biomed On-Call')`,
					req.DeviceID, "Auto-escalated: "+eval.Message); err != nil {
					writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to escalate work order"})
					return
				}
				workOrderCreated = true
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to commit telemetry"})
		return
	}

	telemetryCounter.Inc()
	if eval.Alert {
		alertCounter.WithLabelValues(eval.Severity).Inc()
		if s.nc != nil && s.nc.IsConnected() {
			b, _ := json.Marshal(map[string]any{"device": devName, "severity": eval.Severity, "message": eval.Message})
			_ = s.nc.Publish("biowatch.alerts", b)
		}
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"ingested": true, "alertTriggered": eval.Alert, "severity": eval.Severity,
		"alertId": alertID, "workOrderCreated": workOrderCreated,
	})
}

func (s *Server) handleAlertAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/alerts/"), "/ack")
	if !isValidUUID(id) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid alert ID"})
		return
	}
	tag, err := s.db.Exec(r.Context(), `UPDATE alerts SET acknowledged = TRUE WHERE id = $1`, id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to acknowledge alert"})
		return
	}
	if tag.RowsAffected() == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Alert not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "acknowledged": true})
}
