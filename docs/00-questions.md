# Design Questions And Answers

This file keeps the product questions close to the decisions made so far.

## Answered

- Original document bytes must be exportable.
- The first useful version is local-first and single-user.
- SQLite stores metadata, not large original file bytes.
- Original blobs live in the filesystem.
- Blob identity is content-addressed with SHA-256 of the original bytes.
- Stored bytes also get a SHA-256 hash.
- Duplicate file imports should share one physical blob.
- Duplicate file imports should still create separate user-visible document
  records.
- Duplicate display names are resolved like an operating system:
  `file.pdf`, `file (1).pdf`, `file (2).pdf`.
- OCR text, thumbnails, previews, and search index rows are derived data.
- Derived data may be regenerated if missing.
- Encryption is not required for the first version.
- Export refuses to overwrite existing files unless `--overwrite` is passed.
- Physical blob deletion is not tied to soft delete; safe cleanup belongs to
  explicit doctor/garbage-collection workflows.
- Compression is MIME-aware and can keep uncompressed bytes when zstd is larger.
- PDF and image OCR runs through the jobs table.
- OCR text is stored as a compressed derived blob before search indexing.
- The first desktop shell is Gio, not Wails/Tauri/webview.
- Trash is a virtual view backed by `deleted_at`.
- Backup restore must target an empty folder unless force is explicitly used.
- The initial portfolio branding package includes a white vector logo with a
  transparent background, credited to Instagram `@btdrws`.

## Still Open

- How much metadata/search data is acceptable in plaintext if vault mode is
  added later?
- What should the packaging target be first: AppImage, Flatpak, distro package,
  or a simple tarball?
- Should permanent delete exist in the desktop UI, and what multi-step
  confirmation should protect it?
- How should generated thumbnails/previews be stored and invalidated?
- How far should the local Gio fork be carried before upstreaming or replacing
  the DnD patch?
- Which logo-derived app icon sizes and screenshots should be generated before
  packaging or publishing a demo release?

## Current Bias

Keep the core boring and recoverable:

- write bytes first
- write metadata after the blob exists
- treat OCR/search/thumbnail data as rebuildable
- prefer explicit errors to silent overwrite
- add background workers only after the synchronous import/export loop is solid
- keep the desktop UI honest: real data only, no placeholder actions
- document the local Gio fork clearly rather than hiding platform workarounds
