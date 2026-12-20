# Deployment and Operations — BioWatch: Medical Equipment Reliability (H06)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. Containerized Infrastructure
`docker-compose.yml` images:
- `grafana/grafana:latest`
- `nats:2.10-alpine`
- `prom/prometheus:latest`
- `timescale/timescaledb:latest-pg16`

## 2. Health Checks & Monitoring
- Backend exposes health endpoints (e.g., `/api/health` or `/health`) and structured logs.
- Production orchestration beyond local Docker Compose (e.g., managed cloud DB, autoscaling) is `PLANNED` unless a `k8s/` manifest is present.
