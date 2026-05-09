# Architecture

## Current Components

```text
cmd/koru
  process entrypoint

internal/app
  CLI command wiring

internal/document
  import/export use cases and document domain types

internal/blob
  filesystem blob storage, zstd compression, extraction, hash checks

internal/db
  SQLite open/init, schema, document repository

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
4. Stream through the requested storage transform, currently `none` or `zstd`.
5. Hash the stored bytes while writing.
6. Write to a temp file.
7. Sync and close the temp file.
8. Rename into `blobs/<2>/<2>/<source_sha256>.blob`.
9. In one SQLite transaction:
   - insert or reuse the blob row by `source_sha256`
   - pick a unique document display name
   - insert the document row
10. Index basic document fields in `document_fts`.

OCR is not part of the default import path yet.

## Export Flow

1. Load the document and stored blob metadata from SQLite.
2. Open the stored blob file by relative path.
3. Hash stored bytes while reading.
4. Decompress if needed.
5. Write original bytes to the destination file.
6. Compare the computed stored hash to `stored_sha256`.
7. Remove the partial export file if extraction fails.

Current gap: export does not yet resolve destination filename collisions.

## Database Rules

- `blobs.source_sha256` is unique.
- `documents.blob_id` points to `blobs.id`.
- `documents.display_name` is unique per active folder.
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
- `db` knows SQLite rows and transactions.
- `search` knows FTS indexing/search, not document import.
- `app` wires concrete implementations together.
- `ocr` knows extraction engines, not storage policy.
