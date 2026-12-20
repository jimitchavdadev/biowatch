# Codebase Guide — BioWatch: Medical Equipment Reliability (H06)

**Verification Status:** `IMPLEMENTED AND VERIFIED`

## 1. Directory & File Inventory
Total tracked source/config files (excluding `node_modules`, `.next`, `.git`, build caches): **28**

```text
.env
.env.example
.gitignore
CHANGELOG.md
DECISIONS.md
PROJECT_STATUS.md
README.md
TESTING.md
docker-compose.host.yml
docker-compose.yml
backend/biowatch-api
backend/go.mod
backend/go.sum
backend/cmd/api/main.go
backend/cmd/api/main_test.go
backend/internal/reliability/threshold.go
backend/internal/reliability/threshold_test.go
backend/migrations/001_biowatch_schema.sql
frontend/package-lock.json
frontend/package.json
frontend/svelte.config.js
frontend/tsconfig.json
frontend/vite.config.ts
frontend/src/app.html
frontend/src/lib/reliability.spec.ts
frontend/src/lib/reliability.ts
frontend/src/routes/+page.svelte
monitoring/prometheus.yml
```

## 2. Entry Points & Key Files
- **Frontend entry/pages:**
- `frontend/src/routes/+page.svelte`
- **Test suites:**
- `backend/cmd/api/main_test.go`
- `backend/internal/reliability/threshold_test.go`
- `frontend/src/lib/reliability.spec.ts`

## 3. Dependency Management
- **Backend packages:** github.com/beorn7/perks, github.com/cespare/xxhash/v2, github.com/jackc/pgpassfile, github.com/jackc/pgservicefile, github.com/jackc/pgx/v5, github.com/jackc/puddle/v2, github.com/klauspost/compress, github.com/munnerz/goautoneg, github.com/nats-io/nats.go, github.com/nats-io/nkeys, github.com/nats-io/nuid, github.com/prometheus/client_golang, github.com/prometheus/client_model, github.com/prometheus/common, github.com/prometheus/procfs, golang.org/x/crypto, golang.org/x/sync, golang.org/x/sys, golang.org/x/text, google.golang.org/protobuf
- **Frontend packages:** @sveltejs/adapter-auto, @sveltejs/kit, @sveltejs/vite-plugin-svelte, svelte, typescript, vite, vitest
