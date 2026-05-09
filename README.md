# Docstore

Docstore is a tiny local-first personal document store.

The goal is deliberately small: one desktop app, one local data directory, one
embedded metadata database, and a blob store that keeps documents compressed,
verifiable, and easy to recover.

This is not meant to be a cloud drive, team workspace, or enterprise DMS. It is
closer to a lightweight local Dropbox for documents: import files, organize them,
search them, and trust that the bytes are still there.

## Product Shape

- Desktop app, not a browser-first service
- Single local data directory
- SQLite metadata database
- Filesystem-backed blob storage
- SHA-256 content hashes
- Mime-aware zstd compression
- Folders and tags
- OCR pipeline with Tesseract
- SQLite FTS search over filename, metadata, and OCR text
- Generated thumbnails and previews
- Storage health checks

## Non-Goals For The First Version

- Cloud sync
- Multi-device conflict resolution
- Multi-user permissions
- LDAP/OIDC
- Workflow automation
- Public sharing links
- Mobile apps
- Fully encrypted searchable index

## Planned Commands

The final product should be a desktop app, but the binary can still expose a few
maintenance commands:

```bash
docstore serve
docstore import ./folder
docstore doctor
docstore backup ./backup.zip
```

## Repository Layout

```text
cmd/docstore/        binary entrypoint
internal/app/        application wiring
internal/blob/       content-addressed blob storage
internal/db/         SQLite connection and schema migrations
internal/document/   document domain model and operations
internal/job/        background job queue
internal/search/     FTS indexing/search boundary
internal/ocr/        Tesseract/OCR adapter
internal/thumbnail/  thumbnail/preview generation boundary
internal/security/   hashing and future encryption helpers
web/                 future React desktop UI bundle
docs/                product and technical design notes
```

