# BioWatch Testing

- **Go (`cd backend && go test -count=1 -v ./...`)**: Verifies telemetry threshold evaluation, PM due-date logic, fleet availability percentage, live TimescaleDB endpoints, validation bounds, NATS alert delivery, and Prometheus `/metrics`.
- **Vitest (`cd frontend && npm test`)**: Verifies availability health-band classification and downtime formatting.
- **Playwright E2E (`cd frontend && npm run test:e2e`)**: Verifies end-to-end UI workflows, reload persistence, error states, and responsive layouts (`1440x900`, `768x1024`, `390x844`) against the live Go API + TimescaleDB + NATS stack.
