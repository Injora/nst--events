# NST-Events Canonical CI & Developer Task Makefile
# All CI commands delegate to the canonical scripts in scripts/ci/ and registry.json.

SHELL := /usr/bin/env bash
PHASE ?= A
ALLOW_EMPTY ?= 0
CI_IMAGE ?= nst-events-ci:local
COMPOSE_CI := docker compose -p nst-events-ci -f docker-compose.ci.yml

.PHONY: ci-local ci-local-fast ci-local-phase ci-local-changed ci-extended ci-act ci-status ci-clean ci-build-image ci-verify-registry help

## ci-local: Run the complete mandatory PR CI suite inside the pinned CI container + Compose services
ci-local:
	@set -euo pipefail; \
	if ! command -v docker >/dev/null 2>&1 || ! docker info >/dev/null 2>&1; then \
		echo "ERROR: Docker daemon is required for 'make ci-local' (pinned CI container parity)." >&2; \
		exit 1; \
	fi; \
	trap './scripts/ci/services.sh down' EXIT INT TERM; \
	if ! docker image inspect "$(CI_IMAGE)" >/dev/null 2>&1; then \
		$(MAKE) ci-build-image; \
	fi; \
	$(COMPOSE_CI) up -d --build postgres pgbouncer; \
	$(COMPOSE_CI) run --rm ci-runner bash -c 'LOCK_HASH=$$(sha256sum pnpm-lock.yaml | cut -d" " -f1); if [ "$$(cat node_modules/.ci-lock-hash 2>/dev/null)" != "$$LOCK_HASH" ]; then pnpm install --frozen-lockfile && echo "$$LOCK_HASH" > node_modules/.ci-lock-hash; fi && python3 scripts/ci/runner.py --profile pr'

## ci-local-fast: Host-only fast convenience checks (NOT equivalent to full pinned-container PR gate)
ci-local-fast:
	@echo "WARNING: ci-local-fast uses host toolchains and skips Docker/DB/codegen-drift suites."
	python3 scripts/ci/runner.py --profile fast

## ci-local-phase: Run registered CI suites for PHASE=<A..L|all|node> (fails with exit 3 if phase has no suites unless ALLOW_EMPTY=1)
ci-local-phase:
	@if [ "$(ALLOW_EMPTY)" = "1" ]; then \
		python3 scripts/ci/runner.py --phase "$(PHASE)" --allow-empty; \
	else \
		python3 scripts/ci/runner.py --phase "$(PHASE)"; \
	fi

## ci-local-changed: Run mandatory PR suites matching changed files (optimization only)
ci-local-changed:
	python3 scripts/ci/runner.py --changed

## ci-extended: Run mandatory PR suites plus extended E2E, load, and Docker smoke suites
ci-extended:
	python3 scripts/ci/runner.py --profile extended

## ci-act: Optional local GitHub Actions workflow simulation using act (if installed)
ci-act:
	@if ! command -v act >/dev/null 2>&1; then \
		echo "ERROR: 'act' is not installed. Install nektos/act or use 'make ci-local' (canonical parity)." >&2; \
		exit 1; \
	fi
	@if ! docker info >/dev/null 2>&1; then \
		echo "ERROR: Docker daemon is not running; 'act' requires Docker." >&2; \
		exit 1; \
	fi
	act pull_request -W .github/workflows/go-backend-ci.yml

## ci-status: Report tool versions, Docker status, CI service health, and registered suites
ci-status:
	@python3 scripts/ci/runner.py --status
	@echo ""
	@./scripts/ci/services.sh status

## ci-clean: Remove ONLY CI-owned containers, networks, and volumes
ci-clean:
	./scripts/ci/services.sh clean

## ci-build-image: Build the pinned canonical CI toolchain Docker image from clean state
ci-build-image:
	docker build --no-cache -t "$(CI_IMAGE)" -f docker/ci/Dockerfile .

## ci-verify-registry: Validate CI suite registry schema and workspace/test/file discovery
ci-verify-registry:
	python3 scripts/ci/runner.py --verify-registry

## help: Show available CI targets
help:
	@grep -E '^## ' Makefile | sed 's/^## //'
