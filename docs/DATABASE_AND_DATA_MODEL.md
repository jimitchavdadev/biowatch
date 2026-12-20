# Database and Data Model — BioWatch: Medical Equipment Reliability (H06)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. Database Technology
- Infrastructure images: grafana/grafana:latest, nats:2.10-alpine, prom/prometheus:latest, timescale/timescaledb:latest-pg16

## 2. Detected Entities / Tables
- `devices`
- `device_telemetry`
- `alerts`
- `work_orders`
- `service_history`

## 3. Entity Relationship Diagram
```mermaid
erDiagram
    devices {
        int id PK
    }
    device_telemetry {
        int id PK
    }
    alerts {
        int id PK
    }
    work_orders {
        int id PK
    }
    service_history {
        int id PK
    }
```

## 4. Migrations & Seed Data
- Schema creation and seed data are executed during service startup or via project migration commands documented in `DEVELOPMENT_AND_SETUP.md`.
