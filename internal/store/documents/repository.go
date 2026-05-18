package documents

import (
	"database/sql"
	"errors"

	"koru/internal/document"
)

type DocumentRepository struct {
	db *sql.DB
}

var _ document.Repository = (*DocumentRepository)(nil)

var ErrMissingDocumentDB = errors.New("document repository db is nil")

func New(db *sql.DB) *DocumentRepository {
	return &DocumentRepository{db: db}
}

func (r *DocumentRepository) validate() error {
	if r == nil || r.db == nil {
		return ErrMissingDocumentDB
	}
	return nil
}
