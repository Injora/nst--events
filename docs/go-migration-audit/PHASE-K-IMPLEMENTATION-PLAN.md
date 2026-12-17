# Phase K — Docker & Kubernetes Migration Plan and Validation Report

**Repository:** `nst-sdc/nst--events`  
**Branch:** `feature/go-backend-migration`  
**Baseline Commit:** `00e107012e5dff80c292b9c22e0b18b2c3780995`  
**Status:** COMPLETE (Container builds, hardened runtime smoke tests, Kustomize overlays, and CI scanning/SBOM pipeline verified; live cluster staging rollout NOT performed because `kubectl` context `rancher` / `NST-SDC | nst-adypu` was not reachable/authorized for automated rollout during this pass).

---

## 1. Existing Infrastructure Findings

- Legacy Node Dockerfiles (`docker/Dockerfile.api`, `docker/Dockerfile.worker`) used `node:20-alpine` with full monorepo `node_modules` and `apps/api/dist`, serving as rollback references until Phase L.
- Existing Kubernetes manifests in `infrastructure/kubernetes/` (`api-deployment.yaml`, `worker-deployment.yaml`, `pgbouncer-deployment.yaml`, `postgres-statefulset.yaml`, `ingress.yaml`, `network-policies.yaml`, `pod-disruption-budgets.yaml`) target namespace `nst-events` on K3s behind Traefik ingress (`events.nstsdc.org`, `api.nst-events.nstsdc.org`).
- `infrastructure/kubernetes/secrets.yaml` is tracked/present in the workspace; Phase K never modifies or exposes production secrets and introduces placeholder-only templates under `infrastructure/kubernetes/go/base/secrets.example.yaml`.

---

## 2. Docker Architecture & Image Design

| Image | Dockerfile | Builder Base (Pinned Digest) | Runtime Base (Pinned Digest) | Size | User |
|---|---|---|---|---:|---|
| Go API | `docker/Dockerfile.go-api` | `golang:1.27.5-alpine@sha256:5f45016684b61f62471a0fb44e9f5db16a4583df2cd2897c8e601123415c124d` | `gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab` | `37.2 MB` | `nonroot:nonroot` (`65532`) |
| Go Worker | `docker/Dockerfile.go-worker` | `golang:1.27.5-alpine@sha256:5f45016684b61f62471a0fb44e9f5db16a4583df2cd2897c8e601123415c124d` | `gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab` | `35.0 MB` | `nonroot:nonroot` (`65532`) |
| Prisma Migrate | `docker/Dockerfile.migrate` | `node:22-alpine@sha256:83d923b3c7447fd998cbada9d918d67f64efc7375a104f4ce681f0e8cd496400` | `node:22-alpine@sha256:83d923b3c7447fd998cbada9d918d67f64efc7375a104f4ce681f0e8cd496400` | `744 MB` | `node` |

- **Build Hardening:** `CGO_ENABLED=0`, `-trimpath`, `-ldflags="-s -w -X main.commit=${GIT_COMMIT} -X main.buildDate=${BUILD_DATE}"`, `/etc/ssl/certs/ca-certificates.crt`, `/usr/share/zoneinfo`, strict `.dockerignore` excluding `.git/`, `.env*`, keys/certs, `docs/`, `tests/`, `node_modules/`, and `infrastructure/kubernetes/secrets.yaml`.
- **Container Security Scan (`aquasec/trivy:0.58.1`, OS + `gobinary` + `secret`):** Both `nst-go-api:phase-k-test` and `nst-go-worker:phase-k-test` (`debian 12.15`) reported **`Total: 0 (HIGH: 0, CRITICAL: 0)`**.
- **Immutable Tagging:** CI builds and tags images with `ghcr.io/nst-sdc/nst-go-api:${{ github.sha }}` and `ghcr.io/nst-sdc/nst-go-worker:${{ github.sha }}` (never `latest`).

---

## 3. Hardened Container Smoke & Signal Tests (Executed Locally)

Both `nst-go-api:phase-k-test` and `nst-go-worker:phase-k-test` were started on `nst-events-ci-net` with `--read-only --cap-drop=ALL --security-opt=no-new-privileges`:
- **Go API (`nst-go-api:phase-k-test`, connected to PgBouncer `pgbouncer:6432` + DirectConn `postgres:5432`):**
  - `/health`: `200`, `/ready`: `200`, `/metrics` (unauth): `401`, `/metrics` (Bearer): `200`, `/v1/events/public`: `200`.
  - `docker stop -t 10` (`SIGTERM`): exited cleanly with code **`0`**.
- **Go Worker (`nst-go-worker:phase-k-test`, `nst_worker` role):**
  - Note: CI `pgbouncer` userlist only provisions `nst_app`/`postgres` (resulting in `SQLSTATE 08P01` when testing `nst_worker` through CI PgBouncer); in production `nst-pgbouncer-secrets` must include `nst_worker`. Against PostgreSQL `postgres:5432` as `nst_worker`: `/health`: `200`, `/ready`: `200`, `/metrics` (unauth): `401`, `/metrics` (Bearer): `200`, `SIGTERM` exit code **`0`**.

---

## 4. Kubernetes Manifests & Overlays (`infrastructure/kubernetes/go/`)

- **Base (`base/`):** `kustomization.yaml`, `configmap.yaml` (`nst-go-config`), `go-api-deployment.yaml` (`Deployment` + `Service` + `PodDisruptionBudget`), `go-worker-deployment.yaml` (`Deployment` + `Service`), `ingress.yaml`, `network-policies.yaml`, `migration-job.yaml`, `secrets.example.yaml`.
- **Overlays:**
  - `overlays/dev`: `namespace: nst-events-dev`, `replicas: 1`, `NODE_ENV: development`, `RATE_LIMIT_REPLICAS: "1"`.
  - `overlays/staging`: `namespace: nst-events-staging`, `replicas: 6`, `RATE_LIMIT_REPLICAS: "6"`, host `staging-events.nstsdc.org`.
  - `overlays/production`: `namespace: nst-events`, `replicas: 6` fixed (DEC-05), `RATE_LIMIT_REPLICAS: "6"`, K3s node affinity (`NotIn nst-n1`, preferred `nst-n6`).
- **Kustomize Validation:** `kubectl kustomize` rendered cleanly for `base` (398 lines), `overlays/dev` (398 lines), `overlays/staging` (388 lines), and `overlays/production` (445 lines), and is enforced by `k8s-kustomize-validate` in `scripts/ci/registry.json`.

---

## 5. Architecture & Policy Alignment

- **DEC-05 (Six-Replica Rate Limiter):** Production and staging pin `replicas: 6` and `RATE_LIMIT_REPLICAS=6` with no HPA, `RollingUpdate` (`maxUnavailable: 1`, `maxSurge: 1`), `PodDisruptionBudget` (`minAvailable: 4`), and `DIRECT_DATABASE_URL` for `LISTEN rate_limit_changed` + 60s fallback polling. During a rolling update, up to 7 pods (`6 + maxSurge: 1`) temporarily exist, increasing the effective transient ceiling by ~1/6 until old pods terminate.
- **DEC-04 (Attendance):** `ATTENDANCE_OFFLINE_SYNC_ENABLED=false` and `TOTP_WINDOW_SECONDS=30` set in `nst-go-config`; Go `config.Load()` refuses startup if `ATTENDANCE_OFFLINE_SYNC_ENABLED=true`.
- **DEC-06 (Prisma Migrate):** Controlled via one-off `migration-job.yaml` (`docker/Dockerfile.migrate`) orchestrated by `scripts/deploy-migration.sh` with Kubernetes Lease locking.
- **Connection Budget (`PgBouncer` & `DirectConn`):** `6 API replicas × 25 MaxConns + 1 Worker × 10 MaxConns = 160` client connections (well within PgBouncer `MAX_CLIENT_CONN=1000` and `DEFAULT_POOL_SIZE=40`), plus `6` `DirectConn` `LISTEN/NOTIFY` connections for `rate_limit_changed` + `6` for SSE `PGListener`.
- **Traefik & SSE:** `events.nstsdc.org` (`/health`, `/ready`, `/auth`, `/v1`) and `api.nst-events.nstsdc.org` route to `nst-api-service` without buffering/compression middleware; Go SSE sends 30s heartbeats and respects `terminationGracePeriodSeconds: 45`. Worker port `3002` is isolated via `worker-network-policy` (monitoring namespace only).
- **CI Pipeline (`.github/workflows/go-backend-ci.yml`):** Added `go-container-and-k8s` job running `kubectl kustomize` on all overlays, Buildx builds for `Dockerfile.go-api` and `Dockerfile.go-worker`, `aquasecurity/trivy-action@v0.33.1` (`CRITICAL,HIGH`, `ignore-unfixed: true`), and CycloneDX SBOM generation (`nst-go-api.sbom.cdx.json`, `nst-go-worker.sbom.cdx.json`) uploaded as `go-container-sboms` artifacts.
- **Node Rollback & Coexistence:** Legacy Node `api-deployment.yaml` and `worker-deployment.yaml` remain untouched in `infrastructure/kubernetes/`. During staging/cutover, only one worker deployment (`nst-worker` Go or Node) should run against a given database queue at a time; rollback patches `nst-api`/`nst-worker` back to the prior Node commit SHA image.

---

## 6. Deferred to Phase L (Pre-Launch Cutover)

1. Live K3s staging cluster rollout & combined 6-replica Traefik SSE load smoke test (cluster `rancher` / `NST-SDC | nst-adypu` was not reachable/authorized for automated deployment in this pass).
2. Adding `nst_worker` credentials to cluster `nst-pgbouncer-secrets` userlist so `nst-worker` routes through `nst-pgbouncer-service:5432`.
3. Updating `.github/workflows/deploy.yml` to build `Dockerfile.go-api`, `Dockerfile.go-worker`, and `Dockerfile.migrate` on `main` cutover.

