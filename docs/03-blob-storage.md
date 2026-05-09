# Blob Storage Design

## Decision

Store large document bytes in the filesystem, not in SQLite BLOB columns.
SQLite stores metadata, hashes, paths, job state, and search indexes.

This keeps the system easy to inspect, backup, and recover.

## Blob Identity

Blob identity is based on SHA-256 of the original bytes.

```text
source_sha256 = sha256(original bytes)
stored_sha256 = sha256(compressed/encrypted stored bytes)
```

Both are useful:

- `source_sha256` deduplicates imports and verifies exported bytes.
- `stored_sha256` detects corruption in the actual stored blob.

## Layout

```text
blobs/ab/cd/abcdef...blob
```

The first two bytes and next two bytes of the hash create directory fanout.

## Compression

Use zstd where it helps.

Compress by default:

- text/plain
- text/markdown
- text/csv
- application/json
- application/xml
- text/html
- logs
- OCR text
- extracted plain text

Skip by default:

- PDF
- JPEG
- PNG
- WebP
- MP4/MOV
- ZIP/7z/gzip
- DOCX/XLSX/PPTX

If compression makes a blob larger, store the original bytes instead and mark
compression as `none`.

## Chunking

Do not chunk blobs in the first version.

Whole-file blobs are simpler and enough for a local personal DMS. Chunking can
come later if resumable import, block-level deduplication, or very large files
become real needs.

## Deletes

Delete document records first. Delete the underlying blob only when no document
references it.

If physical deletion fails, leave a cleanup job. The health check can detect and
repair orphaned files later.

