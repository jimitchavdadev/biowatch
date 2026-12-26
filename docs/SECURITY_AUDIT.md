# Security Audit — BioWatch

## 1. Verified Security Controls (Post-Remediation)
- **SQL Injection Prevention:** All PostgreSQL/TimescaleDB queries use `pgx` parameterized placeholders (`$1`, `$2`, ...); zero string interpolation into SQL.
- **Input & JSON Hardening:** `decodeJSON` applies `http.MaxBytesReader` (1 MiB) and `DisallowUnknownFields()`; UUIDs are validated via regex before DB calls; numeric telemetry/PM readings enforce finite-number and physical domain bounds (`temp -50..200`, `vib 0..100`, `power 0..100000`, `pressure 0..5000`, `downtime 0..525600`).
- **Error Sanitization:** Raw Postgres `SQLSTATE` constraint/syntax errors are no longer returned to clients; clients receive clean `400`/`404`/`409`/`500` JSON messages.
- **HTTP & CORS Headers:** Configurable `CORS_ORIGIN` (default `http://localhost:4106`, replacing wildcard `*`), `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, and `http.Server` read/write/idle timeouts.
- **XSS:** Svelte escapes interpolated text by default; zero `{@html ...}` usage.
- **Secrets:** `.env` is gitignored; no credentials committed in source.

## 2. Unresolved Risks & Recommendations
- **No Authentication / Authorization (Open — Recommended for Production):** Endpoints (`/api/devices`, `/api/telemetry`, `/api/work-orders`, `/api/service-history`, `/metrics`) are unauthenticated because authentication was outside the BioWatch baseline scope. Before production deployment, place behind an OIDC/JWT gateway or add role-based JWT middleware (`ADMIN`, `BMET`, `TELEMETRY_INGESTOR`) and TLS termination.
- **Rate Limiting:** Telemetry ingestion has no per-device rate limiter; add token-bucket rate limiting at reverse proxy or middleware before internet/hospital-VLAN exposure.
