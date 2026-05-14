package app

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunSearchReturnsNoErrorForEmptyQuery(t *testing.T) {
	dataDir := t.TempDir()

	err := Run([]string{"search", "-data-dir", dataDir, ""})
	if err != nil {
		t.Fatalf("Run(search empty query) returned error: %v", err)
	}
}

func TestRunSearchReturnsNoErrorForNoResults(t *testing.T) {
	dataDir := t.TempDir()

	err := Run([]string{"search", "-data-dir", dataDir, "nothing-will-match-this"})
	if err != nil {
		t.Fatalf("Run(search no results) returned error: %v", err)
	}
}

func TestRunSearchPrintsFlatDocumentTable(t *testing.T) {
	dataDir := t.TempDir()
	inputPath := filepath.Join(t.TempDir(), "invoice.txt")

	if err := os.WriteFile(inputPath, []byte("invoice total paid"), 0o644); err != nil {
		t.Fatalf("write input file: %v", err)
	}

	if err := Run([]string{"import", "-data-dir", dataDir, inputPath}); err != nil {
		t.Fatalf("import document: %v", err)
	}

	output := captureStdout(t, func() {
		err := Run([]string{"search", "-data-dir", dataDir, "-limit", "10", "invoice"})
		if err != nil {
			t.Fatalf("search document: %v", err)
		}
	})

	if !strings.Contains(output, "ID\tNAME\tSTATUS\tMIME\tIMPORTED") &&
		!strings.Contains(output, "ID  NAME  STATUS  MIME  IMPORTED") {
		t.Fatalf("search output missing flat table header:\n%s", output)
	}

	if !strings.Contains(output, "invoice.txt") {
		t.Fatalf("search output missing imported document name:\n%s", output)
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	oldStdout := os.Stdout

	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		t.Fatalf("create stdout pipe: %v", err)
	}

	os.Stdout = writePipe

	fn()

	if err := writePipe.Close(); err != nil {
		t.Fatalf("close stdout writer: %v", err)
	}
	os.Stdout = oldStdout

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, readPipe); err != nil {
		t.Fatalf("read captured stdout: %v", err)
	}
	if err := readPipe.Close(); err != nil {
		t.Fatalf("close stdout reader: %v", err)
	}

	return buf.String()
}
