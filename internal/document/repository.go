package document

import (
	"context"

	"koru/internal/blob"
)

type ListFilter struct {
	TagID          *int64
	Limit          int
	Offset         int
	IncludeDeleted bool
	OnlyDeleted    bool
}

type Repository interface {
	SaveImport(ctx context.Context, doc Document, storedBlob blob.StoreResult, tagIDs []int64) (Document, error)
	Get(ctx context.Context, documentID int64) (Document, error)
	GetWithStoredObject(ctx context.Context, documentID int64) (Document, blob.StoredObject, error)
	List(ctx context.Context, filter ListFilter) ([]Document, error)
	SoftDelete(ctx context.Context, id int64) error
	Restore(ctx context.Context, id int64) error
	UpdateStatus(ctx context.Context, id int64, status Status) error
	SaveDerivedBlob(ctx context.Context, dblob DerivedBlob) error
	GetDerivedBlob(ctx context.Context, documentID int64, kind DerivedKind) (DerivedBlob, error)
	GetTagsString(ctx context.Context, documentID int64) (string, error)
	GetIndexableDocuments(ctx context.Context) ([]IndexableDocument, error)
}

type IndexableDocument struct {
	ID               int64
	Title            string
	OriginalFilename string
	DisplayName      string
	MimeType         string
	Tags             string
	DerivedPath      string
	BlobPath         string
	Compression      string
	Encryption       string
}

type TagRepository interface {
	// Tags
	CreateTag(ctx context.Context, name string) (Tag, error)
	GetTagByName(ctx context.Context, name string) (Tag, error)
	GetOrCreateTag(ctx context.Context, name string) (Tag, error)
	ListTags(ctx context.Context) ([]Tag, error)

	// Document tags
	AddDocumentTag(ctx context.Context, documentID int64, tagName string) error
	RemoveDocumentTag(ctx context.Context, documentID int64, tagName string) error
	ListDocumentTags(ctx context.Context, documentID int64) ([]Tag, error)
}

type DocumentReader interface {
	Get(ctx context.Context, documentID int64) (Document, error)
}
