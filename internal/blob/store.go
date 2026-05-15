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

type tempBlob struct {
	Path         string
	SourceSHA256 string
	StoredSHA256 string
	OriginalSize int64
	StoredSize   int64
	Compression  Compression
}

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

	written, err := s.writeTempBlob(ctx, req)
	if err != nil {
		return StoreResult{}, err
	}

	removeTemp := true
	defer func() {
		if removeTemp {
			_ = os.Remove(written.Path)
		}
	}()

	if written.Compression == CompressionZstd && written.StoredSize >= written.OriginalSize {
		seeker, ok := req.Source.(io.Seeker)
		if !ok {
			return StoreResult{}, fmt.Errorf("cannot retry uncompressed fallback: source is not seekable")
		}

		if _, err := seeker.Seek(0, io.SeekStart); err != nil {
			return StoreResult{}, fmt.Errorf("rewind source for uncompressed fallback: %w", err)
		}

		_ = os.Remove(written.Path)

		req.Compression = CompressionNone

		written, err = s.writeTempBlob(ctx, req)
		if err != nil {
			return StoreResult{}, err
		}
	}

	relativePath := PathForSHA256(written.SourceSHA256)
	finalPath := filepath.Join(s.blobDir, relativePath)

	if err := os.MkdirAll(filepath.Dir(finalPath), 0o755); err != nil {
		return StoreResult{}, fmt.Errorf("create blob fanout dir: %w", err)
	}

	if err := os.Rename(written.Path, finalPath); err != nil {
		return StoreResult{}, fmt.Errorf("commit blob file: %w", err)
	}
	removeTemp = false

	return StoreResult{
		SourceSHA256: written.SourceSHA256,
		StoredSHA256: written.StoredSHA256,
		RelativePath: relativePath,
		OriginalSize: written.OriginalSize,
		StoredSize:   written.StoredSize,
		MimeType:     req.MimeType,
		Compression:  written.Compression,
		CompressionLevel: finalCompressionLevel(
			written.Compression,
			req.CompressionLevel,
		),
		Encryption: req.Encryption,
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

func (s *Storage) writeTempBlob(ctx context.Context, req StoreRequest) (tempBlob, error) {
	tmpFile, err := os.CreateTemp(s.tempDir, "blob-*.tmp")
	if err != nil {
		return tempBlob{}, fmt.Errorf("%w: %w", apperrors.ErrDataNotCreated, err)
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
		return tempBlob{}, err
	}

	if err := tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		return tempBlob{}, fmt.Errorf("sync blob temp file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return tempBlob{}, fmt.Errorf("close blob temp file: %w", err)
	}

	info, err := os.Stat(tmpPath)
	if err != nil {
		return tempBlob{}, fmt.Errorf("stat blob temp file: %w", err)
	}

	removeTemp = false

	return tempBlob{
		Path:         tmpPath,
		SourceSHA256: hex.EncodeToString(hOriginal.Sum(nil)),
		StoredSHA256: hex.EncodeToString(hStored.Sum(nil)),
		OriginalSize: originalSize,
		StoredSize:   info.Size(),
		Compression:  req.Compression,
	}, nil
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

func finalCompressionLevel(compression Compression, level int) int {
	if compression != CompressionZstd {
		return 0
	}

	return level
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
