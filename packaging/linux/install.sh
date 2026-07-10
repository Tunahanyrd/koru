#!/usr/bin/env bash
set -euo pipefail

umask 022

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
BIN_DIR=${XDG_BIN_HOME:-"$HOME/.local/bin"}
DATA_HOME=${XDG_DATA_HOME:-"$HOME/.local/share"}

desktop_exec_quote() {
  local value=$1
  case "$value" in
    *$'\n'*|*$'\r'*)
      printf 'desktop executable path contains a newline\n' >&2
      return 1
      ;;
  esac
  value=${value//\\/\\\\}
  value=${value//\"/\\\"}
  value=${value//\`/\\\`}
  value=${value//\$/\\\$}
  value=${value//%/%%}
  printf '"%s"' "$value"
}

desktop_string_escape() {
  local value=$1
  case "$value" in
    *$'\n'*|*$'\r'*)
      printf 'desktop executable path contains a newline\n' >&2
      return 1
      ;;
  esac
  value=${value//\\/\\\\}
  printf '%s' "$value"
}

install -d -m 0755 "$BIN_DIR"
install -m 0755 "$ROOT_DIR/bin/koru" "$BIN_DIR/koru"
install -d -m 0755 "$DATA_HOME/applications"

desktop_target="$DATA_HOME/applications/koru.desktop"
desktop_temp=$(mktemp "$DATA_HOME/applications/.koru.desktop.XXXXXX")
trap 'rm -f "$desktop_temp"' EXIT
exec_value=$(desktop_exec_quote "$BIN_DIR/koru")
try_exec_value=$(desktop_string_escape "$BIN_DIR/koru")
while IFS= read -r line || [ -n "$line" ]; do
  case "$line" in
    Exec=*) printf 'Exec=%s desktop --foreground\n' "$exec_value" ;;
    TryExec=*) printf 'TryExec=%s\n' "$try_exec_value" ;;
    *) printf '%s\n' "$line" ;;
  esac
done < "$ROOT_DIR/share/applications/koru.desktop" > "$desktop_temp"
install -m 0644 "$desktop_temp" "$desktop_target"

install -D -m 0644 \
  "$ROOT_DIR/share/icons/hicolor/scalable/apps/koru.svg" \
  "$DATA_HOME/icons/hicolor/scalable/apps/koru.svg"

if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$DATA_HOME/applications" >/dev/null 2>&1 || true
fi

printf 'Koru installed. Launch it from your app menu or run: "%s" desktop\n' "$BIN_DIR/koru"
