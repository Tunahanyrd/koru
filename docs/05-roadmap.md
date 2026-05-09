# Roadmap

## v0.1: Local Document Core

- Go binary starts cleanly
- SQLite schema and migrations
- Filesystem blob store
- SHA-256 deduplication
- Mime-aware zstd compression
- Document import
- Folder and tag metadata
- Basic search by filename and metadata
- Duplicate import message

## v0.2: Searchable Documents

- Text extraction
- Tesseract OCR job
- OCR text stored as compressed derived blob
- SQLite FTS5 indexing
- Search highlighting
- Rebuild search index

## v0.3: Desktop Experience

- React UI packaged as desktop app
- Drag-and-drop import
- Folder tree
- Tag editor
- Document preview
- Thumbnail generation
- Import progress

## v0.4: Reliability Tools

- `doctor` health check
- Backup archive
- Restore command
- Orphan cleanup
- Derived data repair

## Later

- Optional vault mode encryption
- Folder import watcher
- Better OCR preprocessing
- Smart metadata extraction
- External storage adapters
- Multi-profile support

