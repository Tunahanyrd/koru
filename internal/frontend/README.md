# Koru Desktop Frontend

This package is the Gio desktop-first frontend for Koru v1.0.0.

Rules:

- Load real SQLite/filesystem state through `LoadSnapshot`.
- Keep `internal/app` as a thin CLI wrapper.
- Keep rendering separate from data access.
- Do not add mock documents, fake counts, placeholder actions, or controls that do not call real backend behavior.

Current scope:

- `koru desktop` and `koru gio` launch the Gio window.
- Snapshot loading covers active documents, trash, tags, graph, jobs, backups, settings, and quick doctor status.
- The main view renders a sectioned navigation rail, searchable board canvas, document cards, graph edges, and a selected-document inspector.
- Document, trash, backup/restore, status, and settings workflows call real backend actions.
- File import supports native Gio explorer selection, command paths, and desktop drag-and-drop.
- First-run and filtered-empty states explain the next action without creating sample data.
- The inspector appears beside the board at wide desktop widths and yields the space at compact widths.
- The v1 interface is English-only. Legacy `language` preference fields are ignored and are not written back.
- The desktop Doctor control runs a quick, report-only scan. Repair hints point to explicit CLI commands; the desktop does not apply repairs.

Visual and accessibility contract:

- The v1 shell uses the dark Koru palette from `styles.go`; text and primary-action color pairs are covered by contrast tests.
- Custom buttons expose button semantics, visibly distinguish hover/pressed/disabled states, and use a high-contrast keyboard focus ring.
- Navigation groups are Library, Workspace, and Koru. Keep destinations in exactly one group.
- `desktopVersion` is surfaced in the sidebar, status bar, and About view and must match the desktop release line.
