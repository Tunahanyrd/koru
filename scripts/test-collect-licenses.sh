#!/usr/bin/env bash
set -euo pipefail

umask 022

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
TEMP_DIR=$(mktemp -d)
trap 'rm -rf "$TEMP_DIR"' EXIT

bundle="$TEMP_DIR/bundle"
mkdir -p "$bundle"

cd "$ROOT_DIR"
bash scripts/collect-licenses.sh "$bundle"

require_nested_file() {
  local suffix=$1
  local match
  match=$(find "$bundle/third-party-licenses" -type f -path "*/$suffix" -print -quit)
  if [ -z "$match" ]; then
    printf 'expected dependency license was not collected: %s\n' "$suffix" >&2
    exit 1
  fi
}

require_nested_file 'harfbuzz/LICENSE'
require_nested_file 'internal/snapref/LICENSE'
require_nested_file 'zstd/internal/xxhash/LICENSE.txt'
require_nested_file 'materialdesign/icons/LICENSE'

go_license_count=$(find "$bundle/third-party-licenses" -type f \
  -path '*/go-toolchain-*/LICENSE' | wc -l)
go_patents_count=$(find "$bundle/third-party-licenses" -type f \
  -path '*/go-toolchain-*/PATENTS' | wc -l)
if [ "$go_license_count" -ne 1 ] || [ "$go_patents_count" -ne 1 ]; then
  printf 'expected one Go toolchain LICENSE and PATENTS pair\n' >&2
  exit 1
fi

grep -Fq 'harfbuzz/LICENSE' "$bundle/DEPENDENCY_LICENSES.txt"
grep -Fq 'materialdesign/icons/LICENSE' "$bundle/DEPENDENCY_LICENSES.txt"
grep -Fq 'Go toolchain ' "$bundle/DEPENDENCY_LICENSES.txt"

printf 'dependency license collection checks passed\n'
