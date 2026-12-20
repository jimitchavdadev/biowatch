# Technical Decisions — BioWatch: Medical Equipment Reliability (H06)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## Recorded Architectural & Implementation Decisions
# BioWatch Architectural Decisions
- **TimescaleDB Hypertable**: `device_telemetry` is partitioned as a TimescaleDB hypertable on `recorded_at` for efficient time-series ingestion and range queries.
- **Prometheus & Grafana Profile**: `/metrics` is exposed directly by the Go API; Prometheus and Grafana run under the optional `monitoring` Docker Compose profile.

- Local Docker networking uses `docker-compose.host.yml` alongside `docker-compose.yml` on hosts where bridge `veth` creation is restricted.
