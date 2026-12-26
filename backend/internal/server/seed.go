package server

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SeedIfEmpty populates initial medical devices when the devices table is empty.
func SeedIfEmpty(ctx context.Context, db *pgxpool.Pool) error {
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
