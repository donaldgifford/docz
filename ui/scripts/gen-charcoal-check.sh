#!/usr/bin/env bash
#
# Drift gate for pkg/theme's generated charcoal and docz themes
# (DESIGN-0028 §11, DESIGN-0032 §3),
# the frontend's half of two checks: regenerate to a temporary file from
# the installed design system and fail if the committed file differs.
# The Go half, TestCharcoalMatchesPinnedDesignSystem, holds the version
# in the file's header to ui/bun.lock; this one holds the bytes, and
# needs node_modules to do it.
#
# Unlike the other gen-*-check scripts it never rewrites the tree: the
# file is committed, so a difference is left for `just gen-charcoal`.
set -euo pipefail

cd "$(dirname "$0")/.."

readonly TOKENS="../pkg/theme/tokens"
tmp_dir="$(mktemp -d)"

cleanup() {
  rm -rf "${tmp_dir}"
}
trap cleanup EXIT

bun scripts/gen-charcoal.ts --out "${tmp_dir}" >/dev/null

status=0
for name in charcoal.css docz.css; do
  if ! diff -u "${TOKENS}/${name}" "${tmp_dir}/${name}" >&2; then
    echo "gen-charcoal-check: ${TOKENS}/${name} is not what the generator writes." >&2
    status=1
  fi
done

if [[ "${status}" -ne 0 ]]; then
  echo "gen-charcoal-check: the files are generated; run 'just gen-charcoal' and commit the result." >&2
  exit 1
fi

echo "gen-charcoal-check: charcoal.css and docz.css are current."
