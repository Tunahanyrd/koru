package ocr

import (
	"context"
	"image"
)

type PageIndex int

type Info struct {
	PageCount    int
	HasTextLayer bool
}

type RenderOptions struct {
	DPI int
}

type TextPage struct {
	PageIndex int
	Text      string
}

type Renderer interface {
	Info(ctx context.Context, path string) (Info, error)
	RenderPage(ctx context.Context, path string, page PageIndex, opts RenderOptions) (image.Image, error)
	ExtractText(ctx context.Context, path string) ([]TextPage, error)
}
