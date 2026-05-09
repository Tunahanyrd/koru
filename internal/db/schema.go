package db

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

CREATE TABLE IF NOT EXISTS folders (
    id INTEGER PRIMARY KEY,
    parent_id INTEGER REFERENCES folders(id),
    name TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS documents (
    id INTEGER PRIMARY KEY,
    blob_id INTEGER NOT NULL REFERENCES blobs(id),
    folder_id INTEGER REFERENCES folders(id),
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
-- It is not declared with content='documents' because tags, folder_path, and
-- OCR text are assembled from multiple tables and derived blobs.
CREATE VIRTUAL TABLE IF NOT EXISTS document_fts USING fts5(
    title,
    original_filename,
    display_name,
    tags,
    folder_path,
    text_content
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_folders_root_name
    ON folders(name)
    WHERE parent_id IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_folders_parent_name
    ON folders(parent_id, name)
    WHERE parent_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_documents_blob_id ON documents(blob_id);
CREATE INDEX IF NOT EXISTS idx_documents_folder_id ON documents(folder_id);
CREATE INDEX IF NOT EXISTS idx_documents_status ON documents(status);
CREATE INDEX IF NOT EXISTS idx_jobs_status_kind ON jobs(status, kind);
CREATE INDEX IF NOT EXISTS idx_derived_blobs_document_id ON derived_blobs(document_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_documents_root_display_name
    ON documents(display_name)
    WHERE folder_id IS NULL AND deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_documents_folder_display_name
    ON documents(folder_id, display_name)
    WHERE folder_id IS NOT NULL AND deleted_at IS NULL;

`
