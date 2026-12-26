# API and Integrations — BioWatch: Medical Equipment Reliability (H06)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. API Architecture
JSON-over-HTTP REST API serving the SvelteKit frontend, Prometheus scraper (`/metrics`), and automated test clients, with NATS alert publishing (`biowatch.alerts`).

## 2. Implemented Endpoints
- `GET /metrics` — Prometheus exposition endpoint (`biowatch_telemetry_ingested_total`, `biowatch_alerts_triggered_total`)
- `GET /api/health` — TimescaleDB ping and NATS connectivity status
- `GET /api/dashboard` — Fleet KPIs, devices, alerts, work orders, service history, and recent telemetry
- `GET /api/devices` — List devices with PM due calculation
- `POST /api/devices` — Register device (`409` on duplicate serial number)
- `POST /api/telemetry` — Transactional TimescaleDB telemetry ingestion, threshold alerting, deduplicated critical work-order escalation, and NATS publish
- `PATCH /api/alerts/{id}/ack` — Acknowledge an alert
- `POST /api/work-orders` — Create a manual work order
- `PATCH /api/work-orders/{id}/status` — Transition work order (`IN_PROGRESS`, `COMPLETED`) and restore `ONLINE` status when no open `HIGH` work orders remain
- `POST /api/service-history` — Record preventive, corrective, or calibration maintenance and downtime

## 3. Validation & Error Responses
- `Decode` enforces `DisallowUnknownFields()`, UUID format checks, enum validation, and physical numeric bounds (`400 Bad Request`).
- Duplicate serial numbers return `409 Conflict`.
- Missing resources return `404 Not Found`.
