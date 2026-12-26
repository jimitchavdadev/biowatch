# BioWatch — Medical Equipment Reliability & Telemetry Platform

![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat-square&logo=go&logoColor=white)
![SvelteKit](https://img.shields.io/badge/SvelteKit-Svelte%205-FF3E00?style=flat-square&logo=svelte&logoColor=white)
![TimescaleDB](https://img.shields.io/badge/TimescaleDB-PG16-FDB515?style=flat-square&logo=postgresql&logoColor=black)
![NATS](https://img.shields.io/badge/NATS-2.10-27AAE1?style=flat-square)
![Prometheus](https://img.shields.io/badge/Prometheus-Metrics-E6522C?style=flat-square&logo=prometheus&logoColor=white)

**BioWatch** is a full-stack clinical engineering and biomedical equipment reliability platform. It ingests time-series equipment telemetry into a **TimescaleDB** hypertable, evaluates threshold rules to publish real-time alerts over **NATS**, auto-escalates critical breaches into deduplicated technician **work orders**, tracks preventive maintenance (PM) schedules and downtime logs, and exposes fleet availability KPIs and **Prometheus** metrics.

---

## Table of Contents

- [Real-World Problem & Value Proposition](#real-world-problem--value-proposition)
- [Key Capabilities](#key-capabilities)
- [Application Screenshots](#application-screenshots)
- [Technology Stack](#technology-stack)
- [System Architecture](#system-architecture)
- [Major Workflows](#major-workflows)
- [Core Modules & Directory Structure](#core-modules--directory-structure)
- [Database & Data Model Overview](#database--data-model-overview)
- [API & Integration Overview](#api--integration-overview)
- [Authentication & Security Approach](#authentication--security-approach)
- [Installation & Local Setup](#installation--local-setup)
- [Environment Configuration](#environment-configuration)
- [Running the Application](#running-the-application)
- [Running Automated Tests](#running-automated-tests)
- [Verification Results](#verification-results)
- [Limitations & Known Issues](#limitations--known-issues)
- [Development Roadmap](#development-roadmap)
- [Documentation Index](#documentation-index)
- [Contributing](#contributing)

---

## Real-World Problem & Value Proposition

Hospital biomedical engineering teams (BMETs) manage critical assets such as MRI scanners, ventilators, infusion pumps, and patient monitors. Unplanned downtime or missed preventive maintenance directly affects clinical capacity and patient safety. BioWatch consolidates:

- **Time-series telemetry ingestion** (`device_telemetry` TimescaleDB hypertable) with deterministic threshold evaluation (`CRITICAL`, `WARNING`, `INFO`).
- **Transactional alert escalation** inside `pgx.Tx` transactions that persist alerts and deduplicate open auto-escalated work orders so repeated threshold breaches do not flood technician queues.
- **Event-driven NATS notifications** (`biowatch.alerts`) and **Prometheus `/metrics`** instrumentation for operational observability.
- **Preventive maintenance & downtime accounting** computing fleet availability percentages directly from logged service downtime.

---

## Key Capabilities

| Capability | Description | Verification Status |
|---|---|---|
| **Device Registry** | Register medical equipment with unique serial numbers, department assignment, criticality tier, and operating thresholds; live search filtering. | Verified (Go integration + Playwright E2E) |
| **Telemetry Ingestion & Thresholding** | Ingest temperature, vibration, voltage, and utilization readings into TimescaleDB; evaluate warning/critical bounds. | Verified (Go unit + integration + Playwright E2E) |
| **Alerting & Acknowledgment** | Persist triggered alerts, publish to NATS `biowatch.alerts`, and acknowledge active alerts via `PATCH /api/alerts/{id}/ack`. | Verified (Go + NATS + Playwright E2E) |
| **Work Order Lifecycle** | Auto-escalate `CRITICAL` alerts to `OPEN` work orders (with deduplication), create manual work orders, and transition `OPEN -> IN_PROGRESS -> COMPLETED`. | Verified (Go integration + Playwright E2E) |
| **Service & PM Tracking** | Log technician maintenance visits, downtime minutes, and next PM due dates; compute fleet availability KPIs. | Verified (Go + Vitest + Playwright E2E) |
| **Observability** | Export Prometheus counters/gauges at `/metrics` with Docker profiles for Prometheus (`9096`) and Grafana (`3006`). | Verified (Go `/metrics` test) |

---

## Application Screenshots

All screenshots below were captured directly from the live running SvelteKit + Go + TimescaleDB + NATS application using headless Chromium.

| Desktop Dashboard | Device Registration Form |
|---|---|
| ![BioWatch Dashboard](docs/assets/screenshots/dashboard.png) | ![BioWatch Device Registration](docs/assets/screenshots/device-registration.png) |

| Critical Telemetry & Alert Escalation | Mobile Responsive Layout (`390x844`) |
|---|---|
| ![BioWatch Telemetry Alert](docs/assets/screenshots/telemetry-alert-workflow.png) | ![BioWatch Mobile Dashboard](docs/assets/screenshots/mobile-dashboard.png) |

| Screenshot | Demonstrated State | Verified Against |
|---|---|---|
| `dashboard.png` | Live fleet KPIs, seeded devices, telemetry stream, alerts, and work orders | `biowatch.spec.ts` |
| `device-registration.png` | Inline device registration form with validation | `biowatch.spec.ts` |
| `telemetry-alert-workflow.png` | Critical temperature ingestion (`58°C`), alert creation, and auto-escalated work order | `biowatch.spec.ts` |
| `mobile-dashboard.png` | Responsive single-column stacking at `390x844` with zero horizontal overflow | `biowatch.spec.ts` |

---

## Technology Stack

- **Backend**: Go (`net/http` `ServeMux`), `pgx/v5` (`pgxpool`), `nats.go`, `prometheus/client_golang`
- **Frontend**: SvelteKit 2, Svelte 5 (Runes), TypeScript 5.7, Vite 6
- **Data & Messaging**: TimescaleDB (PostgreSQL 16 hypertable), NATS 2.10
- **Observability**: Prometheus, Grafana (optional Docker Compose `monitoring` profile)
- **Testing**: `go test`, Vitest, Playwright (headless Chromium)

---

## System Architecture

```mermaid
flowchart LR
    UI["SvelteKit 5 UI (:4106)"] -->|HTTP/JSON| API["Go REST API (:8086 / :8106)"]
    API -->|pgxpool / pgx.Tx| TSDB[("TimescaleDB PG16\nHypertable + Relational Tables")]
    API -->|Publish biowatch.alerts| NATS["NATS Broker (:4226)"]
    API -->|/metrics| PROM["Prometheus (:9096)"]
    PROM --> GRAF["Grafana (:3006)"]
```

---

## Major Workflows

1. **Telemetry -> Alert -> Work Order Escalation**:
   - `POST /api/telemetry` validates device existence (`404` if missing) and numeric bounds (`400` on out-of-range metrics).
   - Evaluates warning/critical thresholds in `internal/reliability/threshold.go`.
   - Inside a PostgreSQL transaction (`pgx.Tx`), inserts the telemetry row, creates an `alerts` record if a threshold is breached, and creates or deduplicates an `OPEN` work order for `CRITICAL` alerts.
   - Publishes an alert event to NATS (`biowatch.alerts`) and increments Prometheus counters.
2. **Maintenance & Availability Calculation**:
   - `POST /api/service-records` records technician name, notes, downtime minutes, and updates `medical_devices.next_pm_due_at`.
   - `GET /api/dashboard` aggregates open alerts, overdue PMs, and downtime-based fleet availability.

---

## Core Modules & Directory Structure

```text
biowatch/
├── backend/
│   ├── cmd/api/
│   │   ├── main.go                  # Server entrypoint & graceful shutdown
│   │   └── main_test.go             # API entrypoint tests
│   ├── internal/
│   │   ├── reliability/
│   │   │   ├── threshold.go         # Pure threshold, PM, and availability logic
│   │   │   └── threshold_test.go    # Unit tests for threshold evaluation
│   │   └── server/
│   │       ├── server.go            # Router, middleware, CORS, Prometheus metrics
│   │       ├── seed.go              # Idempotent demo equipment & telemetry seeding
│   │       ├── handlers_devices.go  # GET/POST /api/devices
│   │       ├── handlers_telemetry.go# POST /api/telemetry
│   │       ├── handlers_ops.go      # Alerts ack, work orders, service records
│   │       ├── handlers_dashboard.go# Aggregated KPI & stream endpoint
│   │       └── server_test.go       # Live TimescaleDB/NATS integration tests
│   └── migrations/
│       └── 001_biowatch_schema.sql  # Hypertable, constraints, indexes
├── frontend/
│   ├── src/
│   │   ├── lib/
│   │   │   ├── api.ts               # Typed API client
│   │   │   ├── metrics.ts           # Availability band & downtime helpers
│   │   │   └── components/          # Modular Svelte 5 UI components
│   │   └── routes/+page.svelte      # Main BioWatch dashboard page
│   └── e2e/biowatch.spec.ts         # Full Playwright browser E2E suite
├── monitoring/prometheus.yml        # Prometheus scrape config
├── docs/                            # Architecture, audit, security & test reports
├── docker-compose.yml               # TimescaleDB, NATS, Prometheus, Grafana
└── docker-compose.host.yml          # Host-network override for restricted environments
```

---

## Database & Data Model Overview

Defined in `backend/migrations/001_biowatch_schema.sql`:
- `medical_devices`: Asset registry with unique `serial_number`, criticality tier, temperature/vibration thresholds, and `next_pm_due_at`.
- `device_telemetry`: TimescaleDB hypertable partitioned on `recorded_at` storing temperature, vibration, voltage, and utilization.
- `alerts`: Threshold breach records (`WARNING`, `CRITICAL`) with acknowledgment state (`acknowledged`, `acknowledged_at`).
- `work_orders`: Technician work orders (`OPEN`, `IN_PROGRESS`, `COMPLETED`) linked to devices and optional triggering alerts.
- `service_records`: Maintenance history and `downtime_minutes` feeding availability calculations.

---

## API & Integration Overview

| Method & Path | Purpose | Status Codes |
|---|---|---|
| `GET /api/health` | Liveness & DB readiness check | `200`, `503` |
| `GET /api/dashboard` | Fleet KPIs, recent telemetry, active alerts, work orders, service logs | `200`, `500` |
| `GET /api/devices` | List registered medical devices | `200`, `500` |
| `POST /api/devices` | Register a new medical device | `201`, `400`, `409` |
| `POST /api/telemetry` | Ingest telemetry & trigger transactional alert/WO escalation | `201`, `400`, `404` |
| `PATCH /api/alerts/{id}/ack` | Acknowledge an alert | `200`, `400`, `404` |
| `POST /api/work-orders` | Create manual technician work order | `201`, `400`, `404` |
| `PATCH /api/work-orders/{id}/status` | Transition work order status (`OPEN`, `IN_PROGRESS`, `COMPLETED`) | `200`, `400`, `404` |
| `POST /api/service-records` | Record maintenance & downtime | `201`, `400`, `404` |
| `GET /metrics` | Prometheus metrics exposition | `200` |

---

## Authentication & Security Approach

- **Current State**: BioWatch is intentionally scoped as a single-tenant demonstration platform without user authentication on API routes.
- **Implemented Controls**:
  - Parameterized SQL queries via `pgx` (no SQL string interpolation).
  - Strict JSON decoding (`DisallowUnknownFields`), UUID path parameter validation, and numeric range validation on telemetry/service inputs.
  - Explicit CORS origin allowlist (`http://localhost:4106`, `http://127.0.0.1:4106` by default) and standard security headers.

---

## Installation & Local Setup

### Prerequisites
- Go `1.23+`
- Node.js `20+` & npm
- Docker & Docker Compose

### Setup Steps

```bash
cp .env.example .env

# Start TimescaleDB (port 5506) and NATS (port 4226)
docker compose -f docker-compose.yml -f docker-compose.host.yml up -d timescaledb nats
# (Use `docker compose up -d timescaledb nats` if standard bridge networking is supported)

# Install frontend dependencies
cd frontend && npm install && cd ..
```

---

## Environment Configuration

Key variables in `.env.example`:

| Variable | Default | Description |
|---|---|---|
| `POSTGRES_USER` | `biowatch` | TimescaleDB username |
| `POSTGRES_PASSWORD` | `biowatch_dev_secret` | TimescaleDB password |
| `POSTGRES_DB` | `biowatch` | Database name |
| `POSTGRES_PORT` | `5506` | Exposed PostgreSQL/TimescaleDB port |
| `NATS_PORT` | `4226` | NATS client port |
| `API_PORT` | `8086` | Go backend HTTP port |

---

## Running the Application

```bash
# Terminal 1: Start Go backend
cd backend
go run ./cmd/api

# Terminal 2: Start SvelteKit frontend (http://localhost:4106)
cd frontend
npm run dev -- --port 4106
```

Optional monitoring stack (Prometheus `9096` + Grafana `3006`):

```bash
docker compose --profile monitoring up -d
```

---

## Running Automated Tests

```bash
# Go unit & live TimescaleDB/NATS integration tests (requires running DB/NATS)
cd backend && go test -count=1 -v ./...

# Frontend unit tests (Vitest)
cd frontend && npm test

# Production build check
cd frontend && npm run build

# End-to-End browser suite (requires live backend + frontend)
cd frontend && npm run test:e2e
```

---

## Verification Results

All checks were executed against the live stack after remediation:

- **Go Test Suite (`go test -count=1 -v ./...`)**: Passed (threshold logic, live TimescaleDB endpoints, validation bounds, NATS publishing, Prometheus `/metrics`).
- **Frontend Unit Tests (`npm test`)**: `2/2` Vitest tests passed.
- **Frontend Build (`npm run build`)**: Succeeded cleanly.
- **Playwright E2E (`biowatch.spec.ts`)**: `1/1` full-stack scenario passed across desktop (`1440x900`), tablet (`768x1024`), and mobile (`390x844`) with zero horizontal overflow and zero unexpected console/page errors.
- **Audit Gate**: **D — Demonstration Ready** (see [FINAL_QUALITY_REPORT.md](docs/FINAL_QUALITY_REPORT.md)).

---

## Limitations & Known Issues

- **No API Authentication/RBAC**: Endpoints are unauthenticated; deploying to a multi-user or hospital network requires adding JWT/OIDC middleware and role-based authorization.
- **NATS Core vs. JetStream**: Alerts use core NATS pub/sub without durable JetStream consumers.
- **Schema Initialization**: Migrations execute via Docker init SQL (`001_biowatch_schema.sql`) rather than an explicit Go migration binary (`goose` / `golang-migrate`).
- **Pagination**: `/api/devices` and `/api/dashboard` return bounded lists without cursor pagination for very large fleets.

---

## Development Roadmap

1. Add JWT/OIDC authentication and role guards (`ADMIN`, `BMET`, `INGEST`).
2. Adopt NATS JetStream for durable alert delivery and dead-letter replay.
3. Add device editing/decommissioning UI and time-series telemetry trend charts.
4. Integrate `goose` or `golang-migrate` for versioned schema migrations.

---

## Documentation Index

- [Project Overview](docs/PROJECT_OVERVIEW.md) · [System Architecture](docs/SYSTEM_ARCHITECTURE.md) · [API & Integrations](docs/API_AND_INTEGRATIONS.md)
- [Database & Data Model](docs/DATABASE_AND_DATA_MODEL.md) · [Development & Setup](docs/DEVELOPMENT_AND_SETUP.md) · [Testing & Quality](docs/TESTING_AND_QUALITY.md)
- [Initial Audit Report](docs/AUDIT_REPORT.md) · [Feature Verification Matrix](docs/FEATURE_VERIFICATION_MATRIX.md) · [Defect Register](docs/DEFECT_REGISTER.md)
- [Security Audit](docs/SECURITY_AUDIT.md) · [E2E Test Report](docs/E2E_TEST_REPORT.md) · [Final Quality Report](docs/FINAL_QUALITY_REPORT.md)

---

## Contributing

1. Branch from `dev` (`git checkout -b feat/<topic>`).
2. Keep Go and Svelte source files modular and concise (`<=200` lines per file).
3. Run `go test -count=1 ./...`, `npm test`, and `npm run build` before opening a pull request.

## License

Copyright 2026 Jimit Chavda. Licensed under the [Apache License, Version 2.0](LICENSE).
