package document

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"koru/internal/apperrors"
	"koru/internal/blob"
	"koru/internal/ocr"
	"koru/internal/search"
	"koru/internal/store/jobs"

	"github.com/gabriel-vasile/mimetype"
)

func (s *Service) Import(ctx context.Context, req ImportRequest) (ImportResult, error) {
	if err := s.validate(); err != nil {
		return ImportResult{}, err
	}
	if strings.TrimSpace(req.Path) == "" {
		return ImportResult{}, apperrors.ErrMissingPath
	}

	file, err := os.Open(req.Path)
	if err != nil {
		return ImportResult{}, fmt.Errorf("open document: %w", err)
	}
	defer file.Close()

	mimeType, err := mimetype.DetectFile(req.Path)
	if err != nil {
		return ImportResult{}, fmt.Errorf("detect document mime type: %w", err)
	}

	storedBlob, err := s.storage.Store(ctx, blob.StoreRequest{
		Source:           file,
		MimeType:         mimeType.String(),
		Compression:      req.Compression,
		CompressionLevel: req.CompressionLevel,
		Encryption:       req.Encryption,
	})
	if err != nil {
		return ImportResult{}, err
	}

	docStatus := StatusImported
	isOCRable := mimeType.String() == "application/pdf" || strings.HasPrefix(mimeType.String(), "image/")
	if isOCRable {
		docStatus = StatusProcessing
	}

	now := time.Now().UTC()
	doc := Document{
		Title:            titleForImport(req, req.Path),
		OriginalFilename: filepath.Base(req.Path),
		DisplayName:      displayNameForImport(req, req.Path),
		Extension:        strings.ToLower(filepath.Ext(req.Path)),
		MimeType:         mimeType.String(),
		Status:           docStatus,
		CreatedAt:        now,
		UpdatedAt:        now,
		ImportedAt:       now,
	}

	doc, err = s.repository.SaveImport(ctx, doc, storedBlob, req.TagIDs)
	if err != nil {
		return ImportResult{}, err
	}

	var ocrJobScheduled bool
	if isOCRable && s.jobsRepo != nil {
		_, err = s.jobsRepo.CreateJob(ctx, doc.ID, jobs.KindOCR)
		if err != nil {
			return ImportResult{}, fmt.Errorf("queue ocr job: %w", err)
		}
		ocrJobScheduled = true
	}

	var indexedText string
	if !ocrJobScheduled {
		indexedText, err = extractIndexableText(req.Path, mimeType.String())
		if err != nil {
			return ImportResult{}, err
		}
	}

	if !ocrJobScheduled && s.searchIndex != nil {
		if err := s.searchIndex.Index(ctx, search.IndexedDocument{
			DocumentID:       doc.ID,
			Title:            doc.Title,
			OriginalFilename: doc.OriginalFilename,
			DisplayName:      doc.DisplayName,
			TextContent:      indexedText,
		}); err != nil {
			return ImportResult{}, err
		}
	}

	return ImportResult{
		Document: doc,
		Blob:     storedBlob,
		Imported: now,
	}, nil
}

func titleForImport(req ImportRequest, path string) string {
	if strings.TrimSpace(req.Title) != "" {
		return strings.TrimSpace(req.Title)
	}

	name := filepath.Base(path)
	ext := filepath.Ext(name)
	return strings.TrimSuffix(name, ext)
}

func displayNameForImport(req ImportRequest, path string) string {
	if strings.TrimSpace(req.DisplayName) != "" {
		return strings.TrimSpace(req.DisplayName)
	}

	return filepath.Base(path)
}

func textContent(result *ocr.ExtractResult) string {
	if result == nil {
		return ""
	}

	return result.Text
}
