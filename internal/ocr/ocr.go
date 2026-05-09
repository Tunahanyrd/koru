package ocr

import (
	"context"
	"image"
)

type Options struct {
	Language    string
	PageSegMode string
	DPI         int
	UseOtsu     bool
}

type Result struct {
	Text       string
	Confidence float64
}

type Engine interface {
	Recognize(ctx context.Context, img image.Image, opts Options) (Result, error)
}
