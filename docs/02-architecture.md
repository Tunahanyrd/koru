# Architecture

## High-Level Components

```text
Desktop shell
  React UI
  Local HTTP/RPC bridge

Go binary
  app wiring
  document service
  blob store
  SQLite metadata database
  FTS search index
  background job runner
  OCR adapter
  thumbnail adapter
```

## Data Directory

```text
data/
  docstore.db
  blobs/
    ab/
      cd/
        <sha256>.blob
  derived/
    ocr/
    thumbnails/
  tmp/
  backups/
```

## Source Of Truth

- Original document bytes are the source of truth.
- SQLite metadata describes those bytes.
- OCR text, thumbnails, and search indexes are derived data.
- Derived data may be deleted and regenerated.

## Import Flow

1. Copy input into a temp file.
2. Stream the temp file through SHA-256.
3. Detect mime type.
4. Decide whether to compress.
5. Write the stored blob to a temp path.
6. Hash the stored bytes.
7. Atomically rename the blob into the content-addressed path.
8. Insert or reuse the blob row.
9. Insert the document row.
10. Enqueue OCR and thumbnail jobs.

## Crash Safety Rule

The database should never point at a blob path that has not been fully written.
Blob writes use temp files and atomic rename. Database changes happen after the
final blob exists.

## Search

SQLite FTS5 indexes:

- document title
- original filename
- tags
- folder path
- extracted text
- OCR text

The FTS index is derived data and can be rebuilt from document metadata plus OCR
text blobs.

