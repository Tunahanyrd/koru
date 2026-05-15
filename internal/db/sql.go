package db

const upsertBlobSQL = `
INSERT INTO blobs (
	source_sha256,
	stored_sha256,
	relative_path,
	original_size,
	stored_size,
	mime_type,
	compression,
	compression_level,
	encryption,
	created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(source_sha256) DO UPDATE SET
	stored_sha256 = excluded.stored_sha256,
	relative_path = excluded.relative_path,
	original_size = excluded.original_size,
	stored_size = excluded.stored_size,
	mime_type = excluded.mime_type,
	compression = excluded.compression,
	compression_level = excluded.compression_level,
	encryption = excluded.encryption
RETURNING id;
`

const insertDocumentSQL = `
INSERT INTO documents (
	blob_id,
	folder_id,
	title,
	original_filename,
	display_name,
	extension,
	mime_type,
	status,
	created_at,
	updated_at,
	imported_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;
`

const selectDocumentColumnsSQL = `
id,
blob_id,
folder_id,
title,
original_filename,
display_name,
extension,
mime_type,
status,
created_at,
updated_at,
imported_at,
deleted_at
`

const selectDocumentQualifiedColumnsSQL = `
documents.id,
documents.blob_id,
documents.folder_id,
documents.title,
documents.original_filename,
documents.display_name,
documents.extension,
documents.mime_type,
documents.status,
documents.created_at,
documents.updated_at,
documents.imported_at,
documents.deleted_at
`

const selectDocumentByIDSQL = `
SELECT ` + selectDocumentColumnsSQL + `
FROM documents
WHERE id = ?;
`

const selectDocumentWithStoredObjectSQL = `
SELECT
d.id,
d.blob_id,
d.folder_id,
d.title,
d.original_filename,
d.display_name,
d.extension,
d.mime_type,
d.status,
d.created_at,
d.updated_at,
d.imported_at,
d.deleted_at,
b.relative_path,
b.source_sha256,
b.stored_sha256,
b.stored_size,
b.compression,
b.encryption
FROM documents d
JOIN blobs b ON b.id = d.blob_id
WHERE d.id = ?
AND d.deleted_at IS NULL;
`
const listTrashDocumentsSQL = `
SELECT ` + selectDocumentColumnsSQL + `
FROM documents
WHERE deleted_at IS NOT NULL
ORDER BY imported_at DESC, id DESC
LIMIT ? OFFSET ?;
`

const listDocumentsSQL = `
SELECT ` + selectDocumentColumnsSQL + `
FROM documents
WHERE (? OR deleted_at IS NULL)
ORDER BY imported_at DESC, id DESC
LIMIT ? OFFSET ?;
`

const listDocumentsByFolderSQL = `
SELECT ` + selectDocumentColumnsSQL + `
FROM documents
WHERE folder_id = ?
	AND (? OR deleted_at IS NULL)
ORDER BY imported_at DESC, id DESC
LIMIT ? OFFSET ?;
`

const listDocumentsWithFolderPathsSQL = `
WITH RECURSIVE folder_tree(id, parent_id, path) AS (
	SELECT id, parent_id, name
	FROM folders
	WHERE parent_id IS NULL

	UNION ALL

	SELECT f.id, f.parent_id, folder_tree.path || '/' || f.name
	FROM folders f
	JOIN folder_tree ON f.parent_id = folder_tree.id
)
SELECT
` + selectDocumentQualifiedColumnsSQL + `,
folder_tree.path
FROM documents
LEFT JOIN folder_tree ON folder_tree.id = documents.folder_id
WHERE (? OR documents.deleted_at IS NULL)
ORDER BY documents.imported_at DESC, documents.id DESC
LIMIT ? OFFSET ?;
`

const softDeleteDocumentSQL = `
UPDATE documents
SET deleted_at = ?, updated_at = ?
WHERE id = ? AND deleted_at IS NULL;
`

const restoreDocumentSQL = `
UPDATE documents
SET deleted_at = NULL, updated_at = ?
WHERE id = ? AND deleted_at IS NOT NULL;
`
