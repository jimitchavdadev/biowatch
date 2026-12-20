# BioWatch Testing

- **Go (`backend/internal/reliability/threshold_test.go`, `backend/cmd/api/main_test.go`)**: Verifies telemetry threshold evaluation, PM due-date logic, fleet availability percentage, and live TimescaleDB dashboard + telemetry alert/work-order integration.
- **Vitest (`frontend/src/lib/reliability.spec.ts`)**: Verifies availability health-band classification and downtime formatting.
