# Phase L — Final Verification & Production Launch Readiness Report

**Repository:** `nst-sdc/nst--events`  
**Branch:** `feature/go-backend-migration`  
**Baseline Commit:** `48d1c6ba5dafa12e58202ea29a751e7d176ed9ca` (Phase K complete)  
**Target Production Cutover:** **NOT EXECUTED** (awaiting explicit project-owner authorization & reachable K3s cluster context).

---

## 1. Executive Launch Verdict

**Verdict: `CONDITIONAL GO` (All Software, Database, Security, Container, PgBouncer `nst_worker`, Backup/Restore, and CI Gates `PASS`; Live K3s Staging Cluster Rollout `BLOCKED` by unreachable remote cluster context `rancher`).**

- **What is Proven (`PASS`):**
  - **Phases A–K Complete:** Go API (`services/backend/cmd/api`), Go Worker (`services/backend/cmd/worker`), PostgreSQL 16 + PostGIS, PgBouncer transaction pooling (`PGX_EXEC_MODE=exec`), `DirectConn` `LISTEN/NOTIFY`, SSE, OpenAPI 3.1 parity, Dashboard, Mobile, and hardened distroless containers.
  - **PgBouncer `nst_worker` & Full Integration Matrix (`19/19 PASS` with `-race`):** Configured `docker-compose.ci.yml` PgBouncer with `AUTH_USER: postgres` + `AUTH_QUERY: "SELECT usename, passwd FROM pg_shadow WHERE usename=$1"`, proving both `nst_app` and `nst_worker` authenticate via SCRAM-SHA-256 through PgBouncer transaction pooling.
  - **3,000-Student Burst & 6-Replica Topology (Phase J):** `3,503/3,503` checks (`100%`), `3,000` distinct `attendance_records`, `0` unexpected errors, `0` `429` rejections; 6-replica round-robin `100/600` (`16.67%`) per replica with `90.99ms`–`189.28ms` `LISTEN/NOTIFY` propagation.
  - **Zero Known Vulnerabilities:** `govulncheck ./...` (`0`), `pnpm audit --json` (`0` across all severities), Trivy `aquasec/trivy:0.58.1` (`0` `HIGH`/`CRITICAL` on both Go images).
  - **Non-Production Backup & Restore Drill (`PASS`):** `pg_dump -Fc` (`542,128` bytes) -> `pg_restore` into `nst_events_restore_drill` completed in `3s` with all `158` `_prisma_migrations` rows intact.
- **What Remains Blocked (`BLOCKED`):**
  - **Live K3s Staging Rollout & Traefik E2E (`BLOCKED`):** `kubectl --request-timeout=5s get namespaces` against context `rancher` (`NST-SDC | nst-adypu`) timed out (`context deadline exceeded`). Live staging ingress, Traefik streaming timeouts, and cluster-side secrets cannot be exercised from this offline/local network environment.

---

## 2. Verification Summary Matrix

| Area | Status | Evidence |
|---|---|---|
| Phases A–K Implementation & CI | **PASS** | Hosted GH Actions run `49995903297` (`4/4` jobs green) |
| Full Go Integration Matrix (`-race`, PgBouncer `exec`) | **PASS** | `19/19` tests in `tests/integration/...` (`15.175s`) |
| `nst_worker` via PgBouncer SCRAM-SHA-256 (`AUTH_QUERY`) | **PASS** | `TestPhaseGWorkerSkipLockedPushReceiptsAndSweeps` (`0.34s`) |
| Student / Organizer / Mentor / Admin E2E (Go + RLS) | **PASS** | `TestPhaseD*`, `TestPhaseE*`, `TestPhaseF*`, `TestPhaseI*` |
| DEC-04 Attendance & Offline-Sync Revocation | **PASS** | `TestPhaseFOfflineSyncPrivilegeRevocationAndMarkExecutable`; DB `routine_privileges` verified (`PUBLIC`, `nst_app`, `nst_worker` have zero `EXECUTE` on offline RPCs; `mark_attendance_v5` executable) |
| DEC-05 6-Replica Topology & Rate Limiter | **PASS** | `TestPhaseJ_SixReplicaTopologyAndDEC05RateLimiter` (`189.28ms` `LISTEN/NOTIFY`, `466.25µs` p50, `772.5µs` p95, `1.09ms` p99, `~24MB` RSS/pod) |
| 3,000-Student Event-Start Burst | **PASS** | `04-attendance.js` (`ATT_PROFILE=burst3000`): `3,000` `201`, `499` `409`, `p95=15.74ms`, SQL `3,000` distinct rows |
| SSE & `DirectConn` `LISTEN/NOTIFY` | **PASS** | `TestPhaseHSSEMultiReplicaDirectConnAuthAndRecovery`, `05-sse.js` (`298/298` `15s` hold) |
| Dependencies & Container Security | **PASS** | `govulncheck`: 0; `pnpm audit`: 0; Trivy: 0 `HIGH`/`CRITICAL` |
| Backup & Restore Drill (Non-Prod) | **PASS** | `pg_dump` + `pg_restore` (`3s`, `158` migrations) |
| Live K3s Staging Deployment & Traefik Wire Test | **BLOCKED** | `kubectl` context `rancher` unreachable (`context deadline exceeded`) |
| Production Alerting Rules (Alertmanager/Prometheus) | **NOT TESTED** | Prometheus `/metrics` endpoints verified (`401` unauth / `200` Bearer), external Alertmanager routing not deployed |

---

## 3. Database Security & Migration Verification

Inspected `pg_proc` and `information_schema.routine_privileges` on `nst_events_test` (`158` Prisma migrations applied, zero schema drift):
- All 5 critical `SECURITY DEFINER` functions (`get_session_qr_context`, `mark_attendance_v5`, `get_rate_limit_settings`, `sync_offline_attendance`, `sync_offline_attendance_v9`) are owned by `postgres` with `proconfig = {"search_path=public, pg_catalog"}`.
- `sync_offline_attendance` and `sync_offline_attendance_v9` grant `EXECUTE` **only** to `postgres` (`PUBLIC`, `nst_app`, `nst_worker` revoked).
- `mark_attendance_v5` remains executable by `PUBLIC`, `nst_app`, `nst_worker`, `postgres`.

---

## 4. Operational Runbooks

1. **API Unavailable (`5xx` / Readiness Failure):** Inspect `kubectl logs -l app=nst-api -n nst-events --tail=100`; verify `/ready` (`503` indicates `AppPool` DB/PgBouncer failure). Check PgBouncer pods (`nst-pgbouncer`).
2. **Worker Unavailable / Queue Backlog:** Check `kubectl logs -l app=nst-worker -n nst-events`; verify `/ready` on port `3002`, `nst_api_worker_queue_depth`, and `notification_jobs` (`status='PROCESSING'` stale locks recover automatically after stale threshold).
3. **Database Unavailable:** Check `nst-postgres-0` pod, Longhorn PVC, and disk space. `AppPool` and `RateLimitSettingsCache` retain last-known-good settings during transient outages.
4. **PgBouncer Unavailable / Auth Error (`08P01`):** Verify `nst-pgbouncer` pods and `AUTH_USER`/`AUTH_QUERY` or `userlist.txt` includes both `nst_app` and `nst_worker`.
5. **Expo Push Provider Unavailable:** Worker classifies HTTP `429`/`5xx` as `TransientError` and retries with exponential backoff up to `WORKER_MAX_RETRIES=4` before `DEAD_LETTER`.
6. **SSE Listener Disconnected:** `PGListener` reconnects with exponential backoff (`SSE_RECONNECT_MAX_BACKOFF_MS=30000`) and reloads missed notifications via `Last-Event-ID` or emits `RESYNC_REQUIRED`.
7. **Failed Prisma Migration:** `scripts/deploy-migration.sh` fails closed before rollout and holds Lease `nst-migration-lock`; inspect Job logs, fix forward-only migration, or restore from pre-release `pg_dump` if schema is incompatible.
8. **Invalid Secret / Config (`STARTUP_VALIDATION_FAILED` / `DEC-04`):** Go API halts immediately on missing `METRICS_TOKEN`, default `AUTH_EVENTS_IP_PEPPER`, or `ATTENDANCE_OFFLINE_SYNC_ENABLED=true`. Fix Secret/ConfigMap and re-apply.
9. **Pod Crash-Loop:** Inspect `kubectl describe pod` and previous container logs (`--previous`); verify `readOnlyRootFilesystem: true` and `runAsUser: 65532`.
10. **Rollback to Node:** Scale `nst-worker` Go to `0` **before** scaling Node `nst-worker` to `1` (never run both workers against the same queue simultaneously); patch `nst-api` back to prior Node commit SHA image (`ghcr.io/nst-sdc/nst-api:<prev-sha>`). Forward-only DB migrations remain compatible unless a breaking DDL change was introduced.

---

## 5. Pre-Cutover Checklist (Requires Explicit Project-Owner Authorization)

1. Confirm `rancher` / `NST-SDC | nst-adypu` cluster connectivity and verify `nst-pgbouncer-secrets` provisions `nst_worker` (or `AUTH_USER`/`AUTH_QUERY`).
2. Populate cluster secrets from `infrastructure/kubernetes/go/base/secrets.example.yaml` (`DIRECT_DATABASE_URL`, `AUTH_EVENTS_IP_PEPPER`, `METRICS_TOKEN`, `JWT_SECRET`, `COOKIE_SECRET`, OAuth, Expo).
3. Run staging rollout (`kubectl apply -k infrastructure/kubernetes/go/overlays/staging`), verify 6 healthy `nst-api` pods + Traefik SSE streaming, and execute smoke tests.
4. Only after staging sign-off: authorize production cutover (`infrastructure/kubernetes/go/overlays/production`), run one-off `migration-job.yaml` (`Dockerfile.migrate`), roll out Go `nst-api` (6 replicas) + Go `nst-worker` (1 replica), and keep Node manifests as rollback until post-launch stability is confirmed.

