# Development and Setup — BioWatch: Medical Equipment Reliability (H06)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. Environment Variables (`.env.example`)
- `POSTGRES_USER`
- `POSTGRES_PASSWORD`
- `POSTGRES_DB`
- `POSTGRES_PORT`
- `NATS_PORT`
- `MQTT_PORT`
- `API_PORT`
- `DATABASE_URL`
- `NATS_URL`
- `WEB_PORT`
- `PUBLIC_API_BASE`

## 2. Setup Instructions (from `README.md`)
# BioWatch: Medical Equipment Reliability

BioWatch improves availability of critical hospital medical equipment through TimescaleDB telemetry ingestion, threshold alerting over NATS, preventive maintenance tracking, downtime reporting, Prometheus metrics, and technician work orders.

## Technology Stack
- **Frontend**: SvelteKit, Svelte 5 (runes), TypeScript, Vitest
- **Backend**: Go, TimescaleDB (PostgreSQL 16 hypertable), NATS, Prometheus `/metrics`
- **Infrastructure**: Docker & Docker Compose (TimescaleDB `5506`, NATS `4226`, Prometheus `9096`, Grafana `3006`)

## Quick Start
```bash
cp .env.example .env
docker compose -f docker-compose.yml -f docker-compose.host.yml up -d timescaledb nats

cd backend && go run ./cmd/api     # http://localhost:8106/api (metrics: /metrics)
cd ../frontend && npm install && npm run dev   # http://localhost:4106
```

