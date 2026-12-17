# Phase M — Staging Deployment & Live Operational Validation Report

**Date:** 2026-12-17  
**Branch:** `feature/go-backend-migration`  
**Tested Commit SHA:** `609b22e81b3e9235e3a0e7ea1d9df4438b897dd8` (baseline `b829517e35019a0bb5557d790f671ca02379c5f6` + Phase L local validation report commit)  
**Verdict:** **`BLOCKED`** — Staging K3s cluster (`NST-SDC | nst-adypu`) is unreachable from this workstation without bypassing TLS (`x509: certificate signed by unknown authority`), and Go container images (`nst-go-api`, `nst-go-worker`, `nst-migrate`) are not yet published to `ghcr.io/nst-sdc/*`.

---

## 1. Staging Access Preflight (Step 2)

- **Available `kubectl` contexts:** `NST-SDC | nst-adypu` (`https://rancher.nstsdc.org/k8s/clusters/local`) and `rancher` (`https://rancher.nstsdc.org`, active context).
- **Cluster connectivity results:**
  - `kubectl --context "NST-SDC | nst-adypu" --request-timeout=10s cluster-info` / `get nodes` / `get ns`: **BLOCKED** — `tls: failed to verify certificate: x509: certificate signed by unknown authority`.
  - `kubectl --context "rancher" --request-timeout=10s cluster-info`: **BLOCKED** — `context deadline exceeded`.
- **Policy compliance:** Per Phase M Non-Negotiable Boundary #6, TLS verification was **not** bypassed (`--insecure-skip-tls-verify` was not used).
- **Registry check:** `gh auth status` is authenticated for `sohamdhande` (`read:packages` scope), and `docker manifest inspect ghcr.io/nst-sdc/nst-go-api:b829517e35019a0bb5557d790f671ca02379c5f6` and `:latest` both returned `manifest unknown`.

---

## 2. Deployment Artifact & Staging Overlay Validation (Step 3)

Validated `infrastructure/kubernetes/go/overlays/staging/kustomization.yaml` and `infrastructure/kubernetes/go/base/*`:

- **Kustomize render & schema check:** `k8s-kustomize-validate` passed (`kubectl kustomize` succeeded for `base`, `overlays/dev`, `overlays/staging`, and `overlays/production`).
- **Namespace & Ingress:** Staging renders to namespace `nst-events-staging` with Ingress host `staging-events.nstsdc.org` (`traefik` ingressClassName) routing `/health`, `/ready`, `/auth`, `/v1` to `nst-api-service` and `/` to `nst-dashboard-service`.
- **Security & Topology:**
  - `nst-api`: `replicas: 6` (DEC-05), `runAsNonRoot: true`, `runAsUser: 65532`, `readOnlyRootFilesystem: true`, `allowPrivilegeEscalation: false`, `capabilities.drop: ["ALL"]`, `automountServiceAccountToken: false`.
  - `nst-worker`: `replicas: 1`, `strategy.type: Recreate`, `terminationGracePeriodSeconds: 35`, same non-root/read-only hardening.
  - `nst-db-migrate-template`: `backoffLimit: 0`, `activeDeadlineSeconds: 300`, `automountServiceAccountToken: false`, `allowPrivilegeEscalation: false`, `capabilities.drop: ["ALL"]`.
  - `NetworkPolicy` isolates `nst-postgres` (`5432`) and `nst-pgbouncer` (`5432`) to authorized pods (`nst-api`, `nst-worker`, `nst-migration`).
  - `ConfigMap` (`nst-go-config`): `RATE_LIMIT_REPLICAS="6"`, `PGX_EXEC_MODE="exec"`, `ATTENDANCE_OFFLINE_SYNC_ENABLED="false"`, `TOTP_WINDOW_SECONDS="30"`.
- **Repository gaps identified (not modified):**
  1. Base manifests still carry `:commit-sha` image placeholders (`ghcr.io/nst-sdc/nst-go-api:commit-sha`, `ghcr.io/nst-sdc/nst-go-worker:commit-sha`, `ghcr.io/nst-sdc/nst-migrate:commit-sha`), while `.github/workflows/deploy.yml` still builds/deploys the legacy Node.js images (`ghcr.io/nst-sdc/nst-api`, `ghcr.io/nst-sdc/nst-worker`).
  2. No Alertmanager or Prometheus `PrometheusRule` / `AlertmanagerConfig` manifests exist in `infrastructure/` (only `infrastructure/grafana/dashboard-traffic-security.json` is present).

---

## 3. Staging Deployment, Live Behavior & Alertmanager (Steps 4–6)

| Workstream | Status | Reason / Evidence |
| --- | --- | --- |
| **Migration Job (`nst-db-migrate-template`)** | **BLOCKED** | Cannot reach `NST-SDC | nst-adypu` (`x509: certificate signed by unknown authority`) and `ghcr.io/nst-sdc/nst-migrate` is not published. |
| **API & Worker Staging Rollout** | **BLOCKED** | Same cluster TLS blocker and unpublished `ghcr.io/nst-sdc/nst-go-api` / `nst-go-worker` images. |
| **Live Staging Smoke / 6-Replica / SSE** | **BLOCKED** | No live staging deployment available; equivalent full-stack flows were validated locally in Phase L (`docs/go-migration-audit/PHASE-L-LOCAL-VALIDATION-REPORT.md`). |
| **Alertmanager & Prometheus Rules** | **BLOCKED / UNVERIFIED** | Cluster unreachable; no Prometheus/Alertmanager rule or receiver manifests exist in `infrastructure/`. |

---

## 4. Regression & Security Verification (Step 7)

- `cd services/backend && make check`: **PASS** (`go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`, `golangci-lint` 0 issues, `redocly lint` valid).
- `make ci-verify-registry`: **PASS**.
- `python3 scripts/ci/runner.py --suite k8s-kustomize-validate`: **PASS**.
- **Security Posture Confirmed:** No public unauthenticated `/metrics` exposure, no bypassed RLS, `ATTENDANCE_OFFLINE_SYNC_ENABLED=false` enforced, and no secrets committed.

---

## 5. Remaining Prerequisites Before Staging Sign-Off

1. Trust the Rancher/K3s CA certificate in the operator/CI kubeconfig for `NST-SDC | nst-adypu` (`rancher.nstsdc.org`) without disabling TLS verification.
2. Build and push immutable commit-SHA-tagged `nst-go-api`, `nst-go-worker`, and `nst-migrate` images to `ghcr.io/nst-sdc/*` (and update `.github/workflows/deploy.yml` when ready for Go rollout).
3. Run the forward-only Prisma migration Job and roll out `infrastructure/kubernetes/go/overlays/staging` in `nst-events-staging`.
4. Verify Prometheus/Alertmanager rule loading, routing, and synthetic alert delivery in `NST-SDC | nst-adypu`.
