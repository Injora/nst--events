# NST Events — k6 Load Testing Suite (Target: 10,000 Concurrent Users)

This directory contains a **k6** load-testing suite, safe test-data seeding/cleanup scripts, and operational guardrails for NST Events.

> [!CAUTION]
> **NEVER run load tests against production (`events.nstsdc.org`).**
> `tests/load/lib/config.js` unconditionally blocks `nstsdc.org` hostnames.
> If production canary testing is ever considered, it requires:
> 1. Explicit operator approval and a scheduled maintenance window.
> 2. A documented rollback/stop plan.
> 3. A separately reviewed **read-only** canary (never automated here).

---

## 1. Installing k6

- **macOS (Homebrew):** `brew install k6`
- **Ubuntu / Debian:** Follow official Grafana k6 apt repository instructions (`sudo apt-get install k6`).
- **Docker:** `docker run --rm -i grafana/k6 run - < tests/load/scenarios/01-smoke.js`

---

## 2. Environment Variables

Provide variables via shell or `source tests/load/.generated/env.sh` (never commit generated files or secrets):

| Variable | Required | Description |
|---|---|---|
| `BASE_URL` | **Yes** | Explicit target API URL (e.g. `http://localhost:3001` or staging URL). `nstsdc.org` is blocked. |
| `LOADTEST_USERS_FILE` | Yes | Path to generated JSON array `[{ userId, accessToken }]` (relative to scenario file or CWD). |
| `TEST_EVENT_ID` | Reg / 10k | UUID of dedicated high-capacity test event. |
| `TEST_CAPACITY_EVENT_ID` | Optional | UUID of dedicated low-capacity (50-seat) test event for contention checks. |
| `TEST_SESSION_ID` | Att / 10k | UUID of dedicated active `AttendanceSession`. |
| `TEST_QR_SECRET` | Att / 10k | Hex QR secret for the dedicated test session (used by `lib/totp.js`). |
| `TEST_VENUE_LAT` / `TEST_VENUE_LNG` | Att / 10k | Coordinates inside the test session's geofence (default `18.6298`, `73.7997`). |
| `FULL_10K_OPT_IN` | For 10k | Must be `"true"` to run `06-mixed-10k.js` at `PROFILE=10k`. |
| `PROFILE` | Optional | `smoke` (0.5% scale), `staged` (10% = 1,000 VUs), or `10k` (10,000 VUs, default, requires opt-in). |
| `MIXED_BROWSING_VUS` / `MIXED_SSE_VUS` / `MIXED_REG_VUS` / `MIXED_ATT_VUS` | Optional | Override VU counts for the mixed workload (defaults: `6000` / `2000` / `1000` / `1000`). |
| `THINK_TIME_MIN_S` / `THINK_TIME_MAX_S` | Optional | Per-step think time bounds in seconds. |

---

## 3. Seeding & Cleaning Up Test Data

Run against an **isolated local or staging database** only:

```bash
# 1. Seed 100 users (smoke/staged) or 10,000 users (full 10k)
ALLOW_LOADTEST_SEED=true \
DATABASE_URL="postgresql://postgres:postgres@localhost:5440/nst_events?schema=public" \
JWT_SECRET="your-test-env-jwt-secret-min-32-chars" \
LOADTEST_USER_COUNT=100 \
pnpm exec ts-node tests/load/scripts/seed-load-test-data.ts

# 2. Load generated test IDs & QR secret (gitignored)
source tests/load/.generated/env.sh
```

Cleanup after testing:

```bash
ALLOW_LOADTEST_CLEANUP=true \
DATABASE_URL="postgresql://postgres:postgres@localhost:5440/nst_events?schema=public" \
pnpm exec ts-node tests/load/scripts/cleanup-load-test-data.ts
```

---

## 4. Scenarios & Covered Endpoints

| Scenario | File | Endpoints Exercised |
|---|---|---|
| **1. Smoke** | `scenarios/01-smoke.js` | `GET /health`, `GET /ready`, `GET /v1/users/me`, `GET /v1/events`, `GET /clubs`, `GET /v1/notifications/unread-count`, optional `POST /auth/refresh` |
| **2. Browsing** | `scenarios/02-browsing.js` | `GET /v1/events/public`, `GET /v1/events`, `GET /v1/events/:id`, `GET /clubs`, `GET /clubs/:id`, `GET /v1/users/me/registrations`, `GET /v1/notifications` |
| **3. Registration** | `scenarios/03-registration.js` | `POST /v1/events/:id/register`, duplicate registration check, capacity contention check, `GET /v1/users/me/registrations` |
| **4. Attendance** | `scenarios/04-attendance.js` | `POST /v1/attendance/mark` (TOTP `v1:<sessionId>:<sig>` + geofence), `GET /v1/users/me/attendance` |
| **5. SSE** | `scenarios/05-sse.js` | `GET /v1/notifications/live` or `GET /v1/events/:id/live` (persistent connection hold > 30s heartbeat, reconnect tracking) |
| **6. Mixed 10k** | `scenarios/06-mixed-10k.js` | Combines Scenarios 2–5 with separate `browsing_vus` (60%), `sse_persistent_vus` (20%), `registration_vus` (10%), `attendance_vus` (10%) |

---

## 5. Running the Tests

```bash
# Smoke test (2 VUs, 15s)
k6 run -e BASE_URL=http://localhost:3001 -e LOADTEST_USERS_FILE=../.generated/users.json \
  tests/load/scenarios/01-smoke.js

# Mixed smoke profile (0.5% of 10k)
k6 run -e BASE_URL=http://localhost:3001 -e PROFILE=smoke \
  tests/load/scenarios/06-mixed-10k.js

# Staged 1,000-VU test (10% of 10k)
k6 run -e BASE_URL=http://localhost:3001 -e PROFILE=staged \
  tests/load/scenarios/06-mixed-10k.js

# Full 10,000-VU mixed test (explicit opt-in required; isolated staging only)
k6 run -e BASE_URL=http://staging.internal:3001 -e PROFILE=10k -e FULL_10K_OPT_IN=true \
  tests/load/scenarios/06-mixed-10k.js

# Peak Situation 1: Auditorium QR Check-In Spike (fast ramp on attendance)
k6 run -e BASE_URL=http://staging.internal:3001 -e RAMP_UP=15s -e HOLD=2m -e ATT_VUS=500 \
  tests/load/scenarios/04-attendance.js

# Peak Situation 2: Registration Launch "Seat Race" (fast ramp on registration + capacity contention)
k6 run -e BASE_URL=http://staging.internal:3001 -e RAMP_UP=10s -e HOLD=2m -e REG_VUS=500 \
  tests/load/scenarios/03-registration.js

# Peak Situation 3: Live Fest / Announcement SSE Hold (2,000 concurrent streams across 2 heartbeats)
k6 run -e BASE_URL=http://staging.internal:3001 -e RAMP_UP=30s -e HOLD=2m -e SSE_VUS=2000 -e SSE_HOLD_SECONDS=65 \
  tests/load/scenarios/05-sse.js
```

---

## 6. Monitoring & Stop Conditions

Monitor during any staged or 10k run:
- **API Pods:** `kubectl top pods -n nst-events -l app=nst-api`, `GET /metrics` (`nst_api_http_requests_total`, `nst_api_http_request_duration_seconds`, `nst_api_sse_active_connections`, `nst_api_nodejs_heap_size_used_bytes`, `prisma_pool_connections_busy`).
- **PostgreSQL:** Active connections (`SELECT count(*) FROM pg_stat_activity`), lock waits, CPU/RAM (`1Gi` limit in staging/prod manifests).
- **Worker Queue:** `nst-worker` `/metrics` (`queueDepth{status="PENDING"}`, `queueDepth{status="PROCESSING"}`).
- **k6 Output:** `http_req_failed`, `http_req_duration` (`p95`/`p99`), `nst_sse_hold_healthy`.

**Immediate Stop Conditions (Ctrl+C / abort k6):**
- 5xx error rate exceeds **2%** over any 30s window.
- `p95` latency exceeds **2,500 ms** sustained.
- Any API/PostgreSQL pod OOMKills or restarts.
- PostgreSQL `pg_stat_activity` hits `max_connections` (default `100`).
- `notification_jobs` `PENDING` backlog grows unbounded without draining.

---

## 7. Known Limits & Untested Assumptions

1. **Rate Limiting:** `apps/api/src/config/env.ts` defaults `RATE_LIMIT_UNAUTH_MAX=2000` and `RATE_LIMIT_ATTENDANCE_MAX=500` per 15-min window across `RATE_LIMIT_REPLICAS=2`. From a single k6 IP, unauthenticated `/v1/events/public` or `/v1/attendance/mark` will hit `429` unless staging tunes these limits or `NODE_ENV=development` is used.
2. **SSE Per-Event Latency:** Vanilla `k6/http` buffers until EOF or timeout (`error_code 1050`), so `05-sse.js` measures connection establishment, hold stability across the 30s heartbeat, and reconnects—not per-message sub-second delivery latency (which requires `xk6-sse`).
3. **Auth Flow:** Tests use pre-minted HS256 JWTs for seeded users rather than live Google OAuth (external dependency).
4. **Cluster Headroom:** Production manifests allocate `512Mi` RAM × 2 replicas for `nst-api` and `1Gi` RAM for `nst-postgres`—10,000 concurrent VUs with 2,000 persistent SSE streams will likely require horizontal scaling / pool tuning in staging before passing.
5. **Local Verification:** `k6` is not installed in this workspace, so k6 scripts were verified statically only.

