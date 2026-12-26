# Independent Software Engineering Audit Report — BioWatch

**Audit Date:** 2026-12-20  
**Branch Audited:** `dev` (commit `fead9b2`) → remediated on `audit/remediation`  
**Scope:** Full-stack discovery, API/DB/UI/E2E verification, security & code quality audit, and remediation.

## 1. Executive Summary & Baseline Condition
The baseline `biowatch` implementation compiled and started, and its 5 existing tests (`3` Go + `2` Vitest) passed, **but independent runtime and browser verification proved that the baseline application was broken in core interactive workflows and misdocumented**:
1. **Work-order completion from the UI never worked (`P0`):** `queryMaps` in `backend/cmd/api/main.go` returned Postgres `UUID` columns as `[16]byte` (serialized to JSON as base64 strings instead of UUID strings). Clicking **Complete** in the UI sent a base64 ID to `PATCH /api/work-orders/{id}/status`, returning `404 Work order not found`, while the frontend ignored `!res.ok` and falsely displayed `"Work order marked COMPLETED"`.
2. **Silent error suppression (`P1`):** Frontend `loadDashboard`, `ingestTelemetry`, `updateWorkOrder`, and `logService` ignored HTTP failure statuses and had no loading/double-submit guards.
3. **Mobile layout failure (`P1`):** `grid-template-columns: 1fr 1fr` had no responsive breakpoint; at `390x844` mobile viewport `scrollWidth > innerWidth` (`overflow: true`).
4. **Missing UI workflows for backend capabilities (`P1`):** Backend supported `POST /api/devices`, `POST /api/work-orders`, `alerts.acknowledged`, `serviceHistory`, and `telemetry` stream, yet the UI exposed none of those views or forms (and lacked `GET /api/devices` and `PATCH /api/alerts/{id}/ack`).
5. **Weak server validation & DB error leakage (`P1`):** Raw Postgres SQLSTATE errors were returned in HTTP `400` JSON responses; negative `downtimeMinutes`, out-of-bounds telemetry, and invalid enum values were not checked before DB queries; telemetry/alerts/work-orders lacked DB transactions and deduplication.
6. **File length & test hygiene (`P2`):** `main.go` (`408` lines) and `+page.svelte` (`208` lines) exceeded the 200-line guideline; `TestBioWatchLiveIntegration` polluted the live dev database without cleanup.

## 2. Documentation vs. Reality Discrepancies (Baseline)
- `docs/SECURITY_AND_RELIABILITY.md` claimed *"Server-side validation enforces required fields and numeric/domain bounds on write endpoints."* — **False at baseline** (`temperatureC`, `vibrationMmS`, `powerWatts`, `pressureKpa`, `downtimeMinutes`, `priority`, `criticality` lacked bounds/domain validation).
- `docs/FEATURE_REFERENCE.md` and `PROJECT_STATUS.md` claimed `"IMPLEMENTED AND VERIFIED"` with zero browser E2E tests and a broken work-order completion button.

## 3. Baseline vs. Post-Remediation Evidence
- **Baseline:** 3 Go tests passed (polluting live DB), 2 Vitest unit tests passed, 0 E2E tests, mobile overflow `true`, UI `Complete` button failing with HTTP 404.
- **Post-Remediation:** 4 Go tests passed (`go test -count=1 -v ./...` with isolated test device + cleanup + NATS assertion), 2 Vitest unit tests passed, 1 comprehensive Playwright E2E test passed across desktop (`1440x900`), tablet (`768x1024`), and mobile (`390x844`) with zero unexpected console/page errors and zero horizontal overflow, plus clean SvelteKit production build (`vite build`).
