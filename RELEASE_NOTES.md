# Koru v1 release candidate — your documents, on your desktop

These notes describe the current v1 desktop candidate. A v1.0.0 tag and public
binary have not been published. The candidate becomes a release only after the
manual release gate passes and the resulting version appears on the repository
[Releases page](https://github.com/Tunahanyrd/koru/releases).

Koru turns the existing local storage core into a polished desktop-first
document workspace. Drop in contracts, invoices, certificates, notes, PDFs, or
scans; search by name, tag, text, or OCR output; arrange records on a visual
board; and export the verified original when you need it.

There is no account and no cloud dependency. Your library remains in a local
directory under your control.

## Candidate highlights

- **A focused native workspace:** grouped navigation, stronger hierarchy,
  movable document cards, pan and zoom, deterministic layouts, a document table,
  and a selected-document inspector.
- **Desktop polish:** clearer first-run and filtered-empty guidance, responsive
  wide/compact layouts, visible keyboard focus, contrast-tested controls, and a
  calmer accent balance.
- **Existing workflows, one shell:** picker and drag-and-drop import, open and
  export, tags, soft-delete and Trash restore, backups, health status, settings,
  OCR progress, and notifications.
- **Local search and OCR:** SQLite FTS5 indexes metadata, tags, text-like files,
  PDF text layers, and Tesseract output.
- **Recoverable originals:** content-addressed storage, MIME-aware compression,
  deduplication, and separate source/stored SHA-256 verification.
- **Desktop delivery foundation:** a launcher icon, About/version information,
  deterministic Linux packaging, checksum, user-level installer, and generated
  dependency license/notices.
- **CLI included:** import, search, export, tags, graph output, OCR, doctor, and
  backup/restore workflows remain scriptable.

## Focused reliability fixes

The candidate deliberately keeps Koru's established backend architecture. It
contains four narrow fixes found during release review:

- <code>export --overwrite</code> stages and verifies output before replacing an
  existing destination.
- Backup creation refuses destinations that overlap protected live database,
  blob, or derived-data paths.
- Normal search excludes soft-deleted documents.
- Stored zstd extraction uses bounded decoder memory and window limits.

## Desktop candidates

The planned prebuilt artifacts are:

- <code>koru-v1.0.0-linux-amd64.tar.gz</code>, with the Linux user installer.
- <code>koru-v1.0.0-windows-amd64.zip</code>, with <code>koru.exe</code> as a
  console-free desktop launcher and <code>koru-cli.exe</code> for terminal use.
- <code>koru-v1.0.0-macos-arm64.zip</code> and
  <code>koru-v1.0.0-macos-amd64.zip</code>, as portable macOS bundles.

The Linux artifact targets glibc-based Linux on <code>amd64</code>. It is built
on Ubuntu 22.04 and requires glibc 2.34 or newer, an X11 or Wayland session,
and working OpenGL/EGL or Vulkan desktop libraries. Windows and macOS artifacts
are portable archives, not signed installers.

On Windows, double-clicking <code>koru.exe</code> launches the desktop directly
without opening a Command Prompt window. On Linux, the installed desktop entry
already uses <code>Terminal=false</code>, and invoking <code>koru</code> without a
subcommand now defaults to the desktop interface.

There is intentionally no v1 download command in these candidate notes. After
publication, obtain the archive and checksum only from the repository Releases
page and verify the checksum before running the included user-level installer.
Uninstalling the application does not remove a Koru library.

Tesseract is optional. Install it with the language packs you intend to use:

~~~bash
# Ubuntu / Debian
sudo apt install tesseract-ocr tesseract-ocr-eng tesseract-ocr-tur

# Fedora
sudo dnf install tesseract tesseract-langpack-eng tesseract-langpack-tur
~~~

## Release clearance still required

The code license and the limited brand grant are recorded. Public binary
publication remains blocked until the exact embedded PDFium WebAssembly payload
has all of the following audited inputs:

- its matching transitive license and notice inventory;
- its exact source revision, source archive hash, and build provenance bound to
  the embedded WASM hash; and
- a completed GPL corresponding-source review confirming how complete source is
  made available with the object code.

The release workflow requires a manifest that cryptographically binds those
documents to the selected <code>go-pdfium</code> module and embedded WASM. Empty
or placeholder notice files do not clear the gate.

## Library and privacy boundaries

Koru retains the existing data-directory behavior: commands use
<code>.koru</code> relative to the process working directory unless
<code>--data-dir</code> is provided. For a stable explicit location:

~~~bash
koru desktop --data-dir "$HOME/Documents/Koru Library"
koru doctor --data-dir "$HOME/Documents/Koru Library" --full
~~~

Koru is local-first, not an encrypted vault. Original blobs, SQLite metadata,
filenames, tags, board state, FTS content, derived OCR text, and backups are
stored locally in plaintext. The candidate does not include encryption, cloud
sync, accounts, sharing, collaboration, telemetry, or mobile apps.

Tesseract is an optional external executable. Generated thumbnails,
manual-link creation, and embedding-based similarity remain future work; the
current semantic edge is a small local title-word overlap heuristic.

See the [changelog](CHANGELOG.md),
[security model](docs/04-security-integrity.md), and
[roadmap](docs/05-roadmap.md).

## Licensing and artwork

Koru source code is licensed under GNU GPL version 3 only. The Koru mark is
original vector artwork by Instagram
[@btdrws](https://www.instagram.com/btdrws) and is not GPL-licensed. The
[brand asset terms](assets/brand/REDISTRIBUTION.md) allow anyone to install,
run, back up, and redistribute an unmodified official Koru distribution with
the terms and attribution intact. They do not permit extracting, modifying,
rebranding, or embedding the artwork in another project; distributed forks
must remove the protected assets and embedded vector coordinates.
