#!/usr/bin/env bash
set -euo pipefail

umask 022

BIN_DIR=${XDG_BIN_HOME:-"$HOME/.local/bin"}
DATA_HOME=${XDG_DATA_HOME:-"$HOME/.local/share"}

rm -f "$BIN_DIR/koru"
rm -f "$DATA_HOME/applications/koru.desktop"
rm -f "$DATA_HOME/icons/hicolor/scalable/apps/koru.svg"

if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$DATA_HOME/applications" >/dev/null 2>&1 || true
fi

printf 'Koru application files removed. Your document library was left untouched.\n'
