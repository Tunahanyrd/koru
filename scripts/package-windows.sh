#!/usr/bin/env bash
set -euo pipefail

umask 022

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  printf 'usage: %s <vMAJOR.MINOR.PATCH> [output-dir]\n' "$0" >&2
  exit 2
fi

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
RELEASE_TAG=$1
OUTPUT_DIR=${2:-dist}
GOOS_VALUE=${GOOS:-windows}
GOARCH_VALUE=${GOARCH:-amd64}

if [[ ! "$RELEASE_TAG" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  printf 'release tag must be a stable semantic version such as v1.0.0: %s\n' "$RELEASE_TAG" >&2
  exit 2
fi
if [ "$GOOS_VALUE" != windows ]; then
  printf 'the Windows packager requires GOOS=windows, got: %s\n' "$GOOS_VALUE" >&2
  exit 2
fi
if [[ ! "$GOARCH_VALUE" =~ ^[0-9A-Za-z_-]+$ ]]; then
  printf 'invalid GOARCH: %s\n' "$GOARCH_VALUE" >&2
  exit 2
fi
if ! command -v zip >/dev/null 2>&1; then
  printf 'release check requires command: zip\n' >&2
  exit 1
fi

cd "$ROOT_DIR"
if [[ "$OUTPUT_DIR" != /* ]]; then
  OUTPUT_DIR="$ROOT_DIR/$OUTPUT_DIR"
fi

VERSION=${RELEASE_TAG#v}
BUNDLE_NAME="koru-v${VERSION}-windows-${GOARCH_VALUE}"
BUNDLE_DIR="$OUTPUT_DIR/$BUNDLE_NAME"
ARCHIVE_PATH="$OUTPUT_DIR/$BUNDLE_NAME.zip"
CHECKSUM_PATH="$ARCHIVE_PATH.sha256"
SOURCE_DATE_EPOCH=${SOURCE_DATE_EPOCH:-$(git show -s --format=%ct HEAD)}
COMMIT=${KORU_BUILD_COMMIT:-$(git rev-parse HEAD)}
BUILD_DATE=${KORU_BUILD_DATE:-$(date -u -d "@$SOURCE_DATE_EPOCH" +%Y-%m-%dT%H:%M:%SZ)}

if [[ ! "$SOURCE_DATE_EPOCH" =~ ^[0-9]+$ ]]; then
  printf 'SOURCE_DATE_EPOCH must be a Unix timestamp: %s\n' "$SOURCE_DATE_EPOCH" >&2
  exit 2
fi
if [[ ! "$COMMIT" =~ ^[0-9a-fA-F]{7,64}$ ]]; then
  printf 'invalid build commit: %s\n' "$COMMIT" >&2
  exit 2
fi

mkdir -p "$OUTPUT_DIR"
rm -rf "$BUNDLE_DIR"
rm -f "$ARCHIVE_PATH" "$CHECKSUM_PATH"
mkdir -p "$BUNDLE_DIR"

COMMON_LDFLAGS="-buildid= -s -w -X koru/internal/app.Version=$VERSION -X koru/internal/app.Commit=$COMMIT -X koru/internal/app.BuildDate=$BUILD_DATE"

GOOS=windows GOARCH="$GOARCH_VALUE" CGO_ENABLED=0 go build \
  -buildvcs=false \
  -trimpath \
  -ldflags "$COMMON_LDFLAGS -H=windowsgui" \
  -o "$BUNDLE_DIR/koru.exe" \
  ./cmd/koru-desktop

GOOS=windows GOARCH="$GOARCH_VALUE" CGO_ENABLED=0 go build \
  -buildvcs=false \
  -trimpath \
  -ldflags "$COMMON_LDFLAGS" \
  -o "$BUNDLE_DIR/koru-cli.exe" \
  ./cmd/koru

sign_windows_binary() {
  local binary=$1

  if [ -z "${KORU_WINDOWS_SIGN_CERT_BASE64:-}" ]; then
    if [ "${KORU_WINDOWS_REQUIRE_SIGNING:-0}" = 1 ]; then
      printf 'Windows signing is required, but KORU_WINDOWS_SIGN_CERT_BASE64 is not set\n' >&2
      exit 1
    fi
    printf 'Windows signing certificate not provided; leaving %s unsigned\n' "$binary" >&2
    return 0
  fi
  if [ -z "${KORU_WINDOWS_SIGN_CERT_PASSWORD:-}" ]; then
    printf 'KORU_WINDOWS_SIGN_CERT_PASSWORD is required when signing Windows binaries\n' >&2
    exit 1
  fi
  if ! command -v osslsigncode >/dev/null 2>&1; then
    printf 'Windows signing requires command: osslsigncode\n' >&2
    exit 1
  fi

  local timestamp_url=${KORU_WINDOWS_SIGN_TIMESTAMP_URL:-http://timestamp.digicert.com}
  local cert_file signed_file
  cert_file=$(mktemp)
  signed_file=$(mktemp)
  trap 'rm -f "$cert_file" "$signed_file"' RETURN

  printf '%s' "$KORU_WINDOWS_SIGN_CERT_BASE64" | base64 -d > "$cert_file"
  osslsigncode sign \
    -pkcs12 "$cert_file" \
    -pass "$KORU_WINDOWS_SIGN_CERT_PASSWORD" \
    -n "Koru" \
    -i "https://github.com/Tunahanyrd/koru" \
    -h sha256 \
    -t "$timestamp_url" \
    -in "$binary" \
    -out "$signed_file"
  mv "$signed_file" "$binary"
  osslsigncode verify "$binary" >/dev/null
  rm -f "$cert_file"
  trap - RETURN
}

sign_windows_binary "$BUNDLE_DIR/koru.exe"
sign_windows_binary "$BUNDLE_DIR/koru-cli.exe"

install -m 0644 README.md "$BUNDLE_DIR/README.md"
install -m 0644 RELEASE_NOTES.md "$BUNDLE_DIR/RELEASE_NOTES.md"
install -m 0644 LICENSE "$BUNDLE_DIR/LICENSE"
install -m 0644 assets/brand/REDISTRIBUTION.md "$BUNDLE_DIR/BRAND_REDISTRIBUTION.md"
install -m 0644 THIRD_PARTY_NOTICES.md "$BUNDLE_DIR/THIRD_PARTY_NOTICES.md"
bash scripts/collect-licenses.sh "$BUNDLE_DIR"

pdfium_input_dir=third_party/notices/pdfium
for mapping in \
  'manifest.json:PDFIUM_MANIFEST.json' \
  'THIRD_PARTY_NOTICES.txt:PDFIUM_THIRD_PARTY_NOTICES.txt' \
  'SOURCE_PROVENANCE.md:PDFIUM_SOURCE_PROVENANCE.md' \
  'CORRESPONDING_SOURCE_REVIEW.md:PDFIUM_CORRESPONDING_SOURCE_REVIEW.md'; do
  input=${mapping%%:*}
  output=${mapping#*:}
  if [ -f "$pdfium_input_dir/$input" ]; then
    install -m 0644 "$pdfium_input_dir/$input" "$BUNDLE_DIR/$output"
  fi
done

if [ "${KORU_PACKAGE_CHECK_WINE:-0}" = 1 ]; then
  version_output=$(wine "$BUNDLE_DIR/koru-cli.exe" version)
  if [[ "$version_output" != "koru $VERSION ("* ]]; then
    printf 'packaged binary reported an unexpected version under Wine: %s\n' "$version_output" >&2
    exit 1
  fi
  printf '%s\n' "$version_output"
fi

find "$BUNDLE_DIR" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
(
  cd "$OUTPUT_DIR"
  LC_ALL=C find "$BUNDLE_NAME" -type f -print | sort | zip -X -q "$ARCHIVE_PATH" -@
  sha256sum "$(basename "$ARCHIVE_PATH")" > "$(basename "$CHECKSUM_PATH")"
)

printf '%s\n' "$ARCHIVE_PATH"
