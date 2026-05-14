# Koru

Koru is a small local-first personal document store.

It keeps original document bytes in a filesystem-backed blob store and keeps
metadata in SQLite. The first goal is reliability: import a file, store it once,
verify the stored bytes, and export it back without depending on a cloud
service.

## Current Status

The core loop works:

- `koru import <path>` stores a document.
- `koru export <document-id> [out-dir]` restores a document.
- `koru list` shows imported documents.
- Blobs are content-addressed by SHA-256 of the original bytes.
- Stored blob bytes are hashed separately.
- Export verifies both stored bytes and restored original bytes.
- Zstd compression is supported.
- Duplicate imports share one blob but create separate document records.
- Duplicate display names become `name.ext`, `name (1).ext`, `name (2).ext`.
- SQLite FTS indexing exists for document search data.
- PDF/text/image OCR extraction code exists, with PDFium and Tesseract support.

Some pieces are intentionally still early:

- `doctor`, `backup`, `serve`, job processing, tags/folders UI, thumbnails, and
  desktop UI are not wired yet.
- Encryption is modeled in metadata but not implemented.
- Compression is currently chosen by the caller; mime-aware compression policy
  is still planned.

## Quick Start

```bash
go build -o ./bin/koru ./cmd/koru

./bin/koru import ./README.md
./bin/koru list
./bin/koru export 1 ./out
./bin/koru export 1 ./out --overwrite
./bin/koru ocr -lang tur+eng -max-pages 1 ./scan.pdf
```

By default Koru writes local data under:

```text
.koru/
  koru.db
  blobs/
  tmp/
```

You can use another data directory:

```bash
koru import -data-dir ~/.local/share/koru ./contract.pdf
koru list -data-dir ~/.local/share/koru
koru export -data-dir ~/.local/share/koru 1 ./out
```

## Commands

```text
koru import [flags] <path>
koru list [flags]
koru export [flags] <document-id> [out-dir]
koru ocr [flags] <pdf>
koru doctor
koru backup <path>
koru serve
```

Only `import`, `list`, `export`, and `ocr` are currently implemented.

Useful flags:

```text
koru list -flat
koru export <document-id> [out-dir] --overwrite
```

## Design Shape

Koru separates physical bytes from user-facing documents:

```text
blobs
  one row per unique original byte stream

documents
  one row per imported user-visible document
```

Importing the same file twice creates two document rows that point at the same
blob. If one document is edited later, it should point at a new blob instead of
mutating the old one.

## Repository Layout

```text
cmd/koru/           binary entrypoint
internal/app/       CLI command wiring
internal/blob/      content-addressed blob storage and extraction
internal/db/        SQLite connection, schema, and repositories
internal/document/  document domain model and import/export service
internal/job/       background job model
internal/search/    SQLite FTS index
internal/ocr/       PDFium/Tesseract OCR pipeline
docs/               product and technical design notes
web/                future desktop UI bundle
```

## Development

```bash
go test ./...
go build -o ./bin/koru ./cmd/koru
```

If the shell cannot write to the default Go build cache, use:

```bash
GOCACHE=/tmp/koru-go-cache go test ./...
```
