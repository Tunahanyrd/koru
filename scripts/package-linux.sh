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
GOOS_VALUE=${GOOS:-$(go env GOOS)}
GOARCH_VALUE=${GOARCH:-$(go env GOARCH)}

if [[ ! "$RELEASE_TAG" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
  printf 'release tag must be a stable semantic version such as v1.0.0: %s\n' "$RELEASE_TAG" >&2
  exit 2
fi
if [[ ! "$GOARCH_VALUE" =~ ^[0-9A-Za-z_-]+$ ]]; then
  printf 'invalid GOARCH: %s\n' "$GOARCH_VALUE" >&2
  exit 2
fi
if [ "$GOOS_VALUE" != linux ]; then
  printf 'the Linux packager requires GOOS=linux, got: %s\n' "$GOOS_VALUE" >&2
  exit 2
fi

cd "$ROOT_DIR"
if [[ "$OUTPUT_DIR" != /* ]]; then
  OUTPUT_DIR="$ROOT_DIR/$OUTPUT_DIR"
fi

VERSION=${RELEASE_TAG#v}
BUNDLE_NAME="koru-v${VERSION}-linux-${GOARCH_VALUE}"
BUNDLE_DIR="$OUTPUT_DIR/$BUNDLE_NAME"
ARCHIVE_PATH="$OUTPUT_DIR/$BUNDLE_NAME.tar.gz"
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
rm -f "$ARCHIVE_PATH" "$CHECKSUM_PATH" "$ARCHIVE_PATH.tmp"
mkdir -p \
  "$BUNDLE_DIR/bin" \
  "$BUNDLE_DIR/share/applications" \
  "$BUNDLE_DIR/share/icons/hicolor/scalable/apps"

GOOS=linux GOARCH="$GOARCH_VALUE" go build \
  -buildvcs=false \
  -trimpath \
  -ldflags "-buildid= -extldflags=-Wl,--build-id=none -s -w -X koru/internal/app.Version=$VERSION -X koru/internal/app.Commit=$COMMIT -X koru/internal/app.BuildDate=$BUILD_DATE" \
  -o "$BUNDLE_DIR/bin/koru" \
  ./cmd/koru

install -m 0755 packaging/linux/install.sh "$BUNDLE_DIR/install.sh"
install -m 0755 packaging/linux/uninstall.sh "$BUNDLE_DIR/uninstall.sh"
install -m 0644 packaging/linux/README.md "$BUNDLE_DIR/README.md"
install -m 0644 packaging/linux/koru.desktop "$BUNDLE_DIR/share/applications/koru.desktop"
install -m 0644 assets/brand/koru-app-icon.svg "$BUNDLE_DIR/share/icons/hicolor/scalable/apps/koru.svg"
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

version_output=$("$BUNDLE_DIR/bin/koru" version)
if [[ "$version_output" != "koru $VERSION ("* ]]; then
  printf 'packaged binary reported an unexpected version: %s\n' "$version_output" >&2
  exit 1
fi
printf '%s\n' "$version_output"

find "$BUNDLE_DIR" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
LC_ALL=C tar \
  --sort=name \
  --mtime="@$SOURCE_DATE_EPOCH" \
  --owner=0 \
  --group=0 \
  --numeric-owner \
  --format=gnu \
  -C "$OUTPUT_DIR" \
  -cf - "$BUNDLE_NAME" |
  gzip -n > "$ARCHIVE_PATH.tmp"
mv "$ARCHIVE_PATH.tmp" "$ARCHIVE_PATH"

(
  cd "$OUTPUT_DIR"
  sha256sum "$(basename "$ARCHIVE_PATH")" > "$(basename "$CHECKSUM_PATH")"
)

printf '%s\n' "$ARCHIVE_PATH"
