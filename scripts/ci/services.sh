#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
COMPOSE_FILE="${REPO_ROOT}/docker-compose.ci.yml"
PROJECT_NAME="nst-events-ci"
PG_CONTAINER="nst-ci-postgres"
PGBOUNCER_CONTAINER="nst-ci-pgbouncer"

CI_PG_HOST="${CI_POSTGRES_HOST:-127.0.0.1}"
CI_PG_PORT="${CI_POSTGRES_PORT:-15432}"
CI_PGB_HOST="${CI_PGBOUNCER_HOST:-127.0.0.1}"
CI_PGB_PORT="${CI_PGBOUNCER_PORT:-16432}"
CI_PG_ADMIN_PW="ci_pg_admin_pw"
CI_NST_APP_PW="ci_nst_app_pw"
CI_NST_WORKER_PW="ci_nst_worker_pw"

compose_cmd() {
  docker compose -p "${PROJECT_NAME}" -f "${COMPOSE_FILE}" "$@"
}

require_docker() {
  if ! command -v docker >/dev/null 2>&1; then
    echo "ERROR: docker CLI is not installed." >&2
    exit 1
  fi
  if ! docker info >/dev/null 2>&1; then
    echo "ERROR: Docker daemon is not running. Start Docker Desktop / dockerd and retry." >&2
    exit 1
  fi
}

pg_exec() {
  docker exec -i "${PG_CONTAINER}" "$@"
}

wait_postgres() {
  for _ in $(seq 1 30); do
    if pg_exec pg_isready -h 127.0.0.1 -p 5432 -U postgres -d nst_events >/dev/null 2>&1; then
      return 0
    fi
    sleep 1
  done
  echo "ERROR: PostgreSQL CI container did not become ready in time." >&2
  return 1
}

wait_pgbouncer() {
  for _ in $(seq 1 30); do
    if pg_exec pg_isready -h pgbouncer -p 6432 -U nst_app -d nst_events_test >/dev/null 2>&1; then
      return 0
    fi
    sleep 1
  done
  echo "ERROR: PgBouncer CI container did not become ready in time." >&2
  return 1
}

cmd_up() {
  require_docker
  if [ "${CI_EXTERNAL_SERVICES:-0}" = "1" ]; then
    echo "Using externally managed CI services."
    return 0
  fi
  compose_cmd up -d postgres
  wait_postgres
}

cmd_prepare_db() {
  cmd_up
  pg_exec psql -U postgres -d postgres -c "DROP DATABASE IF EXISTS nst_events_shadow;" >/dev/null
  pg_exec psql -U postgres -d postgres -c "CREATE DATABASE nst_events_shadow;" >/dev/null
  pg_exec psql -U postgres -d postgres -c "DROP DATABASE IF EXISTS nst_events_test;" >/dev/null
  pg_exec psql -U postgres -d postgres -c "CREATE DATABASE nst_events_test;" >/dev/null

  export DATABASE_URL="postgresql://postgres:${CI_PG_ADMIN_PW}@${CI_PG_HOST}:${CI_PG_PORT}/nst_events_test?schema=public"
  export SHADOW_DATABASE_URL="postgresql://postgres:${CI_PG_ADMIN_PW}@${CI_PG_HOST}:${CI_PG_PORT}/nst_events_shadow"

  "${REPO_ROOT}/scripts/check-schema-drift.sh" "${SHADOW_DATABASE_URL}"
  pnpm --filter @nst/database db:validate
  pnpm --filter @nst/database db:generate
  pnpm --filter @nst/database db:migrate:deploy
  pg_exec psql -U postgres -d nst_events_test -c "ALTER ROLE nst_app WITH PASSWORD '${CI_NST_APP_PW}'; ALTER ROLE nst_worker WITH PASSWORD '${CI_NST_WORKER_PW}';" >/dev/null
}

cmd_check_sqlc_drift() {
  cmd_prepare_db
  DATABASE_URL="postgresql://postgres:${CI_PG_ADMIN_PW}@127.0.0.1:5432/nst_events_test" \
  PG_DUMP_BIN="docker exec ${PG_CONTAINER} pg_dump" \
    "${REPO_ROOT}/services/backend/db/generate-schema.sh" "${REPO_ROOT}/services/backend/db/schema.sql"
  make -C "${REPO_ROOT}/services/backend" sqlc-generate build
  git -C "${REPO_ROOT}" diff --exit-code -- services/backend/db/schema.sql services/backend/internal/database/sqlc/
}

cmd_run_pgbouncer_test() {
  local mode="${1:?Usage: services.sh run-pgbouncer-test <exec|simple_protocol>}"
  require_docker
  if [ "${CI_EXTERNAL_SERVICES:-0}" != "1" ]; then
    compose_cmd up -d postgres pgbouncer
  fi
  wait_postgres
  if [ "${CI_EXTERNAL_SERVICES:-0}" != "1" ] && ! pg_exec psql -U postgres -d nst_events_test -tAc "SELECT 1 FROM pg_roles WHERE rolname = 'nst_app';" 2>/dev/null | grep -q 1; then
    cmd_prepare_db
  fi
  wait_pgbouncer
  DATABASE_URL="postgresql://nst_app:${CI_NST_APP_PW}@${CI_PGB_HOST}:${CI_PGB_PORT}/nst_events_test?sslmode=disable" \
  DIRECT_DATABASE_URL="postgresql://nst_app:${CI_NST_APP_PW}@${CI_PG_HOST}:${CI_PG_PORT}/nst_events_test?sslmode=disable" \
  ADMIN_DATABASE_URL="postgresql://postgres:${CI_PG_ADMIN_PW}@${CI_PG_HOST}:${CI_PG_PORT}/nst_events_test?sslmode=disable" \
  DB_QUERY_EXEC_MODE="${mode}" \
    make -C "${REPO_ROOT}/services/backend" test-integration
}

cmd_run_node_ci() {
  cmd_prepare_db
  pnpm --filter @nst/database db:seed
  pnpm --filter @nst/database build
  DATABASE_URL="postgresql://nst_app:${CI_NST_APP_PW}@${CI_PG_HOST}:${CI_PG_PORT}/nst_events_test?schema=public" \
  ADMIN_DATABASE_URL="postgresql://postgres:${CI_PG_ADMIN_PW}@${CI_PG_HOST}:${CI_PG_PORT}/nst_events_test?schema=public" \
  WORKER_DATABASE_URL="postgresql://nst_worker:${CI_NST_WORKER_PW}@${CI_PG_HOST}:${CI_PG_PORT}/nst_events_test?schema=public" \
    pnpm --dir "${REPO_ROOT}" validate:ci
}

cmd_docker_smoke_node() {
  cmd_prepare_db
  docker build -t nst-api:ci -f "${REPO_ROOT}/docker/Dockerfile.api" "${REPO_ROOT}"
  docker build -t nst-worker:ci -f "${REPO_ROOT}/docker/Dockerfile.worker" "${REPO_ROOT}"

  docker rm -f nst-ci-api-smoke nst-ci-worker-smoke >/dev/null 2>&1 || true
  trap 'docker rm -f nst-ci-api-smoke nst-ci-worker-smoke >/dev/null 2>&1 || true' RETURN

  docker run -d --name nst-ci-api-smoke --network host \
    --label com.nst-events.ci=true \
    -e DATABASE_URL="postgresql://postgres:${CI_PG_ADMIN_PW}@${CI_PG_HOST}:${CI_PG_PORT}/nst_events_test?schema=public" \
    -e JWT_SECRET="ci_test_jwt_secret_minimum_32_characters_long_xxxx" \
    -e COOKIE_SECRET="ci_test_cookie_secret_min_32_characters_long_xx" \
    -e GOOGLE_CLIENT_ID="ci-dummy" \
    -e GOOGLE_CLIENT_SECRET="ci-dummy" \
    -e GOOGLE_CALLBACK_URL="http://localhost:3001/auth/google/callback" \
    -e AUTH_EVENTS_IP_PEPPER="ci_test_ip_pepper_minimum_32_characters_long_xxxx" \
    -e METRICS_TOKEN="ci_test_metrics_token_minimum_32_characters_long_xxxx" \
    -e PORT=3001 \
    nst-api:ci

  local ok=0
  for _ in $(seq 1 30); do
    if curl -sf http://127.0.0.1:3001/health >/dev/null; then
      ok=1
      break
    fi
    sleep 1
  done
  if [ "${ok}" -ne 1 ]; then
    docker logs nst-ci-api-smoke
    exit 1
  fi
  docker rm -f nst-ci-api-smoke >/dev/null 2>&1 || true

  docker run -d --name nst-ci-worker-smoke --network host \
    --label com.nst-events.ci=true \
    -e DATABASE_URL="postgresql://postgres:${CI_PG_ADMIN_PW}@${CI_PG_HOST}:${CI_PG_PORT}/nst_events_test?schema=public" \
    -e WORKER_DATABASE_URL="postgresql://postgres:${CI_PG_ADMIN_PW}@${CI_PG_HOST}:${CI_PG_PORT}/nst_events_test?schema=public" \
    -e EXPO_ACCESS_TOKEN="dummy" \
    nst-worker:ci

  ok=0
  for _ in $(seq 1 30); do
    if curl -sf http://127.0.0.1:3002/health >/dev/null; then
      ok=1
      break
    fi
    sleep 1
  done
  if [ "${ok}" -ne 1 ]; then
    docker logs nst-ci-worker-smoke
    exit 1
  fi
}

cmd_down() {
  if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
    compose_cmd down --remove-orphans >/dev/null 2>&1 || true
  fi
}

cmd_clean() {
  if ! command -v docker >/dev/null 2>&1 || ! docker info >/dev/null 2>&1; then
    echo "Docker daemon not running; skipping container cleanup."
    return 0
  fi
  compose_cmd down --volumes --remove-orphans >/dev/null 2>&1 || true
  local cids
  cids="$(docker ps -aq --filter label=com.nst-events.ci=true || true)"
  if [ -n "${cids}" ]; then
    # shellcheck disable=SC2086
    docker rm -f ${cids} >/dev/null 2>&1 || true
  fi
  local nids
  nids="$(docker network ls -q --filter label=com.nst-events.ci=true || true)"
  if [ -n "${nids}" ]; then
    # shellcheck disable=SC2086
    docker network rm ${nids} >/dev/null 2>&1 || true
  fi
  echo "Cleaned CI-owned containers and networks only."
}

cmd_status() {
  if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
    compose_cmd ps
  else
    echo "Docker daemon: NOT RUNNING"
  fi
}

case "${1:-}" in
  up) cmd_up ;;
  prepare-db) cmd_prepare_db ;;
  check-sqlc-drift) cmd_check_sqlc_drift ;;
  run-pgbouncer-test) shift; cmd_run_pgbouncer_test "$@" ;;
  run-node-ci) cmd_run_node_ci ;;
  docker-smoke-node) cmd_docker_smoke_node ;;
  down) cmd_down ;;
  clean) cmd_clean ;;
  status) cmd_status ;;
  *)
    echo "Usage: $0 {up|prepare-db|check-sqlc-drift|run-pgbouncer-test <mode>|run-node-ci|docker-smoke-node|down|clean|status}" >&2
    exit 2
    ;;
esac

