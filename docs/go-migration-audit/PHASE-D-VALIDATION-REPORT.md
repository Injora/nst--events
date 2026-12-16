# Phase D Validation Closure & Security Audit Report

**Repository:** `nst-sdc/nst--events`  
**Branch:** `feature/go-backend-migration`  
**Base Commit:** `7e4aeee02ec623bc4a4dd6a148db31143e590086`  
**Date:** 2026-12-16  
**Overall Phase D Verdict:** **PARTIALLY COMPLETE / READY FOR REVIEW** *(All Go Phase D unit, OAuth/OIDC, JWT, refresh-rotation, security-version, and DEC-07 RBAC/RLS PostgreSQL+PgBouncer integration tests pass; `sqlc-schema-and-drift` fails solely due to uncommitted Phase D generated files; `e2e-auth-verification` Playwright suite is blocked by missing Playwright setup and Phase E dashboard API dependencies.)*

---

## 1. Phase D Implementation Inventory

- **Config:** `services/backend/internal/config/config.go` (`ENABLE_STORE_REVIEWER_LOGIN`, `CAMPUS_CIDR_BLOCKS` / `CAMPUS_EGRESS_CIDRS`)
- **Database Queries & Generated `sqlc` (`v1.31.1`):**
  - `services/backend/db/queries/auth.sql` -> `services/backend/internal/database/sqlc/auth.sql.go`
  - `services/backend/db/queries/rbac.sql` -> `services/backend/internal/database/sqlc/rbac.sql.go`
  - `services/backend/internal/database/sqlc/querier.go`
- **Auth Domain (`services/backend/internal/auth/`):**
  - `jwt.go` (`JWTService`: HS256, 15m TTL, `{ sub, secVer }`, `alg=none` & expiry rejection, SHA-256 opaque token hashing)
  - `cookies.go` (`CookieConfig`: Express `cookie-parser` `s:<val>.<sig>` HMAC-SHA256 signing/verification, `refreshToken`, `oauth_state`, `oauth_nonce`, `user_role`)
  - `google.go` (`GoogleOIDCClient`: `golang.org/x/oauth2` + `google.golang.org/api/idtoken.Validate` + explicit `iss`, `email_verified`, `nonce` checks)
  - `academic.go` (`ParseAdypuEmail`, `ResolveAdypuBatchID`)
  - `telemetry.go` (`TelemetryLogger`: bounded async/sync `auth_events` persistence, IP normalization/HMAC hashing, campus CIDR classification)
  - `service.go` (`Service`: `Authenticate`, `LoginWithIDToken`, `RefreshTokens`, `Logout`, `CreateMobileAuthCode`, `RedeemMobileAuthCode`, `IsAllowedEmail`)
  - `auth_test.go` (unit tests)
- **Middleware (`services/backend/internal/http/middleware/`):**
  - `auth.go` (`Authenticate`, `OptionalAuthenticate`, `ValidateClientPlatform`, RFC 7807 Problem Details errors)
  - `authorize.go` (`Authorizer`: `RequireRole`, `CanManageClubDetails`, `CanViewClubOversight`, `CanManageClubMembers`, `CanManageEvent`, `CanApproveEvent`, `CanLockEvent`)
  - `auth_test.go` (unit tests)
- **HTTP Handlers & Wiring (`services/backend/internal/http/handlers/`, `server/`, `cmd/api/`):**
  - `handlers/auth.go` (`/auth/google`, `/auth/google/callback`, `/auth/mobile/login-id-token`, `/auth/mobile/exchange`, `/auth/refresh`, `/auth/logout`)
  - `handlers/compat.go` (`GET /users/me`, `GET /v1/users/me`, `GET /v1/teams/{id}/invitations`)
  - `handlers/auth_test.go`, `server/router.go`, `cmd/api/main.go`
- **PostgreSQL + PgBouncer Integration Suite:**
  - `services/backend/tests/integration/phase_d_auth_rls_test.go` (`TestPhaseDOAuthOIDCRefreshAndSecurityVersion`, `TestPhaseDDEC07AuthorizationMatrixAndTeamCompat`)

---

## 2. Node.js Parity Audit Findings

| Area | Node.js Source of Truth | Go Phase D Implementation | Parity |
|---|---|---|---|
| JWT | `apps/api/src/lib/jwt.ts` (`HS256`, `15m`, `{ sub, secVer }`) | `internal/auth/jwt.go` (`HS256` only, `900s`, `{ sub, secVer }`, `exp` required) | **EXACT** |
| `Authenticate` / `secVer` | `middleware/authenticate.ts` (`withUserContext`, `deletedAt`, `securityVersion`) | `auth/service.go:137-166` + `middleware/auth.go` (403 deactivated, 401 revoked, 500 fail-closed) | **EXACT** |
| Cookies | `lib/cookies.ts` (`refreshToken` Strict `/auth`, `oauth_state`/`oauth_nonce` signed Lax `/auth`, `user_role` Lax `/`) | `internal/auth/cookies.go` (identical names, attributes, Express `s:<val>.<sig>` HMAC format) | **EXACT** |
| OAuth / OIDC | `auth.router.ts` + `google.oauth.ts` (`state` + `nonce` cookies, `email_verified`, `ALLOWED_EMAIL_DOMAINS`, `lookup_authorized_student`, `upsert_oauth_user`) | `handlers/auth.go` + `auth/google.go` + `auth/service.go` (one-time cookies cleared before exchange; `U0001` & `23505` retry) | **EXACT** |
| Mobile Auth | `mobile-auth-codes.ts` (`60s` TTL, atomic `DELETE ... RETURNING`) + `/auth/mobile/login-id-token` + `/auth/mobile/exchange` | `auth/service.go` + `handlers/auth.go` | **EXACT** |
| Refresh Rotation | `auth.service.ts:220-355` (`lookup_refresh_token`, `set_config`, `<=5s` grace race, `>5s` family revocation + `REUSE_DETECTED`) | `auth/service.go` (`WithSystemTx` + `set_config('app.user_id', ..., true)` + synchronous `REUSE_DETECTED`) | **EXACT** |
| CSRF Mitigation | `validateClientPlatform` (`X-Client-Platform: web\|mobile`) | `middleware.ValidateClientPlatform` (`400 BAD_REQUEST` on missing/invalid) | **EXACT** |
| RBAC Guards | `middleware/authorize.ts` (all 7 guards) | `middleware/authorize.go` (all 7 guards via `WithUserContext`) | **EXACT** |

---

## 3. DEC-07 Compliance

1. **Dual-tier `FACULTY_MENTOR`:** Verified in `TestPhaseDDEC07AuthorizationMatrixAndTeamCompat` against real PostgreSQL RLS (`nst_app` `NOBYPASSRLS`):
   - `GlobalRole.FACULTY_MENTOR` receives `403` on `PLATFORM_ADMIN` and `FACULTY_ADMIN` routes and `403` on unrelated clubs.
   - `ClubRole.FACULTY_MENTOR` receives `200` on club oversight, primary-club event approval, event lock, and attendance roster read, and `403` on club membership mutations, club detail edits, event editing, and manual attendance.
   - `FACULTY_ADMIN` vs `PLATFORM_ADMIN` privilege boundaries are preserved (`FACULTY_ADMIN` gets `403` on `PLATFORM_ADMIN`-only routes and `CanManageClubMembers`).
2. **Dead/Shadowed Route Cleanup:** Shadowed `registrations.router.ts:60-86` `/events/:id/teams` duplicates and dead unversioned `/attendance/*` rate-limiter mounts are excluded.
3. **Temporary Deprecation Compatibility:** `/users/me`, `/v1/users/me`, and `GET /v1/teams/{id}/invitations` (`200 []` for team leader, `403` non-leader, `404` missing) are preserved and tested.

---

## 4. `sqlc` Reproducibility & Drift-Check Explanation

Running `make -C services/backend sqlc-generate` twice consecutively produced **zero diff** (`diff -u` exit `0`) and identical SHA-256 digests:
- `db/schema.sql`: `a076da44dfb8a3356777a3c2bba07eec28bfcf6ef23ebde8f27c158b764ef847`
- `internal/database/sqlc/auth.sql.go`: `490b18f491e1d536c3fc5e208b69dbd9b7892cf5c54f2cb79839821c191c56f0`
- `internal/database/sqlc/db.go`: `3ca71a7f007a39987cae838da64303419dd804d2d1b6227676f47177971d76cf`
- `internal/database/sqlc/foundation.sql.go`: `abdd48f2caf3f09f9d980bfc0bb8fcc0398560fe53721178a635137de060a17e`
- `internal/database/sqlc/models.go`: `0a3dcc1a0c8245884d3b248d016fd838d84ce18f356c2759e7cf44dfc31c7d36`
- `internal/database/sqlc/querier.go`: `4aaf25b1258838580987ace0458c74ee81e199adb729e8e0135808c5e9fbfe80`
- `internal/database/sqlc/rbac.sql.go`: `a4801f4fc2e751d396d28a521ccbacd099bcdb4c533e3c777ca9f8e67790ca99`

**Why `sqlc-schema-and-drift` failed in `make ci-local`:** `scripts/ci/services.sh:92` executes `git diff --exit-code -- services/backend/db/schema.sql services/backend/internal/database/sqlc/`. Because Phase D's modified `querier.go` is intentionally uncommitted prior to human review, `git diff --exit-code` exits `1`. No generated files were manually edited.

---

## 5. E2E Authentication Test (`tests/e2e/auth-verification.spec.ts`)

- **Classification:** **BLOCKED BY ENVIRONMENT / PHASE SCOPE**
- **Exact Blockers:**
  1. `@playwright/test` and `playwright.config.*` are not installed or configured in the repository (`pnpm exec playwright test` exits `1: error: unknown command 'test'`).
  2. `tests/e2e/auth-verification.spec.ts:86` navigates to the Next.js dashboard (`http://localhost:3000/student/profile`), which requires Phase E user/student endpoints (`/v1/students/me/profile`, `/v1/users/me/registrations`) not yet migrated in Go.

---

## 6. Final Validation Command Results

| Command / Suite | Status | Notes |
|---|---|---|
| `cd services/backend && make check` | **PASS** | `go vet`, `go build`, `go test -race -count=1 ./...` (all packages), `golangci-lint` (`0 issues`), `redocly lint` valid |
| `make ci-verify-registry` | **PASS** | `28` suites verified |
| `./scripts/ci/services.sh run-pgbouncer-test exec` | **PASS** | Phase B/C/D PostgreSQL + PgBouncer (`exec`) integration suite passed with `-race` |
| `./scripts/ci/services.sh run-pgbouncer-test simple_protocol` | **PASS** | Phase B/C/D PostgreSQL + PgBouncer (`simple_protocol`) integration suite passed with `-race` |
| `python3 scripts/ci/runner.py --phase D --profile pr` | **5 PASS / 1 BLOCKED** | `ci-registry-verify`, `ci-runner-self-test`, `workflows-actionlint`, `go-phase-d-unit`, `go-phase-d-auth-integration` **PASS**; `e2e-auth-verification` (`extended`) **BLOCKED BY ENVIRONMENT** |
| `make ci-local` (pinned Docker `ci-runner`) | **23 PASS / 1 FAIL (uncommitted)** | 23/24 `pr` suites **PASS**; `sqlc-schema-and-drift` **FAIL (exit=1)** solely due to uncommitted `querier.go` |

---

## 7. Remaining Security Concerns & Limitations

- Live Google JWKS network verification (`idtoken.Validate` against real Google-signed tokens) was not exercised against live Google OAuth credentials in CI; `GoogleOAuthClient` uses `google.golang.org/api/idtoken.Validate` + `ValidateGoogleClaims`, with unit tests covering claim/issuer/nonce/`email_verified` enforcement and integration tests covering full callback/replay/DB flows via a fake client.
- `e2e-auth-verification` remains deferred until Playwright is configured and Phase E user/student endpoints are available.

---

## 8. Phase D Acceptance Criteria Assessment

All Go Phase D implementation and PostgreSQL+PgBouncer security/RBAC/RLS criteria are **VERIFIED PASSING**. Final CI green status on `sqlc-schema-and-drift` requires committing the verified Phase D changes upon human approval; `e2e-auth-verification` remains blocked by environment/Phase E dependencies.

---

## 9. Git Status

- **Branch:** `feature/go-backend-migration`
- **HEAD:** `7e4aeee02ec623bc4a4dd6a148db31143e590086`
- **Working Tree:** Phase D implementation, tests, `sqlc` generated files, `registry.json`, `DEC-07` documentation updates, `PHASE-D-VALIDATION-REPORT.md`, and preserved `AGENTS.md` / `docs/go-migration-audit/` files. **No commit and no push occurred.**

