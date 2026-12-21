# Security and Reliability — BioWatch: Medical Equipment Reliability (H06)

**Verification Status:** `REMEDIATED AND VERIFIED`

## 1. Input Validation & Data Protection
- Server-side validation enforces UUID format, unknown-field rejection, enum values (`HIGH`/`MEDIUM`/`LOW`, `IN_PROGRESS`/`COMPLETED`, `PREVENTIVE`/`CORRECTIVE`/`CALIBRATION`), and numeric domain bounds on write endpoints.
- Parameterized `pgx` SQL queries prevent SQL injection; database constraint errors are sanitized before returning HTTP `400`/`409`.
- `CORS_ORIGIN` defaults to `http://localhost:4106` (no wildcard `*`), alongside `X-Content-Type-Options: nosniff` and `X-Frame-Options: DENY`.
- Environment configuration is separated into `.env` (gitignored) and `.env.example`.

## 2. Reliability Controls
- Multi-table telemetry escalation, work-order updates, and preventive maintenance updates execute inside PostgreSQL transactions (`pgx.Tx`).
- Auto-escalated `HIGH` work orders are deduplicated when an open auto-escalated work order already exists for the device.
- HTTP server configures read/write/idle timeouts and graceful `SIGINT`/`SIGTERM` shutdown.

## 3. Known Limitations
- API endpoints are unauthenticated in this baseline architecture; JWT/OIDC auth, RBAC, TLS termination, and rate limiting are required before production exposure (see `docs/SECURITY_AUDIT.md`).
