#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

if ! command -v actionlint >/dev/null 2>&1; then
  echo "ERROR: actionlint is required to validate GitHub workflows." >&2
  exit 1
fi

cd "${REPO_ROOT}"
for wf in .github/workflows/*.yml; do
  if [ "$(basename "${wf}")" = "deploy.yml" ]; then
    actionlint -config-file .github/actionlint.yaml -ignore 'SC2129' "${wf}"
  else
    actionlint -config-file .github/actionlint.yaml "${wf}"
  fi
done
echo "actionlint: all workflows valid."
