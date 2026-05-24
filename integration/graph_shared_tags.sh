#!/usr/bin/env bash
# integration/graph_shared_tags.sh — shared-tag graph edges across trash lifecycle
set -euo pipefail
source "$(dirname "$0")/lib.sh"

suite_header "GRAPH: Shared Tag Edges"
build_koru

if ! command -v python3 &>/dev/null; then
    echo "python3 is required for graph JSON assertions"
    exit 1
fi

SANDBOX_DIR=$(mktemp -d)
trap 'rm -rf "$SANDBOX_DIR"' EXIT

TMP_FIXTURES=$(mktemp -d)
trap 'rm -rf "$TMP_FIXTURES"' EXIT

printf "alpha invoice tax\n" > "$TMP_FIXTURES/alpha.txt"
printf "beta invoice tax\n" > "$TMP_FIXTURES/beta.txt"
printf "gamma tax\n" > "$TMP_FIXTURES/gamma.txt"
printf "delta unrelated\n" > "$TMP_FIXTURES/delta.txt"

run_koru import "$TMP_FIXTURES/alpha.txt" > /dev/null
run_koru import "$TMP_FIXTURES/beta.txt"  > /dev/null
run_koru import "$TMP_FIXTURES/gamma.txt" > /dev/null
run_koru import "$TMP_FIXTURES/delta.txt" > /dev/null

run_koru tag add 1 invoice   > /dev/null
run_koru tag add 1 tax       > /dev/null
run_koru tag add 2 invoice   > /dev/null
run_koru tag add 2 tax       > /dev/null
run_koru tag add 3 tax       > /dev/null
run_koru tag add 4 unrelated > /dev/null

TAG_COUNT=$(db_query "SELECT COUNT(*) FROM document_tags;")
assert_eq "seeded all document tags" "$TAG_COUNT" "6"

OUT=$(run_koru graph 2>&1 || true)
assert_contains "graph without --json is rejected" "$OUT" "usage: koru graph --json"

assert_graph() {
    local label="$1" want_nodes="$2" want_edges="$3"
    local graph_file="$SANDBOX_DIR/graph.json"

    run_koru graph --json > "$graph_file"
    python3 - "$graph_file" "$want_nodes" "$want_edges" <<'PY'
import json
import sys

path, want_nodes, want_edges = sys.argv[1], int(sys.argv[2]), sys.argv[3]
with open(path, "r", encoding="utf-8") as f:
    graph = json.load(f)

nodes = graph.get("nodes", [])
edges = graph.get("edges", [])

expected = {}
if want_edges:
    for raw_edge in want_edges.split(";"):
        pair, reasons = raw_edge.split(":")
        src, dst = pair.split("-")
        expected[(int(src), int(dst))] = reasons.split(",") if reasons else []

actual = {}
for edge in edges:
    key = (edge["from_document_id"], edge["to_document_id"])
    actual[key] = edge.get("reasons", [])
    if edge.get("kind") != "shared_tag":
        raise SystemExit(f"unexpected edge kind for {key}: {edge.get('kind')}")

if len(nodes) != want_nodes:
    raise SystemExit(f"nodes={len(nodes)} want={want_nodes}: {nodes}")
if actual != expected:
    raise SystemExit(f"edges={actual} want={expected}")
PY
    assert_eq "$label" "ok" "ok"
}

assert_graph "graph connects shared-tag document pairs" \
    "4" \
    "1-2:invoice,tax;1-3:tax;2-3:tax"

OUT=$(run_koru delete 2)
assert_contains "delete prints confirmation" "$OUT" "deleted document 2"

assert_graph "graph excludes deleted documents and their edges" \
    "3" \
    "1-3:tax"

OUT=$(run_koru restore 2)
assert_contains "restore prints confirmation" "$OUT" "restored document 2"

assert_graph "graph restores edges when document is restored" \
    "4" \
    "1-2:invoice,tax;1-3:tax;2-3:tax"

suite_result
