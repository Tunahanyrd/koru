package document

import (
	"fmt"
	stdmime "mime"
	"os"
	"strings"
)

const maxIndexedTextBytes = 1 << 20 // 1 MiB

func extractIndexableText(path string, mimeType string) (string, error) {
	if !isPlainTextLike(mimeType) {
		return "", nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read text content for search index: %w", err)
	}

	if len(data) > maxIndexedTextBytes {
		data = data[:maxIndexedTextBytes]
	}

	return string(data), nil
}

func isPlainTextLike(mimeType string) bool {
	mimeType = baseMimeType(mimeType)

	if strings.HasPrefix(mimeType, "text/") {
		return true
	}

	switch mimeType {
	case
		"application/json",
		"application/xml",
		"application/x-yaml",
		"application/yaml",
		"application/toml":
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
