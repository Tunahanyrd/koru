package app

import (
	"errors"
	"fmt"
)

const Name = "koru"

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

	case "list":
		return runList(args[1:])

	case "search":
		return runSearch(args[1:])

	case "export":
		return runExport(args[1:])

	case "delete":
		return runDelete(args[1:])

	case "restore":
		return runRestore(args[1:])

	case "tag":
		return runTag(args[1:])

	case "doctor":
		return commandNotImplemented("doctor")

	case "backup":
		return commandNotImplemented("backup")

	case "ocr":
		return runOCR(args[1:])

	case "work":
		return runWork(args[1:])

	case "help", "-h", "--help":
		return printHelp()

	default:
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func printHelp() error {
	fmt.Println(`koru

Usage:
  koru serve
  koru work [flags]
  koru import <path>
  koru list [flags]
  koru search [flags] <query>
  koru export <document-id> [out-dir]
  koru delete <document-id>
  koru restore <document-id>
  koru tag add <document-id> <tag>
  koru tag remove <document-id> <tag>
  koru tag list <document-id>
  koru doctor
  koru backup <path>
  koru ocr [flags] <pdf>

List flags:
  --trash
        List only trashed documents
  --all
        Include deleted documents
  --tag string
        List documents with this tag

Search flags:
  --limit int
        Maximum search results to show (default 20)

OCR flags:
  --lang string
        Tesseract language, for example eng, tur, or tur+eng (default "eng")
  --dpi int
        PDF render DPI for OCR fallback (default 300)
  --max-pages int
        Maximum pages to process; 0 means all pages
  --otsu
        Apply Otsu binarization before Tesseract
  --psm string
        Tesseract page segmentation mode (default "3")
  --no-text-layer
        Always render pages and run OCR even if PDF text layer exists`)
	return nil
}

func commandNotImplemented(name string) error {
	return fmt.Errorf("%s: %w", name, ErrNotImplemented)
}
