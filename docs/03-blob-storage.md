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
-> optional zstd encoder
-> temp file + tee stored_sha256
-> fsync + close
-> atomic rename
```

Supported storage compression modes:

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
```

This verifies that the stored blob file has not changed unexpectedly.

Current gap: export does not yet recompute `source_sha256` over the restored
original bytes. It can be added with another hash writer during extraction.

## Compression Policy

The app currently compresses when the caller asks for `zstd`; CLI import defaults
to `zstd`.

Planned policy:

- compress text-like files by default
- skip already-compressed formats by default
- if compression grows the data, store the original bytes as `none`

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
