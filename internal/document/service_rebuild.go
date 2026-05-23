package document

import (
	"bytes"
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"

	"koru/internal/blob"
	"koru/internal/search"
	"koru/internal/zstdutil"
)

func (s *Service) RebuildIndex(ctx context.Context, dataDir string) error {
	if err := s.validate(); err != nil {
		return err
	}

	indexables, err := s.repository.GetIndexableDocuments(ctx)
	if err != nil {
		return err
	}

	var searchDocs []search.IndexedDocument

	for _, d := range indexables {
		var textContent string

		if d.DerivedPath != "" {
			fullPath := filepath.Join(dataDir, d.DerivedPath)
			compressed, err := os.ReadFile(fullPath)
			if err != nil {
				log.Printf("Warning: failed to read derived OCR text file %s for document %d: %v\n", fullPath, d.ID, err)
			} else {
				decompressed, err := zstdutil.Decompress(compressed)
				if err != nil {
					log.Printf("Warning: failed to decompress derived OCR text for document %d: %v\n", d.ID, err)
				} else {
					textContent = string(decompressed)
				}
			}
		}

		if textContent == "" && (strings.HasPrefix(d.MimeType, "text/") || d.MimeType == "application/x-empty") {
			obj := blob.StoredObject{
				RelativePath: d.BlobPath,
				Compression:  blob.Compression(d.Compression),
				Encryption:   blob.EncryptionMode(d.Encryption),
			}
			var buf bytes.Buffer
			if _, err := s.storage.Extract(ctx, obj, &buf); err != nil {
				log.Printf("Warning: failed to extract text content from original blob %s for document %d: %v\n", d.BlobPath, d.ID, err)
			} else {
				textContent = buf.String()
			}
		}

		searchDocs = append(searchDocs, search.IndexedDocument{
			DocumentID:       d.ID,
			Title:            d.Title,
			OriginalFilename: d.OriginalFilename,
			DisplayName:      d.DisplayName,
			Tags:             d.Tags,
			TextContent:      textContent,
		})
	}

	return s.searchIndex.Rebuild(ctx, searchDocs)
}
