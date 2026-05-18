package documents

import (
	"database/sql"
	"fmt"

	"koru/internal/document"
	"koru/internal/store"
)

type scanner interface {
	Scan(dest ...any) error
}

func scanDocumentWithExtra(row scanner, doc *document.Document, extra ...any) error {
	var (
		status     string
		createdAt  string
		updatedAt  string
		importedAt string
		deletedAt  sql.NullString
	)

	if err := row.Scan(
		append([]any{
			&doc.ID,
			&doc.BlobID,
			&doc.Title,
			&doc.OriginalFilename,
			&doc.DisplayName,
			&doc.Extension,
			&doc.MimeType,
			&status,
			&createdAt,
			&updatedAt,
			&importedAt,
			&deletedAt,
		}, extra...)...,
	); err != nil {
		return err
	}

	doc.Status = document.Status(status)

	var err error
	if doc.CreatedAt, err = store.ParseDBTime(createdAt); err != nil {
		return fmt.Errorf("parse created_at: %w", err)
	}
	if doc.UpdatedAt, err = store.ParseDBTime(updatedAt); err != nil {
		return fmt.Errorf("parse updated_at: %w", err)
	}
	if doc.ImportedAt, err = store.ParseDBTime(importedAt); err != nil {
		return fmt.Errorf("parse imported_at: %w", err)
	}
	if deletedAt.Valid {
		t, err := store.ParseDBTime(deletedAt.String)
		if err != nil {
			return fmt.Errorf("parse deleted_at: %w", err)
		}
		doc.DeletedAt = &t
	}

	return nil
}

func scanDocument(row scanner) (document.Document, error) {
	var doc document.Document
	if err := scanDocumentWithExtra(row, &doc); err != nil {
		return document.Document{}, err
	}
	return doc, nil
}
