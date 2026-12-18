# Phase F — Registrations, Teams & Attendance: Implementation Audit & Plan

**Repository:** `nst-sdc/nst--events`  
**Branch:** `feature/go-backend-migration`  
**Baseline Commit:** `780bdee26716bdc6905fd9f0f30306da6ac7069a`  
**Status:** `INCREMENT 1 COMPLETE (DB Security Foundation, Config & Registrations) — Teams & Attendance Pending`  
**Date:** `2026-12-17`

### Increment 1 Status Summary (Implemented & Verified, Uncommitted)
- **Forward-only Prisma migration (`DEC-04`):** Created `packages/database/prisma/migrations/20261217000000_revoke_offline_attendance_sync_exec/migration.sql` revoking `EXECUTE` on `public.sync_offline_attendance(jsonb)` and `public.sync_offline_attendance_v9(jsonb)` from `PUBLIC`, `nst_app`, and `nst_worker`; regenerated `services/backend/db/schema.sql`.
- **Config (`DEC-04`):** Updated `services/backend/internal/config/config.go` (`TOTPWindowSeconds = 30`, `AttendanceOfflineSyncEnabled = false`, startup error if `true`) + `config_test.go`.
- **Registrations Domain:** Implemented `services/backend/internal/database/rls.go` (`WithUserContextTx`), `services/backend/internal/modules/registrations/registrations.go` (all 6 active routes, `register_event`/`cancel_registration`, form validation/persistence, `notifications.Enqueue` inside TX, `student_profile_values` upsert), `registrations_test.go`, and mounted in `services/backend/internal/http/server/router.go`. Fixed `notifications/enqueue.go` (`notifications.type` text, `notification_jobs.available_at`).
- **Tests & CI:** Added `services/backend/tests/integration/phase_f_foundation_and_registrations_test.go` (`TestPhaseFOfflineSyncPrivilegeRevocationAndMarkExecutable`, `TestPhaseFRegistrationsConcurrencyWaitlistAndNotifications`) and registered `go-phase-f-unit` & `go-phase-f-integration` in `scripts/ci/registry.json`.
- **Verification:** `make check` PASS (`0 issues.`); `make ci-local-phase PHASE=F` PASS (`5/5` suites); `make ci-local` **26/28 PASS** (`prisma-validate-and-drift`, `sqlc-schema-and-drift`, `go-pgbouncer-exec`, `go-pgbouncer-simple`, `go-phase-c/d/e/f` all PASS; `node-turbo-ci-full` failed solely on `ATTENDANCE-07` `42501 permission denied for function sync_offline_attendance_v9` due to the approved `DEC-04` revocation; `pgtap-suite` 7/8 PASS, `test_auth09_waitlist.sql` failed on `event_clubs_event_id_fkey` cleanup).

---

## 1. Executive Assessment & Scope

### 1.1 Migration State Verification
- **Branch / HEAD:** `feature/go-backend-migration` at `780bdee26716bdc6905fd9f0f30306da6ac7069a` (`Phase E` committed and pushed; `26/26` local CI suites and GitHub Actions run `49870145679` passed).
- **`main` & `origin/main`:** Untouched at `e05dbebcf0c4665fea50b0699a86b16ead085f4c`.
- **Decision Gates:** All 13 architectural decisions (`DEC-01`–`DEC-13`) are **`APPROVED`** (`DEC-04` approved `2026-12-17`; `DEC-07` approved `2026-12-16`).

### 1.2 Phase F Scope
Port the three remaining concurrency- and security-critical API domains into `services/backend/`:
1. **Registrations** (`apps/api/src/modules/registrations/`) — 6 active routes.
2. **Teams & Admin Teams** (`apps/api/src/modules/teams/`, `events.router.ts` `GET/POST /:id/teams`, `apps/api/src/modules/admin/teams.router.ts`) — 12 routes (with `GET /v1/teams/:id/invitations` already preserved in Phase D, and shadowed `registrations.router.ts:60-86` duplicates excluded per `DEC-07`).
3. **Attendance** (`apps/api/src/modules/attendance/`) — 13 routes, `v1` custom HMAC-SHA256 QR (`30s`, `[currentEpoch, currentEpoch - 1]`), online `mark_attendance_v5` (`409 ALREADY_RECORDED`), `ATTENDANCE_OFFLINE_SYNC_ENABLED=false` (`OFFLINE_SYNC_DISABLED`), and a forward-only Prisma migration revoking `EXECUTE` on `sync_offline_attendance*`.

**Out of Scope:** Phase G (`cmd/worker`), Phase H (SSE `/live`), Phases I–L.

---

## 2. Existing Node Architecture & Business Workflows

### 2.1 Registrations Workflow
- **Register (`POST /v1/events/:id/register`):** `withUserContext` → `register_event(p_event_id)` (`SECURITY DEFINER`) locks the event row, validates eligibility/audience/window/`registration_mode` (`REQUIRED` vs `OPTIONAL`), enforces `max_capacity`, assigns `REGISTERED` or `WAITLISTED`, and persists `event_registration_responses`.
- **Cancel (`DELETE /v1/events/:id/register`):** `withUserContext` → `cancel_registration(p_event_id)` cancels registration, atomically promotes waitlisted registrants, and returns promoted `user_id`s for `WAITLIST_PROMOTED` notifications.

### 2.2 Teams Workflow
- **Create (`POST /v1/events/:id/teams` in `events.router.ts`):** `create_team(p_event_id, p_team_name)` + optional registration responses.
- **List & Read (`GET /v1/events/:id/teams`, `GET /v1/teams/:id`):** Uses `get_team_member_counts(uuid[])`, `get_team_leader_display_names(uuid[])`, and `get_authorized_team_rosters(uuid[])` (`SECURITY DEFINER` RPCs) to respect RLS while hiding unauthorized member PII.
- **Join (`POST /v1/teams/:id/join`):** `get_team_members(uuid)` + `join_team(p_team_id)` + responses + `TEAM_MEMBER_JOINED` / `TEAM_LOCKED` notifications.
- **Leave / Remove (`DELETE /v1/teams/:id/leave`, `DELETE /v1/teams/:id/members/:userId`):** `get_team_members(uuid)` + `leave_team(p_team_id, p_target_user_id)` + `TEAM_MEMBER_LEFT` / `TEAM_MEMBER_REMOVED` / `WAITLIST_PROMOTED` notifications.
- **Transfer Leadership (`POST /v1/teams/:id/transfer-leadership`):** `transfer_leadership(p_team_id, p_new_leader_id)` + notification.
- **Admin Teams (`/v1/admin/teams/*`):** `CLUB_ADMIN`-scoped (`canManageEvent(getEventIdFromTeam, ['CLUB_ADMIN'])`) calling `manual_promote_team`, `cancel_team`, `leave_team`, and `transfer_leadership`.

### 2.3 Attendance Session Lifecycle & Verification (`DEC-04`)
- **Exposed Session Lifecycle Endpoints (already in `events.router.ts` / Phase E `internal/modules/events/events.go`):**
  - `GET /v1/events/:id/sessions` (`events.service.ts:1205`)
  - `POST /v1/events/:id/sessions` (`events.service.ts:1148-1187` — generates `qrSecret = crypto.randomBytes(32).toString('hex')` and enforces `SINGLE` attendance type limit)
  - `PATCH /v1/events/:id/sessions/:sessionId` (`events.service.ts:1220-1256` — updates `open_at`, `close_at`, geofence radius/coordinates)
  - **Phase F Cross-Check:** Verify Phase E's `events.go` `createSession` generates `qr_secret` using 32 CSPRNG bytes hex-encoded so `attendance.generateQr` / `mark` never encounters an empty `qr_secret`.
- **Internal (Non-HTTP) Lifecycle Operations:**
  - `open_at <= now() <= close_at` window enforcement inside `get_session_qr_context` and `mark_attendance_v5`.
  - Event `PUBLISHED`, `!is_locked`, and `now() < end_time + 24h` enforcement inside `generateQr` and `mark_attendance_v5`.
  - There are **no** separate `/v1/attendance/sessions/*` HTTP endpoints.

```mermaid
sequenceDiagram
    autonumber
    actor Org as Organizer (Dashboard)
    actor Stu as Student (Mobile App)
    participant API as Go API (services/backend)
    participant DB as PostgreSQL 16 + PostGIS

    Org->>API: POST /v1/attendance/generate-qr {session_id}
    API->>DB: WithUserContext -> session qr_secret, event state/lock
    API-->>Org: 200 {qr_payload: "v1:<sid>:<16B64U>", expires_at}
    Stu->>API: POST /v1/attendance/mark {session_id, totp_token, lat, lng, device_id, ...}
    API->>DB: WithUserContext -> get_session_qr_context(session_id)
    API->>API: Verify HMAC-SHA256([currentEpoch, currentEpoch - 1], []byte(qr_secret))
    API->>DB: mark_attendance_v5(...) [ST_DWithin, gps<=100, pg_advisory_xact_lock]
    alt New Attendance
        API->>DB: INSERT attendance_attempts (is_success=true)
        API-->>Stu: 201 {attendance_id, status, points_awarded: 5, flagged}
    else Duplicate (is_new == false)
        API->>DB: INSERT attendance_attempts (is_success=false, ALREADY_RECORDED)
        API-->>Stu: 409 Conflict {code: ALREADY_RECORDED}
    end
```

---

## 3. Exact API Compatibility Inventory

### 3.1 Registrations (`/v1`)
| Method & Path | Auth / Role | Request Schema (Node Verified) | Response & Status | Errors |
|---|---|---|---|---|
| `POST /v1/events/:id/register` | Auth | `params.id` (UUID); `body.responses?: [{fieldDefinitionId: uuid, value: string}]` | `201` registration object | `400/403/404/409/422` via `MapError` |
| `DELETE /v1/events/:id/register` | Auth | `params.id` (UUID) | `204 No Content` | `404/422` |
| `GET /v1/events/:id/registrations` | Auth + `canManageEvent` | `params.id`; `query: {cursor?: uuid, limit?: 1..100 (20), filter_status?: string}` | `200 {data, pagination}` | `403/404` |
| `GET /v1/events/:id/registrations/:registrationId/responses` | Auth + `canManageEvent` | `params.id`, `params.registrationId` | `200 {data}` | `403/404` |
| `GET /v1/users/me/registrations` | Auth (self) | — | `200` user registrations | `401` |
| `GET /v1/events/:id/my-registration` | Auth (self) | `params.id` (UUID) | `200` registration status | `404` |

### 3.2 Teams & Admin Teams (`/v1/events/:id/teams`, `/v1/teams/*`, `/v1/admin/teams/*`)
| Method & Path | Auth / Role | Request Schema (Node Verified) | Response & Status |
|---|---|---|---|
| `GET /v1/events/:id/teams` | Auth | `params.id`; `query: {cursor?: uuid, limit?: 1..100 (50 in events.router)}` | `200 {data, pagination}` |
| `POST /v1/events/:id/teams` | Auth | `params.id`; `body: {team_name: string (3..50), responses?: [...]}` | `201` team object |
| `GET /v1/teams/:id` | Auth | `params.id`; `query.eventId?: uuid` | `200` team + authorized roster |
| `GET /v1/teams/:id/invitations` | Auth (leader) | `params.id` (**Already in Phase D** `TeamInvitationsCompat`) | `200 []` |
| `POST /v1/teams/:id/join` | Auth | `params.id`; `body: {eventId: uuid, responses?: [...]}` | `201` membership |
| `DELETE /v1/teams/:id/leave` | Auth | `params.id` | `204 No Content` |
| `POST /v1/teams/:id/transfer-leadership` | Auth (leader) | `params.id`; `body: {new_leader_id: uuid}` | `200` |
| `DELETE /v1/teams/:id/members/:userId` | Auth (leader) | `params.id`, `params.userId` | `204 No Content` |
| `POST /v1/admin/teams/:id/promote-waitlist` | Auth + `CLUB_ADMIN` | `params.id` | `200` |
| `POST /v1/admin/teams/:id/cancel` | Auth + `CLUB_ADMIN` | `params.id` | `200` |
| `DELETE /v1/admin/teams/:id/members/:userId` | Auth + `CLUB_ADMIN` | `params.id`, `params.userId` | `204 No Content` |
| `POST /v1/admin/teams/:id/transfer-leadership` | Auth + `CLUB_ADMIN` | `params.id`; `body: {new_leader_id: uuid}` | `200` |

### 3.3 Attendance (`/v1`)
| Method & Path | Auth / Role | Request Schema (Node Verified) | Response & Status (Observed vs Go) |
|---|---|---|---|
| `POST /v1/attendance/generate-qr` | Auth + `canManageEvent` + `attendance` RL | `body: {session_id: uuid}` | `200 {qr_payload, expires_at}` (`EVENT_LOCKED` 422) |
| `POST /v1/attendance/mark` | Auth + `attendance` RL | `body: {session_id, totp_token, latitude, longitude, device_id, device_os, gps_accuracy >= 0, mock_location_detected, app_version}` | `201 {attendance_id, status, points_awarded: 5, flagged}`; **`409 Conflict` (`ALREADY_RECORDED`)** on duplicate; **Go tightens** HMAC to `[0, -1]` (Node had `[-1, 0, +1]`); `LOCATION_VERIFICATION_FAILED` masks `OUTSIDE_GEOFENCE`/`MOCK_LOCATION_REJECTED` |
| `POST /v1/attendance/sync-offline` | Auth + `attendance` RL | `body: {records: [...] (max 1000)}` | **Node:** `200 {processed, skipped, errors}` → **Go (`DEC-04`):** disabled (`ATTENDANCE_OFFLINE_SYNC_ENABLED=false`), returns **`OFFLINE_SYNC_DISABLED`** before DB |
| `GET /v1/events/:id/attendance/roster` | Auth + `CLUB_ADMIN`/`CORE_MEMBER`/`FACULTY_MENTOR` | `params.id`; `query: {session_id: uuid, search?, filter_status: ALL\|UNMARKED\|PRESENT\|ABSENT\|EXCUSED, cursor?: uuid, limit: 1..100 (50)}` | `200 {data, summary, pagination}` |
| `GET /v1/events/:id/attendance` | Auth + `CLUB_ADMIN`/`CORE_MEMBER`/`FACULTY_MENTOR` | `params.id`; `query: {cursor?, limit: 1..100 (20), filter_session_id?, filter_status?, filter_flagged?}` | `200 {data, nextCursor}` |
| `GET /v1/events/:id/attendance/export` | Auth + `CLUB_ADMIN`/`CORE_MEMBER`/`FACULTY_MENTOR` | `params.id` | `200` `text/csv` attachment |
| `GET /v1/users/me/attendance` | Auth (self) | `query: {cursor?, limit: 1..100 (20), filter_event_id?}` | `200` |
| `POST /v1/events/:id/attendance/manual` | Auth + `CLUB_ADMIN` | `params.id`; `body: {session_id, user_id, status: PRESENT\|ABSENT, reason?}` | `201` / `200` |
| `POST /v1/events/:id/attendance/manual/bulk` | Auth + `CLUB_ADMIN` | `params.id`; `body: {session_id, user_ids (1..200), reason?}` | `200` |
| `POST /v1/attendance/disputes` | Auth (self) | `body: {session_id, reason (10..1000), evidence_urls? (<=5)}` | `201` |
| `GET /v1/attendance/disputes` | Auth (RLS-filtered) | `query: {cursor?, limit (20), filter_status?, filter_event_id?, filter_club_id?}` | `200` |
| `PATCH /v1/attendance/disputes/:id` | Auth (RLS/RPC: `FACULTY_MENTOR`/`FACULTY_ADMIN`/`PLATFORM_ADMIN`) | `params.id`; `body: {resolution: APPROVED\|REJECTED, review_notes?}` | `200` |
| `PATCH /v1/attendance/:id/review` | Auth (RLS/RPC) | `params.id` | `200` |

---

## 4. `DEC-07` Authorization & `DEC-04` Hardening Requirements

### 4.1 `DEC-07` `FACULTY_MENTOR` Isolation
- `GlobalRole.FACULTY_MENTOR` grants **no** global admin privileges and **no** implicit club membership or oversight.
- `ClubRole.FACULTY_MENTOR` is strictly **primary-club scoped** (`event_clubs.is_primary = true` for event operations):
  - **Allowed:** `GET /v1/events/:id/attendance`, `GET /v1/events/:id/attendance/roster`, `GET /v1/events/:id/attendance/export`, read-only team rosters, and `PATCH /v1/attendance/disputes/:id`.
  - **Prohibited (`403`):** `POST /v1/events/:id/attendance/manual`, `POST /v1/events/:id/attendance/manual/bulk`, `POST /v1/admin/teams/:id/*`, `DELETE /v1/admin/teams/:id/members/:userId`, and non-primary-club event/attendance access.

### 4.2 Offline Feature Flag & Startup Guard (`DEC-04`)
- `ATTENDANCE_OFFLINE_SYNC_ENABLED` **must remain `false` for V1**.
- `config.Load()` **must fail startup** if `ATTENDANCE_OFFLINE_SYNC_ENABLED=true` is supplied in V1 (preventing an environment override from reactivating the insecure offline-sync path), and `POST /v1/attendance/sync-offline` must always return `OFFLINE_SYNC_DISABLED` without opening a DB transaction or invoking any RPC.
- **Forward-Only Prisma Migration:** Add a new migration executing:
  - `REVOKE ALL ON FUNCTION public.sync_offline_attendance(jsonb) FROM PUBLIC, nst_app, nst_worker;`
  - `REVOKE ALL ON FUNCTION public.sync_offline_attendance_v9(jsonb) FROM PUBLIC, nst_app, nst_worker;`
  - Preserve `PUBLIC` revocation; do **not** drop either function or edit historical migrations.

---

## 5. Transactional Notifications & Consistency

- **Node.js Behavior (Observed):** `registrations.service.ts`, `teams.service.ts`, and `admin/teams.service.ts` call `enqueueNotification` *after* the domain RPC transaction commits, using a separate DB transaction; if `enqueueNotification` fails, the domain mutation remains committed and the notification is lost.
- **Go Design (`internal/modules/notifications/enqueue.go`):** `notifications.Enqueue(ctx, tx, EnqueueParams)` executes **inside the caller's `pgx.Tx`** using `SAVEPOINT nst_enqueue_notif` and `ON CONFLICT (idempotency_key) DO NOTHING` (SHA-256 of `<user_id>:<idempotency_string>`), inserting both `notifications` and `notification_jobs` atomically with the domain mutation.
  - **Consistency & Retry:** If the domain TX rolls back, no notification/job is persisted. Deterministic `IdempotencyString` (e.g., `waitlist_promoted:<eventId>:<userId>:<regId>`) prevents duplicate delivery on retries. If an operation treats notification failure as non-fatal, `Enqueue` rolls back only to `SAVEPOINT nst_enqueue_notif` and logs the error without aborting the domain TX.

---

## 6. Ordered Implementation Sequence & File Map

1. **Step 1 — Forward-Only DB Migration & Config (`DEC-04`):** Add `REVOKE ALL` migration for `sync_offline_attendance*`, regenerate `services/backend/db/schema.sql`, add `TOTPWindowSeconds` (`30`) and `AttendanceOfflineSyncEnabled` (`false`, startup error if `true`) in `internal/config/config.go`. Verify `events.go` `createSession` CSPRNG `qr_secret` generation.
2. **Step 2 — Registrations (`internal/modules/registrations`):** Port 6 routes + `register_event`/`cancel_registration` + `notifications.Enqueue`.
3. **Step 3 — Teams & Admin Teams (`internal/modules/teams`):** Port 11 new routes (preserving Phase D `GET /v1/teams/:id/invitations`, excluding shadowed `registrations.router.ts` duplicates).
4. **Step 4 — Attendance (`internal/modules/attendance`):** Port `totp.go` (UTF-8 `[]byte(qrSecret)`, `[currentEpoch, currentEpoch - 1]`, cross-language vectors) + 13 routes (`409 ALREADY_RECORDED`, `OFFLINE_SYNC_DISABLED`, CSV streaming, `LOCATION_VERIFICATION_FAILED` masking, `attendance_attempts` telemetry).
5. **Step 5 — Router Wiring, CI Registration & Full Verification:** Mount in `router.go`, register `go-phase-f-unit` & `go-phase-f-integration` in `scripts/ci/registry.json`, run `make check`, `make ci-local-phase PHASE=F`, and `make ci-local`.

---

## 7. Testing Strategy (Mandatory Coverage)

- **PostgreSQL Privilege Verification (`DEC-04`):**
  - Do **not** run `SET ROLE PUBLIC` (invalid in PostgreSQL).
  - Inspect `pg_proc.proacl`, `information_schema.routine_privileges`, `pg_default_acl`, `pg_auth_members`, and `pg_proc.proowner` to confirm no inherited or default privilege grants `EXECUTE` on `sync_offline_attendance*`.
  - Test execution as `nst_app`, `nst_worker`, and a separate unprivileged role (e.g., `nst_unpriv_test`) proving `permission denied` on both offline-sync RPCs, while verifying `mark_attendance_v5` remains executable and functional as `nst_app`.
- **Concurrency & Domain Integrity:**
  - Concurrent registration capacity races (`REGISTERED` vs `WAITLISTED`) and duplicate registration rejection.
  - Concurrent team-capacity and membership tests (parallel `join_team` at `max_team_size`, `leave_team` + waitlist promotion concurrency).
  - Notification failure/retry tests (idempotency key deduplication + `SAVEPOINT` isolation).
  - Primary-club `FACULTY_MENTOR` isolation tests: allowed read-only roster/attendance/dispute resolution for primary club; `403` on non-primary club, `GlobalRole.FACULTY_MENTOR` without club membership, manual attendance, and admin team mutations.
  - QR cross-language Node/Go vectors, `[0, -1]` acceptance / `+1` & `-2` rejection, two-replica verification, `409 ALREADY_RECORDED`, `pg_advisory_xact_lock` device collision, `ST_DWithin` geofence, `ATTENDANCE_OFFLINE_SYNC_ENABLED=true` startup rejection, and `OFFLINE_SYNC_DISABLED` pre-DB guard.
- **Regressions & PgBouncer:** All Phase B (`pgtap`, `pgbouncer` `exec`/`simple`), C, D, and E suites remain green.

---

## 8. Unresolved Questions

1. **Event-session `qr_secret` generation in Phase E `events.go`:** Confirm during Step 1 whether `events.go` `createSession` already generates a 32-byte CSPRNG hex `qr_secret` matching Node's `events.service.ts:1172`, or needs updating in Phase F Step 1.
2. **Telemetry & Audit Retention TTLs (non-blocking for Phase F coding):** `attendance_attempts`, `audit_logs`, and `attendance_records.audit_metadata` retention policy remains an open operational decision from `DEC-04` for Phase G/L.

---

## 9. Increment 1 Status & Full-CI Verification

- **Scope Completed:**
  - `DEC-04` forward-only Prisma migration (`20261217000000_revoke_offline_attendance_sync_exec`) revoking `EXECUTE` on `sync_offline_attendance(jsonb)` and `sync_offline_attendance_v9(jsonb)` from `PUBLIC`, `nst_app`, and `nst_worker`, plus PostgreSQL privilege and `mark_attendance_v5` executability tests.
  - `internal/config/config.go` (`TOTPWindowSeconds`, `AttendanceOfflineSyncEnabled` startup guard rejecting `true`).
  - `internal/modules/notifications/enqueue.go` (in-transaction `SAVEPOINT` + `ON CONFLICT DO NOTHING` idempotency) and `internal/modules/registrations/` (6 routes + sqlc queries + unit/integration tests).
  - Legacy Node compatibility alignment (`POST /v1/attendance/sync-offline` and `AttendanceService.syncOffline` returning `403 OFFLINE_SYNC_DISABLED` before any DB transaction/RPC, updated legacy offline-sync integration tests, and `test_auth09_waitlist.sql` dependency-ordered cleanup).
- **Verified Checks:**
  - `pnpm --filter @nst/api typecheck`: PASS
  - `services/backend` `make check`: PASS (`go vet`, `go build`, `go test -race`, `golangci-lint`, `redocly lint`)
  - `make ci-verify-registry`: PASS (32 suites)
  - `make ci-local-phase PHASE=F`: PASS (5/5 suites)
  - `make ci-local`: **PASS — 28/28 PR-profile suites green** (`node-turbo-ci-full`, `pgtap-suite` 8/8, `prisma-validate-and-drift`, `sqlc-schema-and-drift`, `go-pgbouncer-exec`, `go-pgbouncer-simple`, and Phases A–F).
- **Remaining Phase F Increments (Not Yet Started):** Teams (`internal/modules/teams`) and Attendance (`internal/modules/attendance`) Go handlers.

---

## 10. Increment 2 Status & Verification (Teams & Admin Teams)

- **Scope Completed:**
  - `services/backend/db/queries/phase_f_teams.sql` & generated `sqlc` (`GetTeamByID`, `GetTeamEventID`, `GetEventForTeams`, `IsEventOrganizerForTeams` with primary-club `FACULTY_MENTOR` scoping, `GetUserActiveTeamForEvent`, `GetUserActiveRegistrationForEvent`, `ListEventTeamsAsc`, `GetActiveTeamMemberIDs`, `CreateTeamAuditLog` with `$4::text::jsonb`).
  - `services/backend/internal/modules/registrations/registrations.go`: exported `FormResponseInput`, `ValidateRegistrationEligibility`, `ValidateRegistrationResponses`, `SaveRegistrationResponses` for shared reuse without logic duplication.
  - `services/backend/internal/modules/teams/teams.go`: implemented all 11 new endpoints (`GET/POST /v1/events/{id}/teams`, `GET /v1/teams/{id}`, `POST /v1/teams/{id}/join`, `DELETE /v1/teams/{id}/leave`, `POST /v1/teams/{id}/transfer-leadership`, `DELETE /v1/teams/{id}/members/{userId}`, `POST /v1/admin/teams/{id}/promote-waitlist`, `POST /v1/admin/teams/{id}/cancel`, `DELETE /v1/admin/teams/{id}/members/{userId}`, `POST /v1/admin/teams/{id}/transfer-leadership`) wired in `internal/http/server/router.go`, preserving Phase D's `GET /v1/teams/{id}/invitations` compatibility stub and excluding shadowed `registrations.router.ts` duplicates (`DEC-07`).
  - `services/backend/internal/modules/teams/teams_test.go` & `services/backend/tests/integration/phase_f_teams_and_admin_test.go` (`TestPhaseFTeamsLifecycleConcurrencyAndNotifications`, `TestPhaseFTeamsDEC07AuthorizationAndIsolation`), registered in `scripts/ci/registry.json`.
- **Verified Checks:**
  - `make -C services/backend check`: **PASS** (exit `0`: `go vet`, `go build`, `go test -race`, `golangci-lint`, `redocly lint`)
  - `make ci-verify-registry`: **PASS** (`32` suites)
  - `make ci-local-phase PHASE=F`: **PASS** (`5/5` suites)
  - `make ci-local`: **27/28 PR-profile suites PASS** (`node-turbo-ci-full`, `pgtap-suite` 8/8, `prisma-validate-and-drift`, `go-pgbouncer-exec`, `go-pgbouncer-simple`, Phases A–F all PASS; `sqlc-schema-and-drift` failed solely on `git diff --exit-code` against uncommitted `services/backend/internal/database/sqlc/` files on `HEAD` `780bdee`, while `sqlc generate`, `gofmt`, and `go build` inside `check-sqlc-drift` succeeded with zero `schema.sql` drift).
- **Remaining Phase F Increment (Not Yet Started):** Attendance (`internal/modules/attendance`).

---

## 11. Increment 3 Status & Verification (Attendance)

- **Scope Completed:**
  - `services/backend/db/queries/phase_f_attendance.sql` & generated `sqlc` (`GetSessionForQR`, `GetSessionEventID`, `InsertAttendanceAttempt`, `GetSessionEventLifecycle`, `GetAttendanceDisputeContext`, `ListEventSessionsForExport`).
  - `services/backend/internal/modules/events/events.go`: updated `createSession` to generate 32-byte CSPRNG 64-char hex `qr_secret`, set `open_at`/`close_at`/`created_by`, and enforce `SINGLE` attendance session limit + `EVENT_LOCKED` / `PUBLISHED`.
  - `services/backend/internal/http/httputil/httputil.go`: added `UnprocessableEntity(detail)` (`422`).
  - `services/backend/internal/modules/attendance/totp.go` & `attendance.go`: implemented `DEC-04` `v1:<sessionId>:<signature>` HMAC-SHA256 QR (`30s` window, UTF-8 secret bytes, `[currentEpoch, currentEpoch - 1]` constant-time verification, future-epoch rejection) and all 13 attendance endpoints (`generate-qr`, `mark` with `409 ALREADY_RECORDED` & `LOCATION_VERIFICATION_FAILED` masking & `attendance_attempts` telemetry, `sync-offline` pre-DB `403 OFFLINE_SYNC_DISABLED`, `roster`, `GET /events/:id/attendance`, `export` 500-row CSV streaming with formula-injection sanitization, `GET /users/me/attendance`, `manual`, `manual/bulk`, `disputes` submit/list/resolve + `ATTENDANCE_DISPUTE_RESOLVED` notification, `review`), mounted in `internal/http/server/router.go`.
  - `services/backend/internal/modules/attendance/totp_test.go` & `services/backend/tests/integration/phase_f_attendance_test.go`, registered in `scripts/ci/registry.json`.
- **Verified Checks:**
  - `make -C services/backend check`: **PASS** (exit `0`)
  - `make ci-verify-registry`: **PASS** (`32` suites)
  - `make ci-local-phase PHASE=F`: **PASS** (`5/5` suites)
  - `make ci-local`: **PASS — 28/28 PR-profile suites green** (`node-turbo-ci-full`, `pgtap-suite` `8/8`, `prisma-validate-and-drift`, `sqlc-schema-and-drift` via working-tree-safe `scripts/ci/verify-sqlc-artifacts.sh`, `go-pgbouncer-exec`, `go-pgbouncer-simple`, and Phases A–F all **PASS**).
- **Phase F Implementation Status:** Increments 1, 2, and 3 implemented and verified (`28/28` PR-profile CI suites passing); awaiting review before commit/push or Phase G.
