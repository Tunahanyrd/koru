#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
INPUT_DIR="$ROOT_DIR/third_party/notices/pdfium"
MANIFEST="$INPUT_DIR/manifest.json"
NOTICES="$INPUT_DIR/THIRD_PARTY_NOTICES.txt"
PROVENANCE="$INPUT_DIR/SOURCE_PROVENANCE.md"
SOURCE_REVIEW="$INPUT_DIR/CORRESPONDING_SOURCE_REVIEW.md"

require_file() {
  local path=$1
  local description=$2
  local minimum_size=$3
  if [ ! -f "$path" ] || [ ! -s "$path" ]; then
    printf 'release blocked: missing %s: %s\n' "$description" "$path" >&2
    exit 1
  fi
  local size
  size=$(wc -c < "$path")
  if [ "$size" -lt "$minimum_size" ]; then
    printf 'release blocked: %s is too small to be an audited input: %s\n' \
      "$description" "$path" >&2
    exit 1
  fi
}

for command_name in go jq sha256sum; do
  if ! command -v "$command_name" >/dev/null 2>&1; then
    printf 'release check requires command: %s\n' "$command_name" >&2
    exit 1
  fi
done

require_file "$MANIFEST" 'PDFium release manifest' 200
require_file "$NOTICES" 'audited PDFium transitive notice inventory' 200
require_file "$PROVENANCE" 'PDFium source and build provenance' 200
require_file "$SOURCE_REVIEW" 'GPL corresponding-source review' 200

if ! jq -e '
  (.schema_version == 1) and
  (.go_pdfium.module | type == "string" and length > 0) and
  (.go_pdfium.version | type == "string" and length > 0) and
  (.go_pdfium.wasm_path | type == "string" and length > 0) and
  (.go_pdfium.wasm_sha256 | type == "string" and length == 64) and
  (.pdfium_source.revision | type == "string" and length == 40) and
  (.pdfium_source.archive_url | type == "string" and length > 0) and
  (.pdfium_source.archive_sha256 | type == "string" and length == 64) and
  (.files.notices_sha256 | type == "string" and length == 64) and
  (.files.source_provenance_sha256 | type == "string" and length == 64) and
  (.files.corresponding_source_review_sha256 | type == "string" and length == 64) and
  (.release_review.approved == true) and
  (.release_review.reviewer | type == "string" and length > 0) and
  (.release_review.reviewed_at | type == "string" and length > 0)
' "$MANIFEST" >/dev/null; then
  printf 'release blocked: PDFium manifest is incomplete or has the wrong schema\n' >&2
  exit 1
fi

module=$(jq -r '.go_pdfium.module' "$MANIFEST")
version=$(jq -r '.go_pdfium.version' "$MANIFEST")
wasm_path=$(jq -r '.go_pdfium.wasm_path' "$MANIFEST")
wasm_sha256=$(jq -r '.go_pdfium.wasm_sha256' "$MANIFEST")
source_revision=$(jq -r '.pdfium_source.revision' "$MANIFEST")
source_url=$(jq -r '.pdfium_source.archive_url' "$MANIFEST")
source_archive_sha256=$(jq -r '.pdfium_source.archive_sha256' "$MANIFEST")
reviewed_at=$(jq -r '.release_review.reviewed_at' "$MANIFEST")

if [ "$module" != 'github.com/klippa-app/go-pdfium' ]; then
  printf 'release blocked: unexpected PDFium Go module: %s\n' "$module" >&2
  exit 1
fi
if [ "$wasm_path" != 'webassembly/pdfium.wasm' ]; then
  printf 'release blocked: unexpected embedded PDFium WASM path: %s\n' "$wasm_path" >&2
  exit 1
fi
if [[ ! "$wasm_sha256" =~ ^[0-9a-f]{64}$ ]] ||
  [[ ! "$source_archive_sha256" =~ ^[0-9a-f]{64}$ ]] ||
  [[ ! "$source_revision" =~ ^[0-9a-f]{40}$ ]]; then
  printf 'release blocked: PDFium manifest hashes or source revision are malformed\n' >&2
  exit 1
fi
if [[ ! "$source_url" =~ ^https://[^[:space:]]+$ ]]; then
  printf 'release blocked: PDFium source archive URL must be an HTTPS URL\n' >&2
  exit 1
fi
if [[ ! "$reviewed_at" =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}$ ]]; then
  printf 'release blocked: release review date must use YYYY-MM-DD\n' >&2
  exit 1
fi

declared_version=$(go list -m -f '{{.Version}}' "$module")
if [ "$version" != "$declared_version" ]; then
  printf 'release blocked: manifest records %s, but go.mod selects %s\n' \
    "$version" "$declared_version" >&2
  exit 1
fi

download_json=$(go mod download -json "$module@$version")
module_zip=$(printf '%s\n' "$download_json" | jq -r '.Zip')
origin_hash=$(printf '%s\n' "$download_json" | jq -r '.Origin.Hash // ""')
module_sum=$(printf '%s\n' "$download_json" | jq -r '.Sum')
if [ "$origin_hash" != "$source_revision" ]; then
  printf 'release blocked: manifest records source revision %s, but module origin is %s\n' \
    "$source_revision" "$origin_hash" >&2
  exit 1
fi
if [ ! -f "$module_zip" ]; then
  printf 'release blocked: selected module source zip is unavailable: %s\n' "$module_zip" >&2
  exit 1
fi
actual_source_archive_sha256=$(sha256sum "$module_zip" | cut -d ' ' -f 1)
if [ "$source_archive_sha256" != "$actual_source_archive_sha256" ]; then
  printf 'release blocked: module source archive hash does not match the selected Go module\n' >&2
  exit 1
fi
module_dir=$(go list -m -f '{{.Dir}}' "$module")
embedded_wasm="$module_dir/$wasm_path"
if [ ! -f "$embedded_wasm" ]; then
  printf 'release blocked: selected module does not contain %s\n' "$wasm_path" >&2
  exit 1
fi
actual_wasm_sha256=$(sha256sum "$embedded_wasm" | cut -d ' ' -f 1)
if [ "$wasm_sha256" != "$actual_wasm_sha256" ]; then
  printf 'release blocked: PDFium WASM hash does not match the selected Go module\n' >&2
  exit 1
fi

verify_recorded_hash() {
  local path=$1
  local manifest_key=$2
  local description=$3
  local expected actual
  expected=$(jq -r "$manifest_key" "$MANIFEST")
  if [[ ! "$expected" =~ ^[0-9a-f]{64}$ ]]; then
    printf 'release blocked: malformed manifest hash for %s\n' "$description" >&2
    exit 1
  fi
  actual=$(sha256sum "$path" | cut -d ' ' -f 1)
  if [ "$expected" != "$actual" ]; then
    printf 'release blocked: manifest hash does not match %s\n' "$description" >&2
    exit 1
  fi
}

verify_recorded_hash "$NOTICES" '.files.notices_sha256' 'PDFium notices'
verify_recorded_hash "$PROVENANCE" '.files.source_provenance_sha256' 'PDFium provenance'
verify_recorded_hash \
  "$SOURCE_REVIEW" \
  '.files.corresponding_source_review_sha256' \
  'corresponding-source review'

printf 'PDFium release inputs match %s %s and the embedded WASM hash\n' \
  "$module" "$version"
printf 'Go module source is %s at %s\n' "$module_sum" "$source_revision"
