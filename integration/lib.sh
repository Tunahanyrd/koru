#!/usr/bin/env bash
# integration/lib.sh — Shared helpers for all integration scripts.
# Source this file at the top of each test script.
set -euo pipefail

# ── ANSI colors ────────────────────────────────────────────────────────────
RED='\033[0;31m'; GREEN='\033[0;32m'; BLUE='\033[0;34m'
CYAN='\033[0;36m'; YELLOW='\033[1;33m'; NC='\033[0m'

# ── Paths (repo root relative) ─────────────────────────────────────────────
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN_PATH="$REPO_ROOT/bin/koru"
FIXTURES_DIR="$REPO_ROOT/testdata/fixtures"

# ── Per-test sandbox ───────────────────────────────────────────────────────
# Each script sets SANDBOX_DIR; lib.sh exposes run_koru on top of it.
run_koru() {
    local cmd="$1"; shift
    if [ "$cmd" = "tag" ]; then
        local sub="$1"; shift
        "$BIN_PATH" tag "$sub" --data-dir "$SANDBOX_DIR" "$@"
    else
        "$BIN_PATH" "$cmd" --data-dir "$SANDBOX_DIR" "$@"
    fi
}

run_worker_until() {
    # Usage: run_worker_until <poll_column> <table> <doc_id> <expected_value> [timeout_secs]
    local col="$1" table="$2" doc_id="$3" expect="$4" timeout="${5:-10}"
    (exec "$BIN_PATH" work --data-dir "$SANDBOX_DIR" --interval 100ms) &
    local pid=$!
    local elapsed=0
    while [ $elapsed -lt $((timeout * 2)) ]; do
        local val
        val=$(sqlite3 "$SANDBOX_DIR/koru.db" "SELECT $col FROM $table WHERE document_id = $doc_id;" 2>/dev/null || true)
        if [ "$val" = "$expect" ]; then break; fi
        sleep 0.5
        elapsed=$((elapsed + 1))
    done
    kill "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
}

# ── Build binary ───────────────────────────────────────────────────────────
build_koru() {
    echo -e "${BLUE}Building Koru binary...${NC}"
    GOCACHE="${GOCACHE:-/tmp/docstore-go-build}" go build -o "$BIN_PATH" "$REPO_ROOT/cmd/koru"
    echo -e "${GREEN}OK: binary built${NC}"
}

# ── Assertion helpers ──────────────────────────────────────────────────────
PASS_COUNT=0
FAIL_COUNT=0

assert_eq() {
    local label="$1" got="$2" want="$3"
    if [ "$got" = "$want" ]; then
        PASS_COUNT=$((PASS_COUNT + 1))
        echo -e "  ${GREEN}✓${NC} $label"
    else
        FAIL_COUNT=$((FAIL_COUNT + 1))
        echo -e "  ${RED}✗${NC} $label"
        echo -e "    got:  ${RED}$got${NC}"
        echo -e "    want: ${GREEN}$want${NC}"
    fi
}

assert_contains() {
    local label="$1" haystack="$2" needle="$3"
    if echo "$haystack" | grep -qF "$needle"; then
        PASS_COUNT=$((PASS_COUNT + 1))
        echo -e "  ${GREEN}✓${NC} $label"
    else
        FAIL_COUNT=$((FAIL_COUNT + 1))
        echo -e "  ${RED}✗${NC} $label (missing: '$needle')"
    fi
}

assert_not_contains() {
    local label="$1" haystack="$2" needle="$3"
    if ! echo "$haystack" | grep -qF "$needle"; then
        PASS_COUNT=$((PASS_COUNT + 1))
        echo -e "  ${GREEN}✓${NC} $label"
    else
        FAIL_COUNT=$((FAIL_COUNT + 1))
        echo -e "  ${RED}✗${NC} $label (should not contain: '$needle')"
    fi
}

db_query() {
    sqlite3 "$SANDBOX_DIR/koru.db" "$1"
}

# ── Suite header/footer ────────────────────────────────────────────────────
suite_header() {
    echo -e "${CYAN}══════════════════════════════════════════${NC}"
    echo -e "${YELLOW}  $1${NC}"
    echo -e "${CYAN}══════════════════════════════════════════${NC}"
}

suite_result() {
    echo -e "${CYAN}══════════════════════════════════════════${NC}"
    if [ "$FAIL_COUNT" -eq 0 ]; then
        echo -e "${GREEN}  ALL ASSERTIONS PASSED ($PASS_COUNT passed)${NC}"
    else
        echo -e "${RED}  FAILURES: $FAIL_COUNT failed, $PASS_COUNT passed${NC}"
    fi
    echo -e "${CYAN}══════════════════════════════════════════${NC}"
    [ "$FAIL_COUNT" -eq 0 ]   # exit 1 on failure
}
