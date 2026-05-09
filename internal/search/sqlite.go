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
		doc.FolderPath,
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
	for rows.Next() {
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

func (s *SQLiteIndex) validate() error {
	if s == nil || s.db == nil {
		return ErrMissingDB
	}
	return nil
}
