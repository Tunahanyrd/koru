package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"koru/internal/apperrors"
	"koru/internal/blob"
	"koru/internal/document"
)

const (
	defaultDocumentListLimit = 50
	maxDocumentListLimit     = 200
)

type DocumentRepository struct {
	db *sql.DB
}

type DocumentListEntry struct {
	Document   document.Document
	FolderPath string
}

var _ document.Repository = (*DocumentRepository)(nil)

var ErrMissingDocumentDB = errors.New("document repository db is nil")

type scanner interface {
	Scan(dest ...any) error
}

func NewDocumentRepository(db *sql.DB) *DocumentRepository {
	return &DocumentRepository{db: db}
}

func (r *DocumentRepository) SaveImport(ctx context.Context, doc document.Document, storedBlob blob.StoreResult) (document.Document, error) {
	if err := r.validate(); err != nil {
		return document.Document{}, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return document.Document{}, fmt.Errorf("begin save import: %w", err)
	}
	defer tx.Rollback()

	var blobID int64
	if err := tx.QueryRowContext(ctx, upsertBlobSQL,
		storedBlob.SourceSHA256,
		storedBlob.StoredSHA256,
		storedBlob.RelativePath,
		storedBlob.OriginalSize,
		storedBlob.StoredSize,
		storedBlob.MimeType,
		string(storedBlob.Compression),
		storedBlob.CompressionLevel,
		string(storedBlob.Encryption),
		formatDBTime(doc.ImportedAt),
	).Scan(&blobID); err != nil {
		return document.Document{}, fmt.Errorf("upsert blob: %w", err)
	}

	doc.BlobID = blobID
	if doc.CreatedAt.IsZero() {
		doc.CreatedAt = time.Now().UTC()
	}
	if doc.UpdatedAt.IsZero() {
		doc.UpdatedAt = doc.CreatedAt
	}
	if doc.ImportedAt.IsZero() {
		doc.ImportedAt = doc.CreatedAt
	}
	displayName, err := r.nextAvailableDisplayName(ctx, tx, doc.FolderID, doc.DisplayName)
	if err != nil {
		return document.Document{}, err
	}
	doc.DisplayName = displayName
	if err := tx.QueryRowContext(ctx, insertDocumentSQL,
		doc.BlobID,
		doc.FolderID,
		doc.Title,
		doc.OriginalFilename,
		doc.DisplayName,
		doc.Extension,
		doc.MimeType,
		string(doc.Status),
		formatDBTime(doc.CreatedAt),
		formatDBTime(doc.UpdatedAt),
		formatDBTime(doc.ImportedAt),
	).Scan(&doc.ID); err != nil {
		return document.Document{}, fmt.Errorf("insert document: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return document.Document{}, fmt.Errorf("commit save import: %w", err)
	}

	return doc, nil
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

	placeholders := strings.TrimRight(strings.Repeat("?,", len(documentIDs)), ",")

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
			&doc.FolderID,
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
	if doc.CreatedAt, err = parseDBTime(createdAt); err != nil {
		return fmt.Errorf("parse created_at: %w", err)
	}
	if doc.UpdatedAt, err = parseDBTime(updatedAt); err != nil {
		return fmt.Errorf("parse updated_at: %w", err)
	}
	if doc.ImportedAt, err = parseDBTime(importedAt); err != nil {
		return fmt.Errorf("parse imported_at: %w", err)
	}
	if deletedAt.Valid {
		t, err := parseDBTime(deletedAt.String)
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
	if filter.FolderID != nil {
		rows, err = r.db.QueryContext(ctx, listDocumentsByFolderSQL, *filter.FolderID, filter.IncludeDeleted, limit, offset)
	} else {
		rows, err = r.db.QueryContext(ctx, listDocumentsSQL, filter.IncludeDeleted, limit, offset)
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

func (r *DocumentRepository) ListWithFolderPaths(ctx context.Context, filter document.ListFilter) ([]DocumentListEntry, error) {
	if err := r.validate(); err != nil {
		return nil, err
	}

	limit := normalizeDocumentListLimit(filter.Limit)
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	rows, err := r.db.QueryContext(ctx, listDocumentsWithFolderPathsSQL, filter.IncludeDeleted, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []DocumentListEntry
	for rows.Next() {
		var (
			doc        document.Document
			folderPath sql.NullString
		)
		if err := scanDocumentWithExtra(rows, &doc, &folderPath); err != nil {
			return nil, err
		}

		entry := DocumentListEntry{Document: doc}
		if folderPath.Valid {
			entry.FolderPath = folderPath.String
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return entries, nil
}

func (r *DocumentRepository) ListTrash(ctx context.Context, filter document.ListFilter) ([]document.Document, error) {
	if err := r.validate(); err != nil {
		return nil, err
	}

	limit := normalizeDocumentListLimit(filter.Limit)
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	rows, err := r.db.QueryContext(ctx, listTrashDocumentsSQL, limit, offset)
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

func (r *DocumentRepository) SoftDelete(ctx context.Context, id int64) error {
	if err := r.validate(); err != nil {
		return err
	}

	now := time.Now().UTC()
	result, err := r.db.ExecContext(ctx, softDeleteDocumentSQL, formatDBTime(now), formatDBTime(now), id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return apperrors.ErrDocumentNotFound
	}

	return nil
}

func (r *DocumentRepository) Restore(ctx context.Context, id int64) error {
	if err := r.validate(); err != nil {
		return err
	}

	now := time.Now().UTC()
	result, err := r.db.ExecContext(ctx, restoreDocumentSQL, formatDBTime(now), id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return apperrors.ErrDocumentNotFound
	}

	return nil
}
func (r *DocumentRepository) validate() error {
	if r == nil || r.db == nil {
		return ErrMissingDocumentDB
	}
	return nil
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

func formatDBTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func parseDBTime(value string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return t, nil
	}
	return time.Parse("2006-01-02 15:04:05.999999999 -0700 MST", value)
}

func (r *DocumentRepository) nextAvailableDisplayName(
	ctx context.Context,
	tx *sql.Tx,
	folderID *int64,
	wanted string,
) (string, error) {
	for i := 0; ; i++ {
		candidate := document.DisplayNameCandidate(wanted, i)

		exists, err := r.displayNameExists(ctx, tx, folderID, candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
}
func (r *DocumentRepository) displayNameExists(
	ctx context.Context,
	tx *sql.Tx,
	folderID *int64,
	displayName string,
) (bool, error) {
	var exists bool

	if folderID == nil {
		err := tx.QueryRowContext(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM documents
				WHERE folder_id IS NULL
				  AND display_name = ?
				  AND deleted_at IS NULL
			);
		`, displayName).Scan(&exists)
		return exists, err
	}

	err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM documents
			WHERE folder_id = ?
			  AND display_name = ?
			  AND deleted_at IS NULL
		);
	`, *folderID, displayName).Scan(&exists)

	return exists, err
}
