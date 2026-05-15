package document

import (
	"time"

	"koru/internal/blob"
	"koru/internal/ocr"
)

type ImportRequest struct {
	Path             string
	TagIDs           []int64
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
