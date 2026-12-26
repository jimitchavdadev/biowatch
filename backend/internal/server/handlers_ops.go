package server

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
)

func (s *Server) handleCreateWorkOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}
	var req struct {
		DeviceID   string `json:"deviceId"`
		Title      string `json:"title"`
		Priority   string `json:"priority"`
		AssignedTo string `json:"assignedTo"`
	}
	if err := decodeJSON(r, &req); err != nil || !isValidUUID(req.DeviceID) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid work order payload or deviceId"})
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.AssignedTo = strings.TrimSpace(req.AssignedTo)
	req.Priority = strings.ToUpper(strings.TrimSpace(req.Priority))
	if req.Priority == "" {
		req.Priority = "NORMAL"
	}
	if req.Title == "" || req.AssignedTo == "" || (req.Priority != "HIGH" && req.Priority != "NORMAL") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title, assignedTo, and priority (HIGH|NORMAL) are required"})
		return
	}

	var exists bool
	if err := s.db.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM devices WHERE id = $1)`, req.DeviceID).Scan(&exists); err != nil || !exists {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Device not found"})
		return
	}
	var id string
	if err := s.db.QueryRow(r.Context(),
		`INSERT INTO work_orders (device_id, title, priority, assigned_to) VALUES ($1,$2,$3,$4) RETURNING id`,
		req.DeviceID, req.Title, req.Priority, req.AssignedTo,
	).Scan(&id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to create work order"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "status": "OPEN"})
}

func (s *Server) handleUpdateWorkOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/work-orders/"), "/status")
	if !isValidUUID(id) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid work order ID"})
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := decodeJSON(r, &req); err != nil || (req.Status != "IN_PROGRESS" && req.Status != "COMPLETED") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "status must be IN_PROGRESS or COMPLETED"})
		return
	}

	ctx := r.Context()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to start transaction"})
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var devID string
	if err := tx.QueryRow(ctx, `UPDATE work_orders SET status = $1, completed_at = CASE WHEN $1 = 'COMPLETED' THEN NOW() ELSE completed_at END WHERE id = $2 RETURNING device_id`, req.Status, id).Scan(&devID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Work order not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to update work order"})
		return
	}
	if req.Status == "COMPLETED" {
		var remainingHigh int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM work_orders WHERE device_id = $1 AND priority = 'HIGH' AND status <> 'COMPLETED'`, devID).Scan(&remainingHigh); err == nil && remainingHigh == 0 {
			_, _ = tx.Exec(ctx, `UPDATE devices SET status = 'ONLINE' WHERE id = $1`, devID)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to commit work order update"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "status": req.Status})
}

func (s *Server) handleRecordService(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}
	var req struct {
		DeviceID        string `json:"deviceId"`
		ServiceType     string `json:"serviceType"`
		Technician      string `json:"technician"`
		Notes           string `json:"notes"`
		DowntimeMinutes int    `json:"downtimeMinutes"`
	}
	if err := decodeJSON(r, &req); err != nil || !isValidUUID(req.DeviceID) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid service record payload or deviceId"})
		return
	}
	req.ServiceType = strings.ToUpper(strings.TrimSpace(req.ServiceType))
	req.Technician = strings.TrimSpace(req.Technician)
	req.Notes = strings.TrimSpace(req.Notes)
	if (req.ServiceType != "PREVENTIVE" && req.ServiceType != "CORRECTIVE" && req.ServiceType != "CALIBRATION") ||
		req.Technician == "" || req.Notes == "" || req.DowntimeMinutes < 0 || req.DowntimeMinutes > 525600 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Valid serviceType, technician, notes, and non-negative downtimeMinutes are required"})
		return
	}

	ctx := r.Context()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to start transaction"})
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM devices WHERE id = $1)`, req.DeviceID).Scan(&exists); err != nil || !exists {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Device not found"})
		return
	}
	var id string
	if err := tx.QueryRow(ctx,
		`INSERT INTO service_history (device_id, service_type, technician, notes, downtime_minutes) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		req.DeviceID, req.ServiceType, req.Technician, req.Notes, req.DowntimeMinutes,
	).Scan(&id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to record service history"})
		return
	}
	if req.ServiceType == "PREVENTIVE" {
		var remainingHigh int
		_ = tx.QueryRow(ctx, `SELECT COUNT(*) FROM work_orders WHERE device_id = $1 AND priority = 'HIGH' AND status <> 'COMPLETED'`, req.DeviceID).Scan(&remainingHigh)
		if remainingHigh == 0 {
			_, _ = tx.Exec(ctx, `UPDATE devices SET last_pm_at = NOW(), status = 'ONLINE' WHERE id = $1`, req.DeviceID)
		} else {
			_, _ = tx.Exec(ctx, `UPDATE devices SET last_pm_at = NOW() WHERE id = $1`, req.DeviceID)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to commit service record"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}
