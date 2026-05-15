package blob

import (
	"path"
	"time"
)

type Compression string
type EncryptionMode string

type Storage struct {
	baseDir string
	tempDir string
	blobDir string
}

const (
	CompressionNone     Compression    = "none"
	CompressionZstd     Compression    = "zstd"
	CompressionAuto     Compression    = "auto"
	EncryptionNone      EncryptionMode = "none"
	EncryptionXChaCha20 EncryptionMode = "xchacha20poly1305"
)

type Blob struct {
	ID               int64
	SourceSHA256     string
	StoredSHA256     string
	RelativePath     string
	OriginalSize     int64
	StoredSize       int64
	MimeType         string
	Compression      Compression
	Encryption       EncryptionMode
	CompressionLevel int
	CreatedAt        time.Time
}

type StoredObject struct {
	RelativePath string
	SourceSHA256 string
	StoredSHA256 string
	StoredSize   int64
	Compression  Compression
	Encryption   EncryptionMode
}

func PathForSHA256(sum string) string {
	if len(sum) < 4 {
		return sum + ".blob"
	}
	return path.Join(sum[0:2], sum[2:4], sum+".blob")
}
