package document

import (
	"context"

	"docstore/internal/blob"
)

type ListFilter struct {
	FolderID       *int64
	Limit          int
	Offset         int
	IncludeDeleted bool
}

type Repository interface {
	SaveImport(ctx context.Context, doc Document, storedBlob blob.StoreResult) (Document, error)
	Get(ctx context.Context, documentID int64) (Document, error)
	GetWithStoredObject(ctx context.Context, documentID int64) (Document, blob.StoredObject, error)
	List(ctx context.Context, filter ListFilter) ([]Document, error)
	SoftDelete(ctx context.Context, id int64) error
}
