# Security And Integrity

## Integrity First

The first version should guarantee that stored bytes can be checked.

Health checks should verify:

- every database blob row has a file
- every blob file hash matches `stored_sha256`
- every document references an existing blob
- every derived OCR/thumbnail record is either present or can be regenerated
- orphan files are reported
- stuck jobs are reported

## Doctor

`docstore doctor` is a storage health check.

It should be safe to run at any time and should eventually support repair modes:

```bash
docstore doctor
docstore doctor --repair-derived
docstore doctor --prune-orphans
```

## Encryption

Encryption is not required for the first version.

When added, the storage pipeline should be:

```text
original bytes
-> compression
-> encryption
-> stored blob
```

Compression must happen before encryption because encrypted data is not
compressible in practice.

## Future Vault Mode

Potential choices:

- Argon2id for key derivation
- XChaCha20-Poly1305 or AES-256-GCM for authenticated encryption
- one nonce per blob
- encrypted original blobs
- explicit warning if metadata and search index remain plaintext

Fully encrypted search is out of scope until the core product is reliable.

