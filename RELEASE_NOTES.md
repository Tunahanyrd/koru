# Koru v1 desktop release notes

Koru v1 is the desktop-first release line for the local document workspace.

The desktop app is the intended entry point. It gives the existing local
storage/search/OCR core a focused native interface for importing documents,
searching content, arranging records on a board, tagging, exporting originals,
checking library health, and managing Trash.

There is no account and no cloud dependency. Your library remains in a local
directory under your control.

## Highlights

- Native Gio desktop shell with grouped navigation, dark visual system,
  responsive desktop layouts, document board, table view, inspector, settings,
  status, and About/version information.
- Drag-and-drop and file-picker import.
- SQLite FTS5 search over names, tags, text-like files, PDF text layers, and
  OCR output.
- Background OCR workers in the desktop app.
- Content-addressed storage, MIME-aware compression, SHA-256 deduplication, and
  export verification.
- Tags, soft-delete, Trash restore, backup/restore, doctor checks, and CLI
  workflows.
- Linux, Windows, and macOS release packages with checksums.
- Windows desktop launcher split from CLI: `koru.exe` is GUI-subsystem and
  `koru-cli.exe` is for terminal use.

## Windows packaging

Windows packages contain:

- `koru.exe`: desktop launcher, built without a Command Prompt window.
- `koru-cli.exe`: command-line interface for scripts and diagnostics.

Windows packages are currently unsigned. Windows may show an unknown-publisher
or SmartScreen warning on first launch. Verify the published `.sha256` checksum
before running the app. Removing that warning properly requires a paid public
code-signing certificate; self-signed certificates do not solve it for normal
users.

## Distribution notes

Release archives are published on:

https://github.com/Tunahanyrd/koru/releases/latest

Each archive has a `.sha256` checksum. Linux packages include a user-level
installer and uninstaller. Windows and macOS packages are portable archives.

Koru is local-first, not an encrypted vault. Original blobs, SQLite metadata,
filenames, tags, board state, FTS content, derived OCR text, and backups are
stored locally in plaintext.

## Licensing and artwork

Koru source code is GPL-3.0-only. The Koru logo, app icon, and brand artwork are
not GPL-licensed and are covered by separate all-rights-reserved terms. Official
unmodified distributions may include them; forks and other projects must remove
or replace the protected brand assets unless prior written permission is given.

See [assets/brand/REDISTRIBUTION.md](assets/brand/REDISTRIBUTION.md).
