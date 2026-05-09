package apperrors

import "errors"

var (
	ErrNilSource            = errors.New("blob source is nil")
	ErrEmptyMimeType        = errors.New("blob mime type is empty")
	ErrInvalidCompression   = errors.New("blob compression is invalid")
	ErrInvalidCompressionLv = errors.New("blob compression level is invalid")
	ErrInvalidEncryption    = errors.New("blob encryption is invalid")
	ErrInvalidStorage       = errors.New("blob storage is not initialized")
	ErrNilDestination       = errors.New("blob destination is nil")
	ErrInvalidBlobPath      = errors.New("blob relative path is invalid")
	ErrEmptyStoredSHA256    = errors.New("blob stored sha256 is empty")
	ErrStoredHashMismatch   = errors.New("blob stored hash mismatch")
)

var (
	ErrDataNotCreated = errors.New("data cannot be created")
)
