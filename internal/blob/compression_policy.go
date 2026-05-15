package blob

import (
	"koru/internal/apperrors"
	stdmime "mime"
	"strings"
)

// ChooseCompression returns the storage compression mode Koru should use for
// a blob.
//
// Explicit caller choices win. The MIME-aware policy only runs when the caller
// asks for automatic compression.
func ChooseCompression(mimeType string, requested Compression) Compression {
	switch requested {
	case "", CompressionAuto:
		return chooseAutomaticCompression(mimeType)
	case CompressionNone, CompressionZstd:
		return requested
	default:
		return requested
	}
}

func chooseAutomaticCompression(mimeType string) Compression {
	if isAlreadyCompressedMime(mimeType) {
		return CompressionNone
	}

	if isCompressibleMime(mimeType) {
		return CompressionZstd
	}

	return CompressionNone
}

func isCompressibleMime(mimeType string) bool {
	mimeType = baseMimeType(mimeType)

	if strings.HasPrefix(mimeType, "text/") {
		return true
	}

	if strings.HasSuffix(mimeType, "+json") || strings.HasSuffix(mimeType, "+xml") {
		return true
	}

	switch mimeType {
	case
		"application/json",
		"application/x-ndjson",
		"application/xml",
		"application/xhtml+xml",
		"application/yaml",
		"application/x-yaml",
		"application/toml",
		"application/sql",
		"application/javascript",
		"application/ecmascript",
		"image/svg+xml":
		return true
	default:
		return false
	}
}

func isAlreadyCompressedMime(mimeType string) bool {
	mimeType = baseMimeType(mimeType)

	switch mimeType {
	case
		"application/pdf",
		"application/zip",
		"application/gzip",
		"application/x-gzip",
		"application/zstd",
		"application/x-zstd",
		"application/x-7z-compressed",
		"application/x-rar-compressed",
		"application/x-bzip2",
		"application/x-xz",
		"application/vnd.rar",
		"application/vnd.ms-cab-compressed",

		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"application/vnd.openxmlformats-officedocument.presentationml.presentation",
		"application/vnd.oasis.opendocument.text",
		"application/vnd.oasis.opendocument.spreadsheet",
		"application/vnd.oasis.opendocument.presentation",

		"image/jpeg",
		"image/png",
		"image/webp",
		"image/gif",
		"image/heic",
		"image/heif",
		"image/avif",

		"audio/mpeg",
		"audio/ogg",
		"audio/opus",
		"audio/flac",

		"video/mp4",
		"video/mpeg",
		"video/quicktime",
		"video/webm":
		return true
	default:
		return false
	}
}

func baseMimeType(mimeType string) string {
	mediaType, _, err := stdmime.ParseMediaType(mimeType)
	if err != nil {
		return strings.TrimSpace(mimeType)
	}

	return strings.TrimSpace(mediaType)
}

func validateSelectedCompression(req StoreRequest) error {
	switch req.Compression {
	case CompressionNone:
		return nil
	case CompressionZstd:
		if req.CompressionLevel < 1 || req.CompressionLevel > 22 {
			return apperrors.ErrInvalidCompressionLv
		}
		return nil
	default:
		return apperrors.ErrInvalidCompression
	}
}
