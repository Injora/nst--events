# Architecture & Migration Decision Log (Approval-Readiness)

**Date:** 2026-12-16  
**Scope:** Pre-launch Go backend migration for `nst-sdc/nst--events`  
**Status Legend:**  
- `APPROVED`: Confirmed by project owner; ready for implementation.  
- `PROPOSED`: Recommended resolution awaiting final human sign-off or pre-implementation gate verification.  
- `BLOCKED`: Cannot proceed until external dependency/conflict is resolved.

---

## Summary Index (12 `APPROVED`, 1 `PROPOSED`)

| ID | Decision Topic | Final Status | Gate / Implementation Timing |
|---|---|---|---|
| **DEC-01** | Pre-Launch Go Migration Timing | **APPROVED** | Migration proceeds pre-launch |
| **DEC-02** | Repository Topology | **APPROVED** | Monorepo `services/backend/` (Phase A) |
| **DEC-03** | Queue Architecture | **APPROVED** | `notification_jobs` + `FOR UPDATE SKIP LOCKED` (Phase G) |
| **DEC-04** | TOTP Attendance Crypto (`30s` vs `ADR-005`) | **PROPOSED** | **Gate before Phase F** attendance implementation |
| **DEC-05** | Rate Limiting Across 6 API Replicas | **APPROVED** | Fixed-topology V1 approval (`RATE_LIMIT_REPLICAS=6`) |
| **DEC-06** | Migration Tooling & Prisma History | **APPROVED** | Prisma Migrate retained as sole authority (Phase B/K) |
| **DEC-07** | `FACULTY_MENTOR` Dual-Tier Semantics & Dead Routes | **APPROVED** | Approved 2026-12-16 (`GlobalRole` vs `ClubRole` + route cleanup) |
| **DEC-08** | PostgreSQL RLS & PgBouncer Transaction Pooling | **APPROVED** | `pgx.QueryExecModeExec` default for PgBouncer `AppPool` (Phase B) |
| **DEC-09** | SSE `LISTEN/NOTIFY` Connection Isolation | **APPROVED** | Separate `DIRECT_DATABASE_URL` (Phase B/H) |
| **DEC-10** | API Contract Source of Truth | **APPROVED** | OpenAPI 3.1 + generated TS + golden JSON (Phase A/E/I) |
| **DEC-11** | Mandatory Transaction-Scoped RLS Context | **APPROVED** | `WithUserContext` required for all user-scoped queries (Phase B) |
| **DEC-12** | Expo Push Delivery in Go Worker | **APPROVED** | Native Go `net/http` client for Expo Push API v2 (Phase G) |
| **DEC-13** | Dashboard API Env Var Alignment | **APPROVED** | Align `API_INTERNAL_URL` in K8s (Phase K) |

---

## DEC-01: Pre-Launch Go Migration Timing
- **Status:** **APPROVED**
- **Technical Rationale:** Migrating before production launch avoids dual-write/live-traffic cutover complexity and delivers lower per-pod memory (`nst-api` × 6), single-binary deploys, and `-race` safety from day one. All audit warnings are launch blockers.
- **Implementation Consequences:** All 19 API modules, `apps/worker`, and integration/load parity must pass before production launch.
- **Required Tests:** Full parity suite ([MIGRATION_TEST_AND_CUTOVER_PLAN.md](./MIGRATION_TEST_AND_CUTOVER_PLAN.md)), k6 `01-smoke`–`06-mixed-10k`, Playwright `auth-verification.spec.ts`.

## DEC-02: Repository Topology
- **Status:** **APPROVED**
- **Technical Rationale:** Keeping Go inside `nst-sdc/nst--events` (`services/backend/`) enables atomic PRs across OpenAPI 3.1, `@nst/shared` generated TS types, Prisma migrations, K8s manifests, and k6 tests.
- **Implementation Consequences:** Initialize `services/backend/go.mod` (`go 1.27.5`) in Phase A; add Go CI jobs with path filters.
- **Required Tests:** CI path-filter and OpenAPI/DTO drift checks.

## DEC-03: Queue Architecture (`notification_jobs` vs. `pgmq`)
- **Status:** **APPROVED**
- **Technical Rationale:** `pgmq` is not installed anywhere in `packages/database/prisma/migrations/` (`NOT IMPLEMENTED`). `apps/worker/src/worker.ts:92-100` uses `notification_jobs` + `FOR UPDATE SKIP LOCKED` with partial indexes `idx_notification_jobs_poll` and `idx_notification_jobs_processing`.
- **Implementation Consequences:** Port `worker.ts` claim query and `enqueueNotification` to Go (`pgx` + `sqlc`); remove `pgmq` claims from docs.
- **Required Tests:** Multi-goroutine `SKIP LOCKED` claim test, stale `PROCESSING` recovery (>5m), `DEAD_LETTER` routing, and `/v1/admin/queue/*` parity.

## DEC-04: TOTP Attendance Crypto (`30s` + `session.qrSecret` vs. `ADR-005`)
- **Status:** **PROPOSED** *(Gate: must be verified and reconciled with `ADR-005` before Phase F)*
- **Evidence:** `apps/api/src/modules/attendance/totp.utils.ts:3-68` and `tests/load/lib/totp.js:1-18` implement a custom versioned token (`v1:<sessionId>:<16-char Base64URL HMAC-SHA256>`) with `TOTP_WINDOW_SECONDS = 30`, `±1` window drift, and per-session `session.qrSecret`. Canonical `ADR-005` specifies `15s` and env var `ATTENDANCE_QR_SECRET`.
- **Technical Rationale:** Retaining `30s` + `session.qrSecret` is **provisional only** (an unapproved migration assumption). Do **not** assume SHA-256 or custom truncation is canonical until verified against mobile/scanner expectations and reconciled with `ADR-005`.
- **Required Verification Checklist (Before Phase F):**
  1. HMAC digest algorithm (`SHA-256` in `totp.utils.ts:19` vs any RFC 6238 expectation).
  2. Secret generation, storage, and encoding (`attendance_sessions.qr_secret` vs `ATTENDANCE_QR_SECRET`).
  3. Time-step duration (`30s` vs `15s`).
  4. Number of digits / truncation format (16-char Base64URL string vs RFC 6238 6-digit dynamic truncation).
  5. Current time-step validation (`floor(nowMs / 30000)`).
  6. Accepted drift window (`[epoch, epoch-1, epoch+1]`).
  7. Rejection boundaries (`epoch ± 2`, malformed prefix/parts).
  8. Constant-time comparison (`crypto/subtle.ConstantTimeCompare`).
  9. Per-session `attendance_sessions.qr_secret` behavior.
  10. Compatibility with mobile scanner and `tests/load/lib/totp.js`.
  11. Formal `ADR-005` reconciliation.

## DEC-05: Rate Limiting Across 6 API Replicas
- **Status:** **APPROVED** *(Approved for V1 implementation)*
- **Evidence:** `api-deployment.yaml:9` runs `6` replicas (no HPA; `service.sticky.cookie: "false"`); `env.ts:32` defaults `RATE_LIMIT_REPLICAS=2`; `app.ts:70` trusts internal K3s/Cloudflare proxy CIDRs (`loopback`, `linklocal`, `uniquelocal`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`); `rate-limit.ts` & `rate-limit-settings.ts` define 6 buckets, fixed-window-per-key (`windowMs`, `standardHeaders: true`, `legacyHeaders: false`), `skipSuccessfulRequests: true` on `auth_oauth_failed`, `resolveQuota()` override precedence (`setting.enabled` -> `user` override -> `ip` override -> bucket default), per-lookup `expiresAt <= now` eviction, `60s` fallback poll, and last-known-good outage retention.
- **Technical Rationale & Limitations:**
  - Setting `RATE_LIMIT_REPLICAS=6` is an **immediate fixed-topology correction**, **not globally shared or globally accurate rate limiting**.
  - Changing `spec.replicas` in `api-deployment.yaml` requires a coordinated `RATE_LIMIT_REPLICAS` update.
  - Pod restarts reset per-pod in-memory counters; under non-sticky Traefik routing, clients may observe uneven bursts or earlier per-pod `429`s.
  - Redis/shared enforcement remains a future design decision, not a V1 migration requirement.
- **Preserved Semantics & Security Requirements:**
  1. **Exact Node.js Parity:** Preserve per-key fixed window (`windowMs`), all 6 buckets (`user`, `unauth`, `auth_token`, `auth_oauth_failed` with `skipSuccessfulRequests`, `auth_ip_ceiling`, `attendance`), `SHA-256(refresh_token)` keying, `resolveQuota()` precedence, exempt routes, `RateLimit-*` + `Retry-After` headers, and RFC 7807 `429` JSON.
  2. **Trusted-Proxy Client IP:** Strip only trusted internal proxy CIDRs (`app.ts:70`) right-to-left from `X-Forwarded-For` so spoofed `X-Forwarded-For` headers cannot determine rate-limit identity.
  3. **Settings & Overrides Lifecycle:** Startup load -> `DirectConn` `LISTEN rate_limit_changed` -> immediate `Reload(ctx)` on reconnect -> `60s` fallback poll. Fallback polling attempts a reload every 60 seconds. Under healthy database connectivity, configuration changes should converge within one polling interval. During database outages, no finite propagation guarantee applies; reconnect must trigger an immediate authoritative reload. Retain last-known-good snapshot during DB outages; enforce `expiresAt <= now` on every lookup so expired overrides stop applying immediately even if a notification is missed.
  4. **Production Safety:** `NoopRateLimiter` must **never** be permitted when `NODE_ENV=production` (startup must fail closed if the real rate limiter is not configured); never log raw refresh tokens or sensitive keys.
- **Implementation Consequences:** Set `RATE_LIMIT_REPLICAS=6` in `nst-api` env, preserve `get_rate_limit_settings()` / `get_active_rate_limit_overrides()` + `pg_notify('rate_limit_changed')`, and remove duplicate `attendanceRateLimiter` (`attendance.router.ts:45,62,86`).
- **Required Tests (Registered under Phase C in `scripts/ci/registry.json`):**
  1. Node.js-to-Go parity tests (`ceil(limit / RATE_LIMIT_REPLICAS)`, window reset, `skipSuccessfulRequests`, override precedence, `RateLimit-*` / `Retry-After` / RFC 7807 `429`, trusted-proxy `X-Forwarded-For` spoofing rejection).
  2. Concurrency (`-race`), pod-restart counter reset, and expired-override enforcement without `NOTIFY`.
  3. 6-instance multi-replica distribution test (`k6` `04-attendance.js`, `06-mixed-10k.js`).
  4. **Disconnect/Reconnect Cache Recovery Test:** Disconnect `PGListener` -> emit `rate_limit_changed` while disconnected -> reconnect `PGListener` -> verify authoritative reload without relying on missed notifications.

## DEC-06: Migration Tooling & Prisma History
- **Status:** **APPROVED**
- **Technical Rationale:** Retaining **Prisma Migrate** as the single migration-history authority throughout the Go migration preserves `_prisma_migrations`, 99 `SECURITY DEFINER` functions, 8 triggers, PostGIS, RLS, `scripts/check-schema-drift.sh`, and `scripts/deploy-migration.sh`. Goose adoption is deferred until a separate migration-tool transition is justified and approved.
- **Implementation Consequences:** `sqlc` consumes a reproducible `pg_dump --schema-only` snapshot generated from Prisma-migrated Postgres 16 + PostGIS (`PROPOSED_GO_ARCHITECTURE.md` Section 4).
- **Required Tests:** `check-schema-drift.sh`, `pgTAP` suite, and `test-backup-restore-e2e.sh`.

## DEC-07: `FACULTY_MENTOR` Dual-Tier Semantics & Dead Routes
- **Status:** **APPROVED** *(Approved: 2026-12-16)*
- **Technical Rationale:** `schema.prisma:643, 654` defines `FACULTY_MENTOR` in **both** `GlobalRole` (auto-assigned to `@newtonschool.co` in `upsert_oauth_user`) and `ClubRole` (`club_memberships.role`). Express and SQL strictly separate the two tiers.
- **Approved Scope & Compatibility Conditions:**
  1. **Dual-tier `FACULTY_MENTOR` authorization:** `GlobalRole.FACULTY_MENTOR` grants no global admin privileges and no implicit club membership or oversight. `ClubRole.FACULTY_MENTOR` grants only club oversight, primary-club event approval/rejection and lock/unlock, attendance read/export, team roster reads, and dispute resolution—never club membership mutations, event editing/cancellation, manual attendance, or admin team mutations.
  2. **Dead/shadowed route cleanup:** Exclude the 2 shadowed duplicate handlers in `registrations.router.ts:60-86` (`POST/GET /v1/events/:id/teams`) while preserving active handlers from `events.router.ts`, and exclude the 3 dead unversioned `/attendance/*` rate-limiter mounts (`app.ts:199-201`) while preserving all `/v1/attendance/*` endpoints.
  3. **Temporary deprecation with compatibility:** Retain `/users/*` aliases alongside `/v1/users/*` and retain `GET /v1/teams/:id/invitations` (returning `[]` for authorized team leader) during Phase D until dashboard and mobile consumers are migrated and verified in a separate cleanup task.

#### Verified `FACULTY_MENTOR` Authorization Matrix (Zero Inference)

| Scope / Tier | Permitted Actions (Verified) | Prohibited Actions (Verified) |
|---|---|---|
| **`GlobalRole = FACULTY_MENTOR`** | • Dashboard admin-portal routing hint (`apps/dashboard/proxy.ts:14`, `auth-helpers.ts:29`)<br>• Listed as valid global role in `admin/users.schema.ts:17,40` and staff filter in `admin/users.service.ts:20`<br>• Standard authenticated user endpoints (`/users/me`, `/clubs`, `/v1/events`, `/v1/projects`, `/v1/notifications`, `/v1/students`) | • **Cannot** access `PLATFORM_ADMIN` or `FACULTY_ADMIN` endpoints (`requireRole` in `admin/users`, `students`, `audit-logs`, `queue`, `rate-limits`, `auth-analytics`, `policies`, `academic-*`, `admin-projects`, `POST /clubs`, `PATCH /clubs/:id/status`)<br>• **Does NOT** bypass club-level checks (`canManageEvent`, `canApproveEvent`, `canLockEvent`, `canViewClubOversight`, `canManageClubDetails`, `canManageClubMembers`) |
| **`ClubRole = FACULTY_MENTOR`** *(scoped to club / primary club of event)* | • `canViewClubOversight` (`authorize.ts:83,111`): `GET /clubs/:id/analytics`, `GET /clubs/:id/activity`<br>• `canApproveEvent` (`authorize.ts:233,265`): `POST /v1/events/:id/approve`, `reject`<br>• `canLockEvent` (`authorize.ts:287,319`): `POST /v1/events/:id/lock`, `unlock`<br>• `canManageEvent(..., ['CLUB_ADMIN','CORE_MEMBER','FACULTY_MENTOR'])` (`attendance.router.ts:104,120,142`): `GET /v1/events/:id/attendance/roster`, `/attendance`, `/attendance/export`<br>• `teams.service.ts:128,286` & `get_authorized_team_rosters`: view team rosters<br>• `attendance.service.ts:834` & `resolve_attendance_dispute`: resolve attendance disputes<br>• `dashboard.service.ts:52`: club oversight in `GET /v1/dashboard/summary` | • **Cannot** insert/update/delete `club_memberships` (`20260829000001_fix_faculty_mentor_rls/migration.sql`, `clubs.router.ts:159,179,202`)<br>• **Cannot** edit club details (`PATCH /clubs/:id` requires `CLUB_ADMIN` or global admin)<br>• **Cannot** create/edit/delete/cancel/archive events, forms, results, or QR sessions (`canManageEvent` defaults to `['CLUB_ADMIN','CORE_MEMBER']`; delete/cancel/archive require `['CLUB_ADMIN']`)<br>• **Cannot** perform manual/bulk attendance (`POST /v1/events/:id/attendance/manual*` requires `['CLUB_ADMIN']`) or admin team actions (`admin/teams.router.ts` requires `['CLUB_ADMIN']`) |

- **Dead/Shadowed Routes:** Omit unreachable `registrations.router.ts:60-86`; confirm whether `GET /v1/teams/:id/invitations` (`[]` stub in `teams.service.ts:420-437`) is removed or retained as `[]`.
- **Required Tests:** RBAC matrix tests for `GlobalRole.FACULTY_MENTOR` vs `ClubRole.FACULTY_MENTOR`.

## DEC-08: PostgreSQL RLS & PgBouncer Transaction Pooling (`pgx` Settings)
- **Status:** **APPROVED**
- **Decision:** Approve `pgx.QueryExecModeExec` as the default query execution mode for the Go application's PgBouncer-backed `AppPool`.
- **Technical Rationale:** `pgbouncer-deployment.yaml` (`L48-74`) runs `edoburu/pgbouncer:v1.23.1-p3` (`POOL_MODE=transaction`, `AUTH_TYPE=scram-sha-256`, `SERVER_RESET_QUERY=DISCARD ALL`, `DEFAULT_POOL_SIZE=40`, `RESERVE_POOL_SIZE=10`). Because `max_prepared_statements` is unset, PgBouncer 1.23.1 has **prepared-statement tracking disabled by default (`0`)**. `pgx.QueryExecModeExec` uses PostgreSQL extended-protocol Parse/Bind/Execute per query without relying on cross-transaction server-side prepared-statement caches, avoiding prepared-statement collisions under PgBouncer transaction pooling while preserving parameterized queries and typed binary parameter encoding.
- **Implementation & Operational Constraints:**
  1. Configure `pgx.QueryExecModeExec` explicitly in `AppPool` (`DefaultConfig` and `NewAppPool`).
  2. Preserve PgBouncer `transaction` pooling with `max_prepared_statements` disabled/unset; do not introduce a prepared-statement cache dependency.
  3. Keep `DirectConn` (`DIRECT_DATABASE_URL`) separate from `AppPool` for direct PostgreSQL session operations such as `LISTEN/NOTIFY`.
  4. Preserve JSONB handling using tested `string` or typed representations; do not pass raw `[]byte` for JSONB parameters where pgx encodes `[]byte` as `bytea`.
  5. Retain both `go-pgbouncer-exec` (`DB_QUERY_EXEC_MODE=exec`) and `go-pgbouncer-simple` (`DB_QUERY_EXEC_MODE=simple_protocol`) integration suites as regression coverage; `pgx.QueryExecModeSimpleProtocol` remains a tested fallback, not the production default.
- **Verified Integration Matrix Evidence:** Both `exec` and `simple_protocol` modes passed `TestPgBouncerAndRLSMatrix` (concurrent `WithUserContext` transactions, `nst_app` `NOBYPASSRLS` isolation, transaction-local `app.user_id` clearing on commit/rollback, RPC & SQLSTATE handling, JSONB/PostGIS parameters, connection reuse across users, pool saturation/rollback, and zero session state) and `TestRateLimitSettingsDisconnectReconnectReload` with `-race` against `edoburu/pgbouncer:v1.23.1-p3` (`POOL_MODE=transaction`, `AUTH_TYPE=scram-sha-256`, `max_prepared_statements` unset) and PostgreSQL 16.

## DEC-09: SSE `LISTEN/NOTIFY` Connection Isolation
- **Status:** **APPROVED**
- **Technical Rationale:** PgBouncer `transaction` pooling breaks session-level `LISTEN`. A dedicated `DIRECT_DATABASE_URL` (`nst-postgres-service:5432`) isolates `PGListener` (`LISTEN/NOTIFY` for SSE and `rate_limit_changed`) from pooled traffic.
- **Required Tests:** `PGListener` reconnect test, `05-sse.js` k6 test, SSE long-lived stream timeout survival test, and `goleak` check.

## DEC-10: API Contract Source of Truth (OpenAPI 3.1)
- **Status:** **APPROVED**
- **Technical Rationale:** OpenAPI 3.1 (`oapi-codegen v2.8.1`, `oapi-codegen/runtime v1.9.0`, `oapi-codegen/nethttp-middleware v1.3.1`, `openapi-typescript v7.13.0`, `@redocly/cli 2.87.0`) with generated TypeScript contracts and golden JSON fixture tests preserves `apps/dashboard` and `apps/mobile` compatibility without modifying frontend business logic.
- **Required Tests:** Nullable fields, `oneOf`/discriminators, optional vs required fields, enums, `snake_case`/`camelCase` parity, RFC 7807 errors, and golden JSON fixture diffing.

## DEC-11: Mandatory Transaction-Scoped RLS Context
- **Status:** **APPROVED**
- **Technical Rationale:** Requiring `WithUserContext` (`SELECT set_config('app.user_id', $1, true)`) for all user-scoped queries eliminates the pre-service un-scoped Prisma bypasses in `projects.router.ts` (`L154+`) and `admin/teams.router.ts` (`L10`).
- **Required Tests:** RLS negative tests as `nst_app` (`NOBYPASSRLS`) without `app.user_id` set.

## DEC-12: Native Go HTTP Client for Expo Push API v2
- **Status:** **APPROVED**
- **Technical Rationale:** Expo Push API v2 is two JSON POST endpoints; a native `net/http` client avoids unmaintained third-party wrappers and controls timeouts, chunking, and receipt handling.
- **Required Tests:** `httptest.Server` tests for 100-item chunking, `DeviceNotRegistered` token cleanup, permanent failures, transient 5xx retries (`30s`/`2m`/`10m`, max 4), receipt polling, and `DEAD_LETTER`.

## DEC-13: Dashboard API Environment-Variable Alignment
- **Status:** **APPROVED**
- **Technical Rationale:** `dashboard-deployment.yaml:70` sets `INTERNAL_API_URL`, whereas `apps/dashboard/next.config.ts:4` reads `API_INTERNAL_URL`. Setting `API_INTERNAL_URL` in K8s during Phase K resolves the mismatch without altering Next.js code.
- **Required Tests:** Next.js rewrite smoke test in K3s staging.
