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
SELECT rowid
FROM document_fts
WHERE document_fts MATCH ?
ORDER BY rank
LIMIT ?;
`
