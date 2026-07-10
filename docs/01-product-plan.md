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

## Current Useful Product

The current implementation proves the full local loop:

1. Import a local file.
2. Hash the original bytes.
3. Compress and store the blob in a content-addressed path.
4. Insert or reuse the blob row.
5. Insert a document row.
6. Resolve duplicate display names.
7. Export the document back through the stored blob.
8. Verify the stored blob hash during extraction.
9. Queue OCR work for PDFs and images.
10. Index text and completed OCR output in SQLite FTS5.
11. Soft-delete and restore documents through the trash view.
12. Back up and restore the local workspace.
13. Inspect storage state through the desktop quick scan or `koru doctor`, and
    run explicit repair modes from the CLI when needed.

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

## Desktop Surface

The Gio desktop build exposes the main user workflows:

- drag-and-drop import
- native file import where Gio explorer is available
- board canvas with document cards, graph edges, zoom, pan, and layout modes
- document table
- trash view and restore action
- tag add/remove dialog
- search box
- preview/OCR status and re-OCR queueing
- export/open actions
- backup and restore panels
- quick, report-only doctor/status panel with CLI repair guidance
- settings for UI scale, layout, workers, storage, and application/runtime info

The v1 desktop interface is English-only. Full localization is deferred until
the interface copy can be translated as a complete, consistent surface.

The desktop UI is still intentionally local-first. The user should be able to
inspect and back up the data directory directly.

## Portfolio Boundary

The project is now suitable to present as a local-first document board with a
real storage engine. The honest portfolio framing is:

- implemented: storage, search, OCR jobs, doctor, backup/restore, Gio desktop
  board, trash, tags, DnD import, and initial vector branding
- partial: visual thumbnails/previews, native packaging, generated app icons,
  and final screenshots
- not implemented: cloud sync, encryption, sharing, mobile apps

## Non-Goals For The First Version

- Cloud sync
- Multi-device conflict resolution
- Multi-user permissions
- LDAP/OIDC
- Workflow automation
- Public sharing links
- Mobile apps
- Fully encrypted searchable index
