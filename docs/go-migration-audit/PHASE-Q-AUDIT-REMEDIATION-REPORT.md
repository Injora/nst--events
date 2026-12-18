# Phase Q — Go Backend Audit Remediation Report

**Repository:** `nst-sdc/nst--events`  
**Branch:** `feature/go-backend-migration`  
**Audit Baseline:** [`PHASE-P-FULL-GO-BACKEND-AUDIT-REPORT.md`](./PHASE-P-FULL-GO-BACKEND-AUDIT-REPORT.md) (committed in `3696d49011f93ba6e627d3f54c9c5faa48eaaa38`)  
**Cluster Status:** K3s staging cluster offline; all validation performed locally with Go unit/race tests, PostgreSQL 16 + PgBouncer integration tests, OpenAPI linting/generation, CI registry checks, `actionlint`, and workspace TypeScript typechecks.

---

## Summary of Remediated Findings

| ID | Severity | Finding | Status | Implementation & Evidence |
| :--- | :--- | :--- | :--- | :--- |
| **P1-02** | P1 | SSE ticket user revalidation | **RESOLVED** | Added `SecVer` (`sec_ver`) to `TicketClaims` and `TicketSigner.Mint` (`services/backend/internal/modules/sse/ticket.go`). `IssueTicket`, `EventsLive`, and `NotificationsLive` validate active user state and `security_version` via `CheckUserActiveForSSE` on connect and every 60s `revalidate` tick, failing closed on soft-delete, `security_version` mismatch, or DB error. Tested in `TestSSETicketRevalidationDisconnectsRevokedDeletedAndDBError`. |
| **P3-02** | P3 | Legacy `?token=` SSE query fallback | **RESOLVED** | Verified zero Dashboard/Mobile clients use `?token=`. Removed `?token=` query authentication from `AuthenticateSSEOrTicket`; only `Authorization: Bearer` or `?ticket=` is accepted. Tested in `services/backend/internal/modules/sse/handler_test.go`. |
| **P2-04** | P2 | `Authorizer` malformed UUID returns 403 | **RESOLVED** | Added `HTTPProblem()` on `*httputil.DomainError` and `writeExtractorError` in `services/backend/internal/http/middleware/authorize.go` so `clubGuard` and `primaryEventClubGuard` return `400`/`422` for malformed UUIDs and `404` for `pgx.ErrNoRows`, preserving `403` for missing/unauthorized IDs. Tested in `TestAuthorizerMalformedAndMissingIDs`. |
| **P2-03** | P2 | JWT missing `iss` / `aud` claims | **RESOLVED** | Added `JWTIssuer` (`nst-events-api`), `JWTAudience` (`nst-events-clients`), and `JWTAllowLegacyIssuerless` (default `true` for 15-minute rolling-deploy transition) to `config.Config` and `auth.NewJWTServiceWithConfig` (`cmd/api/main.go`). Wrong `iss`/`aud` and partial claims are always rejected; strict mode rejects issuerless tokens. Tested in `TestJWTIssuerAudiencePolicy` (9 subtests). |
| **P2-01** | P2 | OpenAPI spec incomplete vs Chi router | **RESOLVED** | Expanded `services/backend/api/openapi/openapi.yaml` to cover all active Chi routes, regenerated `internal/http/openapi/openapi.gen.go` (`oapi-codegen v2.8.1`) and `packages/shared/src/generated/openapi.ts` (`openapi-typescript 7.13.0`), and added `TestOpenAPIRouteParity` in `services/backend/internal/http/server/openapi_parity_test.go` (excludes `/metrics`). |
| **P2-02** | P2 | Zero-coverage modules & worker gaps | **RESOLVED** | Added unit/handler tests for `academics` (37.5%), `dashboard` (20.8%), `fielddefs` (44.2%), `notifications` (19.3%), `policies` (20.0%), and `users` (29.8%), plus `worker` nil-pool guards and lifecycle/retry/shutdown tests (29.5%). Total Go statement coverage rose from **16.1%** to **19.6%**. |
| **P3-01** | P3 | Manual `WithSystemTx` + `set_config` | **RESOLVED** | Migrated user-authenticated handlers in `notifications` (1 site), `clubs.updateMemberRole` (1 site), and `students` `/me/*` (5 sites) to `database.WithUserContextTx`. Remaining `WithSystemTx` sites are documented below. |
| **P3-03** | P3 | DB/PgBouncer pool capacity verification | **RESOLVED** | Verified Kubernetes pool math (`max_connections=300` vs 2 PgBouncer pods × (`40` + `10` reserve) = `100` server conns + `6` API `DirectConn` + worker/admin <= `116`, leaving `184` headroom). Added and ran `bounded_50_goroutines_with_user_context` in `TestPgBouncerAndRLSMatrix` against live PostgreSQL 16 + PgBouncer (`QueryExecModeExec`). |
| **P1-01** | P1 | `production` GitHub Environment reviewers | **EXTERNAL ACTION REQUIRED** | Cannot be enforced in repository code or workflow YAML alone. Before production cutover, a repository admin must configure required reviewers on the `production` Environment in GitHub repository settings (`Settings -> Environments -> production`). |

---

## Staged JWT `iss`/`aud` Rollout (P2-03)

1. **Deploy with default `JWT_ALLOW_LEGACY_ISSUERLESS=true`:** New tokens are minted with `iss="nst-events-api"` and `aud=["nst-events-clients"]`. Tokens minted before rollout (15-minute TTL) remain valid during rolling pod replacement; tokens with wrong `iss`, wrong `aud`, or partial claims are rejected immediately.
2. **Enforce strict mode after 15 minutes:** Set `JWT_ALLOW_LEGACY_ISSUERLESS=false` in Kubernetes config/secrets and roll pods so legacy issuerless tokens are rejected.

---

## Remaining `WithSystemTx` Call Sites (P3-01)

The following `WithSystemTx` call sites were audited and intentionally retained:
- **Public / unauthenticated or optional-auth endpoints:** `policies.getPublished`, `students.listDirectory`, `students.getBySlug`, `clubs.list` (when caller is unauthenticated), `events` / `eventresults` / `projects` public or optional-auth read paths.
- **Cross-tenant `PLATFORM_ADMIN` operations:** `admin/analytics.go`, `admin/ops.go`, `admin/users.go` (protected by `authz.RequireRole("PLATFORM_ADMIN")` + explicit `app.user_id` setting for audit/RLS).
- **System/background telemetry & enqueue:** `attendance.go` attempt telemetry insert and `notifications/enqueue.go` cross-user notification delivery.

---

## Verification Results (Post-Final Edit)

- `cd services/backend && gofmt -s -w . && make check`: **PASS** (`fmt-check`, `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...` across all packages, `golangci-lint` `0 issues`, `redocly lint` valid).
- `TestOpenAPIRouteParity`: **PASS** (`0` missing routes/operations).
- `TestPgBouncerAndRLSMatrix` (including `bounded_50_goroutines_with_user_context` against `nst-events-ci` PostgreSQL 16 + PgBouncer): **PASS** (`0.85s`, all 6 subtests).
- `make ci-verify-registry`: **PASS** (`38 suites, all workspace/test targets covered`).
- `./scripts/ci/validate-workflows.sh`: **PASS** (`actionlint: all workflows valid`).
- `pnpm --filter @nst/shared typecheck && pnpm --filter @nst/dashboard typecheck && pnpm --filter @nst/mobile typecheck`: **PASS**.
