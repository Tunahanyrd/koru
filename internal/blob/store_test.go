package blob

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"koru/internal/apperrors"

	"github.com/klauspost/compress/zstd"
)

func TestStoreWithoutCompression(t *testing.T) {
	content := []byte("plain document bytes")
	storage := NewStorage(t.TempDir())

	result, err := storage.Store(context.Background(), StoreRequest{
		Source:      bytes.NewReader(content),
		MimeType:    "text/plain",
		Compression: CompressionNone,
	})
	if err != nil {
		t.Fatalf("Store returned error: %v", err)
	}

	wantSHA := sha256Hex(content)
	if result.SourceSHA256 != wantSHA {
		t.Fatalf("SourceSHA256 = %q, want %q", result.SourceSHA256, wantSHA)
	}
	if result.StoredSHA256 != wantSHA {
		t.Fatalf("StoredSHA256 = %q, want %q", result.StoredSHA256, wantSHA)
	}
	if result.OriginalSize != int64(len(content)) {
		t.Fatalf("OriginalSize = %d, want %d", result.OriginalSize, len(content))
	}
	if result.StoredSize != int64(len(content)) {
		t.Fatalf("StoredSize = %d, want %d", result.StoredSize, len(content))
	}

	stored := readStoredBlob(t, storage.baseDir, result.RelativePath)
	if !bytes.Equal(stored, content) {
		t.Fatalf("stored content = %q, want %q", stored, content)
	}
}

func TestExtractWithoutCompression(t *testing.T) {
	content := []byte("plain document bytes")
	storage := NewStorage(t.TempDir())

	result, err := storage.Store(context.Background(), StoreRequest{
		Source:      bytes.NewReader(content),
		MimeType:    "text/plain",
		Compression: CompressionNone,
	})
	if err != nil {
		t.Fatalf("Store returned error: %v", err)
	}

	var extracted bytes.Buffer
	written, err := storage.Extract(context.Background(), storedObjectFromResult(result), &extracted)
	if err != nil {
		t.Fatalf("Extract returned error: %v", err)
	}
	if written != int64(len(content)) {
		t.Fatalf("Extract wrote %d bytes, want %d", written, len(content))
	}
	if !bytes.Equal(extracted.Bytes(), content) {
		t.Fatalf("extracted content = %q, want %q", extracted.Bytes(), content)
	}
}

func TestStoreWithZstdCompression(t *testing.T) {
	content := []byte(strings.Repeat("compressible document text\n", 100))
	storage := NewStorage(t.TempDir())

	result, err := storage.Store(context.Background(), StoreRequest{
		Source:           bytes.NewReader(content),
		MimeType:         "text/plain",
		Compression:      CompressionZstd,
		CompressionLevel: 3,
	})
	if err != nil {
		t.Fatalf("Store returned error: %v", err)
	}

	if result.SourceSHA256 != sha256Hex(content) {
		t.Fatalf("SourceSHA256 = %q, want original content hash", result.SourceSHA256)
	}

	stored := readStoredBlob(t, storage.baseDir, result.RelativePath)
	if result.StoredSHA256 != sha256Hex(stored) {
		t.Fatalf("StoredSHA256 = %q, want stored blob hash", result.StoredSHA256)
	}
	if result.StoredSHA256 == result.SourceSHA256 {
		t.Fatalf("StoredSHA256 should differ from SourceSHA256 for compressed content")
	}

	decoder, err := zstd.NewReader(bytes.NewReader(stored))
	if err != nil {
		t.Fatalf("create zstd decoder: %v", err)
	}
	defer decoder.Close()

	decoded, err := decoder.DecodeAll(stored, nil)
	if err != nil {
		t.Fatalf("decode stored blob: %v", err)
	}
	if !bytes.Equal(decoded, content) {
		t.Fatalf("decoded content mismatch")
	}
}

func TestExtractWithZstdCompression(t *testing.T) {
	content := []byte(strings.Repeat("compressible document text\n", 100))
	storage := NewStorage(t.TempDir())

	result, err := storage.Store(context.Background(), StoreRequest{
		Source:           bytes.NewReader(content),
		MimeType:         "text/plain",
		Compression:      CompressionZstd,
		CompressionLevel: 3,
	})
	if err != nil {
		t.Fatalf("Store returned error: %v", err)
	}

	var extracted bytes.Buffer
	written, err := storage.Extract(context.Background(), storedObjectFromResult(result), &extracted)
	if err != nil {
		t.Fatalf("Extract returned error: %v", err)
	}
	if written != int64(len(content)) {
		t.Fatalf("Extract wrote %d bytes, want %d", written, len(content))
	}
	if !bytes.Equal(extracted.Bytes(), content) {
		t.Fatalf("extracted content mismatch")
	}
}

func TestExtractVerifiesSourceHash(t *testing.T) {
	content := []byte(strings.Repeat("compressible document text\n", 100))
	storage := NewStorage(t.TempDir())

	result, err := storage.Store(context.Background(), StoreRequest{
		Source:           bytes.NewReader(content),
		MimeType:         "text/plain",
		Compression:      CompressionZstd,
		CompressionLevel: 3,
	})
	if err != nil {
		t.Fatalf("Store returned error: %v", err)
	}

	obj := storedObjectFromResult(result)
	obj.SourceSHA256 = sha256Hex([]byte("different original bytes"))

	var extracted bytes.Buffer
	_, err = storage.Extract(context.Background(), obj, &extracted)
	if !errors.Is(err, apperrors.ErrSourceHashMismatch) {
		t.Fatalf("Extract error = %v, want ErrSourceHashMismatch", err)
	}
}

func readStoredBlob(t *testing.T, baseDir string, relativePath string) []byte {
	t.Helper()

	path := filepath.Join(baseDir, "blobs", relativePath)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read stored blob %s: %v", path, err)
	}
	return content
}

func sha256Hex(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func storedObjectFromResult(result StoreResult) StoredObject {
	return StoredObject{
		RelativePath: result.RelativePath,
		SourceSHA256: result.SourceSHA256,
		StoredSHA256: result.StoredSHA256,
		StoredSize:   result.StoredSize,
		Compression:  result.Compression,
		Encryption:   result.Encryption,
	}
}
