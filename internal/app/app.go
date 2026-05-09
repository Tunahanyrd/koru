package app

import (
	"errors"
	"fmt"
)

const Name = "docstore"

var ErrNotImplemented = errors.New("not implemented yet")

func Run(args []string) error {
	if len(args) == 0 {
		return printHelp()
	}

	switch args[0] {
	case "serve":
		return commandNotImplemented("serve")
	case "import":
		return runImport(args[1:])
	case "export":
		return runExport(args[1:])
	case "doctor":
		return commandNotImplemented("doctor")
	case "backup":
		return commandNotImplemented("backup")
	case "ocr":
		return runOCR(args[1:])
	case "help", "-h", "--help":
		return printHelp()
	default:
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func printHelp() error {
	fmt.Println(`docstore

Usage:
  docstore serve
  docstore import <path>
  docstore export <document-id> [out-dir]
  docstore doctor
  docstore backup <path>
  docstore ocr [flags] <pdf>

OCR flags:
  -lang string
        Tesseract language, for example eng, tur, or tur+eng (default "eng")
  -dpi int
        PDF render DPI for OCR fallback (default 300)
  -max-pages int
        Maximum pages to process; 0 means all pages
  -otsu
        Apply Otsu binarization before Tesseract
  -psm string
        Tesseract page segmentation mode (default "3")
  -no-text-layer
        Always render pages and run OCR even if PDF text layer exists`)
	return nil
}

func commandNotImplemented(name string) error {
	return fmt.Errorf("%s: %w", name, ErrNotImplemented)
}
