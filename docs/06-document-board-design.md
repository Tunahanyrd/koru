# Document Board Design

The Board is Koru's primary desktop workspace. It gives local records spatial
context without turning the application into a folder tree or pretending that
unimplemented AI relationships exist.

## v1.0.0 implementation status

Available in the Gio desktop app:

- document cards backed by real library state;
- pan, zoom, selection, and drag repositioning;
- persisted positions in `board_nodes`;
- free, auto, cluster, radial, and inbox layouts;
- search and tag filtering;
- implicit shared-tag edges;
- automatic semantic edges from a local title-word overlap heuristic;
- rendering support for stored manual edges;
- selected-node edge focus for dense boards;
- desktop drag-and-drop import;
- document table and selected-document inspector; and
- open, export, tag, re-OCR, soft-delete, and Trash workflows around the board.

Not implemented in v1.0.0:

- visual thumbnail generation;
- an authoring UI for manual links;
- embedding-based similarity generation;
- group frames; and
- a rich relationship/thread inspector.

The renderer can distinguish known edge kinds. The v1 `semantic` edge is a
simple, fully local title-word overlap heuristic; it is not an embedding model
or a claim of meaning-aware search.

## Visual model

```mermaid
graph LR
    Contract["Contract.pdf\n#home"]
    Invoice["Invoice.pdf\n#home #paid"]
    Note["Notes.md\n#research"]

    Contract -.->|shared tag: home| Invoice
```

Cards expose identity and useful state rather than simulated paper previews:

- title and file type;
- processing/ready/failed status;
- tags and size;
- available text preview; and
- actions in the surrounding toolbar, table, and inspector.

Until generated thumbnails ship, metadata and verified extracted text are the
honest preview surface.

## Interaction rules

### Navigation

The desktop navigation has three stable groups:

```text
LIBRARY    Board · Documents · Trash
WORKSPACE  Status · Backups
KORU       Settings · About
```

Each destination appears once. Board and Documents share search and selection;
Trash and destructive actions remain visibly separate.

### Canvas

- Dragging a card changes its stored board position.
- Dragging empty space pans the viewport.
- Zoom controls change the viewport without changing document data.
- Dropping local file paths imports them and shows drop feedback.
- Layout modes are deterministic so the board does not continuously move under
  the user.
- Search and tag filters hide non-matching cards without deleting positions.
- Text search and tag filters operate on the loaded desktop snapshot.

### Empty and loading states

The first-run board explains file picker and drag-and-drop import. Filtered
empty states offer a clear-filter action. Koru does not create sample documents
or fake activity to make these states look populated.

### Selection and actions

Selection is shared by the board, document table, toolbar, and inspector.
Actions must operate on a real selected document and surface failure rather
than silently changing only local UI state.

Delete remains a soft-delete action. Documents can be restored from the
dedicated Trash view; physical cleanup remains an explicit maintenance concern
outside the active Board.

## Relationship types

| Kind | v1 visual treatment | v1 source | Authoring status |
| --- | --- | --- | --- |
| Shared tag | Amber/dashed | Derived from overlapping tags | Automatic |
| Manual | Red/solid | Stored `document_links` row | No desktop authoring UI |
| Semantic | Green/dotted | Local significant title-word overlap | Automatic heuristic |

The distinction between storage and generation is deliberate. Manual rows can
already be represented by the schema and graph DTO, while the future UI must
define labels, direction, duplicate behavior, and deletion. A future
embedding-based mode must be fully local and clearly distinguished from the v1
title heuristic.

## Persisted schema

```sql
CREATE TABLE IF NOT EXISTS document_links (
    id INTEGER PRIMARY KEY,
    source_document_id INTEGER NOT NULL
        REFERENCES documents(id) ON DELETE CASCADE,
    target_document_id INTEGER NOT NULL
        REFERENCES documents(id) ON DELETE CASCADE,
    description TEXT,
    created_at TEXT NOT NULL,
    UNIQUE(source_document_id, target_document_id)
);

CREATE TABLE IF NOT EXISTS board_nodes (
    board_name TEXT NOT NULL,
    document_id INTEGER NOT NULL
        REFERENCES documents(id) ON DELETE CASCADE,
    x REAL NOT NULL DEFAULT 0.0,
    y REAL NOT NULL DEFAULT 0.0,
    pinned INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (board_name, document_id)
);
```

Board positions are metadata. They may move without changing original document
bytes or their blob identity.

## Accessibility and responsive behavior

- Custom controls expose button semantics and enabled/selected state.
- Hover, pressed, disabled, and keyboard-focus states must remain visibly
  distinct.
- Primary-action color pairs are covered by contrast tests.
- The inspector sits beside the board at wide widths and yields space in compact
  layouts.
- UI scale is a user preference and must not alter stored board coordinates.

## Next design work

1. Generate thumbnails as cacheable derived data with invalidation rules.
2. Design manual-link creation and a relationship inspector.
3. Add group frames after their persistence and interaction semantics are clear.
4. Evaluate local embeddings only with an explicit model footprint, rebuild
   policy, privacy boundary, and opt-in control.
