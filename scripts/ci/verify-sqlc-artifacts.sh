#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="${REPO_ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"
SCHEMA_FILE="${REPO_ROOT}/services/backend/db/schema.sql"
SQLC_DIR="${REPO_ROOT}/services/backend/internal/database/sqlc"

TMP_DIR="$(mktemp -d)"
cleanup() {
  rm -rf "${TMP_DIR}"
}
trap cleanup EXIT

BEFORE_SCHEMA="${TMP_DIR}/before_schema.sql"
BEFORE_SQLC="${TMP_DIR}/before_sqlc"
mkdir -p "${BEFORE_SQLC}"

if [ -f "${SCHEMA_FILE}" ]; then
  cp "${SCHEMA_FILE}" "${BEFORE_SCHEMA}"
fi
if [ -d "${SQLC_DIR}" ]; then
  cp -R "${SQLC_DIR}/." "${BEFORE_SQLC}/"
fi

if [ -n "${SQLC_DRIFT_SCHEMA_CMD:-}" ]; then
  eval "${SQLC_DRIFT_SCHEMA_CMD}"
else
  "${REPO_ROOT}/services/backend/db/generate-schema.sh" "${SCHEMA_FILE}"
fi

if [ -n "${SQLC_DRIFT_GENERATE_CMD:-}" ]; then
  eval "${SQLC_DRIFT_GENERATE_CMD}"
else
  make -C "${REPO_ROOT}/services/backend" sqlc-generate build
fi

python3 - "${BEFORE_SCHEMA}" "${SCHEMA_FILE}" "${BEFORE_SQLC}" "${SQLC_DIR}" <<'PY'
import difflib
import os
import sys

before_schema, after_schema, before_sqlc, after_sqlc = sys.argv[1:5]
errors = []

def read_bytes(path):
    if not os.path.exists(path):
        return None
    with open(path, "rb") as f:
        return f.read()

def list_files(root):
    out = {}
    if not os.path.isdir(root):
        return out
    for dirpath, _, filenames in os.walk(root):
        for name in filenames:
            full = os.path.join(dirpath, name)
            rel = os.path.relpath(full, root)
            out[rel] = full
    return out

b_schema = read_bytes(before_schema)
a_schema = read_bytes(after_schema)
if b_schema != a_schema:
    if b_schema is None:
        errors.append("schema.sql was missing before regeneration")
    elif a_schema is None:
        errors.append("schema.sql is missing after regeneration")
    else:
        diff = "\n".join(difflib.unified_diff(
            b_schema.decode("utf-8", errors="replace").splitlines(),
            a_schema.decode("utf-8", errors="replace").splitlines(),
            fromfile="before/schema.sql",
            tofile="after/schema.sql",
            lineterm="",
        ))
        errors.append(f"schema.sql drifted upon regeneration:\n{diff}")

b_files = list_files(before_sqlc)
a_files = list_files(after_sqlc)

for rel in sorted(set(b_files) | set(a_files)):
    if rel not in b_files:
        errors.append(f"sqlc generated new/missing file not present before regeneration: {rel}")
    elif rel not in a_files:
        errors.append(f"sqlc removed unexpected/stale file during regeneration: {rel}")
    else:
        b_data = read_bytes(b_files[rel])
        a_data = read_bytes(a_files[rel])
        if b_data != a_data:
            diff = "\n".join(difflib.unified_diff(
                b_data.decode("utf-8", errors="replace").splitlines(),
                a_data.decode("utf-8", errors="replace").splitlines(),
                fromfile=f"before/sqlc/{rel}",
                tofile=f"after/sqlc/{rel}",
                lineterm="",
            ))
            errors.append(f"sqlc artifact drifted upon regeneration ({rel}):\n{diff}")

if errors:
    sys.stderr.write("\n".join(errors) + "\n")
    sys.exit(1)

print("sqlc schema and generated artifacts match canonical regeneration (0 drift).")
PY

