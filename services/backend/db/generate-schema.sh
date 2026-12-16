#!/usr/bin/env bash
set -euo pipefail

# Deterministically generates services/backend/db/schema.sql from a disposable
# PostgreSQL 16 + PostGIS database migrated by Prisma Migrate (sole authority).
#
# Usage:
#   DATABASE_URL="postgresql://..." ./generate-schema.sh [output_path]

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
OUT_PATH="${1:-${SCRIPT_DIR}/schema.sql}"
DB_URL="${DATABASE_URL:?DATABASE_URL must point to a Prisma-migrated PostgreSQL 16 + PostGIS database}"

RAW_DUMP="$(mktemp)"
trap 'rm -f "${RAW_DUMP}"' EXIT

pg_dump "${DB_URL}" \
  --schema-only \
  --no-owner \
  --no-privileges \
  --schema=public \
  --exclude-table="_prisma_migrations" \
  > "${RAW_DUMP}"

# Deterministic normalization for sqlc v1.31.1:
# - Strip pg_dump session/header comments and SET/pg_catalog.set_config lines
# - Strip extension/event-trigger DDL unsupported by sqlc's parser
# - Preserve all tables, columns, enums, constraints, indexes, views, and functions
python3 - "${RAW_DUMP}" "${OUT_PATH}" <<'PY'
import re
import sys

src_path, dst_path = sys.argv[1], sys.argv[2]
with open(src_path, "r", encoding="utf-8") as f:
    text = f.read()

# Remove pg_dump header/footer comments and session-level SET statements
lines = []
skip_prefixes = (
    "SET ",
    "SELECT pg_catalog.set_config",
    "CREATE EXTENSION ",
    "COMMENT ON EXTENSION ",
    "-- Dumped from database version",
    "-- Dumped by pg_dump version",
)
for line in text.splitlines():
    if any(line.startswith(p) for p in skip_prefixes):
        continue
    lines.append(line)

cleaned = "\n".join(lines)
# Collapse 3+ consecutive blank lines deterministically
cleaned = re.sub(r"\n{3,}", "\n\n", cleaned).strip() + "\n"

with open(dst_path, "w", encoding="utf-8") as f:
    f.write(cleaned)
PY

echo "Generated ${OUT_PATH} from ${DB_URL%%@*}@***"

