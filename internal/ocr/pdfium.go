package ocr

import (
	"context"
	"errors"
	"image"
	"strings"
	"time"

	"github.com/klippa-app/go-pdfium"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/responses"
	"github.com/klippa-app/go-pdfium/webassembly"
)

const defaultPDFiumTimeout = 30 * time.Second

var (
	ErrMissingPDFiumInstance = errors.New("pdfium instance is nil")
	ErrInvalidPageIndex      = errors.New("pdf page index must be non-negative")
	ErrRenderedImageMissing  = errors.New("pdfium rendered image is nil")
)

type PDFiumConfig struct {
	Timeout  time.Duration
	MinIdle  int
	MaxIdle  int
	MaxTotal int
}

type PDFiumRenderer struct {
	pool     pdfium.Pool
	instance pdfium.Pdfium
	timeout  time.Duration
}

var _ Renderer = (*PDFiumRenderer)(nil)

func NewPDFiumRenderer(config PDFiumConfig) (*PDFiumRenderer, error) {
	timeout := config.Timeout
	if timeout <= 0 {
		timeout = defaultPDFiumTimeout
	}

	minIdle := positiveOrDefault(config.MinIdle, 1)
	maxIdle := positiveOrDefault(config.MaxIdle, 1)
	maxTotal := positiveOrDefault(config.MaxTotal, 1)

	pool, err := webassembly.Init(webassembly.Config{
		MinIdle:  minIdle,
		MaxIdle:  maxIdle,
		MaxTotal: maxTotal,
	})
	if err != nil {
		return nil, err
	}

	instance, err := pool.GetInstance(timeout)
	if err != nil {
		_ = pool.Close()
		return nil, err
	}

	return &PDFiumRenderer{
		pool:     pool,
		instance: instance,
		timeout:  timeout,
	}, nil
}

func (r *PDFiumRenderer) Close() error {
	if r == nil {
		return nil
	}

	var closeErr error
	if r.instance != nil {
		closeErr = errors.Join(closeErr, r.instance.Close())
		r.instance = nil
	}
	if r.pool != nil {
		closeErr = errors.Join(closeErr, r.pool.Close())
		r.pool = nil
	}

	return closeErr
}

func (r *PDFiumRenderer) Info(ctx context.Context, path string) (Info, error) {
	if err := r.validate(ctx); err != nil {
		return Info{}, err
	}

	doc, err := r.openDocument(path)
	if err != nil {
		return Info{}, err
	}
	defer r.closeDocument(doc)

	pageCount, err := r.instance.FPDF_GetPageCount(&requests.FPDF_GetPageCount{
		Document: doc.Document,
	})
	if err != nil {
		return Info{}, err
	}

	hasTextLayer, err := r.hasTextLayer(ctx, doc, pageCount.PageCount)
	if err != nil {
		return Info{}, err
	}

	return Info{
		PageCount:    pageCount.PageCount,
		HasTextLayer: hasTextLayer,
	}, nil
}

func (r *PDFiumRenderer) RenderPage(ctx context.Context, path string, page PageIndex, opts RenderOptions) (image.Image, error) {
	if page < 0 {
		return nil, ErrInvalidPageIndex
	}
	if err := r.validate(ctx); err != nil {
		return nil, err
	}

	doc, err := r.openDocument(path)
	if err != nil {
		return nil, err
	}
	defer r.closeDocument(doc)

	rendered, err := r.instance.RenderPageInDPI(&requests.RenderPageInDPI{
		Page: requests.Page{
			ByIndex: &requests.PageByIndex{
				Document: doc.Document,
				Index:    int(page),
			},
		},
		DPI: normalizedDPI(opts.DPI),
	})
	if err != nil {
		return nil, err
	}
	defer rendered.Cleanup()

	if rendered.Result.Image == nil {
		return nil, ErrRenderedImageMissing
	}

	return cloneRGBA(rendered.Result.Image), nil
}

func (r *PDFiumRenderer) ExtractText(ctx context.Context, path string) ([]TextPage, error) {
	if err := r.validate(ctx); err != nil {
		return nil, err
	}

	doc, err := r.openDocument(path)
	if err != nil {
		return nil, err
	}
	defer r.closeDocument(doc)

	pageCount, err := r.instance.FPDF_GetPageCount(&requests.FPDF_GetPageCount{
		Document: doc.Document,
	})
	if err != nil {
		return nil, err
	}

	pages := make([]TextPage, 0, pageCount.PageCount)
	for page := 0; page < pageCount.PageCount; page++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		text, err := r.getPageText(doc, page)
		if err != nil {
			return nil, err
		}
		pages = append(pages, TextPage{
			PageIndex: page,
			Text:      text,
		})
	}

	return pages, nil
}

func (r *PDFiumRenderer) validate(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r == nil || r.instance == nil {
		return ErrMissingPDFiumInstance
	}
	return nil
}

func (r *PDFiumRenderer) openDocument(path string) (*responses.OpenDocument, error) {
	return r.instance.OpenDocument(&requests.OpenDocument{
		FilePath: &path,
	})
}

func (r *PDFiumRenderer) closeDocument(doc *responses.OpenDocument) {
	if doc == nil {
		return
	}
	_, _ = r.instance.FPDF_CloseDocument(&requests.FPDF_CloseDocument{
		Document: doc.Document,
	})
}

func (r *PDFiumRenderer) hasTextLayer(ctx context.Context, doc *responses.OpenDocument, pageCount int) (bool, error) {
	checkPages := boundedPageCount(pageCount, 3)
	for page := 0; page < checkPages; page++ {
		if err := ctx.Err(); err != nil {
			return false, err
		}

		text, err := r.getPageText(doc, page)
		if err != nil {
			return false, err
		}
		if strings.TrimSpace(text) != "" {
			return true, nil
		}
	}

	return false, nil
}

func (r *PDFiumRenderer) getPageText(doc *responses.OpenDocument, page int) (string, error) {
	text, err := r.instance.GetPageText(&requests.GetPageText{
		Page: requests.Page{
			ByIndex: &requests.PageByIndex{
				Document: doc.Document,
				Index:    page,
			},
		},
	})
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(text.Text), nil
}

func cloneRGBA(img *image.RGBA) *image.RGBA {
	if img == nil {
		return nil
	}

	cloned := image.NewRGBA(img.Bounds())
	copy(cloned.Pix, img.Pix)
	return cloned
}

func positiveOrDefault(value int, fallback int) int {
	if value <= 0 {
		return fallback
	}
	return value
}
