# Security And Integrity

## Integrity First

Koru is currently focused on integrity, not secrecy.

Implemented:

- hash original bytes on import
- hash stored bytes on import
- deduplicate by `source_sha256`
- verify `stored_sha256` while extracting
- store blob and document metadata in SQLite
- use temp files and atomic rename for blob writes
- verify `source_sha256` over restored bytes during export
- refuse export overwrite unless requested

Not implemented yet:

- `koru doctor`
- automatic orphan blob cleanup
- derived blob repair
- encryption

## Doctor

`koru doctor` should become the storage health check.

It should be safe to run at any time and should eventually verify:

- every database blob row has a file
- every blob file hash matches `stored_sha256`
- every document references an existing blob
- every active display name is unique in its folder
- every derived OCR/thumbnail/preview row is present or rebuildable
- orphan files are reported
- stuck jobs are reported

Possible repair modes:

```bash
koru doctor
koru doctor --repair-derived
koru doctor --prune-orphans
koru doctor --rebuild-search
```

## Encryption

Encryption is not implemented in the first version.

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
names, tags, folder paths, timestamps, OCR text, and other sensitive data.

Fully encrypted search is out of scope until the local storage core is reliable.

## Time Encoding

SQLite stores timestamps as `TEXT`.

Koru writes new timestamps as:

```go
time.RFC3339Nano
```

The repository still parses older Go time strings so local smoke-test databases
created before the format change can be exported.
