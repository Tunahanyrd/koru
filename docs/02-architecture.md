# Architecture

## Current Components

```text
cmd/koru
  process entrypoint

internal/app
  CLI command wiring, including desktop launch wiring

internal/document
  import/export, soft delete/restore, tags, derived data references,
  graph DTOs, and document domain types

internal/blob
  filesystem blob storage, zstd compression, extraction, path layout,
  and hash checks

internal/store
  SQLite open/init, schema, settings, timestamp encoding, and persistence
  package root

internal/store/documents
  document repository, derived blob metadata, document graph queries,
  and index rebuild helpers

internal/store/tags
  tag repository

internal/store/jobs
  background job repository

internal/search
  SQLite FTS5 index boundary

internal/ocr
  PDF text extraction, PDFium rendering, Otsu preprocessing, and
  Tesseract adapter

internal/job
  background worker loop for queued OCR jobs

internal/frontend
  Gio desktop frontend, snapshot loading, action controller, board canvas,
  dialogs, drag-and-drop import, and desktop preferences

assets/brand
  transparent-background vector logo assets used by the desktop shell and
  portfolio materials

internal/doctor
  storage diagnostics, derived-data checks, orphan reporting, and
  explicit repair actions

internal/backup
  local backup creation and restore flows

third_party/gio
  local Gio fork used to support external desktop drag-and-drop routing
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
  derived/
    ocr/
      ab/
        cd/
          <ocr_text_sha256>.blob
  tmp/
```

Optional data areas:

```text
backups/
  workspace backup archives created by the desktop UI

future derived data:
  thumbnails/
  previews/
```

## Source Of Truth

- Original document bytes are the source of truth.
- The blob file is the stored representation of those bytes.
- SQLite metadata describes blobs, documents, tags, jobs, derived blobs, graph
  links, and board positions.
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
   - attach any provided tag IDs
11. If the imported file is a PDF or image, mark the document as `processing`
    and queue an OCR job.
12. Otherwise, index document metadata and text-like file contents in
    `document_fts`.

OCR is asynchronous for PDF and image imports. The import command creates a
queued OCR job, and `koru work` processes that job later.

Known gap: OCR job creation currently happens after the document import
transaction. If job creation fails, the document row may already exist while the
caller receives an import error.

## OCR And Job Flow

1. `koru import` creates a queued OCR job for PDF and image documents.
2. `koru work` starts one or more worker goroutines based on the
   `active_workers` setting.
3. A worker acquires the next queued OCR job.
4. The original document is extracted from blob storage into a temporary file.
5. The OCR service extracts text with PDFium/Tesseract.
6. OCR text is compressed and stored under `derived/ocr/`.
7. Derived blob metadata is saved in SQLite.
8. The FTS index is updated with OCR text and current tags.
9. The job is marked `done` and the document status becomes `ready`.

Failed OCR jobs are retried up to three attempts. During retries, the document
stays in `processing`; after the final failure, the job becomes `failed` and the
document status becomes `failed`.

## Export Flow

1. Load the document and stored blob metadata from SQLite.
2. Open the stored blob file by relative path.
3. Hash stored bytes while reading.
4. Decompress if needed.
5. Write original bytes to a new destination file, or to a sibling staging file
   when `--overwrite` is enabled.
6. Compare the computed stored hash to `stored_sha256`.
7. Verify the restored original bytes against `source_sha256`.
8. Sync and close verified output.
9. With `--overwrite`, atomically replace the destination with the staged file.
10. Remove the partial or staged export file if any earlier step fails.

Export refuses to overwrite an existing destination file unless the caller
passes `--overwrite`. Export also rejects stored display names that are not a
single safe filename.

## Delete And Restore

Deletion is currently soft delete:

1. `koru delete <document-id>` sets `deleted_at`.
2. Default `koru list` hides deleted documents.
3. `koru list --trash` shows only deleted documents.
4. `koru list --all` includes both active and deleted documents.
5. `koru restore <document-id>` clears `deleted_at`.
6. Normal FTS search excludes deleted documents.

Blob files are not removed during soft delete because several document records
can point to the same physical blob. Physical cleanup is handled by explicit
health-check repair modes, especially `koru doctor --prune-orphans`.

## Tags

The schema and document domain include tags:

```text
tags
document_tags
```

The CLI can add, remove, and list document tags. List can filter by tag, and
tag changes update the FTS tag column for already-indexed documents.

## Graph And Boards

Koru models document relationships and board positions in SQLite:

```text
document_links
board_nodes
```

Current graph output can include document nodes, board positions, tags, explicit
links, and implicit shared-tag edges. The Gio desktop board uses this data for
canvas cards, persisted positions, and edge rendering.

## Doctor And Repair

`koru doctor` is the storage health check. It can verify metadata consistency,
file presence, file sizes, stored hashes during full scans, orphan files,
derived data, and stuck jobs.

Repair actions are explicit:

```bash
koru doctor --repair-derived
koru doctor --prune-orphans
koru doctor --rebuild-search
```

## Backup And Restore

`koru backup create` snapshots SQLite with `VACUUM INTO`, writes a backup
manifest, and includes stored blob and derived-data files. `koru backup restore`
restores into a temporary directory first, validates the restored data, and then
moves it into the target data directory.

Backup creation rejects destinations that resolve onto protected live database,
blob, or derived-data paths.

## Database Rules

- `blobs.source_sha256` is unique.
- `documents.blob_id` points to `blobs.id`.
- `documents.display_name` is unique among active documents.
- `document_fts.rowid` must equal `documents.id`.
- `document_tags` uses `(document_id, tag_id)` as its primary key.
- `derived_blobs` is unique by `(document_id, kind)`.
- Time values are stored as RFC3339Nano text.
- Legacy Go time strings are still parsed for old local smoke databases.

## Crash Safety Rule

The database should not point at a blob path that has not been fully written.
Blob writes use temp files and atomic rename. Database changes happen after the
final blob exists.

Known gaps:

- If the blob write succeeds and the DB transaction fails, an orphan blob file
  may remain. `koru doctor` can detect it and can optionally prune it later.
- If document import succeeds but OCR job creation fails, the document row may
  remain without a queued OCR job. This should be tightened if OCR queuing needs
  to be part of the same atomic import unit.
- The backup archive currently includes blob and derived directories rather than
  only files referenced by the database snapshot.
- External desktop drag-and-drop is implemented in a local Gio fork. This is
  acceptable for the current app, but it should be documented clearly if the
  project is packaged or upstreamed later.
- Brand rendering uses a Go vector path derived from the source logo. The SVG
  asset remains in `assets/brand/` as the editable/exportable reference.

## Package Boundaries

- `blob` knows byte storage, compression, paths, and stored object extraction.
- `document` knows user-facing document behavior.
- `store` knows SQLite open/init, schema, settings, and timestamp encoding.
- `store/documents` knows document persistence and index rebuild hydration.
- `store/tags` knows tag persistence.
- `store/jobs` knows job persistence.
- `search` knows FTS indexing/search, not document import.
- `ocr` knows extraction engines, not storage policy.
- `job` knows background job execution, not CLI parsing.
- `frontend` knows Gio rendering and desktop interaction, but delegates storage
  mutations to the action controller and existing services.
- `doctor` knows diagnostics and explicit repair actions.
- `backup` knows backup and restore workflows.
- `app` wires concrete implementations together.
