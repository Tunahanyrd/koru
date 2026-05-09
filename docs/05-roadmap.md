# Roadmap

## Done: Local Storage Core

- Go module and `koru` CLI entrypoint
- SQLite schema initialization
- Filesystem-backed blob storage
- SHA-256 original byte hashing
- SHA-256 stored byte hashing
- Zstd compression
- Content-addressed blob layout
- Blob extraction with stored hash verification
- Document import service
- Document export service
- Duplicate display-name resolution
- SQLite FTS5 index package
- PDF/Tesseract OCR package
- Avoid overwriting existing files on export
- Add a `list` command for quick inspection with tree view
- Verify `source_sha256` during export

## Next: Polish The Core

- Add a `search` command over `document_fts`
- Add focused repository tests for duplicate names and export metadata
- Make compression mime-aware
- Keep uncompressed bytes when zstd makes output larger

## v0.2: Derived Data And Jobs

- Create OCR jobs during import
- Add a simple worker loop
- Store OCR text as a compressed derived blob
- Index OCR text after extraction
- Track job attempts and failures
- Rebuild the FTS index

## v0.3: Reliability Tools

- Implement `koru doctor`
- Verify DB rows against blob files
- Detect missing blobs
- Detect orphan blob files
- Rebuild derived data
- Prune safe orphans
- Add backup archive command
- Add restore command

## v0.4: Desktop Experience

- Package a desktop shell
- Drag-and-drop import
- Document list
- Folder tree
- Tag editor
- Search UI
- Export/open-in-folder action
- OCR status and retry action
- Preview/thumbnail surface

## Later

- Optional vault mode encryption
- Folder import watcher
- Better OCR preprocessing
- Smart metadata extraction
- External storage adapters
- Multi-profile support
