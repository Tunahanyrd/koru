#!/usr/bin/env bash
# integration/export_integrity.sh — import → export → source hash verify
set -euo pipefail
source "$(dirname "$0")/lib.sh"

suite_header "EXPORT: Integrity and Overwrite Protection"
build_koru

SANDBOX_DIR=$(mktemp -d)
trap 'rm -rf "$SANDBOX_DIR"' EXIT

EXPORT_DIR=$(mktemp -d)
trap 'rm -rf "$EXPORT_DIR"' EXIT

# ── Import ───────────────────────────────────────────────────────────────────
run_koru import "$FIXTURES_DIR/plain.txt" > /dev/null
run_koru import "$FIXTURES_DIR/secret.txt" > /dev/null

# ── Export doc 1 to dir ──────────────────────────────────────────────────────
OUT=$(run_koru export 1 "$EXPORT_DIR")
assert_contains "export prints success" "$OUT" "exported"

EXPORTED_FILE="$EXPORT_DIR/plain.txt"
[ -f "$EXPORTED_FILE" ] && \
    assert_eq "exported file exists" "yes" "yes" || \
    assert_eq "exported file exists" "no" "yes"

# Source hash of exported bytes must match original.
ORIG_HASH=$(sha256sum "$FIXTURES_DIR/plain.txt" | awk '{print $1}')
EXPORTED_HASH=$(sha256sum "$EXPORTED_FILE" | awk '{print $1}')
assert_eq "exported file hash matches original" "$EXPORTED_HASH" "$ORIG_HASH"

# ── Overwrite protection ─────────────────────────────────────────────────────
OUT=$(run_koru export 1 "$EXPORT_DIR" 2>&1 || true)
assert_contains "export without --overwrite is rejected" "$OUT" "export destination exists"

# ── Duplicate import deduplication ───────────────────────────────────────────
OUT=$(run_koru import "$FIXTURES_DIR/plain.txt")
assert_contains "re-import same file creates new doc" "$OUT" "imported document 3"

BLOB_COUNT=$(db_query "SELECT COUNT(DISTINCT stored_sha256) FROM blobs;")
assert_eq "duplicate file stored as single blob on disk" "$BLOB_COUNT" "2"

DOC_COUNT=$(db_query "SELECT COUNT(*) FROM documents;")
assert_eq "two import calls create two document rows" "$DOC_COUNT" "3"

suite_result
