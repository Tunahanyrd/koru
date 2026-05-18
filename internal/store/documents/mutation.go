package documents

import (
	"context"
	"time"

	"koru/internal/apperrors"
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
