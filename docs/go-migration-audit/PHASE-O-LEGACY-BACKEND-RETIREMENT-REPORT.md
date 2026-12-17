# Phase O — Legacy Node.js Backend Retirement & Repository Cleanup Report

**Date:** 2026-12-17  
**Branch:** `feature/go-backend-migration`  
**Starting HEAD:** `02a3e15099d878ea55de58d0f298063e8a1bb05e`  
**Verdict:** **PHASE O PASS**

---

## 1. Retired & Deleted Legacy Backend Assets

- **Source Directories Deleted:**
  - `apps/api/` (legacy TypeScript/Express API)
  - `apps/worker/` (legacy Node.js background worker)
- **Legacy Docker & Kubernetes Files Deleted:**
  - `docker/Dockerfile.api`
  - `docker/Dockerfile.worker`
  - `infrastructure/kubernetes/api-deployment.yaml`
  - `infrastructure/kubernetes/worker-deployment.yaml`
- **Dependencies & Tooling Removed:**
  - Removed `@nst/worker>*` pnpm overrides from root `package.json`.
  - Updated `pnpm-lock.yaml` via `pnpm install --no-frozen-lockfile`, pruning 170 workspace/backend-only packages.
  - Removed `apps/api` and `apps/worker` `COPY` lines from `docker/Dockerfile.dashboard`.
  - Removed `docker-smoke-node` from `scripts/ci/registry.json` and `scripts/ci/services.sh`, and removed `apps/api` / `apps/worker` targets from `scripts/ci/registry.json` and `scripts/ci/runner_test.py`.
- **Deployment Workflow Retired:**
  - Updated `.github/workflows/deploy.yml` to remove all Node `nst-api` / `nst-worker` build, migration, and deploy/rollback steps while preserving manual `workflow_dispatch` (40-char SHA) deployment for `nst-dashboard` and Mobile OTA (`update-mobile`).

> [!IMPORTANT]
> **Rollback Notice:** Removing `apps/api/` and `apps/worker/` also removes source-level rollback capability to the legacy Node.js backend. Production must be migrated to the Go backend through the separately authorized deployment workflow (`.github/workflows/go-deploy.yml`).

---

## 2. Retained Frontend, Migration & Node.js Infrastructure

- **Frontend Retained Intact:** `apps/dashboard/` (Next.js 16.4.6), `apps/mobile/` (Expo React Native), `packages/shared/` (generated OpenAPI TypeScript client & Zod schemas), `packages/config/`, and root Turborepo/pnpm configuration.
- **Prisma Migration Assets & Runner Retained:**
  - `packages/database/prisma/schema.prisma` and all 158 historical migrations under `packages/database/prisma/migrations/` remain untouched and independent of `apps/api/`.
  - `docker/Dockerfile.migrate` remains minimal (`node:22-alpine`, `package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml`, `packages/database/`) and executes `pnpm --filter @nst/database db:migrate:deploy`.
- **Remaining Node.js Dependencies & Why:**
  - `next`, `react`, `expo`, `react-native`, `vitest`, `eslint`, `typescript`, `turbo`: required by `apps/dashboard/`, `apps/mobile/`, and `packages/shared/`.
  - `prisma`, `@prisma/client` (`5.22.0`): required by `docker/Dockerfile.migrate` (DEC-06 sole migration authority) and `packages/database/`.
  - `@redocly/cli`, `openapi-typescript`: required by `services/backend/Makefile` for OpenAPI linting and TypeScript contract generation.

---

## 3. Historical References Deliberately Retained

Non-executable comments and historical docs still mention `apps/api` or `apps/worker` (e.g., `docs/go-migration-audit/`, `tests/load/README.md`, `tests/load/lib/totp.js`, `scripts/test-database-cutover.sh`, `apps/dashboard/lib/form-utils.ts`, `apps/mobile/tests/notifications.test.ts`, `.github/CODEOWNERS`, `.github/ISSUE_TEMPLATE/bug_report.md`). Zero active build, test, Docker, or deployment workflows reference deleted backend paths.

---

## 4. Verification Results

| Check | Result |
| --- | --- |
| `pnpm install --frozen-lockfile` | **PASS** (after `-170` package prune) |
| `pnpm run validate:local` | **PASS** (Turbo lint + typecheck across remaining 5 workspace packages) |
| `pnpm --filter @nst/dashboard test` & `build` | **PASS** (`61` test files + Next.js production build) |
| `pnpm --filter @nst/mobile typecheck` & `test` | **PASS** (`38` test files, `491` tests) |
| `pnpm --filter @nst/shared` unit tests | **PASS** (`event-types.test.ts`: `4/4` tests) |
| `cd services/backend && make check` | **PASS** (`go vet`, `go build`, `go test -race`, `golangci-lint` 0 issues, `redocly lint` valid) |
| `make ci-verify-registry` & `runner_test.py` | **PASS** (`38` suites verified; `11/11` runner tests) |
| `k8s-kustomize-validate` & `validate-workflows.sh` | **PASS** (`actionlint: all workflows valid`) |
| Go & Migrate Docker builds (`Dockerfile.go-api`, `Dockerfile.go-worker`, `Dockerfile.migrate`) | **PASS** (`nst-migrate` verified `158` migration directories) |
