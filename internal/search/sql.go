package search

const removeIndexedDocumentSQL = `
DELETE FROM document_fts
WHERE rowid = ?;
`

const insertIndexedDocumentSQL = `
INSERT INTO document_fts (
    rowid,
    title,
    original_filename,
    display_name,
    tags,
    text_content
) VALUES (?, ?, ?, ?, ?, ?);
`

const updateIndexedDocumentTagsSQL = `
UPDATE document_fts
SET tags = ?
WHERE rowid = ?;
`

const searchDocumentIDsSQL = `
SELECT document_fts.rowid
FROM document_fts
JOIN documents ON documents.id = document_fts.rowid
WHERE document_fts MATCH ?
	AND documents.deleted_at IS NULL
ORDER BY rank
LIMIT ?;
`
