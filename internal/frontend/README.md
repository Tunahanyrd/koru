# Koru Gio Frontend

This package is the Gio desktop frontend for Koru.

Rules:

- Load real SQLite/filesystem state through `LoadSnapshot`.
- Keep `internal/app` as a thin CLI wrapper.
- Keep rendering separate from data access.
- Do not add mock documents, fake counts, placeholder actions, or controls that do not call real backend behavior.

Current scope:

- `koru desktop` and `koru gio` launch the Gio window.
- Snapshot loading covers active documents, trash, tags, graph, jobs, backups, settings, and quick doctor status.
- The main view renders a left navigation rail, searchable board canvas, document cards, graph edges, and a selected-document inspector.
- Document, trash, backup/restore, status, and settings workflows call real backend actions.
- File import supports native Gio explorer selection, command paths, and desktop drag-and-drop.
