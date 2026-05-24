# Koru

Koru is a small local-first personal document store.

It keeps original document bytes in a filesystem-backed blob store and keeps
metadata in SQLite. The first goal is reliability: import a file, store it once,
find it again, and export it back without depending on a cloud service.

The current product direction is a tag-driven, searchable document archive
rather than a folder-heavy file manager. The CLI is the working surface today;
desktop UI, boards, thumbnails, and sharing workflows are planned on top of the
same local storage core.

## Current Status

Koru is currently at `v0.4`: reliability tools are wired into the CLI.

The core loop is implemented:

- `koru import <path>` stores a document.
- `koru list` shows imported documents.
- `koru search <query>` searches indexed document metadata and text-like file
  contents.
- `koru export <document-id> [out-dir]` restores a document.
- `koru delete <document-id>` soft-deletes a document.
- `koru restore <document-id>` restores a soft-deleted document.
- Blobs are content-addressed by SHA-256 of the original bytes.
- Stored blob bytes are hashed separately.
- Export verifies both stored bytes and restored original bytes.
- Export refuses to overwrite existing files unless `--overwrite` is passed.
- Automatic MIME-aware compression is supported, with explicit `none` and
  `zstd` modes available.
- Duplicate imports share one physical blob but create separate document records.
- Duplicate display names become `name.ext`, `name (1).ext`, `name (2).ext`.
- Plain text-like files are indexed during import.
- SQLite FTS5 backs document search.
- PDF/text/image OCR extraction code exists, with PDFium and Tesseract support.
- Tags can be added, removed, listed, filtered, and searched after tag changes.
- OCR jobs run through the background worker and store derived OCR text.
- `koru doctor` checks local storage health and can repair explicit safe cases.
- `koru backup create` and `koru backup restore` support local recovery flows.

Some pieces are intentionally still early:

- `serve`, boards, thumbnails, and desktop UI are not wired yet.
- Encryption is modeled in metadata but not implemented.

## Quick Start

```bash
go build -o ./bin/koru ./cmd/koru

./bin/koru import ./README.md
./bin/koru list
./bin/koru search README
./bin/koru search -limit 10 reliability
./bin/koru export 1 ./out
./bin/koru export 1 ./out --overwrite
./bin/koru delete 1
./bin/koru list --trash
./bin/koru restore 1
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
koru search -data-dir ~/.local/share/koru contract
koru export -data-dir ~/.local/share/koru 1 ./out
koru delete -data-dir ~/.local/share/koru 1
```

## Commands

```text
koru import [flags] <path>
koru list [flags]
koru search [flags] <query>
koru export [flags] <document-id> [out-dir]
koru delete [flags] <document-id>
koru restore [flags] <document-id>
koru tag add [flags] <document-id> <tag>
koru tag remove [flags] <document-id> <tag>
koru tag list [flags] <document-id>
koru ocr [flags] <pdf>
koru work [flags]
koru doctor
koru backup create <path>
koru backup restore <backup-path> <target-data-dir>
koru graph --json
koru serve
```

Currently implemented:

```text
koru import
koru list
koru search
koru export
koru delete
koru restore
koru tag add
koru tag remove
koru tag list
koru ocr
koru doctor
koru backup create
koru backup restore
koru work
koru graph
```

Not wired yet:

```text
koru serve
```

Useful flags:

```text
koru import --compression auto|none|zstd --compression-level 3 <path>
koru list --limit 50 --offset 0
koru list --trash
koru list --all
koru list --tag okul
koru search -limit 20 <query>
koru export <document-id> [out-dir] --overwrite
koru ocr --lang tur+eng --max-pages 1 --otsu <pdf>
koru doctor --full --repair-derived --prune-orphans
koru backup create ./backup.tar.gz --mode archive
koru backup restore ./backup.tar.gz ./restored-data
koru graph --json
```

## Search

Search uses SQLite FTS5.

The first version indexes document metadata and plain text-like file contents
during import. This means files such as Markdown, plain text, JSON, XML, YAML,
and TOML can be searched by their contents immediately after import.

PDF and image OCR search will come later through derived data and background job
processing.

Examples:

```bash
koru search invoice
koru search -limit 5 contract
koru search "README (1)"
```

Empty searches and no-result searches exit successfully.

## Trash

Delete is currently a soft delete.

```bash
koru delete 12
koru list --trash
koru restore 12
koru list --all
```

Soft-deleted documents are hidden from the default list. The blob file is not
physically removed by delete, because duplicate document records can share one
physical blob. A later doctor/cleanup workflow should handle safe pruning.

## Design Shape

Koru separates physical bytes from user-facing documents:

```text
blobs
  one row per unique original byte stream

documents
  one row per imported user-visible document
```

Importing the same file twice creates two document rows that point at the same
blob:

```text
documents:
  README.md      -> blob_id 1
  README (1).md  -> blob_id 1

blobs:
  id 1 -> compressed content-addressed bytes
```

The original document bytes are the source of truth. SQLite stores metadata,
paths, hashes, and indexes. OCR text, thumbnails, previews, search rows, and job
state are derived or operational data.

If a document is edited later, it should point at a new blob instead of mutating
the old one.

## Integrity Model

Koru stores two hashes for each blob:

```text
source_sha256 = sha256(original bytes)
stored_sha256 = sha256(stored blob bytes)
```

`source_sha256` identifies the original byte stream and is used for
deduplication.

`stored_sha256` verifies the stored blob file under `.koru/blobs`.

On export, Koru verifies both:

- the stored blob bytes still match `stored_sha256`
- the restored original bytes still match `source_sha256`

If verification fails, export removes the partial output file and returns an
error.

## Repository Layout

```text
cmd/koru/           binary entrypoint
internal/app/       CLI command wiring
internal/blob/      content-addressed blob storage and extraction
internal/document/  document domain model and import/export service
internal/job/       background job model
internal/search/    SQLite FTS5 index
internal/ocr/       PDFium/Tesseract OCR pipeline
internal/store/     SQLite connection, schema, and persistence packages
docs/               product and technical design notes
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
