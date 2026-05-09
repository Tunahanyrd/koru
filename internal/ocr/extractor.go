package ocr

import (
	"context"
	"errors"
	"fmt"
	"image"
	"os"
	"strings"
)

var (
	ErrUnsupportedContentType = errors.New("unsupported OCR content type")
	ErrMissingPDFService      = errors.New("ocr pdf service is nil")
	ErrMissingImageEngine     = errors.New("ocr image engine is nil")
)

type Extractor interface {
	Extract(ctx context.Context, req ExtractRequest) (ExtractResult, error)
}

type ExtractRequest struct {
	Path     string
	MimeType string
	Options  Options
	PDF      PDFOptions
}

type ExtractResult struct {
	Text   string
	Source string
}

type Service struct {
	PDFService  *PDFService
	ImageEngine Engine
}

func (s Service) Extract(ctx context.Context, req ExtractRequest) (ExtractResult, error) {
	mimeType := strings.ToLower(strings.TrimSpace(req.MimeType))

	switch {
	case mimeType == "application/pdf":
		if s.PDFService == nil {
			return ExtractResult{}, ErrMissingPDFService
		}
		text, err := s.PDFService.ExtractText(ctx, req.Path, req.PDF)
		if err != nil {
			return ExtractResult{}, err
		}
		return ExtractResult{Text: text, Source: "pdf"}, nil
	case strings.HasPrefix(mimeType, "image/"):
		if s.ImageEngine == nil {
			return ExtractResult{}, ErrMissingImageEngine
		}
		text, err := s.extractImage(ctx, req)
		if err != nil {
			return ExtractResult{}, err
		}
		return ExtractResult{Text: text, Source: "image"}, nil
	case strings.HasPrefix(mimeType, "text/"):
		text, err := os.ReadFile(req.Path)
		if err != nil {
			return ExtractResult{}, fmt.Errorf("read text for OCR extraction: %w", err)
		}
		return ExtractResult{Text: string(text), Source: "text"}, nil
	default:
		return ExtractResult{}, fmt.Errorf("%w: %s", ErrUnsupportedContentType, req.MimeType)
	}
}

func (s Service) extractImage(ctx context.Context, req ExtractRequest) (string, error) {
	file, err := os.Open(req.Path)
	if err != nil {
		return "", fmt.Errorf("open image for OCR extraction: %w", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return "", fmt.Errorf("decode image for OCR extraction: %w", err)
	}

	result, err := s.ImageEngine.Recognize(ctx, img, req.Options)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(result.Text), nil
}
