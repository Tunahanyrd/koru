#!/usr/bin/env bash
# integration/trash_tags_search.sh — delete / restore / trash listing
set -euo pipefail
source "$(dirname "$0")/lib.sh"

suite_header "TRASH: Soft-Delete, Restore, Trash Listing"
build_koru

SANDBOX_DIR=$(mktemp -d)
trap 'rm -rf "$SANDBOX_DIR"' EXIT

run_koru import "$FIXTURES_DIR/plain.txt"  > /dev/null
run_koru import "$FIXTURES_DIR/secret.txt" > /dev/null
run_koru tag add 1 personal > /dev/null
run_koru tag add 2 secret   > /dev/null

# ── Delete ──────────────────────────────────────────────────────────────────
OUT=$(run_koru delete 1)
assert_contains "delete prints confirmation" "$OUT" "deleted document 1"

OUT=$(run_koru list)
assert_not_contains "deleted doc not in normal list" "$OUT" "plain.txt"
assert_contains     "non-deleted doc still in list"  "$OUT" "secret.txt"

# ── Trash ───────────────────────────────────────────────────────────────────
OUT=$(run_koru list --trash)
assert_contains     "trash list shows deleted doc"     "$OUT" "plain.txt"
assert_not_contains "trash list hides non-deleted doc" "$OUT" "secret.txt"

# ── Tags survive trash ───────────────────────────────────────────────────────
assert_contains "trashed doc retains tags in trash listing" "$OUT" "personal"

# ── Restore ─────────────────────────────────────────────────────────────────
OUT=$(run_koru restore 1)
assert_contains "restore prints confirmation" "$OUT" "restored document 1"

OUT=$(run_koru list)
assert_contains "restored doc back in normal list" "$OUT" "plain.txt"

OUT=$(run_koru list --trash)
assert_not_contains "restored doc no longer in trash" "$OUT" "plain.txt"

suite_result
