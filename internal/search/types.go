package search

import "context"

type Index interface {
	Index(ctx context.Context, doc IndexedDocument) error
	Remove(ctx context.Context, documentID int64) error
	Search(ctx context.Context, query string, limit int) ([]Result, error)
}

type IndexedDocument struct {
	DocumentID       int64
	Title            string
	OriginalFilename string
	DisplayName      string
	Tags             string
	FolderPath       string
	TextContent      string
}

type Result struct {
	DocumentID int64
}
