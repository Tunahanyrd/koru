package document

import (
	"time"

	"docstore/internal/blob"
	"docstore/internal/ocr"
)

type ImportRequest struct {
	Path             string
	FolderID         *int64
	Title            string
	DisplayName      string
	Compression      blob.Compression
	CompressionLevel int
	Encryption       blob.EncryptionMode
	OCR              ocr.ExtractRequest
}

type ImportResult struct {
	Document Document
	Blob     blob.StoreResult
	OCR      *ocr.ExtractResult
	Imported time.Time
}
