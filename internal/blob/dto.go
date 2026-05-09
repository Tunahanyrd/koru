package blob

import "io"

type StoreRequest struct {
	Source           io.Reader
	MimeType         string
	Compression      Compression
	CompressionLevel int
	Encryption       EncryptionMode
}

type StoreResult struct {
	SourceSHA256     string
	StoredSHA256     string
	RelativePath     string
	OriginalSize     int64
	StoredSize       int64
	MimeType         string
	Compression      Compression
	CompressionLevel int
	Encryption       EncryptionMode
}
