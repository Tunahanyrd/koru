package documents

import (
	"context"
	"time"

	"koru/internal/apperrors"
	"koru/internal/document"
	"koru/internal/store"
)

func (r *DocumentRepository) SoftDelete(ctx context.Context, id int64) error {
	if err := r.validate(); err != nil {
		return err
	}

	now := time.Now().UTC()
	result, err := r.db.ExecContext(ctx, softDeleteDocumentSQL, store.FormatDBTime(now), store.FormatDBTime(now), id)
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
	result, err := r.db.ExecContext(ctx, restoreDocumentSQL, store.FormatDBTime(now), id)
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

func (r *DocumentRepository) UpdateStatus(ctx context.Context, id int64, status document.Status) error {
	if err := r.validate(); err != nil {
		return err
	}

	now := time.Now().UTC()
	result, err := r.db.ExecContext(ctx, updateDocumentStatusSQL, string(status), store.FormatDBTime(now), id)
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

func (r *DocumentRepository) SaveDerivedBlob(ctx context.Context, dblob document.DerivedBlob) error {
	if err := r.validate(); err != nil {
		return err
	}

	createdAtStr := store.FormatDBTime(dblob.CreatedAt)
	updatedAtStr := store.FormatDBTime(dblob.UpdatedAt)

	var id int64
	err := r.db.QueryRowContext(ctx, insertDerivedBlobSQL,
		dblob.DocumentID,
		string(dblob.Kind),
		dblob.RelativePath,
		dblob.SHA256,
		dblob.Size,
		dblob.MimeType,
		createdAtStr,
		updatedAtStr,
	).Scan(&id)
	if err != nil {
		return err
	}

	return nil
}

func (r *DocumentRepository) GetDerivedBlob(ctx context.Context, documentID int64, kind document.DerivedKind) (document.DerivedBlob, error) {
	if err := r.validate(); err != nil {
		return document.DerivedBlob{}, err
	}

	var (
		dblob     document.DerivedBlob
		kindStr   string
		createdAt string
		updatedAt string
	)

	err := r.db.QueryRowContext(ctx, selectDerivedBlobSQL, documentID, string(kind)).Scan(
		&dblob.ID,
		&dblob.DocumentID,
		&kindStr,
		&dblob.RelativePath,
		&dblob.SHA256,
		&dblob.Size,
		&dblob.MimeType,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		return document.DerivedBlob{}, err
	}

	dblob.Kind = document.DerivedKind(kindStr)
	dblob.CreatedAt, _ = store.ParseDBTime(createdAt)
	dblob.UpdatedAt, _ = store.ParseDBTime(updatedAt)

	return dblob, nil
}

