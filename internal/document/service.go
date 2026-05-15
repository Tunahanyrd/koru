package document

import (
	"context"
	"errors"
	"fmt"
	stdmime "mime"
	"os"
	"path/filepath"
	"strings"
	"time"

	"koru/internal/apperrors"
	"koru/internal/blob"
	"koru/internal/ocr"
	"koru/internal/search"

	"github.com/gabriel-vasile/mimetype"
)

var (
	ErrMissingBlobStorage      = errors.New("document blob storage is nil")
	ErrMissingRepository       = errors.New("document repository is nil")
	ErrMissingPath             = errors.New("document path is empty")
	ErrExportDestinationExists = errors.New("export destination exists")
)

type Service struct {
	storage     *blob.Storage
	repository  Repository
	ocr         ocr.Extractor
	searchIndex search.Index
}

func NewService(storage *blob.Storage, repository Repository, extractor ocr.Extractor, searchIndex search.Index) *Service {
	return &Service{
		storage:     storage,
		repository:  repository,
		ocr:         extractor,
		searchIndex: searchIndex,
	}
}

func (s *Service) Import(ctx context.Context, req ImportRequest) (ImportResult, error) {
	if err := s.validate(); err != nil {
		return ImportResult{}, err
	}
	if strings.TrimSpace(req.Path) == "" {
		return ImportResult{}, ErrMissingPath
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

	now := time.Now().UTC()
	doc := Document{
		FolderID:         req.FolderID,
		Title:            titleForImport(req, req.Path),
		OriginalFilename: filepath.Base(req.Path),
		DisplayName:      displayNameForImport(req, req.Path),
		Extension:        strings.ToLower(filepath.Ext(req.Path)),
		MimeType:         mimeType.String(),
		Status:           StatusImported,
		CreatedAt:        now,
		UpdatedAt:        now,
		ImportedAt:       now,
	}

	doc, err = s.repository.SaveImport(ctx, doc, storedBlob)
	if err != nil {
		return ImportResult{}, err
	}

	var ocrResult *ocr.ExtractResult
	if s.ocr != nil {
		extractReq := req.OCR
		extractReq.Path = req.Path
		extractReq.MimeType = mimeType.String()

		extracted, err := s.ocr.Extract(ctx, extractReq)
		if err != nil {
			return ImportResult{}, err
		}
		ocrResult = &extracted
	}

	indexedText := textContent(ocrResult)
	if indexedText == "" {
		indexedText, err = extractIndexableText(req.Path, mimeType.String())
		if err != nil {
			return ImportResult{}, err
		}
	}

	if s.searchIndex != nil {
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
		OCR:      ocrResult,
		Imported: now,
	}, nil
}

func (s *Service) Export(ctx context.Context, documentID int64, outDir string, overwrite bool) error {
	var (
		file *os.File
		err  error
	)

	if err := s.validate(); err != nil {
		return err
	}

	doc, obj, err := s.repository.GetWithStoredObject(ctx, documentID)
	if err != nil {
		return err
	}

	if strings.TrimSpace(outDir) == "" {
		outDir = "."
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("create export dir: %w", err)
	}

	outPath := filepath.Join(outDir, doc.DisplayName)

	if overwrite {
		file, err = os.OpenFile(
			outPath,
			os.O_CREATE|os.O_WRONLY|os.O_TRUNC,
			0o644,
		)
	} else {
		file, err = os.OpenFile(
			outPath,
			os.O_CREATE|os.O_EXCL|os.O_WRONLY,
			0o644,
		)
	}
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s (use --overwrite to replace it)", ErrExportDestinationExists, outPath)
		}
		return fmt.Errorf("open export destination %s: %w", outPath, err)
	}

	_, err = s.storage.Extract(ctx, obj, file)
	if err != nil {
		_ = file.Close()
		_ = os.Remove(outPath)

		if errors.Is(err, apperrors.ErrStoredHashMismatch) || errors.Is(err, apperrors.ErrSourceHashMismatch) {
			return fmt.Errorf("export integrity check failed for document %d: %w", documentID, err)
		}
		return err
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close exported document: %w", err)
	}

	return nil
}

func (s *Service) validate() error {
	if s == nil || s.storage == nil {
		return ErrMissingBlobStorage
	}
	if s.repository == nil {
		return ErrMissingRepository
	}
	return nil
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
