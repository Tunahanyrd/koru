package documents

import (
	"context"
	"database/sql"

	"koru/internal/blob"
	"koru/internal/document"
)

const (
	defaultDocumentListLimit = 50
	maxDocumentListLimit     = 200
)

type DocumentListEntry struct {
	Document document.Document
	Tags     string
}

func (r *DocumentRepository) Get(ctx context.Context, documentID int64) (document.Document, error) {
	if err := r.validate(); err != nil {
		return document.Document{}, err
	}

	doc, err := scanDocument(r.db.QueryRowContext(ctx, selectDocumentByIDSQL, documentID))
	if err != nil {
		return document.Document{}, err
	}
	return doc, nil
}

func (r *DocumentRepository) GetWithStoredObject(ctx context.Context, documentID int64) (document.Document, blob.StoredObject, error) {
	if err := r.validate(); err != nil {
		return document.Document{}, blob.StoredObject{}, err
	}

	var (
		doc         document.Document
		obj         blob.StoredObject
		compression string
		encryption  string
	)
	if err := scanDocumentWithExtra(r.db.QueryRowContext(ctx,
		selectDocumentWithStoredObjectSQL, documentID),
		&doc,
		&obj.RelativePath,
		&obj.SourceSHA256,
		&obj.StoredSHA256,
		&obj.StoredSize,
		&compression,
		&encryption,
	); err != nil {
		return document.Document{}, blob.StoredObject{}, err
	}

	obj.Compression = blob.Compression(compression)
	obj.Encryption = blob.EncryptionMode(encryption)

	return doc, obj, nil
}

func (r *DocumentRepository) BulkGet(ctx context.Context, documentIDs []int64) ([]document.Document, error) {
	if err := r.validate(); err != nil {
		return nil, err
	}
	if len(documentIDs) == 0 {
		return nil, nil
	}

	placeholders := buildPlaceholders(len(documentIDs))

	query := `
	SELECT ` + selectDocumentColumnsSQL + `
	FROM documents
	WHERE id IN (` + placeholders + `);
	`

	args := make([]any, 0, len(documentIDs))
	for _, id := range documentIDs {
		args = append(args, id)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byID := make(map[int64]document.Document, len(documentIDs))

	for rows.Next() {
		doc, err := scanDocument(rows)
		if err != nil {
			return nil, err
		}
		byID[doc.ID] = doc
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	docs := make([]document.Document, 0, len(documentIDs))
	for _, id := range documentIDs {
		doc, ok := byID[id]
		if !ok {
			continue
		}
		docs = append(docs, doc)
	}

	return docs, nil
}

func (r *DocumentRepository) List(ctx context.Context, filter document.ListFilter) ([]document.Document, error) {
	if err := r.validate(); err != nil {
		return nil, err
	}

	limit := normalizeDocumentListLimit(filter.Limit)
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	var (
		rows *sql.Rows
		err  error
	)
	if filter.TagID != nil {
		rows, err = r.db.QueryContext(ctx, listDocumentsByTagSQL, *filter.TagID, filter.OnlyDeleted, filter.IncludeDeleted, limit, offset)
	} else {
		rows, err = r.db.QueryContext(ctx, listDocumentsSQL, filter.OnlyDeleted, filter.IncludeDeleted, limit, offset)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var docs []document.Document
	for rows.Next() {
		doc, err := scanDocument(rows)
		if err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return docs, nil
}

func (r *DocumentRepository) ListWithTags(ctx context.Context, filter document.ListFilter) ([]DocumentListEntry, error) {
	if err := r.validate(); err != nil {
		return nil, err
	}

	limit := normalizeDocumentListLimit(filter.Limit)
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	var (
		rows *sql.Rows
		err  error
	)
	if filter.TagID != nil {
		rows, err = r.db.QueryContext(ctx, listDocumentsWithTagsByTagSQL, *filter.TagID, filter.OnlyDeleted, filter.IncludeDeleted, limit, offset)
	} else {
		rows, err = r.db.QueryContext(ctx, listDocumentsWithTagsSQL, filter.OnlyDeleted, filter.IncludeDeleted, limit, offset)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []DocumentListEntry
	for rows.Next() {
		var (
			doc      document.Document
			tagNames string
		)
		if err := scanDocumentWithExtra(rows, &doc, &tagNames); err != nil {
			return nil, err
		}

		entries = append(entries, DocumentListEntry{
			Document: doc,
			Tags:     tagNames,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return entries, nil
}

func normalizeDocumentListLimit(limit int) int {
	if limit <= 0 {
		return defaultDocumentListLimit
	}
	if limit > maxDocumentListLimit {
		return maxDocumentListLimit
	}
	return limit
}

func buildPlaceholders(n int) string {
	if n <= 0 {
		return ""
	}
	b := make([]byte, 0, n*2-1)
	for i := 0; i < n; i++ {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, '?')
	}
	return string(b)
}

func (r *DocumentRepository) GetTagsString(ctx context.Context, documentID int64) (string, error) {
	if err := r.validate(); err != nil {
		return "", err
	}
	var tags string
	err := r.db.QueryRowContext(ctx, selectTagsStringSQL, documentID).Scan(&tags)
	return tags, err
}

func (r *DocumentRepository) GetIndexableDocuments(ctx context.Context) ([]document.IndexableDocument, error) {
	if err := r.validate(); err != nil {
		return nil, err
	}

	rows, err := r.db.QueryContext(ctx, selectIndexableDocumentsSQL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var docs []document.IndexableDocument
	for rows.Next() {
		var d document.IndexableDocument
		if err := rows.Scan(
			&d.ID,
			&d.Title,
			&d.OriginalFilename,
			&d.DisplayName,
			&d.MimeType,
			&d.Tags,
			&d.DerivedPath,
			&d.BlobPath,
			&d.Compression,
			&d.Encryption,
		); err != nil {
			return nil, err
		}
		docs = append(docs, d)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return docs, nil
}

