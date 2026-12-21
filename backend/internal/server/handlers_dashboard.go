package server

import (
	"net/http"
	"time"

	"github.com/jimitchavdadev/biowatch/internal/reliability"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}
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

func (s *Server) listDevices(r *http.Request) ([]map[string]any, int, int, error) {
	rows, err := s.db.Query(r.Context(), `SELECT id, serial_number, name, category, department, criticality, status, max_temp_c, max_vibration, pm_interval_days, last_pm_at FROM devices ORDER BY criticality, name`)
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()

	devices := make([]map[string]any, 0)
	online, pmDueCount := 0, 0
	now := time.Now()
	for rows.Next() {
		var id, serial, name, cat, dept, crit, status string
		var maxT, maxV float64
		var pmDays int
		var lastPM time.Time
		if err := rows.Scan(&id, &serial, &name, &cat, &dept, &crit, &status, &maxT, &maxV, &pmDays, &lastPM); err != nil {
			return nil, 0, 0, err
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
	return devices, online, pmDueCount, rows.Err()
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}
	ctx := r.Context()
	devices, online, pmDueCount, err := s.listDevices(r)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to load devices"})
		return
	}

	alerts, err := queryMaps(ctx, s.db, `SELECT a.id::text, a.device_id::text, d.name AS device_name, a.severity, a.message, a.acknowledged, a.created_at FROM alerts a JOIN devices d ON d.id = a.device_id ORDER BY a.created_at DESC LIMIT 20`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to load alerts"})
		return
	}
	workOrders, err := queryMaps(ctx, s.db, `SELECT w.id::text, w.device_id::text, d.name AS device_name, w.title, w.priority, w.assigned_to, w.status, w.created_at FROM work_orders w JOIN devices d ON d.id = w.device_id ORDER BY w.created_at DESC LIMIT 20`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to load work orders"})
		return
	}
	services, err := queryMaps(ctx, s.db, `SELECT sh.id::text, sh.device_id::text, d.name AS device_name, sh.service_type, sh.technician, sh.notes, sh.downtime_minutes, sh.performed_at FROM service_history sh JOIN devices d ON d.id = sh.device_id ORDER BY sh.performed_at DESC LIMIT 20`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to load service history"})
		return
	}
	telemetry, err := queryMaps(ctx, s.db, `SELECT t.recorded_at, t.device_id::text, d.name AS device_name, t.temperature_c, t.vibration_mm_s, t.power_watts, t.pressure_kpa FROM device_telemetry t JOIN devices d ON d.id = t.device_id ORDER BY t.recorded_at DESC LIMIT 20`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to load telemetry"})
		return
	}

	var openWorkOrders, unackAlerts, totalDowntime int
	if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM work_orders WHERE status <> 'COMPLETED'`).Scan(&openWorkOrders); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to summarize work orders"})
		return
	}
	if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM alerts WHERE acknowledged = FALSE`).Scan(&unackAlerts); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to summarize alerts"})
		return
	}
	if err := s.db.QueryRow(ctx, `SELECT COALESCE(SUM(downtime_minutes), 0) FROM service_history`).Scan(&totalDowntime); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to summarize downtime"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"summary": map[string]any{
			"totalDevices":         len(devices),
			"onlineDevices":        online,
			"availabilityPercent":  reliability.ComputeAvailabilityPercent(len(devices), online),
			"pmDueCount":           pmDueCount,
			"openWorkOrders":       openWorkOrders,
			"unacknowledgedAlerts": unackAlerts,
			"totalDowntimeMins":    totalDowntime,
		},
		"devices":        devices,
		"alerts":         alerts,
		"workOrders":     workOrders,
		"serviceHistory": services,
		"telemetry":      telemetry,
	})
}
