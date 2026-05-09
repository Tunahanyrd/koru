# Planning Questions

## Product

- Which files are first-class documents: PDF, images, plain text, office files,
  email exports?
- Must every imported document be exportable byte-for-byte in its original form?
- Is the app an archive, an inbox, or a working folder?
- Should folders be the primary organization model, with tags as a second axis?
- What should happen when the same file is imported twice?
- Should the first version be single-user only?
- What maintenance operations must exist even if the main UI is desktop-first?

## Blob Storage

- Should large files live in SQLite BLOB columns or in the filesystem?
- Should blob identity be content-addressed by hash?
- Should duplicate files create duplicate documents but share one stored blob?
- Should blobs be chunked in the first version?
- When a document is deleted, should the underlying blob be removed immediately
  or through garbage collection?
- What derived blobs should exist: OCR text, thumbnails, previews?

## Compression

- Which mime types should be compressed?
- Should already-compressed formats be skipped automatically?
- Should the app keep the original bytes if compression makes the stored blob
  larger?
- Should compression level be global, per import, or hidden?
- Should OCR text always be compressed?

## Integrity

- Which hashes are stored: original bytes, stored bytes, or both?
- Should import verify stored bytes after writing?
- What should the health check verify?
- How should orphan blobs and missing derived files be repaired?

## Security

- Is encryption a first-version requirement or a later vault mode?
- If encryption exists, is metadata/search plaintext acceptable?
- What is the threat model: lost laptop, malicious local user, or cloud backup
  exposure?
- Which key derivation and cipher should be used?

