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

## Still Open

- Should export overwrite existing files, fail, or auto-generate a new filename?
- Should physical blob deletion happen immediately when the last document is
  deleted, or through a later garbage-collection job?
- Which mime types should be compressed by default?
- If compression makes a stored blob larger, should Koru keep the uncompressed
  bytes instead?
- Should OCR run synchronously for small files or always through the jobs table?
- Should OCR text be stored as a derived blob before indexing?
- How much metadata/search data is acceptable in plaintext if vault mode is
  added later?
- What should the first desktop shell be: Wails, Tauri, or a small local HTTP
  bridge plus web UI?

## Current Bias

Keep the core boring and recoverable:

- write bytes first
- write metadata after the blob exists
- treat OCR/search/thumbnail data as rebuildable
- prefer explicit errors to silent overwrite
- add background workers only after the synchronous import/export loop is solid
