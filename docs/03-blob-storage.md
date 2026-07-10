# Blob Storage Design

## Decision

Store original document bytes outside SQLite in a content-addressed filesystem
layout. SQLite stores metadata, hashes, paths, job state, and search indexes.

This keeps the system easy to inspect, backup, and recover.

## Identity And Hashes

Koru stores two hashes:

```text
source_sha256 = sha256(original bytes)
stored_sha256 = sha256(stored blob bytes)
```

`source_sha256` is the logical identity of a blob. It deduplicates repeated
imports.

`stored_sha256` verifies the actual file under `blobs/`. For compressed blobs,
this is the hash of compressed bytes.

## Layout

```text
blobs/ab/cd/abcdef...blob
```

The first two and next two hex characters of `source_sha256` create directory
fanout.

## Store Pipeline

Current implemented pipeline:

```text
source reader
-> tee source_sha256
-> optional zstd encoder chosen by compression policy
-> temp file + tee stored_sha256
-> fsync + close
-> atomic rename
```

Supported storage compression modes:

- `auto`
- `none`
- `zstd`

Encryption is represented in metadata but unsupported in the storage pipeline.

## Extract Pipeline

Current implemented pipeline:

```text
stored file
-> tee stored_sha256
-> optional zstd decoder
-> destination writer
-> stored hash check
-> source hash check
```

This verifies that the stored blob file has not changed unexpectedly and that
the restored original bytes still match the source hash recorded at import time.
The zstd decoder uses explicit memory and window limits so a stored frame cannot
request an unbounded decoder allocation.

## Compression Policy

CLI import defaults to `auto`.

Current policy:

- compress text-like files by default
- skip already-compressed formats by default

Likely compressible:

- `text/plain`
- `text/markdown`
- `text/csv`
- `application/json`
- `application/xml`
- OCR text
- extracted plain text

Likely skip:

- PDF
- JPEG/PNG/WebP
- MP4/MOV
- ZIP/7z/gzip
- DOCX/XLSX/PPTX

## Chunking

Do not chunk blobs in the first version.

Whole-file blobs are simpler and enough for a local personal document store.
Chunking can come later if resumable import, block-level deduplication, or very
large files become real needs.

## Deletes

Document deletion should first soft-delete the document row.

Physical blob deletion should happen only when no active document references the
blob. This is best handled through a later cleanup or doctor workflow so failed
filesystem deletes do not corrupt metadata.
