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
	title,
	original_filename,
	display_name,
	extension,
	mime_type,
	status,
	created_at,
	updated_at,
	imported_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id;
`

// SELECT
const selectDocumentColumnsSQL = `
id,
blob_id,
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

const selectDocumentByIDSQL = `
SELECT ` + selectDocumentColumnsSQL + `
FROM documents
WHERE id = ?;
`

const selectDocumentWithStoredObjectSQL = `
SELECT
d.id,
d.blob_id,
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

// LIST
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

const listDocumentsByTagSQL = `
SELECT ` + selectDocumentColumnsSQL + `
FROM documents d
JOIN document_tags dt ON dt.document_id = d.id
WHERE dt.tag_id = ?
	AND (? OR d.deleted_at IS NULL)
ORDER BY d.imported_at DESC, d.id DESC
LIMIT ? OFFSET ?;
`

const listDocumentsWithTagsSQL = `
SELECT
	d.id,
	d.blob_id,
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
	COALESCE(
		(SELECT GROUP_CONCAT(t2.name, ', ') FROM (
			SELECT t.name FROM document_tags dt2
			JOIN tags t ON t.id = dt2.tag_id
			WHERE dt2.document_id = d.id
			ORDER BY t.name
		) t2),
	'') AS tag_names
FROM documents d
WHERE (? OR d.deleted_at IS NULL)
ORDER BY d.imported_at DESC, d.id DESC
LIMIT ? OFFSET ?;
`

// DELETE/RESTORE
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

// TAGS
const insertTagSQL = `
INSERT INTO tags (name, created_at)
VALUES (?, ?)
RETURNING id, name, created_at;
`

const selectTagByNameSQL = `
SELECT id, name, created_at
FROM tags
WHERE name = ?;
`

const listTagsSQL = `
SELECT id, name, created_at
FROM tags
ORDER BY name ASC;
`

const insertDocumentTagSQL = `
INSERT OR IGNORE INTO document_tags (document_id, tag_id)
VALUES (?, ?);
`

const deleteDocumentTagSQL = `
DELETE FROM document_tags
WHERE document_id = ? AND tag_id = ?;
`

const listDocumentTagsSQL = `
SELECT t.id, t.name, t.created_at
FROM tags t
JOIN document_tags dt ON dt.tag_id = t.id
WHERE dt.document_id = ?
ORDER BY t.name ASC;
`
