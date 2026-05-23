package search

import (
	"context"
	"database/sql"
	"errors"
)

type SQLiteIndex struct {
	db *sql.DB
}

var _ Index = (*SQLiteIndex)(nil)

var (
	ErrMissingDB         = errors.New("search sqlite db is nil")
	ErrInvalidDocumentID = errors.New("search document id must be positive")
)

func NewSQLiteIndex(db *sql.DB) *SQLiteIndex {
	return &SQLiteIndex{db: db}
}

func (s *SQLiteIndex) Index(ctx context.Context, doc IndexedDocument) error {
	if err := s.validate(); err != nil {
		return err
	}
	if doc.DocumentID <= 0 {
		return ErrInvalidDocumentID
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, removeIndexedDocumentSQL, doc.DocumentID); err != nil {
		return err
	}

	if _, err := tx.ExecContext(
		ctx,
		insertIndexedDocumentSQL,
		doc.DocumentID,
		doc.Title,
		doc.OriginalFilename,
		doc.DisplayName,
		doc.Tags,
		doc.TextContent,
	); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *SQLiteIndex) Remove(ctx context.Context, documentID int64) error {
	if err := s.validate(); err != nil {
		return err
	}
	if documentID <= 0 {
		return ErrInvalidDocumentID
	}

	_, err := s.db.ExecContext(ctx, removeIndexedDocumentSQL, documentID)
	return err
}

func (s *SQLiteIndex) UpdateTags(ctx context.Context, documentID int64, tags string) error {
	if err := s.validate(); err != nil {
		return err
	}
	if documentID <= 0 {
		return ErrInvalidDocumentID
	}

	_, err := s.db.ExecContext(ctx, updateIndexedDocumentTagsSQL, tags, documentID)
	return err
}

// Search returns document IDs whose indexed fields match the plain-text query.
//
// The query is normalized with BuildMatchQuery before being passed to SQLite
// FTS5, so callers should pass user input directly rather than constructing
// MATCH expressions themselves.
//
// Empty input and no-result searches both return an empty slice and nil error.
// The returned IDs must be hydrated by the document repository; this package
// only owns the search index boundary.
func (s *SQLiteIndex) Search(ctx context.Context, query string, limit int) ([]Result, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}

	matchQuery := BuildMatchQuery(query)
	if matchQuery == "" {
		return nil, nil
	}
	rows, err := s.db.QueryContext(ctx, searchDocumentIDsSQL, matchQuery, NormalizeLimit(limit))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []Result
	for rows.Next() { // database cursor loop
		var result Result
		if err := rows.Scan(&result.DocumentID); err != nil {
			return nil, err
		}
		results = append(results, result)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func (s *SQLiteIndex) Rebuild(ctx context.Context, docs []IndexedDocument) error {
	if err := s.validate(); err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "DELETE FROM document_fts;"); err != nil {
		return err
	}

	for _, doc := range docs {
		if _, err := tx.ExecContext(
			ctx,
			insertIndexedDocumentSQL,
			doc.DocumentID,
			doc.Title,
			doc.OriginalFilename,
			doc.DisplayName,
			doc.Tags,
			doc.TextContent,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *SQLiteIndex) validate() error {
	if s == nil || s.db == nil {
		return ErrMissingDB
	}
	return nil
}
