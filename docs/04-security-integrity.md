# Security And Integrity

## Integrity First

Koru is currently focused on integrity and recoverability before secrecy.

Implemented:

- hash original bytes on import
- hash stored bytes on import
- deduplicate physical blobs by `source_sha256`
- store blob and document metadata in SQLite
- use temp files, fsync, and atomic rename for blob writes
- verify `stored_sha256` while extracting stored blobs
- verify `source_sha256` over restored original bytes during export
- refuse export overwrite unless `--overwrite` is requested
- stage, sync, and verify overwrite export before atomically replacing an
  existing destination
- reject export display names that could escape the destination directory
- store searchable metadata and text-like file contents in SQLite FTS5
- exclude soft-deleted documents from normal search results
- queue OCR work for PDF and image imports
- store OCR output as compressed derived data
- index OCR output after the worker finishes extraction
- run `koru doctor` health checks for storage, derived data, jobs, and orphan files
- explicitly prune safe orphan files with `koru doctor --prune-orphans`
- queue safe derived-data rebuilds with `koru doctor --repair-derived`
- rebuild the search index with `koru doctor --rebuild-search`
- create and restore local backups with `koru backup`
- reject backup targets that overlap protected live database, blob, or derived
  storage paths
- bound zstd decoder memory and window size during stored-blob extraction

Not implemented yet:

- encryption for stored blobs
- encryption for SQLite metadata, FTS rows, tags, or OCR text
- encrypted search
- automatic background cleanup without an explicit doctor repair flag

Known limitations:

- If a blob write succeeds but the later database transaction fails, an orphan
  blob file may remain. `koru doctor` can report these files and can prune safe
  old orphans only when `--prune-orphans` is passed.
- OCR job creation currently happens after the document import transaction. If
  job creation fails, the caller receives an error after the document row may
  already exist. This should be tightened if OCR queuing becomes part of the
  same atomic import unit.
- Backup currently creates a database snapshot with SQLite `VACUUM INTO` and then
  copies `blobs/` and `derived/`. This is conservative, but the archive is not
  yet limited to only paths referenced by the database snapshot.

## Doctor

`koru doctor` is the storage health check.

Quick scans check metadata, file presence, sizes, orphan files, and stuck jobs.
Full scans additionally hash stored files and compare them with the hashes kept
in SQLite.

It verifies or reports:

- every document references an existing blob row
- every database blob row has a stored file
- every stored blob file has the expected size
- every stored blob file matches `stored_sha256` during full scans
- every derived data row has a stored file
- every derived data file has the expected size
- every derived data file matches its stored hash during full scans
- orphan files under `blobs/` and `derived/`
- stuck jobs

Repair modes are explicit:

```bash
koru doctor
koru doctor --full
koru doctor --repair-derived
koru doctor --prune-orphans
koru doctor --rebuild-search
```

Repair behavior:

- `--repair-derived` queues rebuild work for missing derived OCR data.
- `--prune-orphans` removes only orphan files that are old enough to be
  considered safe to prune.
- `--rebuild-search` rebuilds FTS rows from document metadata and available
  extracted text.

## Backups

`koru backup create` supports archive and local clone modes.

The backup flow snapshots SQLite with `VACUUM INTO`, writes a `manifest.json`,
and includes stored blob and derived-data files. Restore validates that the
backup contains a database file before swapping the restored directory into
place.

Creation refuses destinations that resolve onto protected live database, blob,
or derived-data paths so a backup cannot overwrite its own source storage.

Backup restore is intentionally conservative:

- it refuses to restore into a non-empty target directory unless `--force` is
  passed
- it restores into a temporary directory first
- it swaps the restored directory into place after validation
- archive restore rejects unsafe entry paths before writing files

## Encryption

Encryption is not implemented yet.

When added, the storage pipeline should be:

```text
original bytes
-> compression
-> encryption
-> stored blob
```

Compression must happen before encryption because encrypted data is not
compressible in practice.

Potential choices:

- Argon2id for key derivation
- XChaCha20-Poly1305 or AES-256-GCM for authenticated encryption
- one nonce per blob
- authenticated metadata for blob identity and compression mode

## Plaintext Metadata Warning

Even with encrypted blobs, SQLite metadata and FTS search rows may reveal file
names, tags, timestamps, OCR text, document relationships, board positions, and
other sensitive data.

Fully encrypted metadata and encrypted search are out of scope until the local
storage core is reliable.

## Time Encoding

SQLite stores timestamps as `TEXT`.

Koru writes new timestamps as:

```go
time.RFC3339Nano
```

The repository still parses older Go time strings so local smoke-test databases
created before the format change can be exported.
