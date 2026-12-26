# Remediation Report — BioWatch

## Summary of Changes
1. **UUID Serialization Fix (`internal/server/server.go`, `internal/server/handlers_dashboard.go`):** Fixed `queryMaps` to convert `[16]byte` UUIDs to canonical hyphenated UUID strings and cast UUID columns `::text` in SQL, fixing broken UI work-order completion and alert actions.
2. **Transactions, Deduplication & Validation (`internal/server/handlers_devices.go`, `handlers_telemetry.go`, `handlers_ops.go`):** Added `GET /api/devices`, `PATCH /api/alerts/{id}/ack`, strict field/bounds/UUID validation, clean `400`/`404`/`409` JSON errors, `pgx.Tx` transactions, auto-escalated work-order deduplication, and `OPEN` high-priority WO check before restoring device `ONLINE`.
3. **Dashboard KPI Accuracy (`internal/server/handlers_dashboard.go`):** Replaced sliced `countOpen` with full SQL `COUNT(*)` queries for open work orders and unacknowledged alerts, and propagated query errors properly.
4. **Hardening (`cmd/api/main.go`, `internal/server/server.go`):** Added `http.Server` timeouts, graceful shutdown, configurable `CORS_ORIGIN`, `X-Content-Type-Options`, and `X-Frame-Options`.
5. **Frontend Overhaul (`frontend/src/lib/*`, `frontend/src/routes/+page.svelte`):** Split into modular Svelte 5 components, added error banners, loading/busy guards, form-error state preservation, accessible `<label for>` tags, Device Registration/Search, Work Order Creation/`Start`, Alert `Acknowledge`, Telemetry Stream table, Service History panel, and responsive `@media (max-width: 900px)` layout.
6. **Automated Regression Tests:** Added `internal/server/server_test.go` (isolated cleanup + NATS verification) and `frontend/e2e/biowatch.spec.ts` (Playwright full-stack E2E).

## Regression Verification
- `go test -count=1 -v ./...` -> All tests pass (`cmd/api`, `internal/reliability`, `internal/server`).
- `npm test` (Vitest) -> 2/2 passed.
- `npm run build` (SvelteKit) -> Build succeeded cleanly.
- `npx playwright test` -> 1/1 end-to-end suite passed across desktop, tablet, and mobile viewports.
