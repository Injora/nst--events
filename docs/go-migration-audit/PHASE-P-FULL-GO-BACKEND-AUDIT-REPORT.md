# Phase P — Complete NST-Events Go Backend Engineering Audit Report

**Date:** 2026-12-17  
**Branch:** `feature/go-backend-migration`  
**Audited Commit SHA:** `bd9e7675e76c30b94b0c969a5b2c62dc06423b9a` (`origin/main` baseline: `e05dbebcf0c4665fea50b0699a86b16ead085f4c`, 43 commits ahead)  
**Verdict:** **`AUDIT CONDITIONAL`** (Zero P0 findings; 2 P1 findings, 4 P2 findings, 3 P3 findings, and offline staging cluster / unverified live Alertmanager delivery remain before production cutover)

---

## 1. Audited Baseline & Architecture

- **Sole Application Backend:** Legacy `apps/api/` and `apps/worker/` were retired in Phase O (`50882f6`). `services/backend/` (Go `1.27.5`) is now the sole backend.
- **Target Topology:** 6 hardened Go API replicas (`RATE_LIMIT_REPLICAS=6`), 1 hardened Go worker (`replicas: 1`, `strategy: Recreate`), PostgreSQL 16 + PostGIS (`max_connections=300`), PgBouncer transaction pooling (`PGX_EXEC_MODE=exec`), dedicated direct PostgreSQL connections for `LISTEN/NOTIFY` (`PGListener` + `RateLimitSettingsCache`), Traefik ingress (`flushInterval: "-1"`), Next.js 16.4.6 dashboard (`apps/dashboard/`), Expo mobile (`apps/mobile/`), and standalone Prisma Migrate runner (`docker/Dockerfile.migrate`, 158 historical migrations in `packages/database/prisma/migrations/`).
- **Decisions DEC-01 through DEC-13:** Preserved in `docs/go-migration-audit/DECISION_LOG.md` and enforced in code/config.

---

## 2. Endpoint Inventory & Audit Coverage by Module

`chi` registers **244** route operations across `services/backend/internal/http/server/router.go`, `internal/http/handlers/auth.go`, `internal/modules/admin/routes.go`, and 17 domain modules:

| Module | Unit Coverage | Key Routes / Scope | Primary Auth / Guard |
| --- | --- | --- | --- |
| `auth` + `handlers/auth.go` | `26.0%` / `26.3%` | `/auth/google`, `/callback`, `/mobile/*`, `/refresh`, `/logout` | Public OAuth + `ValidateClientPlatform` + RateLimiter |
| `academics` | `0.0%` | `GET /v1/academic-batches`, `/academic-programs` | `authn` |
| `admin` | `5.0%` (+PgBouncer int.) | `/v1/admin/{users,students,audit-logs,academic-*,rate-limits,queue,analytics}` | `authn` + `RequireRole` (`PLATFORM_ADMIN`/`FACULTY_ADMIN`) |
| `attendance` | `4.6%` (+E2E) | `/v1/attendance/{mark,generate-qr,sync-offline,disputes,review}`, `/v1/events/{id}/attendance*` | `authn` + `CanManageEvent` (DEC-04/DEC-07) |
| `clubs` | `2.0%` (+PgBouncer int.) | `/clubs/*` (search, list, CRUD, members, oversight) | `authn` + `RequireRole` / `CanManageClub*` / `CanViewClubOversight` |
| `dashboard` | `0.0%` | `GET /v1/dashboard/summary` | `authn` |
| `eventforms` | `3.2%` | `/v1/events/{id}/forms*` | `authn` + `CanManageEvent` |
| `eventresults` | `10.1%` | `/v1/events/{id}/results*` | `optAuthn` / `authn` + `CanManageEvent` |
| `events` | `2.6%` (+PgBouncer int.) | `/v1/events/*` (public, CRUD, lifecycle, sessions) | `optAuthn` / `authn` + `CanManageEvent` / `CanApproveEvent` / `CanLockEvent` |
| `fielddefs` | `0.0%` | `/v1/field-definitions*` | `authn` |
| `notifications` | `0.0%` | `/v1/notifications*` | `authn` |
| `policies` | `0.0%` | `/v1/policies*`, `/v1/admin/policies*` | Public / `authn` + `RequireRole` |
| `projects` | `4.1%` | `/v1/projects*`, `/v1/admin/projects*` | `optAuthn` / `authn` + `RequireRole` |
| `registrations` | `5.2%` (+E2E) | `/v1/events/{id}/register*`, `/users/me/registrations` | `authn` + `CanManageEvent` |
| `sse` | `60.1%` | `POST /v1/sse/ticket`, `GET /v1/notifications/live`, `/v1/events/{id}/live` | `authn` / `AuthenticateSSEOrTicket` |
| `students` | `12.2%` | `/v1/students/*` | `authn` |
| `teams` | `6.8%` (+E2E) | `/v1/events/{id}/teams*`, `/v1/teams/*`, `/v1/admin/teams/*` | `authn` + `CanManageEvent` |
| `users` | `0.0%` | `/users/*`, `/v1/users/*` | `authn` |

---

## 3. Prioritized Findings (P0–P3)

### P1 — High Severity

#### `P1-01`: `production` GitHub Environment Has No Approval Protection Rules
- **Location:** GitHub Repository Environment `production` (`gh api repos/nst-sdc/nst--events/environments`), referenced by `.github/workflows/deploy.yml:34-36` and `.github/workflows/go-deploy.yml:32`.
- **Technical Explanation:** `protection_rules` on `production` is `[]` (empty). Although automatic triggers on `main` merge were removed, any collaborator with `workflow_dispatch` permission can deploy to production without a second-person approval gate.
- **Recommended Fix:** Add required reviewers to the `production` (and `staging`) GitHub Environments in GitHub Repository Settings → Environments.
- **Verification:** Re-query `gh api repos/nst-sdc/nst--events/environments` and confirm `required_reviewers` is non-empty.

#### `P1-02`: `NotificationsLive` SSE Ticket Streams Do Not Revalidate User Status/Revocation Every 60s
- **Location:** `services/backend/internal/modules/sse/ticket.go:126-137` and `services/backend/internal/modules/sse/handler.go:276-284`.
- **Technical Explanation:** When a client connects to `/v1/notifications/live?ticket=sse_v1...`, `AuthenticateSSEOrTicket` validates the 60s HMAC ticket without querying `users` (`deleted_at` / `security_version`). Inside `NotificationsLive`, `token := middleware.TokenFromRequest(r, true)` returns `""` for `?ticket=` connections, causing `revalidate` (`handler.go:277-284`) to return `true` unconditionally every 60s (`SSE_REVALIDATION_INTERVAL_MS`).
- **Affected Functionality:** Long-lived SSE notification streams remain open after user deactivation or `revoke-sessions` (`security_version` increment) if opened via `?ticket=`.
- **Recommended Fix:** Have `NotificationsLive` (and `EventsLive`) check `user` active/not-deleted status in `revalidate` using `userID` from context (or verify `security_version` embedded in `TicketClaims` against `GetUserByID`).
- **Verification:** Add a unit/integration test in `sse/handler_test.go` proving a `?ticket=` stream terminates when the user is soft-deleted or `security_version` changes.

---

### P2 — Medium Severity

#### `P2-01`: OpenAPI 3.1 Contract Covers 43 Paths vs. 244 Registered Go Routes
- **Location:** `services/backend/api/openapi/openapi.yaml` (43 path entries) vs. `services/backend/internal/http/server/router.go` + `internal/modules/*` (244 route registrations).
- **Technical Explanation:** Only core foundation/auth/health/SSE paths are currently in `openapi.yaml`; most Phase E/F business endpoints are not covered by OpenAPI schema linting or generated TypeScript contracts.
- **Recommended Fix:** Incrementally document remaining active `/v1/*` business routes in `openapi.yaml` and regenerate `openapi.gen.go` + `packages/shared/src/generated/openapi.ts`.

#### `P2-02`: Ten Go Modules Have 0%–12% Unit-Test Coverage (Total Statement Coverage: `16.1%`)
- **Location:** `services/backend/internal/modules/{academics,dashboard,fielddefs,notifications,policies,users}` (`0.0%` unit coverage) and `internal/worker/{worker.go,send_push.go,receipt_polling.go,sweeps.go}` (`17.0%` package coverage).
- **Technical Explanation:** Database-backed module handlers and worker retry/receipt loops rely primarily on full-stack E2E or env-gated integration suites rather than isolated unit/mocked tests.
- **Recommended Fix:** Add handler/service tests for `notifications`, `users`, `dashboard`, and worker `ProcessBatch` / `executeReceiptPolling` failure branches.

#### `P2-03`: JWT `Verify` Does Not Enforce `iss` (Issuer) or `aud` (Audience) Claims
- **Location:** `services/backend/internal/auth/jwt.go:60-120`.
- **Technical Explanation:** `Sign` and `Verify` validate `HS256`, `exp`, `sub` UUID, and `secVer`, but do not emit or validate `iss` or `aud` claims.
- **Recommended Fix:** Add `Issuer` and `Audience` claims in `Sign` and `jwt.WithIssuer` / `jwt.WithAudience` in `Verify` (with a coordinated rollout for active 15-min tokens).

#### `P2-04`: `Authorizer` Maps Invalid UUID Path Parameters to `403 FORBIDDEN` Instead of `400/422`
- **Location:** `services/backend/internal/http/middleware/authorize.go:96-100,141-145`.
- **Technical Explanation:** `clubGuard` and `primaryEventClubGuard` return `http.StatusForbidden` (`"Club ID is required"` / `"Event ID is required"`) whenever `getClubID(r)` or `getEventID(r)` returns an error, masking malformed UUID errors (`400`/`422`).
- **Recommended Fix:** Propagate `httputil.Error` from `getClubID`/`getEventID` via `httputil.HandleError(w, err)` before returning `403`.

---

### P3 — Low Severity

#### `P3-01`: 169 Call Sites Use `WithSystemTx` + Manual `set_config` Instead of `WithUserContextTx`
- **Location:** `services/backend/internal/database/rls.go` and `internal/modules/*`.
- **Technical Explanation:** Using `WithSystemTx` followed by manual `SELECT set_config('app.user_id', ...)` works identically when remembered, but increases human error risk in future handlers compared to `WithUserContextTx`.
- **Recommended Fix:** Prefer `WithUserContextTx` for all user-authenticated module handlers.

#### `P3-02`: `AuthenticateSSEOrTicket` Still Permits Legacy `?token=` Access JWT Query Fallback
- **Location:** `services/backend/internal/modules/sse/ticket.go:122-140`.
- **Technical Explanation:** Although the dashboard uses `?ticket=sse_v1...` (60s TTL), the server still accepts `?token=<15m_JWT>` via `middleware.AuthenticateSSE`, which places a full access JWT in query logs if used.
- **Recommended Fix:** Deprecate and remove `?token=` support once all mobile/web clients are confirmed on `POST /v1/sse/ticket`.

#### `P3-03`: Aggregate `MaxConns` (`175`) + Direct `LISTEN` (`12`) Requires PgBouncer Pool Verification Under Peak Load
- **Location:** `services/backend/internal/database/config.go:17` (`DefaultMaxConns = 25`) vs. `infrastructure/kubernetes/postgres-statefulset.yaml:47` (`max_connections=300`).
- **Technical Explanation:** 6 API replicas x 25 + 1 worker x 25 = 175 PgBouncer client slots plus 12 direct `LISTEN/NOTIFY` connections fit within `max_connections=300`, but PgBouncer `default_pool_size` / `max_client_conn` should be explicitly tuned in staging for 3,000-student burst concurrency.

---

## 4. Security, Database, Concurrency & Operational Assessment

- **Authentication & Single-Pass JWT (Phase N):** Verified safe. `WithVerifiedClaims` (`internal/auth/jwt.go`) uses an unexported context key (`verifiedClaimsContextKey{}`) bound to the exact `rawToken` string and only attached in-process after `jwtSvc.Verify`. HTTP headers cannot spoof it; tampered/mismatched tokens fall back to `s.jwt.Verify`.
- **RBAC & DEC-07:** Verified. `GlobalRole.FACULTY_MENTOR` grants no global admin privileges; `ClubRole.FACULTY_MENTOR` is restricted to primary-club oversight, event approval/lock, and attendance export (`authorize.go`).
- **Database & PgBouncer (DEC-08):** `PGX_EXEC_MODE=exec` verified compatible with PgBouncer transaction pooling (`max_prepared_statements` unset). `sync_offline_attendance` / `sync_offline_attendance_v9` execute privileges revoked from `PUBLIC`, `nst_app`, and `nst_worker`.
- **Attendance & QR (DEC-04):** `totp.go` implements constant-time HMAC-SHA256 verification over `[currentEpoch, currentEpoch - 1]` (30s default), rejecting future epochs. `syncOfflineDisabled` returns `403 OFFLINE_SYNC_DISABLED` before opening any DB transaction.
- **Worker & Concurrency:** `FOR UPDATE SKIP LOCKED` claiming, `SIGTERM` drain (`25s` budget vs `35s` K8s `terminationGracePeriodSeconds`), bounded `TelemetryLogger` semaphore, and `MemoryRateLimiter` single-execution per request (`TestRateLimiterExecutesOncePerRequest`) verified clean under `go test -race`.
- **Dockerfiles & Supply Chain:** `Dockerfile.go-api`, `Dockerfile.go-worker`, and `Dockerfile.migrate` use pinned SHA256 base digests, non-root users (`65532` / `node`), read-only rootfs compatibility, and `capabilities.drop: ["ALL"]`. `govulncheck ./...` reported **0 vulnerabilities**.

---

## 5. Executed Checks & Coverage Summary

| Check | Outcome | Observed Result |
| --- | --- | --- |
| `cd services/backend && make check` | **PASS** | `go vet`, `go build`, `go test -race -count=1`, `golangci-lint` (`0` issues), `redocly lint` valid |
| `go test -race -coverprofile=... ./...` | **PASS** | `16.1%` total statement coverage (10 domain packages `0.0%–12.2%` unit-only; DB tests env-gated) |
| `govulncheck ./...` | **PASS** | `No vulnerabilities found.` |
| `make ci-verify-registry` | **PASS** | `38` suites verified |
| `k8s-kustomize-validate` | **PASS** | `base`, `dev`, `staging`, `production` overlays valid (`0.51s`) |
| `./scripts/ci/validate-workflows.sh` | **PASS** | `actionlint: all workflows valid.` |
| Prior Phase L E2E + k6 (local, `b829517`) | **PASS** | 6-replica Traefik + PgBouncer + Worker + Mock Expo + Next.js Dashboard (`180/180` smoke, `458/458` attendance, `p95=16.18ms`) |

---

## 6. Staging-Only / Production-Only Unverified Items

1. Live K3s staging deployment (`NST-SDC | nst-adypu` unreachable due to TLS `x509` / Cloudflare Access handshake).
2. Live Prometheus rule evaluation & Alertmanager webhook delivery (`infrastructure/monitoring/*.yaml`).
3. Real Expo Push API v2 delivery & live iOS/Android physical device testing.
4. Production GitHub Environment approval enforcement (`P1-01`).

---

## 7. Prioritized Remediation Plan

1. **[P1-01]** Configure required reviewers on `production` (and `staging`) GitHub Environments.
2. **[P1-02]** Enforce DB/user-status revalidation on `?ticket=` SSE streams in `NotificationsLive`.
3. **[P2-04]** Return `400/422` instead of `403` on malformed UUIDs in `Authorizer`.
4. **[P2-02]** Add unit/mock tests for `notifications`, `users`, `dashboard`, and worker error transitions.
5. **[P2-01 / P2-03]** Expand `openapi.yaml` coverage and add JWT `iss`/`aud` validation.
6. **Staging Gate:** Restore `NST-SDC | nst-adypu` access, deploy `go-deploy.yml` to `staging`, and verify Alertmanager synthetic alert delivery.

