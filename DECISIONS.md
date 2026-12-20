# BioWatch Architectural Decisions
- **TimescaleDB Hypertable**: `device_telemetry` is partitioned as a TimescaleDB hypertable on `recorded_at` for efficient time-series ingestion and range queries.
- **Prometheus & Grafana Profile**: `/metrics` is exposed directly by the Go API; Prometheus and Grafana run under the optional `monitoring` Docker Compose profile.
