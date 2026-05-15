package blob

import (
	"context"
	"strings"
	"testing"
)

func TestChooseCompressionAutoCompressesTextLikeMIME(t *testing.T) {
	got := ChooseCompression("text/plain; charset=utf-8", CompressionAuto)
	if got != CompressionZstd {
		t.Fatalf("ChooseCompression(text/plain, auto) = %q, want %q", got, CompressionZstd)
	}
}

func TestChooseCompressionAutoSkipsAlreadyCompressedMIME(t *testing.T) {
	tests := []string{
		"application/pdf",
		"application/zip",
		"image/jpeg",
		"image/png",
		"image/webp",
		"video/mp4",
	}

	for _, mimeType := range tests {
		t.Run(mimeType, func(t *testing.T) {
			got := ChooseCompression(mimeType, CompressionAuto)
			if got != CompressionNone {
				t.Fatalf("ChooseCompression(%q, auto) = %q, want %q", mimeType, got, CompressionNone)
			}
		})
	}
}

func TestChooseCompressionExplicitChoiceWins(t *testing.T) {
	if got := ChooseCompression("text/plain", CompressionNone); got != CompressionNone {
		t.Fatalf("ChooseCompression(text/plain, none) = %q, want %q", got, CompressionNone)
	}

	if got := ChooseCompression("application/zip", CompressionZstd); got != CompressionZstd {
		t.Fatalf("ChooseCompression(application/zip, zstd) = %q, want %q", got, CompressionZstd)
	}
}

func TestStoreAutoCompressesTextWhenSmaller(t *testing.T) {
	storage := NewStorage(t.TempDir())

	input := strings.Repeat("hello hello hello hello hello\n", 1000)

	result, err := storage.Store(context.Background(), StoreRequest{
		Source:           strings.NewReader(input),
		MimeType:         "text/plain; charset=utf-8",
		Compression:      CompressionAuto,
		CompressionLevel: 3,
		Encryption:       EncryptionNone,
	})
	if err != nil {
		t.Fatalf("Store returned error: %v", err)
	}

	if result.Compression != CompressionZstd {
		t.Fatalf("Compression = %q, want %q", result.Compression, CompressionZstd)
	}
	if result.CompressionLevel != 3 {
		t.Fatalf("CompressionLevel = %d, want 3", result.CompressionLevel)
	}
	if result.StoredSize >= result.OriginalSize {
		t.Fatalf("StoredSize = %d, want smaller than OriginalSize %d", result.StoredSize, result.OriginalSize)
	}
}

func TestStoreAutoFallsBackToNoneWhenZstdIsNotSmaller(t *testing.T) {
	storage := NewStorage(t.TempDir())

	result, err := storage.Store(context.Background(), StoreRequest{
		Source:           strings.NewReader("123"),
		MimeType:         "text/plain; charset=utf-8",
		Compression:      CompressionAuto,
		CompressionLevel: 3,
		Encryption:       EncryptionNone,
	})
	if err != nil {
		t.Fatalf("Store returned error: %v", err)
	}

	if result.Compression != CompressionNone {
		t.Fatalf("Compression = %q, want %q", result.Compression, CompressionNone)
	}
	if result.CompressionLevel != 0 {
		t.Fatalf("CompressionLevel = %d, want 0", result.CompressionLevel)
	}
	if result.StoredSize != result.OriginalSize {
		t.Fatalf("StoredSize = %d, want OriginalSize %d", result.StoredSize, result.OriginalSize)
	}
}

func TestStoreAutoSkipsAlreadyCompressedMIME(t *testing.T) {
	storage := NewStorage(t.TempDir())

	result, err := storage.Store(context.Background(), StoreRequest{
		Source:           strings.NewReader("pretend zip bytes"),
		MimeType:         "application/zip",
		Compression:      CompressionAuto,
		CompressionLevel: 3,
		Encryption:       EncryptionNone,
	})
	if err != nil {
		t.Fatalf("Store returned error: %v", err)
	}

	if result.Compression != CompressionNone {
		t.Fatalf("Compression = %q, want %q", result.Compression, CompressionNone)
	}
	if result.CompressionLevel != 0 {
		t.Fatalf("CompressionLevel = %d, want 0", result.CompressionLevel)
	}
	if result.StoredSize != result.OriginalSize {
		t.Fatalf("StoredSize = %d, want OriginalSize %d", result.StoredSize, result.OriginalSize)
	}
}
