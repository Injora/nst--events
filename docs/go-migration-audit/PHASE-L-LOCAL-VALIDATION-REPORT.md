# Phase L — Local End-to-End Go Backend Validation Report

**Date:** 2026-12-17  
**Branch:** `feature/go-backend-migration`  
**Commit:** `b829517e35019a0bb5557d790f671ca02379c5f6`  
**Environment:** macOS 27.2.1 (Build 26B131), 10 CPU cores, 16 GB RAM  
**Verdict:** **PASS (Local Full-Stack E2E Validated; Mobile Simulator/Device & Real Expo Push Not Executed)**

---

## 1. Local Validation Topology

All components ran in an isolated local validation environment without modifying `main`, production configurations, or pre-existing local Docker containers (`nst-postgres` on port `5440`, `backend-*`):

- **PostgreSQL 16 + PostGIS (`nst-ci-postgres`):** `127.0.0.1:15432`, 158 Prisma migrations applied via `docker/Dockerfile.migrate` (`nst-migrate:local-e2e`).
- **PgBouncer (`nst-ci-pgbouncer`):** `127.0.0.1:16432`, transaction pooling with `AUTH_QUERY` SCRAM-SHA-256.
- **Go API (`e2e-api-0`..`e2e-api-5`):** 6 hardened containers built from `docker/Dockerfile.go-api` (`nst-go-api:local-e2e`) with `--read-only --cap-drop=ALL --security-opt=no-new-privileges`, `RATE_LIMIT_REPLICAS=6`, `PGX_EXEC_MODE=exec`, `DATABASE_URL` via PgBouncer (`pgbouncer:6432`), and `DIRECT_DATABASE_URL` via PostgreSQL (`postgres:5432`).
- **Go Worker (`e2e-worker`):** 1 hardened container built from `docker/Dockerfile.go-worker` (`nst-go-worker:local-e2e`) with `--read-only --cap-drop=ALL --security-opt=no-new-privileges`, `WORKER_DATABASE_URL` via PgBouncer (`pgbouncer:6432` as `nst_worker`), `EXPO_API_BASE_URL=http://host.docker.internal:18099`, port `127.0.0.1:18182:3002`.
- **Traefik v3.3 (`e2e-traefik`):** `127.0.0.1:18080`, `flushInterval: "-1"` for SSE streaming, `/ready` health checks (`1s` interval), load-balancing across `e2e-api-0..5`.
- **Mock Expo Push API v2:** Local HTTP server on `0.0.0.0:18099` supporting `/push/send`, `/push/getReceipts`, `DeviceNotRegistered` responses, and `503` fault injection.
- **Next.js 16.4.6 Dashboard:** `http://127.0.0.1:13000` configured with `NEXT_PUBLIC_API_URL=http://127.0.0.1:18080` and `INTERNAL_API_URL=http://127.0.0.1:18080`.

---

## 2. Verification Results Summary

| Check Area | Outcome | Key Observed Evidence |
| --- | --- | --- |
| **Container Image Builds & Prisma Migrate** | **PASS** | `nst-go-api:local-e2e`, `nst-go-worker:local-e2e`, and `nst-migrate:local-e2e` built cleanly; `nst-migrate:local-e2e` verified `158 migrations found in prisma/migrations`, `No pending migrations to apply`. |
| **Health, Readiness & Metrics Gates** | **PASS** | Traefik `/health` = `200`, `/ready` = `200`; Worker `/health` = `200`, `/ready` = `200`, `/metrics` unauthenticated = `401`, `/metrics` with bearer token = `200`. |
| **API, Auth, DEC-04 & DEC-07 E2E** | **PASS** | Individual registration (`201`), team creation on team event (`201`), online TOTP attendance mark (`201`), duplicate mark (`409`), future-epoch TOTP rejection, `POST /v1/attendance/sync-offline` returning `403` (`OFFLINE_SYNC_DISABLED`), primary `FACULTY_MENTOR` CSV export (`200`), and secondary-club `FACULTY_MENTOR` isolation (`403`). |
| **Worker + PgBouncer + Mock Expo E2E** | **PASS** | `SEND_PUSH` jobs consumed via `nst_worker` through PgBouncer; valid push token reached `WAITING_FOR_RECEIPTS`; `DeviceNotRegistered` token triggered permanent failure (`FAILED`) and deleted the invalid row from `push_tokens`. |
| **Traefik SSE (`LISTEN/NOTIFY`) E2E** | **PASS** | `POST /v1/sse/ticket` (`200`) -> `GET /v1/notifications/live?ticket=...` (`200`) streamed `pg_notify` `E2E_LIVE_PING` event cleanly through Traefik (`flushInterval: "-1"`). |
| **Next.js Dashboard (Playwright Chromium)** | **PASS** | `6/6` routes (`/`, `/login`, `/events`, `/clubs`, `/privacy-policy`, `/event/e2e-event-1797495920943`) returned HTTP `200`, non-empty titles, `pageErrors: 0`, `server5xx: 0`. |
| **6-Replica Resilience & Recovery** | **PASS** | `24/24` `/health` requests `200`; stopping `e2e-api-2` yielded `18/18` (`ok=18 fail=0`) via Traefik `/ready` healthCheck and recovered to `200` on restart; `e2e-worker` `SIGTERM` exited cleanly (`ExitCode=0`) and restarted `/ready=200`; Mock Expo `503` transitioned job to `RETRY_PENDING:1` and recovered to `WAITING_FOR_RECEIPTS:1` once Expo returned `200`. |
| **k6 Smoke & Attendance Burst (100 seeded users)** | **PASS** | `01-smoke.js`: `180/180` checks (`100%`), `0.00%` errors, `avg=6.3ms`, `p95=16.52ms`. `04-attendance.js`: `458/458` checks (`100%`), `0.00%` unexpected errors, `avg=10.12ms`, `p95=16.18ms`. Per-API container memory `52.37–59.02 MiB` (`0.20–0.26%` CPU). |
| **Go Verification (`make check`)** | **PASS** | `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`, `golangci-lint` (`0 issues`), and `redocly lint` (`api/openapi/openapi.yaml` valid). |
| **K8s Kustomize Validation** | **PASS** | `k8s-kustomize-validate` passed (`0.41s`) across `base`, `overlays/dev`, `overlays/staging`, and `overlays/production`. |
| **Mobile & Shared Suites** | **PASS** | `@nst/mobile typecheck` PASS; `@nst/mobile test` `38/38` files (`491/491` tests) PASS; `@nst/shared test` `5/5` files (`33/33` tests) PASS. |
| **Live Mobile Simulator / Physical Device** | **NOT TESTED** | No iOS Simulator booted and `adb` not installed on validation host; tested via `@nst/mobile` unit/integration suite and API contract checks instead. |
| **Real Expo Push Delivery** | **NOT TESTED** | Deliberately mocked via local Expo Push API v2 server to avoid sending real push notifications during local validation. |

---

## 3. Defects Found & Resolved During Validation

No defects were found in the Go API, Go Worker, Prisma migrations, or Next.js Dashboard source code. All initial failures encountered during validation were test-harness mismatches in the temporary E2E driver (`/tmp/phase-l-e2e/run-e2e.mjs`) and were corrected in the harness (e.g., `ClubMembership` model name, `RegistrationMode.REQUIRED`, team-event `team_name` payload, `PushToken.expoToken`/`deviceId` fields, worker `job_type: "SEND_PUSH"`, and Traefik `/ready` healthCheck configuration).

---

## 4. Reproducible Local Startup & Teardown Reference

1. Start PostgreSQL + PgBouncer and apply migrations:
   ```bash
   docker compose -p nst-events-ci -f docker-compose.ci.yml up -d postgres pgbouncer
   ./scripts/ci/prepare-db.sh
   ```
2. Build hardened local images:
   ```bash
   docker build -f docker/Dockerfile.go-api -t nst-go-api:local-e2e .
   docker build -f docker/Dockerfile.go-worker -t nst-go-worker:local-e2e .
   docker build -f docker/Dockerfile.migrate -t nst-migrate:local-e2e .
   ```
3. Teardown isolated validation stack:
   ```bash
   docker rm -f e2e-traefik e2e-worker e2e-api-0 e2e-api-1 e2e-api-2 e2e-api-3 e2e-api-4 e2e-api-5
   docker compose -p nst-events-ci -f docker-compose.ci.yml down -v
   ```

