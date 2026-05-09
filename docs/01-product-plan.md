# Product Plan

## Core Idea

Koru is a local-first personal document vault for people who want searchable
documents without running a heavy self-hosted DMS or sending everything to a
cloud drive.

The app should feel boring in the best way: fast startup, simple import, obvious
storage location, reliable export, and understandable failure modes.

## Target User

- Keeps invoices, contracts, certificates, scans, notes, and personal records
- Wants OCR/search without a cloud dependency
- Is comfortable installing a desktop app
- Cares about recoverability more than collaboration features

## Product Boundary

Koru is not trying to replace Dropbox, Google Drive, or Paperless-ngx. It is a
smaller local document inbox and archive with strong search, predictable
storage, and easy recovery.

## Current Useful Core

The current implementation proves the storage loop:

1. Import a local file.
2. Hash the original bytes.
3. Compress and store the blob in a content-addressed path.
4. Insert or reuse the blob row.
5. Insert a document row.
6. Resolve duplicate display names.
7. Export the document back through the stored blob.
8. Verify the stored blob hash during extraction.

## Duplicate Import Behavior

If the same file is imported twice, Koru stores the bytes once and creates a new
document record.

Example:

```text
documents:
  README copy.md      -> blob_id 1
  README copy (1).md  -> blob_id 1
  README copy (2).md  -> blob_id 1

blobs:
  id 1 -> compressed content-addressed bytes
```

This keeps user-visible behavior familiar while keeping storage deduplicated.

## First Desktop Version

The first desktop build should expose:

- drag-and-drop import
- document list
- folder tree
- tags
- search box
- preview/OCR status
- export/open-in-folder action
- health check status

It should not feel like a cloud app running locally. The user should be able to
see and backup the data directory directly.

## Non-Goals For The First Version

- Cloud sync
- Multi-device conflict resolution
- Multi-user permissions
- LDAP/OIDC
- Workflow automation
- Public sharing links
- Mobile apps
- Fully encrypted searchable index
