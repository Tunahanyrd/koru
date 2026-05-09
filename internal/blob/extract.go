package blob

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"docstore/internal/apperrors"

	"github.com/klauspost/compress/zstd"
)

func (s *Storage) Extract(ctx context.Context, obj StoredObject, dst io.Writer) (int64, error) {
	if err := s.validate(); err != nil {
		return 0, err
	}
	if err := validateExtractReq(obj, dst); err != nil {
		return 0, err
	}

	sourcePath := filepath.Join(s.blobDir, obj.RelativePath)
	file, err := os.Open(sourcePath)
	if err != nil {
		return 0, fmt.Errorf("open stored blob: %w", err)
	}
	defer file.Close()

	h := sha256.New()
	teeReader := io.TeeReader(file, h)
	var reader io.Reader = teeReader

	switch obj.Compression {
	case CompressionNone:
		reader = teeReader
	case CompressionZstd:
		decoder, err := zstd.NewReader(teeReader,
			zstd.WithDecoderConcurrency(max(1, runtime.NumCPU()/2)))
		if err != nil {
			return 0, fmt.Errorf("create zstd decoder: %w", err)
		}
		reader = decoder
		defer decoder.Close()
	default:
		return 0, apperrors.ErrInvalidCompression
	}

	written, err := copyWithContext(ctx, dst, reader)
	if err != nil {
		return written, fmt.Errorf("extract blob bytes: %w", err)
	}

	got := hex.EncodeToString(h.Sum(nil))
	if got != obj.StoredSHA256 {
		return written, fmt.Errorf("%w: got %s want %s", apperrors.ErrStoredHashMismatch, got, obj.StoredSHA256)
	}

	return written, nil
}

func validateExtractReq(obj StoredObject, dst io.Writer) error {
	if dst == nil {
		return apperrors.ErrNilDestination
	}
	if strings.TrimSpace(obj.StoredSHA256) == "" {
		return apperrors.ErrEmptyStoredSHA256
	}
	if obj.Encryption != "" && obj.Encryption != EncryptionNone {
		return apperrors.ErrInvalidEncryption
	}
	if !validRelativeBlobPath(obj.RelativePath) {
		return apperrors.ErrInvalidBlobPath
	}
	switch obj.Compression {
	case CompressionNone, CompressionZstd:
		return nil
	default:
		return apperrors.ErrInvalidCompression
	}
}

func validRelativeBlobPath(p string) bool {
	p = strings.TrimSpace(p)
	if p == "" || filepath.IsAbs(p) {
		return false
	}

	clean := filepath.Clean(p)
	return clean != "." && clean != ".." && !strings.HasPrefix(clean, ".."+string(filepath.Separator))
}
