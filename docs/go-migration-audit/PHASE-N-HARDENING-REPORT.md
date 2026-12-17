# Phase N — Pre-Merge Go Backend Hardening & Repository Cleanup Report

**Date:** 2026-12-17  
**Branch:** `feature/go-backend-migration`  
**Starting HEAD:** `c07aea5f6c2ff322551548afd4df464475a36e68`  
**Verdict:** **PHASE N PASS** (Staging live cluster & Alertmanager runtime remain unverified while staging K3s access is offline)

---

## 1. Confirmed Findings & Implemented Fixes

### 1.1 Duplicate Rate-Limiter Execution (Task 1) — CONFIRMED & FIXED
- **What changed:** Removed the redundant `/auth` (`ar.Use(deps.RateLimiter.Middleware("auth"))`) and attendance (`attLimiter`) middleware mounts in `services/backend/internal/http/server/router.go` and `services/backend/internal/modules/attendance/attendance.go`. The global `RateLimiter.Middleware("general")` already dispatches `/auth/*` and `/v1/attendance/{mark,sync-offline,generate-qr}` by path, so every request now executes the rate limiter **exactly once**.
- **Tests added:** `TestRateLimiterExecutesOncePerRequest` in `services/backend/internal/http/server/server_test.go` covering `POST /auth/refresh`, failed `/auth/*`, `POST /v1/attendance/mark`, `POST /v1/attendance/generate-qr`, `POST /v1/attendance/sync-offline`, and `GET /v1/events`.

### 1.2 Go Image Publication & Gated Deployment Pipeline (Task 2) — CONFIRMED & FIXED
- **What changed:**
  - Added `.github/workflows/go-images.yml` to build and publish immutable commit-SHA-tagged images (`ghcr.io/nst-sdc/nst-go-api:<sha>`, `ghcr.io/nst-sdc/nst-go-worker:<sha>`, `ghcr.io/nst-sdc/nst-migrate:<sha>`) from `docker/Dockerfile.go-api`, `docker/Dockerfile.go-worker`, and `docker/Dockerfile.migrate`.
  - Added `.github/workflows/go-deploy.yml` gated strictly behind `workflow_dispatch` (`environment: staging | production`) and protected GitHub Environment approval. Uses `kustomize edit set image` to pin commit-SHA tags (explicitly rejecting `:latest`), runs the forward-only Prisma migration Job, and rolls out `nst-api` and `nst-worker`.
  - Preserved `.github/workflows/deploy.yml` untouched for the existing Node.js deployment and rollback path.
- **Limitation:** GHCR image publication was not executed from this local session; workflow syntax (`actionlint`) and all three Docker builds passed locally.

### 1.3 Batched CSV Student Imports (Task 3) — CONFIRMED & FIXED
- **What changed:** Replaced the per-row `INSERT` loop in `importStudentsCSV` (`services/backend/internal/modules/admin/users.go`) with a single `unnest($1::text[])` batch insert preserving email normalization, `ON CONFLICT (normalized_email) DO NOTHING`, audit fields, transaction rollback, and the 5,000-row cap.
- **Tests added:** `TestImportStudentsCSVValidation` and `TestAdminIntegrationCSVBatchOverridesAndRoles` in `services/backend/internal/modules/admin/admin_test.go` (empty CSV, invalid header/CSV, >5,000 rows, mixed-case + duplicate emails, repeated import, and 5,000-row batch against PgBouncer `QueryExecModeExec`).

### 1.4 Bounded Admin Rate-Limit Override Pagination (Task 4) — CONFIRMED & FIXED
- **What changed:** Added `httputil.ParseLimit(r, 50, 200)` and `LIMIT $1` to `listRateLimitOverrides` in `services/backend/internal/modules/admin/ops.go`.
- **Tests added:** `TestListRateLimitOverridesLimitBounds` and 60-row PgBouncer integration verification in `services/backend/internal/modules/admin/admin_test.go`.

### 1.5 Single-Pass JWT Verification (Task 5) — CONFIRMED & FIXED
- **What changed:** Added an unexported context key (`WithVerifiedClaims` / `verifiedClaimsFromContext`) in `services/backend/internal/auth/jwt.go`, wired `SetRequestUserExtractor` in `services/backend/internal/http/middleware/ratelimit.go` and `services/backend/cmd/api/main.go`, and updated `auth.Service.Authenticate` (`services/backend/internal/auth/service.go`) to reuse verified claims only when `rawToken` matches the in-process context entry (never trusting HTTP headers).
- **Tests added:** `TestSinglePassJWTVerification` in `services/backend/internal/auth/auth_test.go`.

### 1.6 High-Risk Business-Module Tests (Task 6) — ADDED
- **Added:**
  - `services/backend/internal/modules/admin/admin_test.go` (CSV batch import, role mutation authz, rate-limit override pagination)
  - `services/backend/internal/modules/events/events_test.go` (event creation, `DRAFT` -> `submit-for-approval` -> `approve`, `PUBLIC` visibility, `STUDENT` and cross-club `FACULTY_MENTOR` rejection)
  - `services/backend/internal/modules/clubs/clubs_test.go` (cross-club `CLUB_ADMIN` isolation, `FACULTY_MENTOR` membership-mutation rejection, primary-club analytics scoping)
- **Remaining untested Go modules (honest scope):** `academics`, `dashboard`, `eventforms`, `eventresults`, `fielddefs`, `notifications`, `policies`, `projects`, `students`, and `users` still have no dedicated `*_test.go` files (their routes are exercised by E2E and CI suites).

### 1.7 Monitoring & Alertmanager Configuration (Task 7) — ADDED (RUNTIME UNVERIFIED)
- **What changed:** Added `infrastructure/monitoring/prometheus-rules.yaml` (alerts for `NSTApiHigh5xxRate`, `NSTApiReplicasUnavailable`, `NSTApiDown`, `NSTWorkerDown`, `NSTWorkerQueueBacklogHigh`, `NSTWorkerDeadLetterGrowth`, `NSTWorkerExpoErrorsBurst`, and `NSTDatabaseOrPgBouncerUnhealthy`) and `infrastructure/monitoring/alertmanager-config.yaml` (secret-file-referenced webhook receivers, zero hardcoded credentials).
- **Limitation:** Runtime alert evaluation and receiver delivery remain **unverified** while the staging K3s cluster is offline.

### 1.8 Unused OpenAPI Server Stubs & `itoa` Helpers (Tasks 8 & 9) — CONFIRMED & CLEANED
- **What changed:**
  - Removed `std-http-server: true` from `services/backend/api/openapi/codegen.yaml` and regenerated `services/backend/internal/http/openapi/openapi.gen.go` (`1,660` -> `595` lines), preserving `models: true`, `embedded-spec: true`, and `nethttpmw.OapiRequestValidator` in `openapi_test.go`.
  - Replaced private `itoa` helpers in `clubs.go`, `admin/users.go`, and `events.go` with `strconv.Itoa`.
  - Removed untracked `scripts/ci/__pycache__/`.
  - Preserved `apps/api/`, `apps/worker/`, Prisma migrations, `AGENTS.md`, and all audit/decision docs.

