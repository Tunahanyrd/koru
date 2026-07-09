# Koru Gio Frontend Delivery Notes

This file is the current frontend delivery record for the Gio desktop frontend.

## Current Direction

Koru is a local-first document board:

- CLI remains the automation and recovery surface.
- Gio desktop is the primary interactive surface.
- SQLite and the filesystem stay inspectable; no cloud service is required.
- UI screens must use real backend state and real actions.

## Non-Negotiables

- No mock documents.
- No fake counts.
- No placeholder buttons.
- No render-time database calls.
- No action without a real backend call or real state change.
- Every substantial change ends with `gofmt`, `go test ./...`, and `go build`.

## Delivered Frontend Scope

### Desktop Shell

- `koru desktop` and `koru gio` launch the Gio window through
  `internal/app/desktop.go`.
- `internal/frontend` owns the desktop model, rendering, commands, dialogs,
  snapshot loading, and action controller.
- Client-side chrome is available for Wayland sessions, while server
  decorations can still be forced with `KORU_SERVER_DECORATIONS=1`.
- The dark sidebar uses the white vector Koru mark with a transparent
  background. Source artwork is credited to Instagram `@btdrws`.

### Snapshot And Real Data

- Snapshot loading reads active documents, trash, tags, graph, board nodes,
  jobs, backups, runtime settings, OCR previews, search previews, and quick
  doctor status.
- OCR previews come from compressed `derived_blobs` cache data; the frontend
  does not run OCR directly.
- Empty workspaces render intentionally.

### Board

- The board renders document cards on a Gio canvas.
- Cards support deterministic fallback positions and persisted board nodes.
- Mouse click selects cards.
- Mouse drag updates card position in memory and persists on release.
- Wheel pans the board.
- Ctrl+wheel and `+`/`-` zoom.
- Layout modes are implemented: `free`, `auto`, `cluster`, `radial`, and
  `inbox`.
- Edge styles are differentiated by type:
  - manual: red solid
  - shared tag: amber dashed
  - semantic/auto: green dotted
- Dense graphs default to selected-node edges, with a toggle for all edges.

### Documents And Inspector

- Documents page uses a table-like list with real document rows.
- The inspector shows selected-document preview/details without dumping
  excessive raw text by default.
- Document actions are real:
  - import
  - drag-and-drop import
  - open through a temporary exported file
  - export
  - tag add/remove
  - requeue OCR
  - soft-delete

### Trash

- Soft-deleted documents are loaded into `Snapshot.Trash`.
- Trash has a dedicated desktop view.
- Restore moves a trashed document back to active documents.
- Permanent delete is intentionally not exposed yet.

### Backup And Restore

- Backup creation writes timestamped archives under `.koru/backups`.
- Backup deletion is restricted to the workspace backup directory.
- Restore uses the backup service and loads the restored data directory after
  success.
- Restore dialog lists all available backups with scroll support.
- Restore refuses non-empty targets unless called through a force-capable path.

### Status, Settings, And Live Updates

- Status view shows quick doctor health, jobs, and tag filters.
- Settings exposes UI scale, board layout, worker count, doctor concurrency,
  language selection, data directory actions, and storage folders.
- Background OCR/job state is refreshed live.
- Job completion and relevant actions can trigger desktop/toast notifications.

### Native And Platform Integration

- Gio explorer handles file picking where available.
- Command palette path input remains a power-user fallback.
- External drag-and-drop is supported through the local Gio fork in
  `third_party/gio`.
- DnD hover feedback is animated before drop.

## Test Coverage Added Around The Frontend

- Snapshot loading for empty and imported workspaces.
- OCR preview loading from derived cache.
- Trash snapshot separation.
- Command parser and registry help.
- Search/tag filtering.
- Board layout modes.
- Hitbox and drag persistence behavior.
- Edge visibility and styling.
- Dialog/fallback behavior.
- Action controller flows for import/export/open/tag/delete/backup/restore.
- Backup restore into fresh and occupied targets.
- OCR queueing.
- Live update notifications.
- Gio transfer routing in the local Gio fork.

## Portfolio Review Notes

Strong points:

- The project has a clear local-first architecture.
- Storage integrity, backups, trash, doctor checks, and OCR jobs are not UI
  mockups; they are backed by real services.
- The desktop board is custom enough to demonstrate Gio/canvas work.
- Tests cover domain behavior and desktop controller behavior.

Known limits to be honest about:

- Thumbnails/previews are not fully implemented yet.
- Native packaging is not done.
- Encryption is modeled but not implemented.
- The Gio DnD support is carried as a local fork under `third_party/gio`.
- Commit history before this final polish includes a duplicated commit message;
  do not rewrite published history unless explicitly preparing a clean demo
  branch.

Commit hygiene for portfolio review:

- Keep the final demo branch in logical slices: platform fork, desktop
  frontend, OCR polish, docs, and branding.
- Avoid mixing generated binaries or local `.koru` state into commits.
- Prefer a clean follow-up commit for branding/docs polish over rewriting
  already-published history.

## Final Verification Commands

```bash
gofmt -w internal/app internal/frontend internal/store/documents internal/ocr internal/job
GOCACHE=/tmp/koru-go-build-cache GOMODCACHE=/tmp/koru-go-mod-cache go test ./...
GOCACHE=/tmp/koru-go-build-cache GOMODCACHE=/tmp/koru-go-mod-cache go build -o ./bin/koru ./cmd/koru
```
