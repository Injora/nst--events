#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
PG_CONTAINER="${PG_CONTAINER:-nst-ci-postgres}"
BASELINE_COMMIT="${PGTAP_BASELINE_COMMIT:-e05dbebcf0c4665fea50b0699a86b16ead085f4c}"
CI_PG_HOST="${CI_POSTGRES_HOST:-127.0.0.1}"
CI_PG_PORT="${CI_POSTGRES_PORT:-15432}"
CI_PG_ADMIN_PW="ci_pg_admin_pw"

if ! docker exec "${PG_CONTAINER}" psql -U postgres -d postgres -tAc "SELECT 1 FROM pg_available_extensions WHERE name = 'pgtap';" | grep -q 1; then
  docker exec "${PG_CONTAINER}" bash -c \
    "sed -i 's|apt.postgresql.org/pub/repos/apt|apt-archive.postgresql.org/pub/repos/apt|g' /etc/apt/sources.list.d/pgdg.list 2>/dev/null || true; apt-get update -qq && apt-get install -y -qq postgresql-16-pgtap >/dev/null"
fi

setup_pgtap_db() {
  local db_name="$1"
  docker exec "${PG_CONTAINER}" psql -U postgres -d "${db_name}" -c "CREATE EXTENSION IF NOT EXISTS pgtap;" >/dev/null
  docker exec "${PG_CONTAINER}" psql -U postgres -d "${db_name}" -c \
    "DO \$\$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'authenticated') THEN CREATE ROLE authenticated NOLOGIN; END IF; END \$\$;" >/dev/null
  docker exec "${PG_CONTAINER}" psql -U postgres -d "${db_name}" -c \
    "GRANT nst_app TO authenticated; GRANT USAGE ON SCHEMA public TO authenticated; GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO authenticated; GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO authenticated;" >/dev/null
}

if [ "${PGTAP_COMPARE_BASELINE:-0}" = "1" ]; then
  docker exec "${PG_CONTAINER}" psql -U postgres -d postgres -c "DROP DATABASE IF EXISTS nst_events_baseline;" >/dev/null
  docker exec "${PG_CONTAINER}" psql -U postgres -d postgres -c "CREATE DATABASE nst_events_baseline;" >/dev/null

  BASELINE_DIR="$(mktemp -d)"
  trap 'git -C "${REPO_ROOT}" worktree remove --force "${BASELINE_DIR}" >/dev/null 2>&1 || rm -rf "${BASELINE_DIR}"' EXIT
  git -C "${REPO_ROOT}" worktree add --detach "${BASELINE_DIR}" "${BASELINE_COMMIT}"
  DATABASE_URL="postgresql://postgres:${CI_PG_ADMIN_PW}@${CI_PG_HOST}:${CI_PG_PORT}/nst_events_baseline?schema=public" \
    "${REPO_ROOT}/node_modules/.bin/prisma" migrate deploy --schema="${BASELINE_DIR}/packages/database/prisma/schema.prisma"
  setup_pgtap_db "nst_events_baseline"

  echo "=== Baseline (${BASELINE_COMMIT:0:7}) pgTAP results ==="
  for f in "${BASELINE_DIR}"/packages/database/tests/pgtap/*.sql; do
    set +e
    docker exec -i "${PG_CONTAINER}" psql -U postgres -d nst_events_baseline -v ON_ERROR_STOP=1 < "$f"
    rc=$?
    set -e
    echo "BASELINE $(basename "$f"): exit=$rc"
  done
  git -C "${REPO_ROOT}" worktree remove --force "${BASELINE_DIR}" >/dev/null 2>&1 || true
fi

setup_pgtap_db "nst_events_test"

passed=()
failed=()
for f in "${REPO_ROOT}"/packages/database/tests/pgtap/*.sql; do
  rel="${f#"${REPO_ROOT}/"}"
  echo "=== Running ${rel} ==="
  set +e
  out="$(docker exec -i "${PG_CONTAINER}" psql -U postgres -d nst_events_test -v ON_ERROR_STOP=1 < "$f" 2>&1)"
  rc=$?
  set -e
  printf '%s\n' "${out}"
  if [ "$rc" -eq 0 ] && ! printf '%s\n' "${out}" | grep -qE '(^|[[:space:]])not ok [0-9]+|Looks like you failed'; then
    passed+=("${rel}")
  else
    if [ "$rc" -eq 0 ]; then
      rc=1
    fi
    failed+=("${rel} (exit=${rc})")
  fi
done

echo "=== pgTAP Summary ==="
echo "Passed (${#passed[@]}):"
for p in ${passed[@]+"${passed[@]}"}; do echo "  PASS: ${p}"; done
echo "Failed (${#failed[@]}):"
for fl in ${failed[@]+"${failed[@]}"}; do echo "  FAIL: ${fl}"; done

if [ "${#failed[@]}" -gt 0 ]; then
  exit 1
fi

