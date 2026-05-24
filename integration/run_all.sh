#!/usr/bin/env bash
# integration/run_all.sh — Run the entire integration suite in order.
set -euo pipefail

SUITE_DIR="$(cd "$(dirname "$0")" && pwd)"
PASS=0; FAIL=0; SCRIPTS=()

# Scripts that can always run (no real OCR required).
SCRIPTS+=(
    "$SUITE_DIR/smoke_text_flow.sh"
    "$SUITE_DIR/trash_tags_search.sh"
    "$SUITE_DIR/graph_shared_tags.sh"
    "$SUITE_DIR/export_integrity.sh"
    "$SUITE_DIR/ocr_failure_retry.sh"
)

# OCR success flow requires tesseract — gated.
if command -v tesseract &>/dev/null; then
    SCRIPTS+=("$SUITE_DIR/ocr_success_flow.sh")
else
    echo -e "\033[1;33mSkipping ocr_success_flow.sh (tesseract not installed)\033[0m"
fi

chmod +x "${SCRIPTS[@]}"

for script in "${SCRIPTS[@]}"; do
    name="$(basename "$script")"
    echo ""
    if bash "$script"; then
        PASS=$((PASS + 1))
        echo -e "\033[0;32m[PASS] $name\033[0m"
    else
        FAIL=$((FAIL + 1))
        echo -e "\033[0;31m[FAIL] $name\033[0m"
    fi
done

echo ""
echo "═══════════════════════════════════════════"
if [ "$FAIL" -eq 0 ]; then
    echo -e "\033[0;32m  Suite passed: $PASS/$((PASS+FAIL)) scripts\033[0m"
else
    echo -e "\033[0;31m  Suite failed: $FAIL/$((PASS+FAIL)) scripts failed\033[0m"
    exit 1
fi
echo "═══════════════════════════════════════════"
