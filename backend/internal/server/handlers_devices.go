package server

import (
	"net/http"
	"strings"
)

func (s *Server) handleDevices(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		devices, _, _, err := s.listDevices(r)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to list devices"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"devices": devices})
	case http.MethodPost:
		s.createDevice(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
	}
}

func (s *Server) createDevice(w http.ResponseWriter, r *http.Request) {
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
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON device payload"})
		return
	}
	req.SerialNumber = strings.TrimSpace(req.SerialNumber)
	req.Name = strings.TrimSpace(req.Name)
	req.Category = strings.TrimSpace(req.Category)
	req.Department = strings.TrimSpace(req.Department)
	req.Criticality = strings.ToUpper(strings.TrimSpace(req.Criticality))

	if req.SerialNumber == "" || req.Name == "" || req.Category == "" || req.Department == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "serialNumber, name, category, and department are required"})
		return
	}
	if req.Criticality != "HIGH" && req.Criticality != "MEDIUM" && req.Criticality != "LOW" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "criticality must be HIGH, MEDIUM, or LOW"})
		return
	}
	if req.MaxTempC == 0 {
		req.MaxTempC = 42
	}
	if req.MaxVibration == 0 {
		req.MaxVibration = 4.5
	}
	if req.PmIntervalDays == 0 {
		req.PmIntervalDays = 90
	}
	if !isFinite(req.MaxTempC) || req.MaxTempC <= 0 || req.MaxTempC > 200 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "maxTempC must be between 0 and 200"})
		return
	}
	if !isFinite(req.MaxVibration) || req.MaxVibration <= 0 || req.MaxVibration > 100 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "maxVibration must be between 0 and 100"})
		return
	}
	if req.PmIntervalDays < 1 || req.PmIntervalDays > 3650 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "pmIntervalDays must be between 1 and 3650"})
		return
	}

	var id string
	err := s.db.QueryRow(r.Context(),
		`INSERT INTO devices (serial_number, name, category, department, criticality, max_temp_c, max_vibration, pm_interval_days)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		req.SerialNumber, req.Name, req.Category, req.Department, req.Criticality, req.MaxTempC, req.MaxVibration, req.PmIntervalDays,
	).Scan(&id)
	if err != nil {
		if isUniqueViolation(err) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "Device serial number already exists"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to create device"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "serialNumber": req.SerialNumber, "name": req.Name})
}
