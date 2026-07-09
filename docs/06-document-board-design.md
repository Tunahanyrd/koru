# Document Board & Visual Canvas Design

Koru is moving away from the traditional, rigid file explorer grid. The desktop
experience centers around a visual document board where documents live as
interactive nodes and relationships are mapped as explicit or derived edges.

This turns document archiving into an active visual workspace for research, case
management, personal history, or contract tracking.

## Implementation Status

Implemented in the Gio desktop app:

- board canvas with document cards
- pan and zoom
- click selection
- drag to reposition cards
- persisted board positions
- search and tag filtering
- layout modes: free, auto, cluster, radial, inbox
- shared-tag and graph edge rendering
- selected-node edge focus for dense graphs
- drag-and-drop file import
- inspector and document table side views

Still future work:

- generated thumbnails
- manual link creation UI
- semantic embedding pipeline
- group frames
- rich thread inspector
- generated app icon sizes and installer packaging

```mermaid
graph TD
    subgraph "Infinite Canvas (Whiteboard)"
        DocA["[Doc 1] Contract.pdf\n(Active Node)"]
        DocB["[Doc 2] Invoice_May.pdf\n(Active Node)"]
        DocC["[Doc 3] Email_Thread.txt\n(Active Node)"]
        
        %% Edges
        DocA -->|Manual Link - Red Thread| DocC
        DocA -.->|Shared Tag: #work - Yellow Thread| DocB
        DocC == "AI Semantic Similarity - Green Thread" ==> DocB
    end
    
    style DocA fill:#1e1e2e,stroke:#cba6f7,stroke-width:2px,color:#cdd6f4
    style DocB fill:#1e1e2e,stroke:#89b4fa,stroke-width:2px,color:#cdd6f4
    style DocC fill:#1e1e2e,stroke:#a6e3a1,stroke-width:2px,color:#cdd6f4
```

---

## 1. Core Concepts

### The Canvas
- **Large Space**: A zoomable, pannable 2D surface.
- **Visual Grid**: A subtle dot-grid background that keeps empty states
  oriented without looking like a file manager.
- **Physical Drag-and-Drop**: Users can drop local files onto the window to
  import them.

### Document Nodes (Cards)
Every document is represented as a card containing:
- **Header**: File type, title, and key metadata.
- **Body**: Status, tags, size, and preview text where available.
- **Actions**: Open, export, tag, re-OCR, soft-delete, and restore through
  the surrounding UI.

### Relationship Threads (Edges)
Threads visualize the connections between documents. They are color-coded and can be filtered or toggled on/off to reduce clutter:

| Thread Type | Visual Style | Logic / Source | Purpose |
| :--- | :--- | :--- | :--- |
| **Manual Links** | Red solid line | Stored `document_links` | Explicit connections like "this receipt belongs to this contract." |
| **Tag Overlaps** | Amber dashed line | Auto-generated when cards share one or more tags | Grouping related topics naturally without folders. |
| **Semantic Links** | Green dotted line | Future local embeddings / cosine similarity | Discovering hidden connections. |

---

## 2. Canvas Interactions & UX

- **Pinning & Freezing**: By default, new documents land in an "Inbox" or at a clean default coordinate. Users can "pin" cards to fix their position on the canvas or let them float organically.
- **Auto Layouts**: Existing layout modes avoid nondeterministic physics. A
  deterministic similarity layout is preferred over force-directed animation for
  now.
- **Thread Inspector**: Clicking on a thread highlights the relationship details (e.g. "Shares tag #invoice", "Semantic score: 92%").
- **Group Frames**: Draw a boundary box (frame) around a group of cards to name the group (e.g., "Tax Season 2026", "Apartment Search").

---

## 3. Database Schema Evolution

To support manual connections between documents, we will extend the SQLite schema. Tag-based and semantic links can be derived at runtime or stored in operational indices, but manual user links must be permanent.

```sql
-- Represents an explicit user-drawn connection between two documents
CREATE TABLE IF NOT EXISTS document_links (
    id INTEGER PRIMARY KEY,
    source_document_id INTEGER NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    target_document_id INTEGER NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    description TEXT, -- e.g., "receipt for", "replies to"
    created_at TEXT NOT NULL,
    UNIQUE(source_document_id, target_document_id)
);

-- Represents visual spatial positions on a named board canvas
CREATE TABLE IF NOT EXISTS board_nodes (
    board_name TEXT NOT NULL,
    document_id INTEGER NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    x REAL NOT NULL DEFAULT 0.0,
    y REAL NOT NULL DEFAULT 0.0,
    pinned INTEGER NOT NULL DEFAULT 0, -- boolean
    PRIMARY KEY (board_name, document_id)
);
```

---

## 4. Semantic Pipeline (Future AI Connectivity)

Semantic edges will be generated locally to maintain Koru's "local-first" privacy model.

1. **Extraction**: During `v0.3` background job indexing, text content is extracted via Markdown parser or Tesseract OCR.
2. **Embedding**: A local, light-weight embedding model (e.g., a mini BERT or Sentence-Transformers model running via `onnxruntime` or `llama.cpp` local bindings) converts text into a 384-dimension vector.
3. **Similarity**: The database indexes these vectors. A background task calculates the cosine similarity between the new document and existing documents.
4. **Edge Creation**: If similarity is higher than a configurable threshold (e.g., `> 0.82`), a semantic link is created with a score.
