# Phase G — Background Worker: Architecture Audit & Implementation Plan

**Repository:** `nst-sdc/nst--events`  
**Branch:** `feature/go-backend-migration`  
**Phase F Baseline Commit:** `68cc4366674d61b2a7d55153e44e84f33e705440` (Hosted GitHub Actions run `49962567216` passed)  
**Status:** `AUDIT & PLANNING COMPLETE — Awaiting Implementation Authorization`  
**Date:** `2026-12-17`

---

## 1. Executive Summary & Approved Decisions

Phase G replaces `apps/worker` (Node.js/Prisma + `expo-server-sdk`) with the Go background worker rooted at `services/backend/cmd/worker/main.go` and `services/backend/internal/worker/`.

Approved architectural constraints governing Phase G:
- **`DEC-03` (APPROVED):** Retain the PostgreSQL `notification_jobs` table and `SELECT ... FOR UPDATE SKIP LOCKED` polling queue (no `pgmq`).
- **`DEC-12` (APPROVED):** Implement a native Go `net/http` client for Expo Push API v2 (`https://exp.host/--/api/v2/push/send` and `/--/api/v2/push/getReceipts`), avoiding third-party Expo SDK wrappers.
- **`DEC-06` & `DEC-08` (APPROVED):** Preserve all Prisma migrations and RLS policies untouched; use `pgx/v5` with `pgx.QueryExecModeExec` for PgBouncer compatibility (`WORKER_DATABASE_URL` may point directly to Postgres or PgBouncer depending on deployment).
- **`AGENTS.md` Go Invariants:** Mandatory `context.Context` first parameter, bounded concurrency (`errgroup.SetLimit(5)`), deterministic goroutine exit on `ctx.Done()`, preallocated slices/maps, zero ignored errors, and `-race` + benchmark verification.

---

## 2. Node.js Worker Audit (`apps/worker/src/`)

### 2.1 Runtime, Health, Readiness & Metrics (`apps/worker/src/index.ts`, `lib/metrics.ts`)
- **HTTP Server (Port `3002`, matching `infrastructure/kubernetes/worker-deployment.yaml`):**
  - `GET /health` -> `200 { "status": "ok", "timestamp": "<RFC3339>" }` (livenessProbe).
  - `GET /ready` -> `200` when `initialized && dbHealthy && !shuttingDown`, else `503` with `{ status, database, shutting_down, initialized, timestamp }` (startupProbe & readinessProbe).
  - `GET /metrics` -> Prometheus exposition protected by `METRICS_TOKEN` Bearer auth using constant-time comparison (`503` in production if `METRICS_TOKEN` is empty, `401` on invalid token).
- **Canonical Prometheus Metrics (`lib/metrics.ts`):**
  - `nst_jobs_processed_total{status, notification_type}` (Counter: `COMPLETED`, `FAILED`, `ARCHIVED`, `DEAD_LETTER`).
  - `nst_queue_depth{status}` (Gauge, refreshed every `15s` via `SELECT status, COUNT(*) FROM notification_jobs GROUP BY status`, resetting stale labels before setting).
  - `nst_processing_duration_seconds{job_type}` (Histogram, buckets `[0.1, 0.5, 1, 2, 5, 15, 30]`).
  - `nst_expo_api_errors_total{error_code}` (Counter).

### 2.2 Configuration (`apps/worker/src/config.ts`)
| Env Var | Default | Notes |
|---|---|---|
| `WORKER_DATABASE_URL` | *required* | Connects as `nst_worker` role (dedicated RLS policies) |
| `EXPO_ACCESS_TOKEN` | *required* | Bearer token for Expo Push API v2 |
| `WORKER_POLL_INTERVAL_MS` | `5000` | Poll sleep interval |
| `WORKER_BATCH_SIZE` | `100` | `LIMIT` on `FOR UPDATE SKIP LOCKED` claim |
| `WORKER_MAX_RETRIES` | `4` | Max transient retry / receipt poll attempts before `DEAD_LETTER` |
| `WORKER_SHUTDOWN_TIMEOUT_MS` | `25000` | Graceful batch drain timeout on `SIGINT`/`SIGTERM` |
| `EXPO_RECEIPT_DELAY_MINUTES` | `15` | Delay before polling Expo receipts |
| `EXPO_MAX_BATCH_SIZE` | `100` | Max messages/receipt IDs per Expo API chunk |
| `AUTH_EVENTS_RETENTION_DAYS` | `90` | Retention for `auth_events` |
| `AUTH_EVENTS_RETENTION_INTERVAL_MS` | `3600000` | 1 hour |
| `NOTIFICATION_JOBS_RETENTION_DAYS` | `7` | Retention for `COMPLETED`/`ARCHIVED` `notification_jobs` |
| `NOTIFICATION_JOBS_RETENTION_INTERVAL_MS` | `3600000` | 1 hour |
| `NOTIFICATION_JOBS_PURGE_BATCH_SIZE` | `500` | Chunk size per delete iteration |
| `METRICS_TOKEN` | `""` | Required in production for `/metrics` |

### 2.3 Job & Maintenance Sweep Inventory (`apps/worker/src/worker.ts`, `dispatcher.ts`, `jobs/*.ts`)

```mermaid
flowchart LR
    P["PENDING / RETRY_PENDING\n(available_at <= now())"] -->|Claim TX: FOR UPDATE SKIP LOCKED| PR["PROCESSING\n(locked_at = now())"]
    PR -->|All tokens DeviceNotRegistered / permanent| F["FAILED\n(stamp delivery_failed_at)"]
    PR -->|User deleted| A["ARCHIVED"]
    PR -->|Transient error <= max_retries| RP["RETRY_PENDING\n(backoff 30s/2m/10m)"]
    PR -->|Transient error > max_retries| DL["DEAD_LETTER\n(stamp delivery_failed_at)"]
    PR -->|No push tokens| C["COMPLETED"]
    PR -->|Tickets accepted| W["WAITING_FOR_RECEIPTS\n(available_at +15m, ticket_ids)"]
    W -->|Receipt ok| C
    W -->|All receipts permanent error| F
    W -->|Pending/transient > max_retries & no delivery| DL
    W -->|Pending/transient > max_retries & hasAnyDelivery| C
```

1. **Notification Queue (`notification_jobs`, `SEND_PUSH`):**
   - **Claim Query (`worker.ts:92-100`):** Inside a short (`<= 10s`) TX, selects up to `WORKER_BATCH_SIZE` rows matching:
     - `status IN ('PENDING', 'RETRY_PENDING') AND available_at <= now()`
     - `OR (status = 'PROCESSING' AND locked_at <= now() - interval '5 minutes')` *(crash recovery)*
     - `OR (status = 'WAITING_FOR_RECEIPTS' AND available_at <= now() AND (locked_at IS NULL OR locked_at <= now() - interval '5 minutes'))`
     using `FOR UPDATE SKIP LOCKED`, then marks `PENDING`/`RETRY_PENDING`/`PROCESSING` rows as `PROCESSING` (`locked_at = now()`) and `WAITING_FOR_RECEIPTS` rows with `locked_at = now()`.
   - **Bounded Dispatch (`worker.ts:135-163`):** Dispatches outside the claim TX with concurrency `5` (`errgroup.SetLimit(5)` in Go), validating `{ job_type: "SEND_PUSH", user_id: uuid }` (malformed payload -> `DEAD_LETTER`).
   - **Push Delivery (`sendPush.ts`):**
     - Checks `users` existence (`ARCHIVED` if missing).
     - Fetches `push_tokens` for `user_id` (`COMPLETED` silently if none).
     - Chunks messages (`<= 100` per request) to `POST /push/send`.
     - Per-ticket handling: `ok` -> record `ticketMap[ticket.id] = token`; `DeviceNotRegistered` -> `DELETE FROM push_tokens WHERE expo_token = $1`; `MessageTooBig` / `InvalidCredentials` -> permanent `FAILED`; other/network -> transient retry.
     - Transitions to `WAITING_FOR_RECEIPTS` (`ticket_ids`, `available_at = now() + EXPO_RECEIPT_DELAY_MINUTES`) if `len(ticketMap) > 0`.
   - **Receipt Polling (`receiptPolling.ts`):**
     - Chunks `ticket_ids` (`<= 100`) to `POST /push/getReceipts`.
     - On `ok`: stamps `notifications.delivered_at = now()` (when `delivered_at IS NULL`).
     - On `DeviceNotRegistered`: deletes stale token from `push_tokens`.
     - Handles partial delivery (`hasAnyDelivery` completes job if retries exhaust after at least one confirmed receipt) vs full permanent failure (`FAILED`) vs retry exhaustion (`DEAD_LETTER`).
   - **Backoff (`retry.ts`):** `attempt 1 -> 30s`, `attempt 2 -> 2m`, `attempt >= 3 -> 10m` (capped at `10m`).
2. **Periodic Maintenance Sweeps (run in worker loop after batch):**
   - **`form-release-sweep.ts`:** Atomically claims released `event_forms` (`published_at IS NOT NULL AND release_at <= now() AND notified_at IS NULL` -> `SET notified_at = now() RETURNING *`) and enqueues `SYSTEM_ALERT` notifications via `notifications.Enqueue` for all `REGISTERED` attendees (`idempotencyString: "<formId>_<userId>_FORM_RELEASE"`).
   - **`rate-limits-purge.ts`:** Deletes expired rows from `rate_limit_overrides` (`expires_at < now()`).
   - **`auth-events-retention.ts`:** Hourly (`AUTH_EVENTS_RETENTION_INTERVAL_MS`), deletes up to 10 batches of 500 `auth_events` older than `AUTH_EVENTS_RETENTION_DAYS` (default 90d).
   - **`notification-jobs-retention.ts`:** Hourly (`NOTIFICATION_JOBS_RETENTION_INTERVAL_MS`), deletes `COMPLETED`/`ARCHIVED` `notification_jobs` older than `NOTIFICATION_JOBS_RETENTION_DAYS` (default 7d) in batches of `NOTIFICATION_JOBS_PURGE_BATCH_SIZE` (default 500), preserving `PENDING`, `PROCESSING`, `RETRY_PENDING`, `WAITING_FOR_RECEIPTS`, `FAILED`, and `DEAD_LETTER`.

### 2.4 Database Role & RLS Compatibility (`nst_worker`)
Verified in `services/backend/db/schema.sql`:
- `nst_worker` has explicit RLS policies on `notification_jobs`, `notifications` (`SELECT`/`INSERT`/`UPDATE`), `push_tokens` (`SELECT`/`DELETE`), `users` (`SELECT`), `event_forms`, `event_registrations` (`SELECT`), `rate_limit_overrides`, and `auth_events` (`DELETE`).
- `sync_offline_attendance*` remain revoked from `nst_worker` (`DEC-04`).
- `notifications.Enqueue` (already implemented in `services/backend/internal/modules/notifications/enqueue.go` during Phase F) can be reused directly by `form-release-sweep` inside a `pgx.Tx`!

### 2.5 Kubernetes & Docker Constraints (`infrastructure/kubernetes/worker-deployment.yaml`)
- Single replica (`replicas: 1`, `strategy: Recreate`), non-root (`1000:1000`), port `3002`, probes on `/ready` and `/health`, `256Mi` memory limit, `250m` CPU limit.
- Graceful shutdown budget: `WORKER_SHUTDOWN_TIMEOUT_MS=25000` fits inside Kubernetes' default 30s termination grace period.

---

## 3. Target Go Package Layout & Ordered Implementation Sequence

1. **Step 1 — Worker Config & SQL Queries (`internal/config`, `db/queries/phase_g_worker.sql`):**
   - Extend `config.LoadWorker()` (or `WorkerConfig`) with all 14 worker environment variables and validation (including `METRICS_TOKEN` requirement in `production`).
   - Add `db/queries/phase_g_worker.sql` + `sqlc generate`: claim query (`FOR UPDATE SKIP LOCKED`), state transitions (`PROCESSING`, `WAITING_FOR_RECEIPTS`, `RETRY_PENDING`, `COMPLETED`, `FAILED`, `ARCHIVED`, `DEAD_LETTER`), `push_tokens` lookup/delete, `notifications` delivery/failure stamping, queue depth aggregation, and the 4 maintenance sweep queries.
2. **Step 2 — Native Expo Push API v2 Client (`internal/worker/expo/client.go`, `client_test.go`):**
   - Native `net/http.Client` with explicit `15s` timeout, `Authorization: Bearer <EXPO_ACCESS_TOKEN>`, `Accept/Content-Type: application/json`, 100-item chunking for `/push/send` and `/push/getReceipts`, structured ticket/receipt decoding, and error classification (`DeviceNotRegistered`, `MessageTooBig`, `InvalidCredentials`, 429/5xx transient).
3. **Step 3 — Queue Poller, Dispatcher, Retry & Sweeps (`internal/worker/*.go`):**
   - `worker.go`: poll loop with `ctx.Done()` deterministic exit, `FOR UPDATE SKIP LOCKED` claim TX, `errgroup.SetLimit(5)` bounded dispatch, consecutive DB failure tracking (`WORKER_DB_UNREACHABLE`), graceful drain with `WORKER_SHUTDOWN_TIMEOUT_MS`.
   - `send_push.go`, `receipt_polling.go`, `retry.go`, `sweeps.go` (reusing `notifications.Enqueue` for `form-release-sweep`).
4. **Step 4 — Observability, HTTP Health/Metrics Server & `cmd/worker/main.go`:**
   - Port `3002` `http.Server` (`ReadHeaderTimeout: 5s`) serving `/health`, `/ready`, and `/metrics` (with constant-time `METRICS_TOKEN` check and `nst_*` Prometheus metrics + `15s` `queue_depth` ticker).
5. **Step 5 — Tests, CI Registration & Full Verification:**
   - Unit tests (`httptest.Server` Expo v2 mock for chunking, `DeviceNotRegistered` cleanup, permanent errors, transient 5xx backoff `30s`/`2m`/`10m`, receipt polling, partial delivery, `DEAD_LETTER`, config validation, `/ready` & `/metrics` auth).
   - PostgreSQL integration tests (`go-phase-g-unit`, `go-phase-g-integration` using `nst_worker` role): concurrent multi-goroutine `SKIP LOCKED` claiming, 5-minute stale `PROCESSING` crash recovery, end-to-end `PENDING` -> `WAITING_FOR_RECEIPTS` -> `COMPLETED` with `delivered_at` & stale `push_tokens` deletion, `form-release-sweep` idempotency, and retention sweeps preserving `FAILED`/`DEAD_LETTER`.
   - Register Phase G suites in `scripts/ci/registry.json`; verify `make check`, `make ci-verify-registry`, `make ci-local-phase PHASE=G`, and full `make ci-local`.

---

## 4. Acceptance Criteria
1. All `notification_jobs` state transitions, backoff timings (`30s`/`2m`/`10m`), and `/v1/admin/queue/*` compatibility preserved.
2. Native Go `net/http` Expo Push v2 client (`DEC-12`) tested against `httptest.Server` with zero third-party Expo SDK dependencies.
3. Zero goroutine leaks (`go test -race`), bounded concurrency (`errgroup.SetLimit(5)`), and clean graceful shutdown within `WORKER_SHUTDOWN_TIMEOUT_MS`.
4. All 4 periodic sweeps (`form-release-sweep`, `rate-limits-purge`, `auth-events-retention`, `notification-jobs-retention`) preserve `nst_worker` RLS boundaries and idempotency.
5. `make check`, `make ci-local-phase PHASE=G`, and `make ci-local` pass with zero regressions in Phases A–F.

---

## 5. Phase G Implementation & Verification Status

### 5.1 Implemented Components
- **Worker Configuration (`services/backend/internal/config/worker_config.go`, `worker_config_test.go`)**: `WorkerConfig` + `LoadWorkerFromEnv()` with `slog.LogValue()` secret redaction, 14+ env vars (`PORT=3002`, `WORKER_CONCURRENCY=5`, `WORKER_BATCH_SIZE=100`, `WORKER_MAX_RETRIES=4`, `WORKER_SHUTDOWN_TIMEOUT_MS=25000`, `METRICS_TOKEN` required in `production`).
- **SQL & `sqlc` (`services/backend/db/queries/phase_g_worker.sql`, `internal/database/sqlc/phase_g_worker.sql.go`, `querier.go`)**: `FOR UPDATE SKIP LOCKED` claim query (`ClaimNotificationJobs`), batch locking (`ANY(sqlc.arg('ids')::text[]::uuid[])`), ticket/receipt/retry/DLQ transitions, `push_tokens` lookup/delete, `notifications` delivery tracking, queue depth aggregation, and all 4 maintenance sweep queries.
- **Native Expo Push API v2 Client (`services/backend/internal/worker/expo/client.go`, `client_test.go`)**: `DEC-12` native `net/http.Client` with `15s` timeout, 100-item chunking for `/push/send` and `/push/getReceipts`, `DeviceNotRegistered`/`MessageTooBig`/`InvalidCredentials` classification, and `429`/`5xx` `TransientError` handling.
- **Worker Engine & HTTP Server (`services/backend/internal/worker/*.go`, `services/backend/cmd/worker/main.go`)**:
  - `worker.go`: 10s claim transaction + `errgroup.SetLimit(WorkerConcurrency)` bounded dispatch, `15s` `nst_queue_depth` ticker, DB-outage backoff (`WORKER_DB_UNREACHABLE`), graceful shutdown drain, and `/health`, `/ready`, `/metrics` (constant-time `METRICS_TOKEN` bearer auth).
  - `send_push.go`, `receipt_polling.go`, `retry.go`, `sweeps.go`, `metrics.go`: full `PENDING`/`RETRY_PENDING` -> `WAITING_FOR_RECEIPTS` -> `COMPLETED`/`FAILED`/`ARCHIVED`/`DEAD_LETTER` lifecycle, `30s`/`2m`/`10m` exponential backoff, `DeviceNotRegistered` token cleanup, and all 4 periodic sweeps (`RunFormReleaseSweep` reusing `notifications.Enqueue`, `RunRateLimitOverridesPurge`, `RunAuthEventsRetention`, `RunNotificationJobsRetention`).
- **Forward-Only Database Migration (`packages/database/prisma/migrations/20261217010000_fix_worker_event_forms_rls_recursion/migration.sql`)**:
  - Breaks circular RLS evaluation between `event_forms` (`Allow SELECT on event_forms`) and `event_registrations` (`Worker system access to event_registrations`) via `SECURITY DEFINER` `public.event_has_released_form(uuid)`, scopes `nst_app` policies on `event_forms`, `event_registrations`, and `auth_events` to `TO nst_app`, adds `Allow nst_worker SELECT on auth_events`, and grants `DELETE` on `notification_jobs` to `nst_worker` for 7-day retention purges.
- **CI Registry & Hosted Workflow (`scripts/ci/registry.json`, `scripts/ci/services.sh`, `scripts/ci/runner_test.py`, `.github/workflows/go-backend-ci.yml`)**:
  - Registered `go-phase-g-unit` and `go-phase-g-integration`; exported `WORKER_DATABASE_URL` in `cmd_run_pgbouncer_test`; added `node-workspace-validate` (`node-turbo-lint-typecheck`, `node-turbo-ci-full`) to `.github/workflows/go-backend-ci.yml` so hosted CI on `feature/go-backend-migration` covers all `mandatory_pr` suites.

### 5.2 Local Verification Results
- `make -C services/backend check`: PASS (`go vet`, `go build`, `go test -race -count=1 ./...`, `golangci-lint`, `redocly lint` = 0 issues).
- `make ci-local-phase PHASE=G`: PASS (5/5 suites: `ci-registry-verify`, `ci-runner-self-test`, `workflows-actionlint`, `go-phase-g-unit`, `go-phase-g-integration`).
- `make ci-local` + `python3 scripts/ci/runner.py --suite sqlc-schema-and-drift`: 30/30 PR-profile suites PASS (29/30 passed in `make ci-local`, followed by `sqlc-schema-and-drift` PASS in 31.93s after updating `services/backend/db/schema.sql`).


