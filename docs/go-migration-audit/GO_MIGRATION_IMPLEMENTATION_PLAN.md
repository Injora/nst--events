# Go Migration Implementation Plan

Phased, dependency-ordered plan from foundation to production cutover. Effort estimates are relative (`S`, `M`, `L`, `XL`).

---

## Phase-Specific Approval Gates (`DEC-01`–`DEC-13`)

**Phase A is unblocked** (`DEC-01` and `DEC-02` are `APPROVED`) and may proceed without pre-approving `DEC-04`, `DEC-05`, `DEC-07`, or `DEC-08`, provided Phase A does not commit to unresolved database execution, rate-limiting, authorization, or attendance crypto behavior.

| Gate / Decision | Status | Phase Blocked Until Resolved |
|---|---|---|
| `DEC-08` — PgBouncer transaction pooling & `pgx` execution mode | `PROPOSED` | **Before Phase B database configuration is finalized** |
| `DEC-05` — Multi-replica rate limiting (`RATE_LIMIT_REPLICAS=6` + recovery) | `PROPOSED` | **Before Phase C rate-limiting implementation is finalized** |
| `DEC-07` — `FACULTY_MENTOR` matrix & dead/stub route behavior | `PROPOSED` | **Before Phase D authorization implementation is finalized** |
| `DEC-04` — Attendance QR protocol, `[0,-1]` window & offline disablement | `APPROVED` (`2026-12-17`) | Phase F unblocked (`ADR-005` reconciliation & DB `EXECUTE` revoke required in Phase F) |

```text
Phase A (Unblocked: Go 1.27.5 workspace, OpenAPI 3.1 scaffold, CI/lint)
   │
   ▼ [Gate: DEC-08]
Phase B (DB, Prisma Migrate authority, sqlc schema.sql, WithUserContext, DirectConn)
   │
   ▼ [Gate: DEC-05]
Phase C (Chi HTTP, net/http.Server timeouts, rate-limit + reconnect reload, metrics)
   │
   ▼ [Gate: DEC-07]
Phase D (Google OAuth/OIDC checks, JWT, refresh rotation, RBAC)
   │
   ├──────────────────────────────────────────────────────────────────────┐
   ▼                                                                      ▼
Phase E (Standard Domains) ─▶ [Gate: DEC-04] ─▶ Phase F (Reg/Attendance)  Phase G (Worker)
   │                                              │                       │
   └──────────────────────────▶ Phase H (SSE) ◀───┴───────────────────────┘
                                    │
                                    ▼
                        Phase I (Frontend & Golden Contract Parity)
                                    │
                                    ▼
                        Phase J (Load, PgBouncer, -race & Security Validation)
                                    │
                                    ▼
                        Phase K (Pinned Dockerfiles, K3s Staging, CI/CD)
                                    │
                                    ▼
                        Phase L (Pre-Launch Cutover & Final Sign-Off)
```

---

## Phase A — Migration Foundation (`Effort: M`) — *Unblocked*
- **Objective**: Establish `services/backend/` Go `1.27.5` workspace (`DEC-02`), OpenAPI 3.1 scaffolding (`DEC-10`), pinned codegen/lint tooling, and CI skeleton without committing to unresolved DB/auth/rate-limit/TOTP behavior.
- **Tasks**: Initialize `services/backend/go.mod` (`go 1.27.5`), `golangci-lint`, `slog` conventions, RFC 7807 `problem` package, pinned `sqlc v1.31.1`, `oapi-codegen v2.8.1` (`runtime v1.9.0`, `nethttp-middleware v1.3.1`), `openapi-typescript v7.13.0`, `@redocly/cli 2.87.0`, and initial `services/backend/api/openapi/openapi.yaml` scaffolding from `@nst/shared`.
- **Dependencies**: None (`DEC-01`, `DEC-02`, `DEC-10` `APPROVED`).
- **Exit Criteria**: `go build ./...`, `go test -race ./...`, OpenAPI lint, and codegen compile verification (proving `oapi-codegen v2.8.1` generated code builds cleanly against `runtime v1.9.0` and `nethttp-middleware v1.3.1`) pass in CI.

## Phase B — Database Layer (`Effort: L`) — *Gate: `DEC-08` before finalizing DB config*
- **Objective**: Connect Go to PostgreSQL 16 + PostGIS + PgBouncer while retaining Prisma Migrate as the single migration-history authority (`DEC-06`) and enforcing `WithUserContext` (`DEC-11`).
- **Tasks**:
  - Run the `DEC-08` integration test matrix against `edoburu/pgbouncer:v1.23.1-p3` (`POOL_MODE=transaction`, `scram-sha-256`, `max_prepared_statements` unset/disabled) starting with `pgx.QueryExecModeExec` to select and approve `pgxpool` `DefaultQueryExecMode`.
  - Implement reproducible `sqlc` schema workflow: apply Prisma migrations to disposable Postgres 16 + PostGIS -> `pg_dump --schema-only` -> `services/backend/db/schema.sql` (with deterministic filter if `sqlc v1.31.1` rejects procedural/extension DDL) -> CI schema-parity check.
  - Implement `DirectConn` (`DIRECT_DATABASE_URL`, `DEC-09`), mandatory `WithUserContext` (`set_config('app.user_id', ..., true)`), and SQLSTATE (`U0001`–`U0056`, `23505`) error mapper.
- **Dependencies**: Phase A; **`DEC-08` approval before finalizing `pgx` config**.
- **Exit Criteria**: `DEC-08` 8-point PgBouncer matrix, `sqlc` CI parity, `WithUserContext` RLS isolation (`nst_app` `NOBYPASSRLS`), and `pgTAP` suite pass.

## Phase C — Core Backend Infrastructure (`Effort: M`) — *Gate: `DEC-05` before finalizing rate limiter*
- **Objective**: Recreate Express middleware pipeline in `chi` with safe `net/http.Server` and SSE timeout controls.
- **Tasks**:
  - Configure `net/http.Server` (`ReadHeaderTimeout: 5s`, `ReadTimeout: 0`, `WriteTimeout: 0`, `IdleTimeout: 90s`, `MaxHeaderBytes: 64KiB`) and route-specific `http.MaxBytesReader` + `http.ResponseController` read/write deadlines (`15s` standard JSON; `60s` / `2MB` for `/v1/admin/students/import`).
  - Implement `config` + `assertProductionConfig`, `requestid`, `slog` redaction logger, Prometheus metrics (`nst_api_*`), security headers, CORS, `version-check` (`426`), `/health`, `/ready`, `/metrics`, and graceful `SIGTERM` shutdown.
  - Implement rate limiting (`RATE_LIMIT_REPLICAS=6` fixed-topology correction per `DEC-05`), `rate_limit_settings` cache initialized at startup and refreshed on `PGListener` reconnect, removing duplicate `attendanceRateLimiter`.
- **Dependencies**: Phase B; **`DEC-05` approval before finalizing rate-limiting implementation**.
- **Exit Criteria**: Middleware unit tests, `/metrics` Grafana query parity, and rate-limit disconnect/reconnect cache-reload test pass.

## Phase D — Authentication & Authorization (`Effort: L`) — *Gate: `DEC-07` before finalizing authz*
- **Objective**: Achieve 100% parity on Google OAuth/OIDC, JWT, cookies, refresh rotation, and RBAC.
- **Tasks**:
  - Implement `/auth/google`, `/auth/google/callback`, `/auth/mobile/login-id-token`, `/auth/mobile/exchange`, `/auth/refresh` (5s grace + family revocation), `/auth/logout`, `auth_events` telemetry.
  - Explicitly implement and test all OAuth/OIDC checks (`idtoken.Validate` signature/iss/exp/aud + independent `state` cookie check + one-time `nonce` comparison & replay rejection + `email_verified` + `ALLOWED_EMAIL_DOMAINS` + `lookup_authorized_student`).
  - Implement `authenticate` (`securityVersion` DB check) and RBAC middlewares matching the `DEC-07` `FACULTY_MENTOR` matrix.
- **Dependencies**: Phase C; **`DEC-07` approval before finalizing authorization**.
- **Exit Criteria**: OAuth/OIDC replay & domain rejection tests, refresh reuse race test, `FACULTY_MENTOR` RBAC matrix tests, and Playwright `auth-verification.spec.ts` pass.

## Phase E — Standard Business Domains (`Effort: XL`, *parallelizable by module*)
- **Objective**: Migrate CRUD/query/workflow domains in dependency order (`users`, `academics`, `policies`, `fielddefs`, `clubs`, `students`, `events`, `eventforms`, `eventresults`, `projects`, `notifications`, `dashboard`, `admin` 10 sub-routers).
- **Dependencies**: Phase D.
- **Exit Criteria**: Every endpoint in `API_ENDPOINT_INVENTORY.md` passes OpenAPI 3.1 validation, golden JSON diffing, and `WithUserContext` RLS tests.

## Phase F — Critical Business Logic: Registrations, Teams & Attendance (`Effort: L`) — *Gate: `DEC-04` before attendance*
- **Objective**: Port concurrency-critical and crypto-critical domains with zero invariant regression.
- **Tasks**:
  - `registrations` & `teams` wrappers calling `register_event`, `cancel_registration`, `create_team`, `join_team`, `leave_team`, `transfer_leadership` + form response upserts.
  - **After `DEC-04` protocol verification & `ADR-005` reconciliation**: port `totp.go` (`crypto/hmac` + `subtle.ConstantTimeCompare`), `mark_attendance_v5`, `sync_offline_attendance_v9` (max 1,000), CSV export, disputes, and `LOCATION_VERIFICATION_FAILED` masking.
- **Dependencies**: Phase E (`events`, `users`); **`DEC-04` approval & `ADR-005` reconciliation before attendance implementation**.
- **Exit Criteria**: Parallel `WaitGroup` capacity/waitlist race tests, TOTP 11-point verification checklist, PostGIS geofence, and device-collision tests pass.

## Phase G — Background Worker (`Effort: M`, *can run parallel with Phases E–F after Phase B*)
- **Objective**: Replace `apps/worker` with `cmd/worker` (`DEC-03`, `DEC-12`).
- **Tasks**: Implement `FOR UPDATE SKIP LOCKED` poller on `notification_jobs` (`WORKER_CONCURRENCY = 5`), stale `PROCESSING` recovery, native `net/http` Expo Push v2 client, receipt polling + exponential backoff (`30s`, `2m`, `10m`, max 4), `DeviceNotRegistered` token cleanup, `form-release-sweep`, `rate-limits-purge`, `auth-events-retention`, `notification-jobs-retention`, and `:3002` `/health`, `/ready`, `/metrics`.
- **Dependencies**: Phase B.
- **Exit Criteria**: Worker `SKIP LOCKED` concurrency tests and `httptest.Server` Expo push/retry/receipt/cleanup tests pass under `-race`.

## Phase H — SSE & Real-Time Features (`Effort: M`)
- **Objective**: Port `/v1/events/:id/live` and `/v1/notifications/live` using `DirectConn` (`DEC-09`) and `ResponseController` write deadlines.
- **Tasks**: Implement `PGListener` reconnect, ref-counted channel subscriptions (`0 <-> 1` `LISTEN/UNLISTEN`), per-client bounded channel (`cap 32`, drop slow consumers), 30s heartbeats, 45s per-write `SetWriteDeadline` + `Flush()`, `X-Accel-Buffering: no`, and `?token=` / `Authorization` auth.
- **Dependencies**: Phase D, Phase E (`events`, `notifications`).
- **Exit Criteria**: Long-lived SSE survival test (> ordinary API request timeout), k6 `05-sse.js`, and `goleak` goroutine check pass.

## Phase I — Frontend & Contract Integration (`Effort: M`)
- **Objective**: Verify `apps/dashboard` and `apps/mobile` work unmodified against Go API (`DEC-10`).
- **Tasks**: Validate OpenAPI 3.1 generated TypeScript types against `@nst/shared` (nullable, `oneOf`/discriminators, enums, `snake_case`/`camelCase`, RFC 7807 errors), golden JSON fixtures, HTTP `Date` clock sync, `426` version gate, CSV upload, and SSE updates.
- **Dependencies**: Phases F, G, H.
- **Exit Criteria**: Zero frontend business-logic changes required.

## Phase J — Performance & Security Validation (`Effort: M`) — COMPLETE
- **Objective**: Benchmark Go vs Node.js and validate multi-replica, PgBouncer, and security posture.
- **Tasks**: Run `tests/load/scenarios/01-smoke.js`–`05-sse.js` (k6), 6-replica rate-limit integration & disconnect/reconnect tests (`DEC-05`), `go test -race`, hot-path `Benchmark*` allocation profiling, PgBouncer saturation & fault-injection testing, and security regression checks (`govulncheck`, `pnpm audit`).
- **Dependencies**: Phase I.
- **Exit Criteria**: Verified in [PHASE-J-VALIDATION-REPORT.md](./PHASE-J-VALIDATION-REPORT.md). All 5 k6 scenarios, Go hot-path benchmarks, `-race` unit/integration suites, and `govulncheck` passed cleanly.

## Phase K — Docker & Kubernetes Migration (`Effort: M`) — COMPLETE (MANIFESTS, IMAGES & CI)
- **Objective**: Containerize Go `1.27.5` binaries and update K3s manifests & CI/CD safely.
- **Tasks**: Multi-stage `golang:1.27.5-alpine@sha256:5f45016684b61f62471a0fb44e9f5db16a4583df2cd2897c8e601123415c124d` -> `gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab` Dockerfiles (`Dockerfile.go-api`, `Dockerfile.go-worker`, `Dockerfile.migrate`), Kustomize base + `dev`/`staging`/`production` overlays under `infrastructure/kubernetes/go/`, `RATE_LIMIT_REPLICAS=6`, `PGX_EXEC_MODE=exec`, `DIRECT_DATABASE_URL`, `ATTENDANCE_OFFLINE_SYNC_ENABLED=false`, Trivy + CycloneDX SBOM CI job in `.github/workflows/go-backend-ci.yml`, and hardened container smoke tests.
- **Dependencies**: Phase J.
- **Exit Criteria**: Documented in [PHASE-K-IMPLEMENTATION-PLAN.md](./PHASE-K-IMPLEMENTATION-PLAN.md). Local container smoke tests, Kustomize rendering, and CI checks pass; live cluster rollout & `deploy.yml` cutover deferred to Phase L.

## Phase L — Final Verification & Launch Readiness (`Effort: S`) — COMPLETE (CONDITIONAL GO; STAGING CLUSTER BLOCKED)
- **Objective**: Pre-launch sign-off across security, database, API parity, and cluster operations before production cutover.
- **Exit Criteria**: Documented in [PHASE-L-LAUNCH-READINESS-REPORT.md](./PHASE-L-LAUNCH-READINESS-REPORT.md). All software, database, PgBouncer (`nst_worker` + `nst_app`), backup/restore, dependency, and hosted CI gates pass; live K3s staging rollout blocked on unreachable `rancher` cluster context. Production cutover awaits explicit project-owner authorization.
