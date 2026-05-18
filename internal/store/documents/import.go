package documents

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"koru/internal/blob"
	"koru/internal/document"
	"koru/internal/store"
)

func (r *DocumentRepository) SaveImport(ctx context.Context, doc document.Document, storedBlob blob.StoreResult, tagIDs []int64) (document.Document, error) {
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
		store.FormatDBTime(doc.ImportedAt),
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
	displayName, err := r.nextAvailableDisplayName(ctx, tx, doc.DisplayName)
	if err != nil {
		return document.Document{}, err
	}
	doc.DisplayName = displayName
	if err := tx.QueryRowContext(ctx, insertDocumentSQL,
		doc.BlobID,
		doc.Title,
		doc.OriginalFilename,
		doc.DisplayName,
		doc.Extension,
		doc.MimeType,
		string(doc.Status),
		store.FormatDBTime(doc.CreatedAt),
		store.FormatDBTime(doc.UpdatedAt),
		store.FormatDBTime(doc.ImportedAt),
	).Scan(&doc.ID); err != nil {
		return document.Document{}, fmt.Errorf("insert document: %w", err)
	}

	for _, tagID := range tagIDs {
		if _, err := tx.ExecContext(ctx, insertDocumentTagSQL, doc.ID, tagID); err != nil {
			return document.Document{}, fmt.Errorf("insert document tag %d: %w", tagID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return document.Document{}, fmt.Errorf("commit save import: %w", err)
	}

	return doc, nil
}

func (r *DocumentRepository) nextAvailableDisplayName(
	ctx context.Context,
	tx *sql.Tx,
	wanted string,
) (string, error) {
	for i := 0; ; i++ {
		candidate := document.DisplayNameCandidate(wanted, i)

		exists, err := r.displayNameExists(ctx, tx, candidate)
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
	displayName string,
) (bool, error) {
	var exists bool

	err := tx.QueryRowContext(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM documents
			WHERE display_name = ?
			  AND deleted_at IS NULL
		);
	`, displayName).Scan(&exists)

	return exists, err
}
