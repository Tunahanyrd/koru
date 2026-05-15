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

	"koru/internal/apperrors"

	"github.com/klauspost/compress/zstd"
)

const defaultCompressionLevel = 3

func NewStorage(baseDir string) Storage {
	return Storage{
		baseDir: baseDir,
		tempDir: filepath.Join(baseDir, "tmp"),
		blobDir: filepath.Join(baseDir, "blobs"),
	}
}

func (s *Storage) Store(ctx context.Context, req StoreRequest) (StoreResult, error) {
	if err := s.validate(); err != nil {
		return StoreResult{}, err
	}

	req = normalizeStoreReq(req)
	if err := validateStoreReq(req); err != nil {
		return StoreResult{}, err
	}

	req.Compression = ChooseCompression(req.MimeType, req.Compression)
	if err := validateSelectedCompression(req); err != nil {
		return StoreResult{}, err
	}

	if err := os.MkdirAll(s.tempDir, 0o755); err != nil {
		return StoreResult{}, fmt.Errorf("create blob temp dir: %w", err)
	}
	if err := os.MkdirAll(s.blobDir, 0o755); err != nil {
		return StoreResult{}, fmt.Errorf("create blob dir: %w", err)
	}

	tmpFile, err := os.CreateTemp(s.tempDir, "blob-*.tmp")
	if err != nil {
		return StoreResult{}, fmt.Errorf("%w: %w", apperrors.ErrDataNotCreated, err)
	}

	tmpPath := tmpFile.Name()
	removeTemp := true
	defer func() {
		if removeTemp {
			_ = os.Remove(tmpPath)
		}
	}()

	hOriginal := sha256.New()
	teeReader := io.TeeReader(req.Source, hOriginal)

	hStored := sha256.New()
	storedWriter := io.MultiWriter(tmpFile, hStored)

	originalSize, err := writeStoredBlob(ctx, teeReader, storedWriter, req)
	if err != nil {
		_ = tmpFile.Close()
		return StoreResult{}, err
	}

	if err := tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		return StoreResult{}, fmt.Errorf("sync blob temp file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return StoreResult{}, fmt.Errorf("close blob temp file: %w", err)
	}

	sourceSHA256 := hex.EncodeToString(hOriginal.Sum(nil))
	storedSHA256 := hex.EncodeToString(hStored.Sum(nil))
	relativePath := PathForSHA256(sourceSHA256)
	finalPath := filepath.Join(s.blobDir, relativePath)

	if err := os.MkdirAll(filepath.Dir(finalPath), 0o755); err != nil {
		return StoreResult{}, fmt.Errorf("create blob fanout dir: %w", err)
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return StoreResult{}, fmt.Errorf("commit blob file: %w", err)
	}
	removeTemp = false

	info, err := os.Stat(finalPath)
	if err != nil {
		return StoreResult{}, fmt.Errorf("stat stored blob: %w", err)
	}

	return StoreResult{
		SourceSHA256:     sourceSHA256,
		StoredSHA256:     storedSHA256,
		RelativePath:     relativePath,
		OriginalSize:     originalSize,
		StoredSize:       info.Size(),
		MimeType:         req.MimeType,
		Compression:      req.Compression,
		CompressionLevel: req.CompressionLevel,
		Encryption:       req.Encryption,
	}, nil
}

func (s *Storage) validate() error {
	if s == nil || strings.TrimSpace(s.baseDir) == "" {
		return apperrors.ErrInvalidStorage
	}
	return nil
}

func validateStoreReq(req StoreRequest) error {
	if req.Source == nil {
		return apperrors.ErrNilSource
	}
	if strings.TrimSpace(req.MimeType) == "" {
		return apperrors.ErrEmptyMimeType
	}

	switch req.Compression {
	case CompressionAuto, CompressionNone, CompressionZstd:
	default:
		return apperrors.ErrInvalidCompression
	}

	return nil
}

func normalizeStoreReq(req StoreRequest) StoreRequest {
	if req.Compression == "" {
		req.Compression = CompressionAuto
	}
	if req.CompressionLevel == 0 {
		req.CompressionLevel = defaultCompressionLevel
	}
	if req.Encryption == "" {
		req.Encryption = EncryptionNone
	}

	return req
}

func writeStoredBlob(ctx context.Context, source io.Reader, stored io.Writer, req StoreRequest) (int64, error) {
	counter := &countingReader{reader: source}

	switch req.Compression {
	case CompressionNone:
		if _, err := copyWithContext(ctx, stored, counter); err != nil {
			return 0, fmt.Errorf("store blob bytes: %w", err)
		}

	case CompressionZstd:
		encoder, err := zstd.NewWriter(
			stored,
			zstd.WithEncoderLevel(zstd.EncoderLevelFromZstd(req.CompressionLevel)),
			zstd.WithEncoderConcurrency(max(1, runtime.NumCPU()/2)),
		)
		if err != nil {
			return 0, fmt.Errorf("create zstd encoder: %w", err)
		}

		if _, err := copyWithContext(ctx, encoder, counter); err != nil {
			_ = encoder.Close()
			return 0, fmt.Errorf("compress blob bytes: %w", err)
		}

		if err := encoder.Close(); err != nil {
			return 0, fmt.Errorf("flush zstd encoder: %w", err)
		}

	default:
		return 0, apperrors.ErrInvalidCompression
	}

	return counter.n, nil
}

func copyWithContext(ctx context.Context, dst io.Writer, src io.Reader) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	return io.Copy(dst, readerWithContext{ctx: ctx, reader: src})
}

type readerWithContext struct {
	ctx    context.Context
	reader io.Reader
}

func (r readerWithContext) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}

	return r.reader.Read(p)
}

type countingReader struct {
	reader io.Reader
	n      int64
}

func (r *countingReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.n += int64(n)

	return n, err
}
