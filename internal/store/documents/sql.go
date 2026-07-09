package documents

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

const selectDocumentColumnsFromDSQL = `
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
d.deleted_at
`

const selectDocumentByIDSQL = `
SELECT ` + selectDocumentColumnsSQL + `
FROM documents
WHERE id = ?;
`

const selectDocumentWithStoredObjectSQL = `
SELECT ` + selectDocumentColumnsFromDSQL + `,
b.relative_path,
b.source_sha256,
b.stored_sha256,
b.stored_size,
b.compression,
b.encryption
FROM documents d
JOIN blobs b ON b.id = d.blob_id
WHERE d.id = ?;
`

// LIST
const listDocumentsSQL = `
SELECT ` + selectDocumentColumnsSQL + `
FROM documents
WHERE (CASE WHEN ? THEN deleted_at IS NOT NULL ELSE (? OR deleted_at IS NULL) END)
ORDER BY imported_at DESC, id DESC
LIMIT ? OFFSET ?;
`

const listDocumentsByTagSQL = `
SELECT ` + selectDocumentColumnsSQL + `
FROM documents d
JOIN document_tags dt ON dt.document_id = d.id
WHERE dt.tag_id = ?
	AND (CASE WHEN ? THEN d.deleted_at IS NOT NULL ELSE (? OR d.deleted_at IS NULL) END)
ORDER BY d.imported_at DESC, d.id DESC
LIMIT ? OFFSET ?;
`

const listDocumentsWithTagsSQL = `
SELECT ` + selectDocumentColumnsFromDSQL + `,
	COALESCE(
		(SELECT GROUP_CONCAT(t2.name, ', ') FROM (
			SELECT t.name FROM document_tags dt2
			JOIN tags t ON t.id = dt2.tag_id
			WHERE dt2.document_id = d.id
			ORDER BY t.name
		) t2),
	'') AS tag_names
FROM documents d
WHERE (CASE WHEN ? THEN d.deleted_at IS NOT NULL ELSE (? OR d.deleted_at IS NULL) END)
ORDER BY d.imported_at DESC, d.id DESC
LIMIT ? OFFSET ?;
`

const listDocumentsWithTagsByTagSQL = `
SELECT ` + selectDocumentColumnsFromDSQL + `,
	COALESCE(
		(SELECT GROUP_CONCAT(t2.name, ', ') FROM (
			SELECT t.name FROM document_tags dt2
			JOIN tags t ON t.id = dt2.tag_id
			WHERE dt2.document_id = d.id
			ORDER BY t.name
		) t2),
	'') AS tag_names
FROM documents d
JOIN document_tags dt ON dt.document_id = d.id
WHERE dt.tag_id = ?
	AND (CASE WHEN ? THEN d.deleted_at IS NOT NULL ELSE (? OR d.deleted_at IS NULL) END)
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

const removeDocumentFTSSQL = `
DELETE FROM document_fts
WHERE rowid = ?;
`

const permanentlyDeleteDocumentSQL = `
DELETE FROM documents
WHERE id = ? AND deleted_at IS NOT NULL;
`

// STATUS & TAG MUTATIONS
const insertDocumentTagSQL = `
INSERT OR IGNORE INTO document_tags (document_id, tag_id)
VALUES (?, ?);
`

const updateDocumentStatusSQL = `
UPDATE documents
SET status = ?, updated_at = ?
WHERE id = ?;
`

// DERIVED BLOBS
const insertDerivedBlobSQL = `
INSERT INTO derived_blobs (
	document_id,
	kind,
	relative_path,
	sha256,
	size,
	mime_type,
	created_at,
	updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(document_id, kind) DO UPDATE SET
	relative_path = excluded.relative_path,
	sha256 = excluded.sha256,
	size = excluded.size,
	mime_type = excluded.mime_type,
	updated_at = excluded.updated_at
RETURNING id;
`

const selectDerivedBlobSQL = `
SELECT id, document_id, kind, relative_path, sha256, size, mime_type, created_at, updated_at
FROM derived_blobs
WHERE document_id = ? AND kind = ?;
`

// SEARCH INDEX REBUILD HELPERS
const selectTagsStringSQL = `
SELECT COALESCE(GROUP_CONCAT(t.name, ', '), '')
FROM document_tags dt
JOIN tags t ON t.id = dt.tag_id
WHERE dt.document_id = ?
ORDER BY t.name;
`

const selectIndexableDocumentsSQL = `
SELECT 
	d.id, 
	d.title, 
	d.original_filename, 
	d.display_name,
	d.mime_type,
	COALESCE((
		SELECT GROUP_CONCAT(t.name, ', ') 
		FROM document_tags dt 
		JOIN tags t ON t.id = dt.tag_id 
		WHERE dt.document_id = d.id
	), '') AS tags,
	COALESCE(db.relative_path, '') AS derived_path,
	b.relative_path AS blob_path,
	b.compression,
	b.encryption
FROM documents d
JOIN blobs b ON b.id = d.blob_id
LEFT JOIN derived_blobs db ON db.document_id = d.id AND db.kind = 'ocr_text'
WHERE d.deleted_at IS NULL;
`

// GRAPH
const listGraphNodesSQL = `
SELECT ` + selectDocumentColumnsFromDSQL + `,
	COALESCE(
		(SELECT GROUP_CONCAT(t2.name, ',') FROM (
			SELECT t.name FROM document_tags dt2
			JOIN tags t ON t.id = dt2.tag_id
			WHERE dt2.document_id = d.id
			ORDER BY t.name
		) t2),
	'') AS tag_names,
	COALESCE(bn.x, 0.0) AS x,
	COALESCE(bn.y, 0.0) AS y,
	COALESCE(bn.pinned, 0) AS pinned
FROM documents d
LEFT JOIN board_nodes bn ON bn.document_id = d.id AND bn.board_name = 'main'
WHERE d.deleted_at IS NULL
ORDER BY d.id ASC;
`

const listSharedTagGraphEdgesSQL = `
SELECT
	dt1.document_id AS from_document_id,
	dt2.document_id AS to_document_id,
	COALESCE(
		(SELECT GROUP_CONCAT(tag_names.name, ',') FROM (
			SELECT t2.name
			FROM document_tags a
			JOIN document_tags b ON b.tag_id = a.tag_id
			JOIN tags t2 ON t2.id = a.tag_id
			JOIN documents da ON da.id = a.document_id
			JOIN documents db ON db.id = b.document_id
			WHERE a.document_id = dt1.document_id
				AND b.document_id = dt2.document_id
				AND a.document_id < b.document_id
				AND da.deleted_at IS NULL
				AND db.deleted_at IS NULL
			ORDER BY t2.name
		) tag_names),
	'') AS shared_tags
FROM document_tags dt1
JOIN document_tags dt2 ON dt2.tag_id = dt1.tag_id
JOIN documents d1 ON d1.id = dt1.document_id
JOIN documents d2 ON d2.id = dt2.document_id
WHERE dt1.document_id < dt2.document_id
	AND d1.deleted_at IS NULL
	AND d2.deleted_at IS NULL
GROUP BY dt1.document_id, dt2.document_id
ORDER BY dt1.document_id ASC, dt2.document_id ASC;
`
