package ocr

import (
	"context"
	"errors"
	"strconv"
	"strings"
)

var (
	ErrMissingRenderer = errors.New("ocr renderer is nil")
	ErrMissingEngine   = errors.New("ocr engine is nil")
)

type PDFService struct {
	Renderer Renderer
	Engine   Engine
}

type PDFOptions struct {
	DPI             int
	Language        string
	PageSegMode     string
	UseOtsu         bool
	MaxPages        int
	PreferTextLayer bool
}

func (s PDFService) ExtractText(ctx context.Context, path string, opts PDFOptions) (string, error) {
	if s.Renderer == nil {
		return "", ErrMissingRenderer
	}

	info, err := s.Renderer.Info(ctx, path)
	if err != nil {
		return "", err
	}

	if opts.PreferTextLayer && info.HasTextLayer {
		text, err := s.extractTextLayer(ctx, path, opts)
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(text) != "" {
			return text, nil
		}
	}

	if s.Engine == nil {
		return "", ErrMissingEngine
	}

	pageCount := boundedPageCount(info.PageCount, opts.MaxPages)
	var out strings.Builder

	for page := 0; page < pageCount; page++ {
		img, err := s.Renderer.RenderPage(ctx, path, PageIndex(page), RenderOptions{
			DPI: normalizedDPI(opts.DPI),
		})
		if err != nil {
			return "", err
		}

		res, err := s.Engine.Recognize(ctx, img, Options{
			Language:    opts.Language,
			PageSegMode: opts.PageSegMode,
			DPI:         normalizedDPI(opts.DPI),
			UseOtsu:     opts.UseOtsu,
		})
		if err != nil {
			return "", err
		}

		writePage(&out, page+1, res.Text)
	}

	return strings.TrimSpace(out.String()), nil
}

func (s PDFService) extractTextLayer(ctx context.Context, path string, opts PDFOptions) (string, error) {
	pages, err := s.Renderer.ExtractText(ctx, path)
	if err != nil {
		return "", err
	}

	pageCount := boundedPageCount(len(pages), opts.MaxPages)
	var out strings.Builder

	for i := 0; i < pageCount; i++ {
		pageNumber := pages[i].PageIndex + 1
		if pageNumber <= 0 {
			pageNumber = i + 1
		}
		writePage(&out, pageNumber, pages[i].Text)
	}

	return strings.TrimSpace(out.String()), nil
}

func boundedPageCount(total int, max int) int {
	if total < 0 {
		return 0
	}
	if max > 0 && max < total {
		return max
	}
	return total
}

func normalizedDPI(dpi int) int {
	if dpi <= 0 {
		return 300
	}
	return dpi
}

func writePage(out *strings.Builder, pageNumber int, text string) {
	if strings.TrimSpace(text) == "" {
		return
	}

	if out.Len() > 0 {
		out.WriteString("\n\n")
	}

	out.WriteString("--- Page ")
	out.WriteString(strconv.Itoa(pageNumber))
	out.WriteString(" ---\n\n")
	out.WriteString(strings.TrimSpace(text))
}
