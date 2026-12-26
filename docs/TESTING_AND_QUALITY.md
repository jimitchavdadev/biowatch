# Testing and Quality — BioWatch: Medical Equipment Reliability (H06)

**Verification Status:** `REMEDIATED AND VERIFIED`

## 1. Test Files
- `backend/internal/reliability/threshold_test.go` — Unit tests for telemetry thresholds, PM due calculation, and availability percentage.
- `backend/cmd/api/main_test.go` — Entrypoint helper test.
- `backend/internal/server/server_test.go` — Live TimescaleDB + NATS integration tests (isolated test device with cleanup, validation bounds, duplicate `409`, UUID serialization, alert ack, WO lifecycle, Prometheus `/metrics`).
- `frontend/src/lib/reliability.spec.ts` — Vitest unit tests for availability bands and downtime formatting.
- `frontend/e2e/biowatch.spec.ts` — Playwright headless Chromium E2E test covering device registration, duplicate error handling, telemetry ingestion, alert ack, work-order creation/transitions, service logging, reload persistence, and responsive viewports (`1440x900`, `768x1024`, `390x844`).

## 2. Verified Execution Results
- `cd backend && go test -count=1 -v ./...` — All tests passed (`cmd/api`, `internal/reliability`, `internal/server`).
- `cd frontend && npm test` — 2/2 Vitest tests passed.
- `cd frontend && npm run build` — Production SvelteKit build succeeded.
- `cd frontend && npm run test:e2e` — 1/1 Playwright E2E suite passed.
