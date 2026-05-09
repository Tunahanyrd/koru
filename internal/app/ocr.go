package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"koru/internal/ocr"
)

func runOCR(args []string) error {
	flags := flag.NewFlagSet("ocr", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)

	language := flags.String("lang", ocr.DefaultLanguage, "Tesseract language")
	dpi := flags.Int("dpi", 300, "PDF render DPI")
	maxPages := flags.Int("max-pages", 0, "maximum pages to process")
	useOtsu := flags.Bool("otsu", false, "apply Otsu binarization before OCR")
	pageSegMode := flags.String("psm", ocr.DefaultPageSegMode, "Tesseract page segmentation mode")
	noTextLayer := flags.Bool("no-text-layer", false, "always render pages and run OCR")

	if err := flags.Parse(normalizeFlagArgs(flags, args)); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New("usage: koru ocr [flags] <pdf>")
	}

	renderer, err := ocr.NewPDFiumRenderer(ocr.PDFiumConfig{})
	if err != nil {
		return err
	}
	defer renderer.Close()

	service := ocr.PDFService{
		Renderer: renderer,
		Engine:   ocr.NewTesseractEngine(""),
	}

	text, err := service.ExtractText(context.Background(), flags.Arg(0), ocr.PDFOptions{
		DPI:             *dpi,
		Language:        *language,
		PageSegMode:     *pageSegMode,
		UseOtsu:         *useOtsu,
		MaxPages:        *maxPages,
		PreferTextLayer: !*noTextLayer,
	})
	if err != nil {
		return err
	}

	fmt.Println(text)
	return nil
}
