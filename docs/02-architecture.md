# Architecture

## Current Components

```text
cmd/koru
  process entrypoint

internal/app
  CLI command wiring

internal/document
  import/export, soft delete/restore, tags, and document domain types

internal/blob
  filesystem blob storage, zstd compression, extraction, hash checks

internal/store
  SQLite open/init, schema, and persistence package root

internal/store/documents
  document repository

internal/store/tags
  tag repository

internal/search
  SQLite FTS5 index boundary

internal/ocr
  PDF text extraction, PDFium rendering, Otsu preprocessing, Tesseract adapter

internal/job
  background job model, not yet wired
```

## Data Directory

Default local data directory:

```text
.koru/
  koru.db
  blobs/
    ab/
      cd/
        <source_sha256>.blob
  tmp/
```

Planned derived data directories:

```text
derived/
  ocr/
  thumbnails/
  previews/
backups/
```

## Source Of Truth

- Original document bytes are the source of truth.
- The blob file is the stored representation of those bytes.
- SQLite metadata describes blobs and documents.
- OCR text, thumbnails, previews, search rows, and jobs are derived or
  operational data.

## Import Flow

Current flow:

1. Open input file.
2. Detect MIME type.
3. Stream original bytes through SHA-256.
4. Choose the storage transform, currently `auto`, `none`, or `zstd`.
5. Stream through the selected storage transform.
6. Hash the stored bytes while writing.
7. Write to a temp file.
8. Sync and close the temp file.
9. Rename into `blobs/<2>/<2>/<source_sha256>.blob`.
10. In one SQLite transaction:
   - insert or reuse the blob row by `source_sha256`
   - pick a unique document display name
   - insert the document row
11. Index document metadata and text-like file contents in `document_fts`.

OCR is not part of the default import path yet.

## Export Flow

1. Load the document and stored blob metadata from SQLite.
2. Open the stored blob file by relative path.
3. Hash stored bytes while reading.
4. Decompress if needed.
5. Write original bytes to the destination file.
6. Compare the computed stored hash to `stored_sha256`.
7. Verify the restored original bytes against `source_sha256`.
8. Remove the partial export file if extraction fails.

Export refuses to overwrite an existing destination file unless the caller
passes `--overwrite`.

## Delete And Restore

Deletion is currently soft delete:

1. `koru delete <document-id>` sets `deleted_at`.
2. Default `koru list` hides deleted documents.
3. `koru list --trash` shows only deleted documents.
4. `koru list --all` includes both active and deleted documents.
5. `koru restore <document-id>` clears `deleted_at`.

Blob files are not removed during soft delete. Physical cleanup should be part
of a later doctor/prune workflow, because several document records can point to
the same blob.

## Tags

The schema and document domain include tags:

```text
tags
document_tags
```

The CLI can add, remove, and list document tags. List can filter by tag, and
tag changes update the FTS tag column for already-indexed documents.

## Database Rules

- `blobs.source_sha256` is unique.
- `documents.blob_id` points to `blobs.id`.
- `documents.display_name` is unique among active documents.
- `document_fts.rowid` must equal `documents.id`.
- Time values are stored as RFC3339Nano text.
- Legacy Go time strings are still parsed for old local smoke databases.

## Crash Safety Rule

The database should not point at a blob path that has not been fully written.
Blob writes use temp files and atomic rename. Database changes happen after the
final blob exists.

Known gap: if the blob write succeeds and the DB transaction fails, an orphan
blob file may remain. `koru doctor` should detect and optionally prune it later.

## Package Boundaries

- `blob` knows byte storage, compression, paths, and stored object extraction.
- `document` knows user-facing document behavior.
- `store` knows SQLite open/init, schema, and timestamp encoding.
- `store/documents` knows document persistence.
- `store/tags` knows tag persistence.
- `search` knows FTS indexing/search, not document import.
- `app` wires concrete implementations together.
- `ocr` knows extraction engines, not storage policy.
