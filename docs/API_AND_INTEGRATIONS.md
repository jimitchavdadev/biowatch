# API and Integrations — BioWatch: Medical Equipment Reliability (H06)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. API Architecture
JSON-over-HTTP REST API serving the frontend application and automated test clients.

## 2. Detected Endpoints
- `HTTP /api/health`
- `HTTP /api/dashboard`
- `HTTP /api/devices`
- `HTTP /api/telemetry`
- `HTTP /api/work-orders`
- `HTTP /api/work-orders/`
- `HTTP /api/service-history`

## 3. Validation & Error Responses
- Malformed JSON or missing required parameters return `400 Bad Request` or `422 Unprocessable Entity`.
- Missing resources return `404 Not Found`.
