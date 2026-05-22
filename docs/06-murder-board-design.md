# Murder Board & Visual Canvas Design

Koru is moving away from the traditional, rigid file explorer grid. The desktop experience will center around a **"Detective's Murder Board"** or **"Infinite Canvas"** (similar to Apple Freeform or Obsidian Canvas) where documents live as interactive nodes, and relationships are mapped as physical or logical threads.

This turns document archiving into an active visual workspace for research, case management, personal history, or contract tracking.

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
- **Infinite Space**: A zoomable, pannable 2D surface.
- **Visual Grid**: A subtle dark-mode dot-grid or blueprint background that feels tactical and premium.
- **Physical Drag-and-Drop**: Users can drop local files directly onto any coordinates of the canvas to import them.

### Document Nodes (Cards)
Every document is represented as a card containing:
- **Header**: Visual icon showing the file type (PDF, Markdown, Image) and thumbnail preview.
- **Body**: Title, original filename, and date imported.
- **Footer**: Interactive pill-shaped tags. Hovering on a tag highlights all other nodes on the canvas that share it.
- **Actions**: Double-click to open in system viewer, right-click to export, delete (soft-delete), or add a custom tag.

### Relationship Threads (Edges)
Threads visualize the connections between documents. They are color-coded and can be filtered or toggled on/off to reduce clutter:

| Thread Type | Visual Style | Logic / Source | Purpose |
| :--- | :--- | :--- | :--- |
| **Manual Links** | **Red Thread** (Solid line) | Created explicitly by the user (drag link handle from Card A to Card B) | Explicit connections like "this receipt belongs to this contract." |
| **Tag Overlaps** | **Yellow Thread** (Dashed line) | Auto-generated when cards share 1 or more tags | Grouping related topics together naturally without folders. |
| **Semantic Links** | **Green Thread** (Neon pulse line) | Calculated locally via LLM/embeddings (cosine similarity threshold) | Discovering hidden connections (e.g. "these two documents discuss similar topics"). |

---

## 2. Canvas Interactions & UX

- **Pinning & Freezing**: By default, new documents land in an "Inbox" or at a clean default coordinate. Users can "pin" cards to fix their position on the canvas or let them float organically.
- **Force-Directed Layouts**: A toggle to let nodes automatically organize themselves using physics (nodes repel each other, threads pull them together) to discover natural clusters.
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

## 4. Semantic Pipeline (AI Connectivity)

Semantic edges will be generated locally to maintain Koru's "local-first" privacy model.

1. **Extraction**: During `v0.3` background job indexing, text content is extracted via Markdown parser or Tesseract OCR.
2. **Embedding**: A local, light-weight embedding model (e.g., a mini BERT or Sentence-Transformers model running via `onnxruntime` or `llama.cpp` local bindings) converts text into a 384-dimension vector.
3. **Similarity**: The database indexes these vectors. A background task calculates the cosine similarity between the new document and existing documents.
4. **Edge Creation**: If similarity is higher than a configurable threshold (e.g., `> 0.82`), a semantic link is created with a score.
