# End-to-End Test Report — BioWatch

**Execution Date:** 2026-12-20  
**Target Environment:** Go API (`http://localhost:8106/api`), SvelteKit preview (`http://localhost:4106`), TimescaleDB (`5506`), NATS (`4226`), Headless Chromium (`chrome-headless-shell` 1243).

## 1. Automated Playwright E2E Suite (`frontend/e2e/biowatch.spec.ts`)
| Step | Scenario | Expected Result | Observed Result |
|---|---|---|---|
| 1 | Initial load & seeded fleet | Displays `Siemens Magnetom Vida 3T` and KPI cards | Pass |
| 2 | Register new device (`E2E Cardiac Monitor`) | Device persisted in DB and appears in registry | Pass |
| 3 | Duplicate serial submission | Displays HTTP `409` error banner, form stays open | Pass |
| 4 | Ingest critical telemetry (`60°C`) | Triggers `CRITICAL` alert, auto-escalates work order, appears in Telemetry Stream | Pass |
| 5 | Acknowledge alert | Updates alert state to `Acknowledged` and decrements Unack Alerts KPI | Pass |
| 6 | Transition work order (`OPEN -> IN_PROGRESS -> COMPLETED`) | Updates status and restores device to `ONLINE` | Pass |
| 7 | Create manual work order & filter devices | Persists `Inspect cooling manifold`, search filters to `1` device | Pass |
| 8 | Log preventive maintenance (`R. Nair, BMET`, `35m`) & reload | Service record & downtime persist across `page.reload()` | Pass |
| 9 | Responsive viewports (`1440x900`, `768x1024`, `390x844`) | Zero horizontal overflow (`scrollWidth <= innerWidth`), zero unexpected console/page errors | Pass |

## 2. Database & Artifact Evidence
- Post-E2E TimescaleDB inspection verified: `4` rows in `devices` (all `ONLINE`), `1` row in `device_telemetry` hypertable, `1` acknowledged `CRITICAL` row in `alerts`, `2` rows in `work_orders` (`COMPLETED` + `OPEN`), `1` row in `service_history` (`PREVENTIVE`, `R. Nair, BMET`, `35` mins).
- Baseline and remediated screenshots stored in `biowatch/test-results/` (`baseline-desktop.png`, `baseline-mobile.png`, `remediated-desktop.png`, `remediated-tablet.png`, `remediated-mobile.png`).
