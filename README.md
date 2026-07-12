<p align="center">
  <img src="assets/brand/koru-app-icon.svg" alt="Koru app icon" width="132" height="132">
</p>

<h1 align="center">Koru</h1>

<p align="center">
  <strong>A desktop-first, local-first board for the documents that matter.</strong><br>
  Import files, find text and OCR results, connect related records visually,<br>
  and keep the original bytes under your control.
</p>

<p align="center">
  <a href="https://github.com/Tunahanyrd/koru/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/Tunahanyrd/koru/actions/workflows/ci.yml/badge.svg"></a>
  <a href="#desktop-release-candidate"><img alt="Desktop release candidate" src="https://img.shields.io/badge/desktop-Linux_%7C_Windows_%7C_macOS_RC-596b75"></a>
  <a href="https://go.dev/"><img alt="Built with Go" src="https://img.shields.io/badge/built_with-Go-00ADD8?logo=go&amp;logoColor=white"></a>
</p>

<p align="center">
  <a href="RELEASE_NOTES.md">v1 release-candidate notes</a> ·
  <a href="https://github.com/Tunahanyrd/koru/issues">Report an issue</a>
</p>

---

Koru is a native Gio workspace for invoices, contracts, certificates, scans,
notes, and other personal records. The desktop app is the primary interface;
the CLI exposes the same local storage core for scripts and maintenance.

## What the v1 candidate gives you

| | Capability |
| --- | --- |
| **Desktop workspace** | A focused dark shell with grouped navigation, a pannable and zoomable document board, table view, inspector, responsive layouts, and accessible interaction states. |
| **Local search** | SQLite FTS5 over document names, tags, text-like files, PDF text layers, and OCR output. |
| **Recoverable originals** | Content-addressed storage, MIME-aware compression, SHA-256 deduplication, and stored/source hash verification during export. |
| **Everyday workflow** | File picker and drag-and-drop import, open/export actions, tags, soft-delete, Trash restore, backups, status, and settings. |
| **Automation** | CLI commands for import, search, export, tags, graph output, OCR, health checks, backup, and restore. |

Koru has no accounts or cloud dependency. It does **not** provide encryption,
cloud sync, sharing, collaboration, or mobile apps. The library, filenames,
metadata, tags, search index, and OCR text are stored locally in plaintext.

## Desktop release candidate

The v1 desktop bundles are release candidates, not published public binary
releases. Do not rely on a v1.0.0 download URL until that release appears on
the repository's
[Releases page](https://github.com/Tunahanyrd/koru/releases). The remaining
distribution gates are recorded under
[Distribution licensing status](#distribution-licensing-status).

Once a cleared Linux bundle is published, its user-level installer will place
the binary in <code>${XDG_BIN_HOME:-$HOME/.local/bin}</code>, register an XDG
desktop launcher, and install the scalable icon. It does not remove or modify
an existing Koru library. It can then be launched from the application menu or
by running:

~~~bash
koru desktop
~~~

The release workflow is prepared to publish:

- <code>koru-v1.0.0-linux-amd64.tar.gz</code>, with the Linux user installer.
- <code>koru-v1.0.0-windows-amd64.zip</code>, with a console-free desktop
  launcher and a separate CLI binary.
- <code>koru-v1.0.0-macos-arm64.zip</code> and
  <code>koru-v1.0.0-macos-amd64.zip</code>, as portable macOS bundles.

The Linux candidate targets glibc-based distributions on <code>amd64</code> and
requires glibc 2.34 or newer, an X11 or Wayland desktop session, and working
OpenGL/EGL or Vulkan desktop libraries. It is built on Ubuntu 22.04. Windows
and macOS packages are portable archives, not signed installers.

On Windows, extract the archive and double-click <code>koru.exe</code>. It is a
GUI-subsystem launcher, so it opens Koru without flashing a Command Prompt
window. Use <code>koru-cli.exe</code> for terminal commands and diagnostics. On
Linux, the installed application entry has <code>Terminal=false</code>; running
<code>koru</code> without a subcommand also launches the desktop interface.

Tesseract is optional. Install it with the language packs you intend to use for
image OCR:

~~~bash
# Ubuntu / Debian
sudo apt install tesseract-ocr tesseract-ocr-eng tesseract-ocr-tur

# Fedora
sudo dnf install tesseract tesseract-langpack-eng tesseract-langpack-tur
~~~

## Quick start

Drop files onto the desktop window or use the import button. Arrange cards on
the Board, switch between layout modes, search or filter the library, and select
a document to open, export, tag, or move it to Trash.

Koru uses a <code>.koru</code> directory relative to the process working
directory unless you pass <code>--data-dir</code>. A typical library contains:

~~~text
.koru/
  koru.db
  blobs/
  derived/
  tmp/
~~~

Use an explicit location when you want a stable library path:

~~~bash
koru desktop --data-dir "$HOME/Documents/Koru Library"
koru import --data-dir "$HOME/Documents/Koru Library" ./contract.pdf
koru search --data-dir "$HOME/Documents/Koru Library" --limit 10 contract
koru export --data-dir "$HOME/Documents/Koru Library" 1 ./exports
~~~

## CLI

Linux and macOS use <code>koru</code> for CLI commands. The portable Windows
bundle uses <code>koru-cli.exe</code> so the default <code>koru.exe</code> can
remain a console-free desktop launcher.

Common commands:

~~~text
koru version
koru desktop [flags]
koru import [flags] <path>
koru list [flags]
koru search [flags] <query>
koru export [flags] <document-id> [out-dir]
koru delete [flags] <document-id>
koru restore [flags] <document-id>
koru tag add [flags] <document-id> <tag>
koru tag remove [flags] <document-id> <tag>
koru tag list [flags] <document-id>
koru graph [flags]
koru ocr [flags] <pdf>
koru work [flags]
koru doctor [flags]
koru backup create [flags] <path>
koru backup restore [flags] <backup-path> <target-data-dir>
~~~

Examples:

~~~bash
LIBRARY="$HOME/Documents/Koru Library"

koru import --data-dir "$LIBRARY" ./contract.pdf
koru list --data-dir "$LIBRARY"
koru list --data-dir "$LIBRARY" --trash
koru search --data-dir "$LIBRARY" --limit 20 contract
koru tag add --data-dir "$LIBRARY" 1 important
koru export --data-dir "$LIBRARY" 1 ./exports
koru delete --data-dir "$LIBRARY" 1
koru restore --data-dir "$LIBRARY" 1
koru graph --data-dir "$LIBRARY" --json
koru doctor --data-dir "$LIBRARY" --full
koru backup create --data-dir "$LIBRARY" ./koru-backup.tar.gz
~~~

PDF and image imports create background OCR jobs. The desktop starts background
workers with the app. For a headless library, run:

~~~bash
koru work --data-dir "$LIBRARY"
~~~

## Reliability boundary

Koru separates original byte streams from user-facing document records. Equal
imports can share one physical blob while retaining separate names, tags, and
board positions.

Each blob records two hashes:

~~~text
source_sha256 = sha256(original bytes)
stored_sha256 = sha256(stored blob bytes)
~~~

Export verifies both the stored representation and the restored original.
Overwrite export stages and verifies the replacement before publishing it.
Normal search excludes soft-deleted documents. Backup creation rejects targets
that overlap protected live database, blob, or derived-data paths. Stored zstd
extraction uses a bounded decoder to avoid accepting an unbounded memory window.

<code>koru doctor</code> provides explicit quick/full checks and repair modes.
Backup and restore remain local recovery tools; they are not encrypted and
should be protected like the source library.

## Build from source

Install the Go version declared in [go.mod](go.mod). Linux desktop builds need
the Gio X11, Wayland, EGL, Vulkan, and WebP development packages:

~~~bash
# Ubuntu / Debian
sudo apt update
sudo apt install \
  gcc pkg-config \
  libegl1-mesa-dev libgles2-mesa-dev libvulkan-dev \
  libwayland-dev libx11-dev libx11-xcb-dev libxcursor-dev \
  libxfixes-dev libxi-dev libxinerama-dev libxkbcommon-dev \
  libxkbcommon-x11-dev libxrandr-dev libxxf86vm-dev libwebp-dev
~~~

Build and run:

~~~bash
go build -trimpath -o ./bin/koru ./cmd/koru
./bin/koru version
./bin/koru desktop --foreground
~~~

## Tests and quality gates

~~~bash
gofmt -w ./cmd ./internal
go vet ./...
go test ./... -count=1
go test -race ./... -count=1
bash integration/run_all.sh
(cd third_party/gio && go test ./... -count=1)
bash scripts/test-collect-licenses.sh
~~~

CI runs the same Linux build, static checks, repository tests, race detector,
integration suite, and local Gio fork tests.

## Distribution licensing status

Koru source code is licensed under the GNU General Public License, version 3
only (`GPL-3.0-only`); see [LICENSE](LICENSE). The Koru logo, app icon, and
brand artwork—including encoded vector path data embedded in source—are
expressly excluded from that source-code license. They are all rights reserved
by `@btdrws`. Anyone may install, run, back up, and redistribute an unmodified
official Koru distribution with the terms and attribution intact. Standalone
use, modification, rebranding, and incorporation into another project require
prior written permission. A distributed fork must remove the protected assets
and embedded vector coordinates and use its own identity; see
[the brand asset terms](assets/brand/REDISTRIBUTION.md).

The packaging script includes the project license, the separate brand terms,
recursively discovered license/notice/patent files from the Go dependency tree,
and the Go toolchain license and patent grant. Public binary publication remains
blocked until all of the following are supplied and reviewed for the exact
embedded PDFium WebAssembly payload:

- the matching transitive license and notice inventory;
- the exact PDFium source revision, source archive hash, and reproducible build
  provenance bound to the embedded WASM hash; and
- a completed GPL corresponding-source review confirming how recipients obtain
  the complete source needed for the distributed object code.

The manual release workflow verifies a hashed manifest for those inputs. No
placeholder manifest or notice file is treated as release clearance.

## Project layout

~~~text
cmd/koru/           binary entry point
internal/app/       CLI and desktop launch wiring
internal/frontend/  native Gio desktop interface
internal/document/  document domain services
internal/blob/      content-addressed blob storage
internal/store/     SQLite schema and repositories
internal/search/    SQLite FTS5 index
internal/ocr/       PDFium and Tesseract extraction
internal/job/       background OCR workers
internal/doctor/    storage health checks
internal/backup/    local backup and restore
third_party/gio/    local Gio fork for desktop drag-and-drop
packaging/linux/    Linux desktop bundle
assets/brand/       vector brand assets
docs/               product and technical design notes
~~~

The Koru mark is original vector artwork by Instagram
[@btdrws](https://www.instagram.com/btdrws) and is governed by the separate
[brand asset terms](assets/brand/REDISTRIBUTION.md).
