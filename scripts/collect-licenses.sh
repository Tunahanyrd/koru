#!/usr/bin/env bash
set -euo pipefail

umask 022

if [ "$#" -ne 1 ]; then
  printf 'usage: %s <bundle-dir>\n' "$0" >&2
  exit 2
fi

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
BUNDLE_DIR=$1
if [[ "$BUNDLE_DIR" != /* ]]; then
  BUNDLE_DIR="$PWD/$BUNDLE_DIR"
fi
if [ ! -d "$BUNDLE_DIR" ]; then
  printf 'bundle directory does not exist: %s\n' "$BUNDLE_DIR" >&2
  exit 1
fi

LICENSE_DIR="$BUNDLE_DIR/third-party-licenses"
INDEX_FILE="$BUNDLE_DIR/DEPENDENCY_LICENSES.txt"

cd "$ROOT_DIR"
rm -rf "$LICENSE_DIR"
mkdir -p "$LICENSE_DIR"

install_file() {
  local source=$1
  local target=$2
  mkdir -p "$(dirname "$target")"
  install -m 0644 "$source" "$target"
}

{
  printf 'Third-party components included in this Koru build\n'
  printf '==================================================\n\n'
  printf 'License, notice, and patent texts are stored at the paths listed below.\n'
  printf 'Nested paths are preserved so separately licensed code remains identifiable.\n\n'
} > "$INDEX_FILE"

while IFS=$'\t' read -r module version module_dir; do
  [ -n "$module" ] || continue
  if [ -z "$module_dir" ] || [ ! -d "$module_dir" ]; then
    printf 'dependency directory is unavailable for %s %s\n' "$module" "$version" >&2
    exit 1
  fi

  slug=$(printf '%s@%s' "$module" "$version" |
    sed 's#[/@:]#__#g; s#[^A-Za-z0-9._+-]#_#g')
  destination="$LICENSE_DIR/$slug"
  if [ -e "$destination" ]; then
    printf 'dependency license destination collision: %s\n' "$destination" >&2
    exit 1
  fi
  mkdir -p "$destination"

  printf -- '- %s %s\n' "$module" "$version" >> "$INDEX_FILE"
  found=0
  while IFS= read -r source; do
    relative=${source#"$module_dir"/}
    if [ "$relative" = "$source" ] || [ -z "$relative" ]; then
      printf 'could not derive dependency-relative license path: %s\n' "$source" >&2
      exit 1
    fi
    install_file "$source" "$destination/$relative"
    printf '  - third-party-licenses/%s/%s\n' "$slug" "$relative" >> "$INDEX_FILE"
    found=1
  done < <(
    find "$module_dir" -type f \
      \( -iname 'LICENSE*' -o -iname '*LICENSE' \
      -o -iname 'COPYING*' -o -iname 'NOTICE*' -o -iname 'PATENTS*' \) \
      -print | LC_ALL=C sort
  )

  if [ "$found" -ne 1 ]; then
    printf 'no license, notice, or patent file found for %s %s\n' "$module" "$version" >&2
    exit 1
  fi
done < <(
  go list -deps \
    -f '{{with .Module}}{{if not .Main}}{{printf "%s\t%s\t%s" .Path .Version .Dir}}{{end}}{{end}}' \
    ./cmd/koru | LC_ALL=C sort -u
)

go_root=$(go env GOROOT)
go_version=$(go env GOVERSION)
go_license_root=
for candidate in \
  "${KORU_GO_LICENSE_DIR:-}" \
  "$go_root" \
  /usr/share/licenses/golang; do
  [ -n "$candidate" ] || continue
  if [ -f "$candidate/LICENSE" ] && [ -f "$candidate/PATENTS" ]; then
    go_license_root=$candidate
    break
  fi
done
if [ -z "$go_license_root" ]; then
  printf 'Go toolchain LICENSE and PATENTS were not found; set KORU_GO_LICENSE_DIR\n' >&2
  exit 1
fi

go_slug=$(printf 'go-toolchain-%s' "$go_version" |
  sed 's#[^A-Za-z0-9._+-]#_#g')
install_file "$go_license_root/LICENSE" "$LICENSE_DIR/$go_slug/LICENSE"
install_file "$go_license_root/PATENTS" "$LICENSE_DIR/$go_slug/PATENTS"
{
  printf -- '- Go toolchain %s\n' "$go_version"
  printf '  - third-party-licenses/%s/LICENSE\n' "$go_slug"
  printf '  - third-party-licenses/%s/PATENTS\n' "$go_slug"
} >> "$INDEX_FILE"
