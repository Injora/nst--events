# Phase R — NST-Events Go Backend Final Release Readiness Audit

**Repository:** `nst-sdc/nst--events`  
**Branch:** `feature/go-backend-migration`  
**Audit Baseline Commit:** `1bf4054c97d70b5300c25de5de9d15c54213666a` (`48` commits ahead of `origin/main` `e05dbebcf0c4665fea50b0699a86b16ead085f4c`, `0` behind)  
**Cluster Status:** K3s staging cluster offline — no staging or production deployment attempted.  
**Verdict:** **`RELEASE CANDIDATE CONDITIONAL`**

---

## 1. Exact Branch & Commit Baseline

- **Branch:** `feature/go-backend-migration`
- **Starting HEAD / Remote HEAD:** `1bf4054c97d70b5300c25de5de9d15c54213666a`
- **`origin/main`:** `e05dbebcf0c4665fea50b0699a86b16ead085f4c`
- **Phase R Additions (this audit):**
  - Bounded `JWT_ALLOW_LEGACY_ISSUERLESS` production enforcement (`config.go`, `auth/jwt.go`, `cmd/api/main.go`, `infrastructure/kubernetes/go/base/configmap.yaml`, `auth_test.go`, `config_test.go`).
  - Phase R Release Readiness Report (`docs/go-migration-audit/PHASE-R-GO-RELEASE-READINESS-REPORT.md`).

---

## 2. Final Architecture

- **Go API (`services/backend/cmd/api`):** Go `1.27.5`, Chi v5 HTTP router, `pgx/v5` `AppPool` via PgBouncer (`QueryExecModeExec`, DEC-08), separate `DirectConn` for `LISTEN`/`NOTIFY`, transaction-scoped RLS (`WithUserContext` / `WithUserContextTx`), fixed 6-replica in-memory rate limiting (`RATE_LIMIT_REPLICAS=6`, DEC-05), custom HMAC-SHA256 `v1` QR protocol with 30s epoch + `[current, current-1]` verification and `OFFLINE_SYNC_DISABLED` V1 enforcement (DEC-04), SSE hub with short-lived HMAC tickets (`sec_ver` bound) and 60s active-user revalidation.
- **Go Worker (`services/backend/cmd/worker`):** Durable `notification_jobs` polling (`FOR UPDATE SKIP LOCKED`, DEC-03), Expo Push API v2 chunking + receipt polling + `DeviceNotRegistered` cleanup, 25s graceful drain budget (below K8s `terminationGracePeriodSeconds`).
- **Database Authority:** Prisma Migrate (`158` migrations + `migration_lock.toml`, DEC-06) with `sqlc v1.31.1` deterministic codegen.

---

## 3. Business Module Test Coverage

Measured via `cd services/backend && go test -coverprofile=coverage.out ./...`:

| Package | Phase P | Phase Q | Phase R |
| :--- | :--- | :--- | :--- |
| `internal/auth` | — | 27.3% | **28.1%** |
| `internal/config` | — | 69.0% | **67.9%** |
| `internal/database` | — | 49.3% | **49.3%** |
| `internal/http/middleware` | — | 67.8% | **67.8%** |
| `internal/http/server` | — | 82.8% | **82.8%** |
| `internal/modules/academics` | 0.0% | 37.5% | **37.5%** |
| `internal/modules/admin` | — | 5.0% | **5.0%** |
| `internal/modules/attendance` | — | 4.6% | **4.6%** |
| `internal/modules/clubs` | — | 2.0% | **2.0%** |
| `internal/modules/dashboard` | 0.0% | 20.8% | **20.8%** |
| `internal/modules/eventforms` | — | 3.2% | **3.2%** |
| `internal/modules/eventresults` | — | 10.1% | **10.1%** |
| `internal/modules/events` | — | 2.6% | **2.6%** |
| `internal/modules/fielddefs` | 0.0% | 44.2% | **44.2%** |
| `internal/modules/notifications` | 0.0% | 19.3% | **19.3%** |
| `internal/modules/policies` | 0.0% | 20.0% | **20.0%** |
| `internal/modules/projects` | — | 4.1% | **4.1%** |
| `internal/modules/registrations` | — | 5.2% | **5.2%** |
| `internal/modules/sse` | — | 56.3% | **56.3%** |
| `internal/modules/students` | — | 12.9% | **12.9%** |
| `internal/modules/teams` | — | 6.8% | **6.8%** |
| `internal/modules/users` | 0.0% | 29.8% | **29.8%** |
| `internal/worker` | 17.0% | 29.5% | **29.5%** |
| `internal/worker/expo` | — | 66.7% | **66.7%** |
| **Total (statements)** | **16.1%** | **19.6%** | **19.6%** |

*Note:* Domain handler SQL paths in `attendance`, `registrations`, `events`, `teams`, `clubs`, and `admin` are primarily exercised end-to-end in `tests/integration/` against live PostgreSQL 16 + PgBouncer (`-tags=integration`).

---

## 4. Security & Authorization Results

- **SSE Ticket Auth (P1-02 / P3-02):** Short-lived HMAC-SHA256 tickets bind `user_id`, `sec_ver`, and stream scope (`events:live:{id}` / `notifications:live`). `CheckUserActiveForSSE` revalidates active/non-deleted status and `security_version` on connect and every 60s, failing closed on DB errors. `?token=` query fallback is removed and returns `401`.
- **JWT `iss` / `aud` Policy (P2-03 & Phase R hardening):**
  - `NODE_ENV=production` defaults `JWT_ALLOW_LEGACY_ISSUERLESS=false` (`infrastructure/kubernetes/go/base/configmap.yaml` sets `JWT_ISSUER="nst-events-api"`, `JWT_AUDIENCE="nst-events-clients"`, `JWT_ALLOW_LEGACY_ISSUERLESS="false"`).
  - `AssertProductionConfig` rejects `JWT_ALLOW_LEGACY_ISSUERLESS=true` in production unless bounded by `JWT_LEGACY_ISSUERLESS_UNTIL` (RFC3339), and `JWTService.Verify` enforces automatic expiry at `LegacyIssuerlessUntil`.
- **Authorization Error Mapping (P2-04):** `Authorizer` returns `400`/`422` for malformed UUIDs, `404` for `pgx.ErrNoRows`, and `403` for missing/unauthorized IDs.

---

## 5. Attendance & Registration Correctness

Verified against disposable PostgreSQL 16 + PgBouncer (`TestPhaseFAttendanceQRMarkingGeofenceCollisionAndDisputes`, `TestPhaseFOfflineSyncPrivilegeRevocationAndMarkExecutable`, `TestPhaseFRegistrationsConcurrencyWaitlistAndNotifications`, `TestPhaseFTeamsLifecycleConcurrencyAndNotifications`, `TestPhaseFTeamsDEC07AuthorizationAndIsolation`, `TestQRProtocolCrossLanguageNodeVectors`):
- Node.js cross-language HMAC-SHA256 `v1` QR vectors verified; `[currentEpoch, currentEpoch - 1]` accepted, `+1` future and `-2` expired rejected.
- `sync_offline_attendance` / `sync_offline_attendance_v9` execute privileges revoked from `PUBLIC`, `nst_app`, and `nst_worker`; handler returns `403 OFFLINE_SYNC_DISABLED`.
- Concurrent check-ins, geofence boundaries, registration capacity/waitlist, and team leadership transfers pass under `-race`.

---

## 6. Database & RLS Integrity

- All `158` Prisma migrations applied cleanly (`./scripts/ci/services.sh prepare-db`).
- `sqlc` generation deterministic (`./scripts/ci/services.sh check-sqlc-drift` — 0 drift).
- PgBouncer `QueryExecModeExec` (`go-pgbouncer-exec`) and `QueryExecModeSimpleProtocol` (`go-pgbouncer-simple`) suites both passed (`13.180s`), including `TestPgBouncerAndRLSMatrix/bounded_50_goroutines_with_user_context`.
- Remaining `WithSystemTx` call sites are restricted to public/optional-auth reads, `PLATFORM_ADMIN` cross-tenant admin routes, and system telemetry/notification enqueueing.

---

## 7. Worker Reliability

- `TestPhaseGWorkerSkipLockedPushReceiptsAndSweeps` + `internal/worker` unit tests (`29.5%`) + `internal/worker/expo` (`66.7%`) pass with `-race`, covering `FOR UPDATE SKIP LOCKED`, retry backoff, dead-letter transitions, receipt polling, `DeviceNotRegistered` cleanup, nil-pool safety, and 25s graceful shutdown drain.

---

## 8. SSE & Rate Limiter Results

- `TestPhaseHSSEMultiReplicaDirectConnAuthAndRecovery` passes with Bearer auth and `401` assertion on `?token=`.
- `TestPhaseJ_SixReplicaTopologyAndDEC05RateLimiter` passes against live Postgres `LISTEN`/`NOTIFY`:
  - `propLatency=75.998708ms`, `p50=456.5µs`, `p95=751.834µs`, `p99=1.014584ms`, `auth=(30/12)`, `ip=(24/6)`, `sticky=(5/5)`.
- Per DEC-05, six-replica in-memory rate limiting is approximate (~6× per-pod budget across 6 replicas), not globally exact.

---

## 9. API Contract Parity & Frontend Verification

- `TestOpenAPIRouteParity`: **PASS** (`0` missing Chi routes/operations vs `services/backend/api/openapi/openapi.yaml`, excluding `/metrics`).
- `make lint-openapi` (`@redocly/cli@2.87.0`): **PASS** (0 errors, 0 warnings).
- `@nst/shared`: `tsc --noEmit` + `5/5` Vitest files passed.
- `@nst/dashboard`: `eslint` (`0` errors, `16` pre-existing warnings), `tsc --noEmit`, `61/61` Vitest files, and `next build` passed (sitemap dynamic fetch warnings expected while API is offline during build).
- `@nst/mobile`: `tsc --noEmit` + `38/38` Vitest files (`491/491` tests) passed.

---

## 10. Performance Measurements

- Measured in `TestPhaseJ_SixReplicaTopologyAndDEC05RateLimiter` (`p50=456.5µs`, `p95=751.834µs`, `p99=1.014584ms`).
- `/opt/homebrew/bin/k6` is present alongside `tests/load/` scripts; live 3,000-student staging k6 bursts remain staging-only until the K3s cluster is online.

---

## 11. Docker Image References & Digests

Built locally from candidate source (`arm64`):
- `nst-events-go-api:rc-phase-r` (`docker/Dockerfile.go-api`): `sha256:bd686e8615f8de36119448b5f0a100736c88e622903ddb8049891904eff7c044`, `User=nonroot:nonroot`
- `nst-events-go-worker:rc-phase-r` (`docker/Dockerfile.go-worker`): `sha256:073a1e5c993a07ceff958973e092ef041ee619902f4715e4e83d8f2d82fa96a1`, `User=nonroot:nonroot`
- `nst-events-migrate:rc-phase-r` (`docker/Dockerfile.migrate`): `sha256:e4e6ceb08ad7812d9ef6a088b473d0888dc00acb5f31c6c7f18a1ceab06175b6`, `User=node`, verified `159` entries (`158` migrations + `migration_lock.toml`) in `/app/packages/database/prisma/migrations`.
- `k8s-kustomize-validate` (`base`, `overlays/dev`, `overlays/staging`, `overlays/production`): **PASS** (`0.44s`).

---

## 12. Security Scans & SBOM Status

- `govulncheck ./...`: **No vulnerabilities found.**
- `aquasec/trivy:0.58.1` (`--severity HIGH,CRITICAL`):
  - `nst-events-go-api:rc-phase-r`: **Total: 0 (HIGH: 0, CRITICAL: 0)**
  - `nst-events-go-worker:rc-phase-r`: **Total: 0 (HIGH: 0, CRITICAL: 0)**
- CycloneDX SBOMs generated and uploaded in GitHub Actions `Go Container Build, Trivy Scan, SBOM & Kustomize` job.

---

## 13. GitHub Environment Protection

Inspected via `gh api repos/nst-sdc/nst--events/environments`:
- `production` (`id: 24552376221`): `protection_rules: []`, `deployment_branch_policy: null`, `can_admins_bypass: true`.
- No `staging` environment exists in GitHub Environments.
- Deployment workflows (`.github/workflows/go-deploy.yml`, `.github/workflows/deploy.yml`) are `workflow_dispatch`-only requiring an explicit commit SHA.

---

## 14. Local E2E Evidence

- `cd services/backend && make check`: **PASS** (`fmt-check`, `go vet`, `go build`, `go test -race`, `golangci-lint` 0 issues, `redocly lint` valid).
- `make ci-verify-registry`: **PASS** (`38` suites).
- `./scripts/ci/validate-workflows.sh`: **PASS** (`actionlint: all workflows valid`).
- PostgreSQL 16 + PgBouncer (`prepare-db`, `check-sqlc-drift`, `exec`, `simple_protocol`): **PASS**.

---

## 15. Remaining Staging & Production Checks

- **Staging-only (blocked by offline K3s cluster):**
  - Deploy SHA-tagged GHCR images to `staging` via `go-deploy.yml`.
  - Verify live pod readiness, PgBouncer/Postgres TLS connectivity, Ingress/Traefik `X-Forwarded-For` stripping, SSE over Ingress, and Alertmanager alert delivery.
  - Execute `tests/load/` k6 burst suite against live 6-replica staging.
- **Production-only:**
  - Configure `production` GitHub Environment required reviewers, `prevent_self_review`, and `main`-only branch policy (`P1-01`).
  - Obtain explicit project-owner authorization to merge `feature/go-backend-migration` -> `main` and dispatch `go-deploy.yml` with the immutable `main` SHA.

---

## 16. Prioritized Unresolved Findings

| ID | Severity | Finding & Reference | Remediation Requirement |
| :--- | :--- | :--- | :--- |
| **P1-01** | **P1** | `production` GitHub Environment has `protection_rules: []`, `deployment_branch_policy: null`, `can_admins_bypass: true` (`gh api repos/nst-sdc/nst--events/environments`). | Repository admin must configure required reviewers, disable self-review/admin bypass where supported, and restrict `production` deployments to `main`. |
| **P2-05** | **P2** | OpenAPI schemas for Phase E/F/G endpoints added in `services/backend/api/openapi/openapi.yaml` use `#/components/schemas/GenericObject` for request/response payloads. | Incrementally replace `GenericObject` with strongly typed per-endpoint DTO schemas in `openapi.yaml`. |
| **P2-06** | **P2** | Direct unit statement coverage in core domain packages (`clubs` 2.0%, `events` 2.6%, `attendance` 4.6%, `admin` 5.0%, `registrations` 5.2%, `teams` 6.8%) relies heavily on `-tags=integration` suites rather than isolated unit mocks. | Add repository-interface unit tests if fast non-DB coverage is desired for those modules. |

---

## 17. Recommended Release Procedure

1. Repository admin configures GitHub Environment protection on `production` (`P1-01`) and creates `staging` environment.
2. When K3s staging cluster is online, dispatch `go-deploy.yml` (`environment=staging`, immutable SHA) and run live smoke + Alertmanager + k6 checks.
3. Merge `feature/go-backend-migration` into `main` via reviewed PR.
4. Dispatch `go-deploy.yml` (`environment=production`, immutable `main` SHA) with reviewer approval.
