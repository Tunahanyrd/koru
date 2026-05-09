# Product Plan

## Core Idea

Docstore is a local-first personal document vault for people who want searchable
documents without running a heavy self-hosted DMS or sending everything to a
cloud drive.

The app should feel boring in the best way: fast startup, simple import, obvious
storage location, and reliable export.

## Target User

- Keeps invoices, contracts, certificates, scans, and personal records
- Wants OCR/search without a cloud dependency
- Is comfortable installing a desktop app
- Cares about recoverability more than collaboration features

## First Useful Version

- Import PDF, images, and text-like files
- Preserve the original file bytes
- Store blobs outside SQLite in a content-addressed filesystem layout
- Compress where it actually helps
- Organize by folders and tags
- Search by filename, metadata, and extracted/OCR text
- Show document preview and thumbnail
- Detect duplicate imports and show a small undoable info message
- Provide a health check that verifies stored data

## Duplicate Import Behavior

If the same file is imported twice, Docstore should not store the bytes twice.
It should create a second document record that points to the existing blob.

Example message:

```text
This file already exists. Saved a new document as "contract(1).pdf".
Undo
```

## Desktop Direction

The app should not feel like a web service that happens to run locally. The
initial UI can be React, but it should be packaged as a desktop app so opening
documents does not start with opening Chrome.

## Product Boundaries

Docstore is not trying to replace Dropbox, Google Drive, or Paperless-ngx. It is
smaller: a local document inbox and archive with strong search, predictable
storage, and easy recovery.

