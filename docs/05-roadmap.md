# Roadmap

Koru has moved past the storage-only phase into a working local desktop app.
The core loop is solid: import original bytes, store them once, verify both
stored and restored bytes, search metadata/text/OCR output, recover through
trash and backup restore, and use the Gio desktop board for daily interaction.

## v0.1: Local Storage Core

Done:

- Go module and `koru` CLI entrypoint
- SQLite schema initialization
- Filesystem-backed blob storage
- Content-addressed blob layout
- SHA-256 hashing for original bytes
- SHA-256 hashing for stored bytes
- Zstd compression
- Duplicate blob deduplication by `source_sha256`
- Duplicate document records for repeated imports
- Duplicate display-name resolution
- Document import service
- Document export service
- Export overwrite protection with explicit `--overwrite`
- Export verification for both `stored_sha256` and `source_sha256`
- Unix-style CLI flag handling after positional args
- `koru list` output for imported documents
- SQLite FTS5 index package
- PDF/Tesseract OCR package
- Focused repository tests for duplicate names
- Focused export tests for overwrite and source-hash behavior
- Clearer user-facing export errors
- README command list and examples for `list` and `--overwrite`
- `koru search` added with `--limit`
- Search results print in the same style as `koru list`
- Plain text-like file contents are indexed during import
Later search polish:

- Add richer snippets or highlighted matches in the desktop UI

## v0.2: Compression Policy

Compression is MIME-aware by default and still allows explicit caller control.

Done:

- Make compression MIME-aware
- Compress text-like inputs by default
- Skip already-compressed formats by default
- Keep uncompressed bytes when zstd makes output larger
- Record the final selected compression mode in blob metadata
## v0.2.5: Trash And Organization Pivot

Done:

- Add `koru delete <document-id>` as soft delete
- Add `koru restore <document-id>`
- Add `koru list --trash`
- Keep restore returning documents to their original folder/state
- Tag schema and domain service groundwork

Canceled:

- Folder-based organization approach
- Add folder creation command
- Add import into folder
- Add move document to folder

Note:

Trash remains a virtual view backed by `deleted_at`, not a real folder row.

Direction:

Koru will move away from filesystem-style folders and toward a tag-driven, board-based organization model.

Documents will be organized through:

- tags
- search
- visual boards
- shared-tag connections
- manual links between documents
- later semantic similarity / kNN clustering

Implemented direction:

- Add document tags
- Add tag search/filtering
- Model boards as visual surfaces containing document cards
- Connect documents that share tags
- Keep Trash as a virtual system view

## v0.2.6: Tags 

Done:

- Tag schema
- Tag domain service
- SQLite tag repository
- Document list tag display
- koru tag add <document-id> <tag>
- koru tag remove <document-id> <tag>
- koru tag list <document-id>
- koru list --tag <tag>
- update search index tags after tag changes

## v0.3: Derived Data And Jobs

Done:

- Create OCR jobs during import instead of synchronous OCR
- Background worker loop with graceful shutdown (`koru work` command)
- Dynamic concurrency worker scaling via `settings` table in SQLite
- Store OCR text as a zstd-compressed derived blob (`derived_blobs` table)
- Index OCR text after extraction in FTS5
- Track job attempts, retry up to 3 times, keep document status as processing during retries
- Rebuild the FTS index from stored metadata and decompressed derived text

## v0.4: Reliability Tools

`koru doctor` should become the safe health check for local storage.

Done:

- Implement `koru doctor`
- Verify every DB blob row has a file
- Verify every blob file hash matches `stored_sha256`
- Verify every document references an existing blob
- Detect orphan blob files
- Detect stuck jobs
- Rebuild derived data
- Rebuild search index
- Prune safe orphans with an explicit flag
- Add backup archive command
- Add restore command

## v0.5: Gio Desktop Experience

Done:

- `koru desktop` and `koru gio` launch the Gio desktop app.
- Real snapshot loading for active documents, trash, tags, graph, jobs,
  backups, settings, OCR previews, search previews, and quick doctor status.
- Board canvas with document cards, selection, pan, zoom, persisted drag
  positions, and layout modes.
- Edge rendering for manual, shared-tag, and semantic/auto relationships.
- Search and tag filtering over board and document views.
- Documents table with real row actions.
- Selected-document inspector with preview/details modes.
- Tag add/remove dialog.
- Soft-delete and dedicated Trash restore view.
- Backup create, restore, and delete workflows.
- Restore dialog with scroll support for many backup archives.
- Settings for UI scale, board layout, graph display, workers, storage, and
  read-only application/runtime information.
- English-only v1 interface; legacy language preference fields are ignored.
- Report-only desktop storage scan with explicit CLI guidance for supported
  repairs.
- Live refresh for OCR/job progress and desktop/toast notifications.
- Gio explorer file selection and command fallback paths.
- External drag-and-drop import through the local Gio fork under
  `third_party/gio`.

Canceled:
- Folder tree
- Folder import watcher

See [06-document-board-design.md](06-document-board-design.md) for the board design
shape.

## v1.0: Desktop-First Release

Planned for the first stable release:

- Refine the Gio interface into a cohesive desktop-first shell with grouped
  navigation, clearer hierarchy, focused empty states, responsive inspector
  placement, visible keyboard focus, and contrast-tested controls.
- Add a desktop launcher icon, About/version presentation, and release build
  metadata.
- Keep v1 interface copy consistently English-only; schedule full localization
  only when every user-facing string can be translated together.
- Publish a reproducible Linux `amd64` bundle with a user-level XDG installer,
  checksum, and GitHub release workflow.
- Make overwrite export stage and verify output before replacing an existing
  destination.
- Reject backup destinations that overlap protected live database, blob, or
  derived-data paths.
- Keep soft-deleted documents out of normal search results.
- Bound zstd decoder memory use while extracting stored blobs.

## Later

- Local AI Embeddings for semantic relationship calculation (BERT/Sentence-Transformers via ONNX)
- Optional vault mode encryption
- Plaintext metadata warnings for encrypted vaults
- Better OCR preprocessing
- Smart metadata extraction
- Windows/macOS packaging and generated platform icon sizes
- Thumbnail and preview generation
- Permanent delete and safe blob garbage collection UX
- External storage adapters
- Multi-profile support
