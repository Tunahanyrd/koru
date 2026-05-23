#!/usr/bin/env bash
# integration/ocr_success_flow.sh — PNG import → OCR → ready → derived blob
# REQUIRES: tesseract must be installed.
set -euo pipefail
source "$(dirname "$0")/lib.sh"

if ! command -v tesseract &>/dev/null; then
    echo -e "${YELLOW}SKIP: tesseract not installed. Set KORU_TEST_REAL_OCR=1 and install tesseract to run.${NC}"
    exit 0
fi

suite_header "OCR SUCCESS: PNG Import → Worker → Ready → Derived Blob"
build_koru

SANDBOX_DIR=$(mktemp -d)
trap 'rm -rf "$SANDBOX_DIR"' EXIT

# ── Generate blank.png if not already in fixtures ────────────────────────────
if [ ! -f "$FIXTURES_DIR/blank.png" ]; then
    cat << 'GOEOF' > /tmp/gen_blank.go
package main
import ("image"; "image/color"; "image/png"; "os")
func main() {
    img := image.NewRGBA(image.Rect(0,0,100,100))
    for y:=0; y<100; y++ { for x:=0; x<100; x++ { img.Set(x,y,color.White) } }
    f,_ := os.Create(os.Args[1]); defer f.Close(); png.Encode(f, img)
}
GOEOF
    go run /tmp/gen_blank.go "$FIXTURES_DIR/blank.png"
    rm -f /tmp/gen_blank.go
fi

# ── Import ───────────────────────────────────────────────────────────────────
OUT=$(run_koru import "$FIXTURES_DIR/blank.png")
assert_contains "import blank.png creates document" "$OUT" "imported document"

DOC_ID=$(db_query "SELECT id FROM documents ORDER BY id DESC LIMIT 1;")
JOB_ID=$(db_query "SELECT id FROM jobs WHERE document_id = $DOC_ID;")

STATUS=$(db_query "SELECT status FROM jobs WHERE id = $JOB_ID;")
assert_eq "initial job status is queued"        "$STATUS"  "queued"
DOC_STATUS=$(db_query "SELECT status FROM documents WHERE id = $DOC_ID;")
assert_eq "document status is processing"        "$DOC_STATUS" "processing"

# ── Run worker until done ────────────────────────────────────────────────────
echo -e "${CYAN}Running worker until job reaches 'done'...${NC}"
run_worker_until "status" "jobs" "$DOC_ID" "done" 15

STATUS=$(db_query "SELECT status FROM jobs WHERE id = $JOB_ID;")
assert_eq "job status is done after OCR"         "$STATUS" "done"

ATTEMPTS=$(db_query "SELECT attempts FROM jobs WHERE id = $JOB_ID;")
assert_eq "exactly 1 attempt for successful OCR" "$ATTEMPTS" "1"

DOC_STATUS=$(db_query "SELECT status FROM documents WHERE id = $DOC_ID;")
assert_eq "document status is ready"             "$DOC_STATUS" "ready"

# ── derived_blobs ────────────────────────────────────────────────────────────
DERIVED_KIND=$(db_query "SELECT kind FROM derived_blobs WHERE document_id = $DOC_ID;")
assert_eq "derived_blobs record has kind ocr_text" "$DERIVED_KIND" "ocr_text"

DERIVED_PATH=$(db_query "SELECT relative_path FROM derived_blobs WHERE document_id = $DOC_ID;")
FULL_PATH="$SANDBOX_DIR/$DERIVED_PATH"
[ -f "$FULL_PATH" ] && \
    assert_eq "derived blob file exists on disk" "yes" "yes" || \
    assert_eq "derived blob file exists on disk" "no"  "yes"

suite_result
