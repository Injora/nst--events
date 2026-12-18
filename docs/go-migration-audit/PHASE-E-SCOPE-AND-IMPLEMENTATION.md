# Phase E — Standard Business Domains: Scope Matrix & Implementation Log

**Repository:** `nst-sdc/nst--events`  
**Branch:** `feature/go-backend-migration`  
**Starting Commit:** `54b844c802611e3a9bde4ae1240bad593ea64d7e`  
**Status:** `COMPLETE (pending commit/push authorization)`

---

## 1. Phase Classification Legend
- **IN SCOPE:** Standard business domain endpoints implemented in Phase E.
- **ALREADY IMPLEMENTED:** Operational, auth, and DEC-07 compatibility endpoints completed in Phases A–D (verify parity; do not rewrite).
- **PHASE F:** Concurrency-critical & crypto-critical registrations, teams, and attendance workflows (`DEC-04` gates attendance).
- **PHASE G:** Background worker (`cmd/worker` notification polling, Expo push, retention sweeps).
- **PHASE H:** SSE & real-time streaming (`/v1/events/:id/live`, `/v1/notifications/live`).
- **LATER PHASE:** Frontend migration (Phase I), performance/security benchmarking (Phase J), Docker/K8s rollout (Phase K), launch (Phase L).

---

## 2. Complete Route-by-Route Scope Matrix

### 2.1 Infrastructure, Auth & Compatibility (Phases A–D)
| Method & Path | Source Router | Classification | Notes |
|---|---|---|---|
| `GET /health`, `GET /ready`, `GET /metrics` | `app.ts` | **ALREADY IMPLEMENTED** | Phase C |
| `GET /auth/google`, `GET /auth/google/callback`, `POST /auth/mobile/*`, `POST /auth/refresh`, `POST /auth/logout` | `auth.router.ts` | **ALREADY IMPLEMENTED** | Phase D |
| `GET /users/me`, `GET /v1/users/me` | `users.router.ts` | **ALREADY IMPLEMENTED** *(extend DTO in Phase E `users`)* | Phase D provided minimal identity; Phase E adds full profile + `PATCH /me`, `profile-values`, `/:id/profile`, `push-token` |
| `GET /v1/teams/:id/invitations` | `teams.router.ts` | **ALREADY IMPLEMENTED** | DEC-07 deprecated compatibility stub (Phase D) |

### 2.2 Phase E In-Scope Domains
| Domain | Endpoints | Node Source | Classification |
|---|---|---|---|
| **Users** | `GET /users/me`, `/v1/users/me`, `GET /users/me/profile-values`, `GET /v1/users/me/profile-values`, `PATCH /users/me`, `PATCH /v1/users/me`, `GET /users/:id/profile`, `GET /v1/users/:id/profile`, `POST /users/me/push-token`, `POST /v1/users/me/push-token` | `users.router.ts`, `users.service.ts` | **IN SCOPE** |
| **Academics** | `GET /v1/academic-batches`, `GET /v1/academic-programs` | `academic-batches.*`, `academic-programs.*` | **IN SCOPE** |
| **Policies** | `GET /v1/policies/:slug`, `GET /v1/admin/policies/:slug`, `PUT /v1/admin/policies/:slug` | `policies.router.ts`, `policies.service.ts` | **IN SCOPE** |
| **Field Definitions** | `GET /v1/field-definitions`, `POST /v1/field-definitions` | `field-definitions.*` | **IN SCOPE** |
| **Notifications** | `GET /v1/notifications`, `GET /v1/notifications/unread-count`, `PATCH /v1/notifications/read-all`, `PATCH /v1/notifications/:id/read`, `GET /v1/notifications/preferences`, `PATCH /v1/notifications/preferences` | `notifications.*` | **IN SCOPE** |
| **Dashboard** | `GET /v1/dashboard/summary` | `dashboard.*` | **IN SCOPE** |
| **Clubs** | `GET /clubs/search`, `GET /clubs`, `GET /clubs/:id`, `GET /clubs/:id/analytics`, `GET /clubs/:id/activity`, `POST /clubs`, `PATCH /clubs/:id`, `PATCH /clubs/:id/status`, `POST /clubs/:id/members`, `PATCH /clubs/:id/members/:userId`, `DELETE /clubs/:id/members/:userId` | `clubs.router.ts`, `clubs.service.ts` | **IN SCOPE** |
| **Events** | `GET /v1/events/public`, `GET /v1/events/public/:slug`, `GET /v1/events/validate-slug`, `GET /v1/events`, `GET /v1/events/:id`, `POST /v1/events`, `PATCH /v1/events/:id`, `DELETE /v1/events/:id`, `GET/PUT /v1/events/:id/form-fields`, `POST /v1/events/:id/{submit-for-approval,approve,reject,lock,unlock,cancel,archive}`, `GET/POST /v1/events/:id/sessions`, `PATCH /v1/events/:id/sessions/:sessionId` *(note: `GET/POST /v1/events/:id/teams` are team-domain handlers -> Phase F)* | `events.router.ts`, `events.service.ts`, `audience.service.ts` | **IN SCOPE** |
| **Event Forms** | `GET /v1/events/:eventId/forms`, `GET /:formId`, `POST /:formId/responses`, `POST /v1/events/:eventId/forms`, `PATCH /:formId`, `DELETE /:formId`, `POST /:formId/{publish,unpublish}`, `PATCH /:formId/fields`, `GET /:formId/responses` | `event-forms.*` | **IN SCOPE** |
| **Event Results** | `GET /v1/events/public/:slug/results`, `POST /v1/events/:id/results/report`, `GET /v1/events/users/:id/achievements`, `GET /v1/events/:id/results/{manage,eligible-participants,eligible-teams}`, `POST /v1/events/:id/results/{draft,publish,correction,withdraw,restore}` | `event-results.*` | **IN SCOPE** |
| **Students** | `GET /v1/students`, `GET /v1/students/:slug`, `GET/PATCH /v1/students/me/profile`, `PATCH /v1/students/me/visibility`, `POST /v1/students/me/curation`, `POST /v1/students/me/handle` | `students.*` | **IN SCOPE** |
| **Projects & Admin Projects** | `GET /v1/projects`, `GET /v1/projects/categories`, `GET /v1/projects/my`, `GET /v1/projects/:slug`, `POST /v1/projects`, `PUT/PATCH /v1/projects/:id`, `POST /v1/projects/:id/{publish,unpublish,slug,like,contributors,report}`, `DELETE /v1/projects/:id`, `DELETE /v1/projects/:id/like`, `GET/DELETE /v1/projects/:id/contributors*`, `POST /v1/projects/contributors/:id/respond`, `GET /v1/admin/projects`, `POST /v1/admin/projects/:id/moderate`, `GET /v1/admin/projects/reports`, `POST /v1/admin/projects/reports/:reportId/resolve` | `projects.*`, `admin-projects.router.ts` | **IN SCOPE** |
| **Admin (remaining 9 sub-routers)** | `/v1/admin/users/*`, `/v1/admin/audit-logs`, `/v1/admin/students/*`, `/v1/admin/academic-programs/*`, `/v1/admin/academic-batches/*`, `/v1/admin/analytics/*`, `/v1/admin/queue/*`, `/v1/admin/rate-limits/*`, `/v1/admin/auth-events`, `/v1/admin/auth-stats` | `admin/*.router.ts` | **IN SCOPE** |

### 2.3 Deferred to Phases F–L (Strict Boundary)
| Domain / Endpoints | Classification | Rationale |
|---|---|---|
| `registrations.router.ts`, `teams.router.ts` (except `GET /:id/invitations`), `events.router.ts` `GET/POST /:id/teams`, `admin/teams.router.ts`, `attendance.router.ts` | **PHASE F** | Concurrency-critical capacity/waitlist/team-join RPCs & crypto-critical TOTP/geofence attendance (`DEC-04` gates attendance) |
| `apps/worker` (`notification_jobs`, Expo push v2, sweeps) | **PHASE G** | Background worker |
| `GET /v1/events/:id/live`, `GET /v1/notifications/live` | **PHASE H** | SSE & `PGListener` (`DirectConn`) |
| Next.js & Mobile client cutover, k6 load tests, K8s manifests | **LATER PHASE (I–L)** | Frontend/Perf/Infra |

---

## 3. Implementation & Verification Summary

### 3.1 Implemented Packages (`services/backend/`)
- `internal/http/httputil/` (`httputil.go`, `httputil_test.go`): shared `DomainError`, `HandleError` (RFC 7807 + `database.MapError`), `WriteJSON`, `DecodeJSON`, `ParseUUIDParam`, `RequireUserID`, `ParseLimit`.
- `db/queries/` & `internal/database/sqlc/`: `phase_e_slice1.sql` (`phase_e_slice1.sql.go`), `phase_e_clubs.sql` (`phase_e_clubs.sql.go`), regenerated `querier.go`.
- `internal/modules/users/` (`users.go`): `/users/*` & `/v1/users/*` (`me`, `profile-values`, `/:id/profile`, `push-token`).
- `internal/modules/academics/` (`academics.go`): `/v1/academic-batches`, `/v1/academic-programs`.
- `internal/modules/policies/` (`policies.go`): `/v1/policies/{slug}`, `/v1/admin/policies/{slug}` (optimistic concurrency revision + `audit_logs`).
- `internal/modules/fielddefs/` (`fielddefs.go`): `/v1/field-definitions`.
- `internal/modules/notifications/` (`notifications.go`, `enqueue.go`): `/v1/notifications/*`, cursor pagination, `notification_jobs` + `pg_notify` enqueue helper.
- `internal/modules/dashboard/` (`dashboard.go`): `/v1/dashboard/summary` (`SCORE_RULES.ATTENDANCE = 5`).
- `internal/modules/clubs/` (`clubs.go`): `/clubs/*` including membership role updates (`increment_user_security_version`, refresh token revocation, `ROLE_CHANGED` notification).
- `internal/modules/events/` (`events.go`): `/v1/events/*` (public, CRUD, form-fields, lifecycle RPCs `submit_event_for_approval`/`approve_event`/`reject_event`/`cancel_event`/`archive_event`/`lock_event`/`unlock_event`, sessions).
- `internal/modules/eventforms/` (`eventforms.go`): `/v1/events/{eventId}/forms/*`.
- `internal/modules/eventresults/` (`eventresults.go`): `/v1/events/*/results/*`, `/v1/events/users/{id}/achievements`.
- `internal/modules/students/` (`students.go`): `/v1/students/*`.
- `internal/modules/projects/` (`projects.go`): `/v1/projects/*`, `/v1/admin/projects/*`.
- `internal/modules/admin/` (`routes.go`, `ops.go`, `users.go`, `analytics.go`): `/v1/admin/*` (`users`, `students` CSV import, `audit-logs`, `academic-programs`, `academic-batches`, `rate-limits`, `auth-events`, `auth-stats`, `queue`, `analytics`).
- `internal/http/server/router.go`: mounted all Phase E modules.
- `tests/integration/phase_e_domains_test.go`: `TestPhaseEBusinessDomainsAndRLSEndToEnd`.
- `scripts/ci/registry.json`: registered `go-phase-e-unit` (`fast`) and `go-phase-e-integration` (`pr`).

### 3.2 Executed Verification
- `cd services/backend && gofmt -s -w . && make check` -> **PASS** (exit 0: `fmt-check`, `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`, `golangci-lint` 0 issues, `@redocly/cli@2.87.0` OpenAPI valid).
- `sqlc` determinism (`shasum -a 256 internal/database/sqlc/*.go` before/after `make sqlc-generate`) -> **PASS** (zero diff).
- `make ci-verify-registry` -> **PASS** (`Registry verified: 30 suites, all workspace/test targets covered.`).
- `make ci-local-phase PHASE=E` -> **PASS** (exit 0: `ci-registry-verify`, `ci-runner-self-test`, `workflows-actionlint`, `go-phase-e-unit`, `go-phase-e-integration` including `TestPhaseEBusinessDomainsAndRLSEndToEnd`).
- `make ci-local-phase PHASE=C` -> **PASS** (exit 0: all 6 suites PASS).
- `make ci-local-phase PHASE=D` -> `go-phase-d-unit` **PASS**, `go-phase-d-auth-integration` **PASS**; `e2e-auth-verification` **FAIL** (extended Playwright E2E suite requires live API server & Playwright setup; retained unchanged).
- `make ci-local` (pinned CI container, PR profile, 26 suites): **25/26 PASS, 1 FAIL**:
  - **PASS (25):** `ci-registry-verify`, `ci-runner-self-test`, `workflows-actionlint`, `go-fmt-check`, `go-vet`, `go-build`, `go-test-race`, `go-lint`, `openapi-lint`, `openapi-codegen-drift`, `shared-typecheck-and-test`, `node-turbo-lint-typecheck`, `node-turbo-ci-full`, `prisma-validate-and-drift`, `go-pgbouncer-exec`, `go-pgbouncer-simple`, `pgtap-suite`, `go-phase-c-unit`, `go-phase-c-build`, `go-phase-c-ratelimit-integration`, `go-phase-d-unit`, `go-phase-d-auth-integration`, `go-phase-e-unit`, `go-phase-e-integration`, `infra-unit-scripts`.
  - **FAIL (1):** `sqlc-schema-and-drift` (exit=1) — Prisma drift check, `prisma migrate deploy`, `generate-schema.sh`, `sqlc generate`, and `go build ./...` all succeeded; `git diff --exit-code` failed solely because Phase E's generated `services/backend/internal/database/sqlc/querier.go` is uncommitted relative to `HEAD` (`54b844c802611e3a9bde4ae1240bad593ea64d7e`).
  - **NOT RUN (extended/other profiles):** `infra-migration-lease-test`, `docker-smoke-node`, `e2e-auth-verification`, `load-tests-k6`.


