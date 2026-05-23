#!/usr/bin/env bash
# integration/smoke_text_flow.sh — import text → list → tag → search
set -euo pipefail
source "$(dirname "$0")/lib.sh"

suite_header "SMOKE: Text Import / List / Tag / Search"
build_koru

SANDBOX_DIR=$(mktemp -d)
trap 'rm -rf "$SANDBOX_DIR"' EXIT

# ── Import ──────────────────────────────────────────────────────────────────
OUT=$(run_koru import "$FIXTURES_DIR/plain.txt")
assert_contains "import plain.txt prints document id" "$OUT" "imported document"
assert_contains "import plain.txt prints blob hash"   "$OUT" "blob "

OUT=$(run_koru import "$FIXTURES_DIR/secret.txt")
assert_contains "import secret.txt succeeds" "$OUT" "imported document 2"

# ── List ────────────────────────────────────────────────────────────────────
OUT=$(run_koru list)
assert_contains "list shows plain.txt"  "$OUT" "plain.txt"
assert_contains "list shows secret.txt" "$OUT" "secret.txt"

# ── Tags ────────────────────────────────────────────────────────────────────
run_koru tag add 1 work  > /dev/null
run_koru tag add 2 secret > /dev/null

OUT=$(run_koru list --tag secret)
assert_contains     "list --tag secret shows secret.txt"      "$OUT" "secret.txt"
assert_not_contains "list --tag secret hides plain.txt"       "$OUT" "plain.txt"

OUT=$(run_koru tag list 1)
assert_contains "tag list shows 'work' for doc 1" "$OUT" "work"

run_koru tag remove 1 work > /dev/null
OUT=$(run_koru tag list 1)
assert_not_contains "tag remove clears 'work' from doc 1" "$OUT" "work"

# ── Search ──────────────────────────────────────────────────────────────────
OUT=$(run_koru search antgravitational)
assert_contains     "search 'antgravitational' finds secret.txt" "$OUT" "secret.txt"
assert_not_contains "search 'antgravitational' hides plain.txt"  "$OUT" "plain.txt"

OUT=$(run_koru search storage)
assert_contains     "search 'storage' finds plain.txt" "$OUT" "plain.txt"

suite_result
