package ocr

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const (
	DefaultTesseractBinary = "tesseract"
	DefaultLanguage        = "eng"
	DefaultPageSegMode     = "3"
)

var ErrNilImage = errors.New("ocr image is nil")

type TesseractEngine struct {
	Binary  string
	TempDir string
}

var _ Engine = (*TesseractEngine)(nil)

func NewTesseractEngine(binary string) *TesseractEngine {
	if strings.TrimSpace(binary) == "" {
		binary = DefaultTesseractBinary
	}

	return &TesseractEngine{Binary: binary}
}

func (e *TesseractEngine) Recognize(ctx context.Context, img image.Image, opts Options) (Result, error) {
	if img == nil {
		return Result{}, ErrNilImage
	}

	input := PrepareForOCR(img, opts.UseOtsu)

	path, cleanup, err := e.writePNG(input)
	if err != nil {
		return Result{}, err
	}
	defer cleanup()

	lang := normalizedLanguage(opts.Language)
	out, err := e.runTesseract(ctx, path, lang, opts)
	if err != nil && lang != DefaultLanguage && isLanguageLoadError(err) {
		out, err = e.runTesseract(ctx, path, DefaultLanguage, opts)
	}
	if err != nil {
		return Result{}, err
	}

	return Result{
		Text:       strings.TrimSpace(string(out)),
		Confidence: 0,
	}, nil
}

func (e *TesseractEngine) runTesseract(ctx context.Context, path, language string, opts Options) ([]byte, error) {
	args := []string{path, "stdout", "-l", language}
	if opts.PageSegMode != "" {
		args = append(args, "--psm", opts.PageSegMode)
	} else {
		args = append(args, "--psm", DefaultPageSegMode)
	}
	if opts.DPI > 0 {
		args = append(args, "--dpi", strconv.Itoa(opts.DPI))
	}

	cmd := exec.CommandContext(ctx, e.binary(), args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}
		return nil, fmt.Errorf("tesseract recognize: %s", message)
	}
	return out, nil
}

func isLanguageLoadError(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "failed loading language") ||
		strings.Contains(message, "error opening data file") ||
		strings.Contains(message, "couldn't load any languages")
}

func (e *TesseractEngine) writePNG(img image.Image) (string, func(), error) {
	file, err := os.CreateTemp(e.TempDir, "koru-ocr-*.png")
	if err != nil {
		return "", func() {}, err
	}

	path := file.Name()
	cleanup := func() {
		_ = os.Remove(path)
	}

	if err := png.Encode(file, img); err != nil {
		_ = file.Close()
		cleanup()
		return "", func() {}, err
	}
	if err := file.Close(); err != nil {
		cleanup()
		return "", func() {}, err
	}

	return path, cleanup, nil
}

func (e *TesseractEngine) binary() string {
	if e == nil || strings.TrimSpace(e.Binary) == "" {
		return DefaultTesseractBinary
	}
	return e.Binary
}

func normalizedLanguage(language string) string {
	if strings.TrimSpace(language) == "" {
		return DefaultLanguage
	}
	return language
}
