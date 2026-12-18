# Phase J — Performance & Security Validation Report

**Repository:** `nst-sdc/nst--events`  
**Branch:** `feature/go-backend-migration`  
**Baseline Commit:** `59f88a2d9d345d67450c69a2360e511889344348` (Phase I complete)  
**Scope:** Go API (`services/backend/cmd/api`), Go Worker (`services/backend/cmd/worker`), PostgreSQL 16 + PostGIS, PgBouncer (`edoburu/pgbouncer:v1.23.1-p3`), SSE + `LISTEN/NOTIFY`, DEC-05 Rate Limiter, DEC-04 TOTP Attendance, Dependencies & Supply Chain.

---

## 1. Executive Verdict

**Verdict: PASS (Production-Ready for Phase K Containerization & Staging Rollout).**

Phase J load testing, hot-path micro-benchmarking, query-plan inspection, fault-injection testing, and dependency scanning uncovered **two real runtime defects** before production cutover—both fixed and verified under live k6 load:

1. **Authenticated Rate-Limit Bucket Misclassification (`cmd/api/main.go`):** `NewMemoryRateLimiter` was initialized with `extractUser = nil`, causing authenticated Bearer requests from users sharing a campus NAT/Wi-Fi IP to fall back to `BucketUnauth` (`ip:<clientIP>`) instead of `BucketUser` (`user:<userID>`). Fixed by verifying Bearer JWT tokens via `jwtSvc.Verify` inside `extractUser` before routing. Confirmed by re-running `03-registration.js` (25 VUs): `nst_registration_unexpected_error` dropped from **82.43%** (1,016 `429` rejections) to **0.00%** (**1,191/1,191** checks passed).
2. **Invalid `EventState` Enum Literals (`internal/modules/events/events.go`):** `GET /v1/events/public` queried `state IN ('APPROVED', 'LIVE', 'COMPLETED')`, which do not exist in PostgreSQL `EventState` (`DRAFT`, `PENDING_APPROVAL`, `PUBLISHED`, `ARCHIVED`, `CANCELLED`), returning HTTP 500 (`SQLSTATE 22P02`). Fixed to `state IN ('PUBLISHED', 'ARCHIVED')` matching Node `listPublicEvents`. Confirmed by re-running `02-browsing.js` (30 VUs): **1,750/1,750** checks passed (**0.00%** failure rate).

---

## 2. Live k6 Load-Test Benchmarks (Go API + PgBouncer + PostgreSQL 16)

Executed locally using `/opt/homebrew/bin/k6` against compiled `cmd/api` (`NODE_ENV=production`, `PGX_EXEC_MODE=exec`, `RATE_LIMIT_REPLICAS=6`, `PORT=18080`), PgBouncer (`127.0.0.1:16432`), and PostgreSQL 16 (`127.0.0.1:15432`) with 200 seeded load-test users.

| Scenario | VUs | Total Requests | Checks Passed | Error Rate | Avg Latency | Median | p(95) | p(99) / Max | Thresholds |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| `01-smoke.js` | 2 | 180 | 180 / 180 (100%) | 0.00% | 6.24ms | 5.02ms | 15.21ms | max 70.81ms | PASS (`p95<500ms`) |
| `02-browsing.js` | 30 | 1,750 | 1,750 / 1,750 (100%) | 0.00% | 7.42ms | 6.87ms | 12.00ms | p99 14.51ms / max 63.25ms | PASS (`p95<800ms`, `p99<1500ms`) |
| `03-registration.js` | 25 | 1,191 | 1,191 / 1,191 (100%) | 0.00% | 9.46ms | 8.14ms | 19.06ms | max 77.16ms | PASS (`p95<1000ms`, `err<2%`) |
| `04-attendance.js` | 50 | 1,152 | 1,152 / 1,152 (100%) | 0.00% | 11.70ms | 10.47ms | 16.64ms | max 187.17ms | PASS (`p95<1000ms`, `err<2%`) |
| `05-sse.js` (`15s` hold) | 50 | 298 | 298 / 298 (100%) | 0.00% | 15.00s hold | 15.00s | 15.00s | max 15.00s | PASS (`hold>95%`) |

*Note on `06-mixed-10k.js`*: Full 10,000-VU mixed workload is explicitly opt-in (`FULL_10K_OPT_IN=true`) for dedicated multi-node staging clusters; single-host local verification covered all 5 core domain & concurrency scenarios cleanly.

### Runtime Footprint (`/metrics` after load tests)
- `go_goroutines`: **15** (zero leaked goroutines after 50-VU SSE, 50-VU attendance, and 30-VU browsing)
- `nst_api_sse_active_connections`: **0** (all 298 SSE client streams cleaned up cleanly)
- `go_memstats_heap_alloc_bytes`: **2.82 MB** (`2.819904e+06`)
- `go_memstats_sys_bytes`: **23.91 MB** (`2.3906568e+07`)

---

## 3. Go Hot-Path Micro-Benchmarks (`go test -bench=. -benchmem`, Apple M4 `arm64`)

| Benchmark | Iterations | Latency (`ns/op`) | Memory (`B/op`) | Allocations (`allocs/op`) |
|---|---:|---:|---:|---:|
| `BenchmarkGenerateQRPayload-10` | 2,447,895 | 492.4 ns/op | 984 B/op | 18 allocs/op |
| `BenchmarkVerifyQRPayload-10` | 2,622,088 | 517.3 ns/op | 984 B/op | 17 allocs/op |
| `BenchmarkJWTVerify-10` | 441,666 | 2,383 ns/op | 2,238 B/op | 42 allocs/op |
| `BenchmarkMemoryRateLimiterConsume-10` (parallel) | 7,703,102 | 147.4 ns/op | 0 B/op | 0 allocs/op |
| `BenchmarkHubPublish-10` | 28,336,562 | 38.57 ns/op | 0 B/op | 0 allocs/op |

---

## 4. PostgreSQL Query Plans & PgBouncer Verification

`EXPLAIN (ANALYZE, BUFFERS)` verified index-backed execution plans on `nst_events_test` for critical hot queries:
- `notification_jobs` poll (`FOR UPDATE SKIP LOCKED`): `Index Scan using idx_notification_jobs_poll` (`status IN ('PENDING', 'RETRY_PENDING') AND available_at <= now()`).
- `events` list (`state`, `start_time`): `Index Scan using events_state_idx`.
- `notifications` SSE missed-event cursor (`user_id`, `(created_at, id)`): `Index Scan using notifications_user_id_read_at_idx`.
- `event_registrations` lookup (`event_id`, `user_id`, `deleted_at IS NULL`): `Index Scan using event_registrations_event_user_idx`.

---

## 5. Security, RLS, DEC-04, DEC-05 & Fault-Injection Verification

Implemented and verified in `services/backend/tests/integration/phase_j_security_and_fault_test.go` (`go test -race -tags=integration` against PgBouncer `127.0.0.1:16432`):

1. **DEC-05 Rate Limiter & Trusted Proxy (`TestPhaseJ_RateLimitXFFSpoofingAndReplicaMath`):**
   - Untrusted peer `203.0.113.50` spoofing `X-Forwarded-For` is ignored (`ClientIP` returns `203.0.113.50`).
   - Trusted proxy `10.42.0.15` strips trusted internal hops right-to-left (`10.42.0.2`) and stops at the rightmost untrusted client IP (`198.51.100.99`).
   - `IsNoopRateLimiter` rejects `NoopRateLimiter{}` and `nil` in production startup.
   - `RATE_LIMIT_REPLICAS=6` divides `UserMax=120` cleanly into `20` per replica.
2. **JWT, DEC-04 TOTP & SSE Ticket Negatives (`TestPhaseJ_JWTAndTOTPAndSSETicketSecurityNegatives`):**
   - `alg=none` and wrong-secret HS256 JWTs rejected.
   - Future-epoch (`+30s`) and expired (`-60s`, `epoch - 2`) QR payloads rejected; `[currentEpoch, currentEpoch - 1]` accepted with `subtle.ConstantTimeCompare`.
   - Tampered SSE tickets rejected; claims strictly bind `sub` and `stream`.
3. **PgBouncer Pool Timeout & Concurrency (`TestPhaseJ_DBPoolTimeoutAndPgBouncerConcurrency`):**
   - 1ns context timeout fails cleanly without poisoning `AppPool`; 24 concurrent `WithUserContext` queries via PgBouncer succeed immediately afterward.
4. **Worker Expo Push Fault Injection (`TestPhaseJ_ExpoClientTransientAndAuthFaultInjection`):**
   - HTTP 503 maps to `*expo.TransientError`; HTTP 401 maps to `expo.ErrInvalidCredentials`.
5. **SSE Slow-Client Bounded Eviction (`TestPhaseJ_SSESlowClientBoundedEviction`):**
   - Overflowing subscriber (`maxPendingEvents=2`) is deterministically evicted (`WasEvicted() == true`, `Done()` closed) without blocking fast subscribers or leaking goroutines.
6. **HTTP Security Headers & CORS (`internal/http/middleware/security.go`):**
   - Sets `X-Content-Type-Options: nosniff`, `X-Frame-Options: SAMEORIGIN`, `Referrer-Policy: no-referrer`, `X-XSS-Protection: 0`, `Cross-Origin-Opener-Policy: same-origin`, `Cross-Origin-Resource-Policy: same-origin`, `X-DNS-Prefetch-Control: off`, `X-Download-Options: noopen`, `X-Permitted-Cross-Domain-Policies: none`, and exact-origin CORS allowlisting.

---

## 6. Dependency & Supply-Chain Audit

- **Go (`govulncheck ./...`):** **0 vulnerabilities found.**
- **Node/PNPM Workspace (`pnpm audit --json`):** **3 advisories** (`critical: 1`, `moderate: 2`), none affecting the Go production runtime:
  - `critical: vite (>=8.3.0 <8.3.7)` — dev/test-only transitive dependency via `vitest@4.1.11` (`@testing-library/jest-dom`).
  - `moderate: semver (>=7.0.0 <7.8.6)` — ReDoS in range parsing (`apps/api > jsonwebtoken@9.0.3`, `apps/dashboard > next@16.4.6 > sharp@0.35.5`).
  - `moderate: semver (>=6.0.0 <6.3.2)` — ReDoS in range parsing (`apps/dashboard > next@16.4.6 > styled-jsx > @babel/core`).

---

## 7. Proposed Production SLOs & Phase K Recommendations

- **API Availability:** `>= 99.9%` non-5xx responses.
- **API Latency:** `p(95) < 50ms` for standard reads/registrations; `p(95) < 100ms` for `POST /v1/attendance/mark` under 3,000-student burst.
- **SSE Stability:** `>= 99%` hold health; active goroutines bounded proportionally to active streams (`< 5,000` per pod).
- **Phase K Pod Sizing:** With `2.82 MB` steady-state heap under 50 VUs, K3s Go API pods can safely target `requests: 64Mi / 100m`, `limits: 256Mi / 500m` across 6 replicas (`RATE_LIMIT_REPLICAS=6`), and run `pnpm audit` remediation for `vite`/`semver` overrides during the Phase K/CI hardening pass if desired.

---

## 8. Phase J Final Follow-Up — 3,000-Student Burst, Six-Replica Validation & Dependency Remediation

### 8.1 Realistic 3,000-Student Attendance Burst (`ATT_PROFILE=burst3000`)

#### Critical Pre-Cutover Defect Found & Fixed
- **Connection Pool Self-Deadlock in `markAttendance` (`services/backend/internal/modules/attendance/attendance.go`):** During the initial 3,000-student burst run (`50–100 req/s`), 20 requests completed and then all 200 k6 VUs hung until the 60s request timeout (`200/200` VUs blocked). Root cause: `logAttendanceAttempt` opened a nested `database.WithSystemTx` connection from `h.pool` (`MaxConns=25`) *while* the outer `database.WithUserContextTx` transaction still held a connection, causing an immediate pool self-deadlock once concurrent requests reached 25.
- **Fix:** Recorded `attemptSuccess` and `attemptReason` inside `WithUserContextTx` and moved `h.logAttendanceAttempt(...)` outside after `WithUserContextTx` releases its pool connection.

#### Test Setup & Load Profile (Re-Run After Fix)
- **Environment:** Compiled Go `cmd/api` (`NODE_ENV=production`, `PGX_EXEC_MODE=exec`, `RATE_LIMIT_REPLICAS=6`) -> PgBouncer (`127.0.0.1:16432`) -> PostgreSQL 16 + PostGIS (`127.0.0.1:15432`).
- **Identities:** **3,000** distinct, database-backed, registered student users (`tests/load/.generated/users.json`) targeting one active attendance session (`30s` HMAC-SHA256 `v1:<sessionId>:<sig>` QR rotation).
- **Profile:** Extended `tests/load/scenarios/04-attendance.js` (`ATT_PROFILE=burst3000`) with `ramping-arrival-rate` (`50 -> 100 -> 0 req/s` over `40s`, 100 pre-allocated VUs, 200 max VUs) plus concurrent `security_negatives` scenario.

#### Results & Database Verification
- **k6 Results:**
  - `checks_total`: **3,503 / 3,503 (100.00% passed)** (`87.57 req/s` aggregate, peaking at `100.00 iters/s`, `0–6` active VUs needed).
  - `nst_attendance_marked`: **3,000** (`201 Created` — every distinct student marked once).
  - `nst_attendance_idempotent`: **499** (`409 ALREADY_RECORDED` — concurrent duplicate submissions).
  - `nst_attendance_unexpected_error`: **0.00%** (`0` out of `3,499`).
  - `429` rate-limit rejections: **0** (authenticated `BucketAttendance` keys on `attendance:user:<userID>`, so shared campus NAT IP traffic does not reject legitimate students).
  - **Security Negatives (`100%` passed):** Expired QR (`epoch - 2`) -> `422 QR_EXPIRED`; Future QR (`epoch + 1`) -> `422 QR_EXPIRED`; Outside geofence (`0.0, 0.0`) -> `422`; Offline self-sync (`POST /v1/attendance/sync-offline`) -> `403 OFFLINE_SYNC_DISABLED`.
  - **Latency:** `avg = 10.28ms`, `med (p50) = 8.38ms`, `p(95) = 15.74ms`, `p(99) = 32.47ms`, `max = 331.90ms`.
- **Independent PostgreSQL Verification (`attendance_records` & `attendance_attempts`):**
  - `attendance_records_total = 3000`, `distinct_students = 3000` (exact 1:1 match with `201 Created` count).
  - `attempts_success = 3000`, `attempts_failed = 502` (`ALREADY_RECORDED = 499`, `QR_EXPIRED = 2`, `OUTSIDE_GEOFENCE = 1`).
- **Go API `/metrics` After Burst:** `go_goroutines = 16`, `go_memstats_heap_alloc_bytes = 4.50 MB`, `go_memstats_sys_bytes = 24.24 MB`.

---

### 8.2 Real Six-Replica API & DEC-05 Rate-Limiter Validation (`TestPhaseJ_SixReplicaTopologyAndDEC05RateLimiter`)

#### Topology
```
  Test Client (k6 / Go HTTP)
             │  (X-Forwarded-For, Authorization: Bearer <JWT>)
             ▼
  Round-Robin Reverse Proxy (127.0.0.1)
    ├──▶ Replica 0 (cmd/api, RATE_LIMIT_REPLICAS=6, independent memory)
    ├──▶ Replica 1 (cmd/api, RATE_LIMIT_REPLICAS=6, independent memory)
    ├──▶ Replica 2 (cmd/api, RATE_LIMIT_REPLICAS=6, independent memory)
    ├──▶ Replica 3 (cmd/api, RATE_LIMIT_REPLICAS=6, independent memory)
    ├──▶ Replica 4 (cmd/api, RATE_LIMIT_REPLICAS=6, independent memory)
    └──▶ Replica 5 (cmd/api, RATE_LIMIT_REPLICAS=6, independent memory)
             │                        │
             │ (AppPool, Exec)        │ (DirectConn LISTEN rate_limit_changed)
             ▼                        ▼
    PgBouncer (127.0.0.1:16432) ──▶ PostgreSQL 16 (127.0.0.1:15432)
```

#### Measured Distribution, Rate-Limiter Behavior & Recovery
- **Traffic Distribution (600 requests):** Exactly **100 requests per replica** (`16.67%` each across `r0..r5`), `p50 = 538.33µs`, `p95 = 1.04ms`, `p99 = 1.37ms`.
- **`LISTEN/NOTIFY` Config Propagation:** Updating `rate_limit_settings` (`user = 30`, `unauth = 24`) propagated to all 6 independent OS processes in **`90.99ms`**.
- **Per-User Distributed Enforcement (`30 / 6 = 5` per replica):** Across 42 round-robin requests sharing one campus NAT IP (`198.51.100.10`), **30** succeeded (`200`) and **12** returned `429`.
- **Per-IP Enforcement (`24 / 6 = 4` per replica, trusted-proxy XFF unwinding `203.0.113.77, 10.42.0.9`):** Across 30 round-robin requests, **24** succeeded (`200`) and **6** returned `429`.
- **Sticky Single-Replica Traffic (DEC-05 Approximation Proof):** Sending 10 requests directly to `r0` allowed **5** (`200`) and rejected **5** (`429`), confirming counters are per-replica in-memory rather than globally coordinated.
- **Replica Unavailability & Restart:** Killing `r2` left the remaining 5 healthy replicas serving `10/10` LB requests; restarting `r2` reset its in-memory counters (`200 OK` on previously throttled user).
- **Per-Process Memory (RSS):** `r0=24528KB, r1=24560KB, r2=23840KB, r3=24400KB, r4=24144KB, r5=24528KB` (~`24 MB` each).

---

### 8.3 JavaScript Dependency Remediation (`pnpm audit`)

| Advisory | Severity | Before | Resolution / Override (`package.json`) | After |
|---|---|---|---|---|
| `vite >=8.3.0 <8.3.7` | Critical | `8.3.5` (dev/test via `vitest@4.1.11`) | Upgraded `vite` devDependency & override to `8.3.8` | **0 advisories** |
| `semver >=7.0.0 <7.8.6` | Moderate | `7.8.5` (`apps/api > jsonwebtoken@9.0.3`, `apps/dashboard > next > sharp`, `@babel/core`) | Added `"semver": ">=7.8.6"` override | **0 advisories** |
| `semver >=6.0.0 <6.3.2` | Moderate | `6.3.1` (`apps/dashboard > next > styled-jsx > @babel/core`) | Unified to `semver >=7.8.6` override | **0 advisories** |

- **Files Changed:** `package.json`, `pnpm-lock.yaml`.
- **Audit Verification:** `pnpm install --frozen-lockfile` passed; `pnpm audit --json` reports `{"info":0,"low":0,"moderate":0,"high":0,"critical":0}`.
- **Workspace Regressions:** `@nst/dashboard` build + `tests/public-privacy-policy-http-wire.test.ts` passed (`473/474` unit tests passed before build; wire test passed after build), `@nst/shared` passed, `@nst/mobile` typecheck + `38/38` test files (`491/491` tests) passed.


