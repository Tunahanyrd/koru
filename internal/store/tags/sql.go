package tags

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
