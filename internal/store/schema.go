package store

const InitialSchema = `
CREATE TABLE IF NOT EXISTS blobs (
    id INTEGER PRIMARY KEY,
    source_sha256 TEXT NOT NULL UNIQUE,
    stored_sha256 TEXT NOT NULL,
    relative_path TEXT NOT NULL UNIQUE,
    original_size INTEGER NOT NULL,
    stored_size INTEGER NOT NULL,
    mime_type TEXT NOT NULL,
    compression TEXT NOT NULL,
    compression_level INTEGER NOT NULL DEFAULT 0,
    encryption TEXT NOT NULL DEFAULT 'none',
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS documents (
    id INTEGER PRIMARY KEY,
    blob_id INTEGER NOT NULL REFERENCES blobs(id),
    title TEXT NOT NULL,
    original_filename TEXT NOT NULL,
    display_name TEXT NOT NULL,
    extension TEXT NOT NULL,
    mime_type TEXT NOT NULL,
    status TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    imported_at TEXT NOT NULL,
    deleted_at TEXT
);

CREATE TABLE IF NOT EXISTS tags (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS document_tags (
    document_id INTEGER NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    tag_id INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (document_id, tag_id)
);

CREATE TABLE IF NOT EXISTS derived_blobs (
    id INTEGER PRIMARY KEY,
    document_id INTEGER NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    relative_path TEXT NOT NULL UNIQUE,
    sha256 TEXT NOT NULL,
    size INTEGER NOT NULL,
    mime_type TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    UNIQUE(document_id, kind)
);

CREATE TABLE IF NOT EXISTS jobs (
    id INTEGER PRIMARY KEY,
    document_id INTEGER NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    status TEXT NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0,
    last_error TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

-- document_fts is a derived search document.
-- Its hidden rowid must always be equal to documents.id.
-- It is not declared with content='documents' because tags and
-- OCR text are assembled from multiple tables and derived blobs.
CREATE VIRTUAL TABLE IF NOT EXISTS document_fts USING fts5(
    title,
    original_filename,
    display_name,
    tags,
    text_content
);

CREATE INDEX IF NOT EXISTS idx_documents_blob_id ON documents(blob_id);
CREATE INDEX IF NOT EXISTS idx_documents_status ON documents(status);
CREATE INDEX IF NOT EXISTS idx_jobs_status_kind ON jobs(status, kind);
CREATE INDEX IF NOT EXISTS idx_derived_blobs_document_id ON derived_blobs(document_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_documents_display_name
    ON documents(display_name)
    WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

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
`
