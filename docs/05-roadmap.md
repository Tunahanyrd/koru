# Roadmap

Koru is currently in the local storage core phase. The main loop is now solid:
import original bytes, store them once, verify both stored and restored bytes,
and export without silently overwriting user files.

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
- `koru list` with folder-tree output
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

- Include folder path in search output
- Add snippets or highlighted matches
- Search OCR text after OCR jobs are wired
- Add a rebuild-search command or doctor repair mode

## v0.2: Compression Policy

Compression works, but policy is still caller-driven.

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

New Plan:

Koru will move away from filesystem-style folders and toward a tag-driven, board-based organization model.

Documents will be organized through:

- tags
- search
- visual boards
- shared-tag connections
- manual links between documents
- later semantic similarity / kNN clustering

The desktop experience should feel closer to a local-first document investigation board than a folder-based file manager.

Initial direction:

- Add document tags
- Add tag search/filtering
- Add automatic tag suggestions for text-like documents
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

## v0.4.1: Shared-Tag Graph Groundwork

This release makes the backend ready for a frontend canvas where documents that
share tags can automatically connect and cluster near each other. It does not
implement the full desktop board yet; it exposes stable graph data that a
frontend can lay out.

Done:

- Add a document graph domain model:
  - nodes represent documents
  - edges represent derived relationships
  - edge reasons include shared tags
- Add a shared-tag edge query in the store layer
- Return one edge per document pair with at least one shared tag
- Include shared tag names on each edge for frontend inspectors/tooltips
- Keep shared-tag edges derived at query time, not persisted
- Add deterministic ordering for graph nodes and edges
- Add tests for:
  - no tags means no edges
  - one shared tag creates one edge
  - multiple shared tags collapse into one edge with all reasons
  - deleted documents are excluded by default
- Add a small CLI/debug command or internal app surface to inspect graph output
- Defer board positions, manual links, and semantic links to v0.5+

## v0.5: Desktop Experience

The desktop experience should feel closer to a local-first document investigation board than a folder-based file manager. Rather than a boring file grid, it introduces a "Murder Board" style infinite canvas.

- Package a desktop shell (Tauri/Wails or Local Bridge + Webview)
- Infinite Canvas ("Murder Board") interface with dark dots grid
- Interactive document node cards with zoom & pan
- Color-coded connection threads:
  - Red: Manual user-drawn links
  - Yellow: Shared-tag implicit links
  - Green: Semantic similarity AI links
- Drag-and-drop local import directly onto canvas coordinates
- Interactive Tag editor & tag highlights on hover
- Unified document search and canvas filtering
- Export & "reveal-in-file-manager" actions
- OCR queue processing status and repair triggers
- Health check summary dashboard

Canceled:
- Folder tree
- Folder import watcher

See [06-murder-board-design.md](file:///home/tunahan/Projects/docstore/docs/06-murder-board-design.md) for the visual canvas architecture.

## Later

- Local AI Embeddings for semantic relationship calculation (BERT/Sentence-Transformers via ONNX)
- Optional vault mode encryption
- Plaintext metadata warnings for encrypted vaults
- Better OCR preprocessing
- Smart metadata extraction
- External storage adapters
- Multi-profile support
