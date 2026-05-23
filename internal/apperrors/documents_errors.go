package apperrors

import "errors"

var (
	ErrMissingBlobStorage      = errors.New("document blob storage is nil")
	ErrMissingRepository       = errors.New("document repository is nil")
	ErrMissingPath             = errors.New("document path is empty")
	ErrExportDestinationExists = errors.New("export destination exists")
	ErrMissingOCRExtractor     = errors.New("OCR extractor is not configured")
)

var (
	ErrMissingTagName    = errors.New("tag name is empty")
	ErrInvalidDocumentID = errors.New("document id is invalid")
	ErrDocumentNotFound  = errors.New("document not found")
)
