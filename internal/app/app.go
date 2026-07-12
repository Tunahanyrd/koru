package app

import (
	"errors"
	"fmt"
)

const Name = "koru"

var ErrNotImplemented = errors.New("not implemented yet")

func Run(args []string) error {
	args = withDefaultCommand(args)

	switch args[0] {
	case "serve":
		return commandNotImplemented("serve")

	case "version", "--version":
		fmt.Println(versionLine())
		return nil

	case "desktop", "gio":
		return runDesktop(args[1:])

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
		return runDoctor(args[1:])

	case "backup":
		return runBackup(args[1:])

	case "graph":
		return runGraph(args[1:])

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

func withDefaultCommand(args []string) []string {
	if len(args) != 0 {
		return args
	}
	return []string{"desktop"}
}

func printHelp() error {
	fmt.Println(`koru

Usage:
  koru
  koru serve
  koru version
  koru desktop [flags]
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
  koru doctor [--full] [--json] [--repair-derived] [--prune-orphans] [--rebuild-search] [--max-concurrency N]
  koru backup create <path> [--mode archive|local]
  koru backup restore <backup-path> <target-data-dir> [--force]
  koru graph --json
  koru ocr [flags] <pdf>

Desktop flags:
  --data-dir string
        Koru data directory (default ".koru")
  --detach
        Start the desktop app in the background and return immediately (default)
  --foreground
        Keep the desktop app attached to this terminal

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

Doctor flags:
  --full
        Run SHA-256 file hash checks
  --repair-derived
        Queue OCR rebuilds for missing derived data
  --prune-orphans
        Delete orphan files that are old enough to prune safely
  --rebuild-search
        Rebuild the search index
  --json
        Print JSON report

Backup flags:
  --mode archive|local
        Backup mode (default "archive")
  --force
        Replace a non-empty target directory during backup restore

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
