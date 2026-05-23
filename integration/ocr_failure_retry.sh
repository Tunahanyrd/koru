#!/usr/bin/env bash
# integration/ocr_failure_retry.sh — corrupt PDF → 3 attempts → failed
set -euo pipefail
source "$(dirname "$0")/lib.sh"

suite_header "OCR FAILURE: Retry Policy and Final Failure"
build_koru

SANDBOX_DIR=$(mktemp -d)
trap 'rm -rf "$SANDBOX_DIR"' EXIT

# ── Import corrupt PDF ───────────────────────────────────────────────────────
# Generate a file with PDF magic bytes but otherwise corrupt structure.
# We use printf to write the literal bytes so the OS MIME detector sees it as PDF.
CORRUPT_PDF="$SANDBOX_DIR/corrupt.pdf"
printf '\x25\x50\x44\x46\x2d\x31\x2e\x34\x0a' > "$CORRUPT_PDF"   # %PDF-1.4 + newline

OUT=$(run_koru import "$CORRUPT_PDF")
assert_contains "import corrupt.pdf succeeds (bytes stored)" "$OUT" "imported document"

DOC_ID=$(db_query "SELECT id FROM documents ORDER BY id DESC LIMIT 1;")

# corrupt.pdf is text/plain if printed with echo, need to verify it triggered OCR.
# Check: if no job was created, document was imported as plain text (not OCR'able),
# which means our fixture needs real PDF detection.
JOB_ID=$(db_query "SELECT id FROM jobs WHERE document_id = $DOC_ID;" 2>/dev/null || echo "")
if [ -z "$JOB_ID" ]; then
    # The file was detected as text/plain, not application/pdf.
    # Use Python to write a proper minimal corrupt PDF.
    python3 -c "
import struct, sys
# Write a minimal PDF header + corrupt xref
data = b'%PDF-1.4\n%%EOF\n'
with open(sys.argv[1], 'wb') as f:
    f.write(data)
" "$CORRUPT_PDF"
    run_koru import "$CORRUPT_PDF" > /dev/null
    DOC_ID=$(db_query "SELECT id FROM documents ORDER BY id DESC LIMIT 1;")
    JOB_ID=$(db_query "SELECT id FROM jobs WHERE document_id = $DOC_ID;" 2>/dev/null || echo "")
fi

if [ -z "$JOB_ID" ]; then
    echo -e "  ${RED}✗${NC} corrupt.pdf was not detected as application/pdf — no OCR job created"
    echo -e "    ${YELLOW}Hint: the fixture needs binary PDF magic bytes${NC}"
    FAIL_COUNT=$((FAIL_COUNT + 1))
    suite_result
    exit 1
fi

STATUS=$(db_query "SELECT status FROM jobs WHERE id = $JOB_ID;")
assert_eq "initial job status is queued"       "$STATUS" "queued"
ATTEMPTS=$(db_query "SELECT attempts FROM jobs WHERE id = $JOB_ID;")
assert_eq "initial attempts is 0"             "$ATTEMPTS" "0"

DOC_STATUS=$(db_query "SELECT status FROM documents WHERE id = $DOC_ID;")
assert_eq "initial document status is processing" "$DOC_STATUS" "processing"

# ── Single worker run drains all 3 attempts ──────────────────────────────────
echo -e "${CYAN}Running worker until job reaches 'failed'...${NC}"
run_worker_until "status" "jobs" "$DOC_ID" "failed" 15

# ── Verify final state ───────────────────────────────────────────────────────
STATUS=$(db_query "SELECT status FROM jobs WHERE id = $JOB_ID;")
assert_eq "job status is failed after 3 attempts" "$STATUS" "failed"

ATTEMPTS=$(db_query "SELECT attempts FROM jobs WHERE id = $JOB_ID;")
assert_eq "attempts == 3 after exhausted retries" "$ATTEMPTS" "3"

LAST_ERR=$(db_query "SELECT last_error FROM jobs WHERE id = $JOB_ID;")
assert_contains "last_error is persisted" "$LAST_ERR" "format"

DOC_STATUS=$(db_query "SELECT status FROM documents WHERE id = $DOC_ID;")
assert_eq "document status is failed" "$DOC_STATUS" "failed"

# ── Verify job is not re-acquirable ─────────────────────────────────────────
# Start worker briefly — it should find nothing to do.
(exec "$BIN_PATH" work --data-dir "$SANDBOX_DIR" --interval 50ms) &
WPID=$!
sleep 0.5
kill "$WPID" 2>/dev/null || true; wait "$WPID" 2>/dev/null || true

ATTEMPTS_AFTER=$(db_query "SELECT attempts FROM jobs WHERE id = $JOB_ID;")
assert_eq "failed job not re-acquired after completion" "$ATTEMPTS_AFTER" "3"

suite_result
