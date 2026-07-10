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

	if err := Run([]string{"search", "-data-dir", dataDir, ""}); err != nil {
		t.Fatalf("Run(search empty query) returned error: %v", err)
	}
}

func TestRunSearchReturnsNoErrorForNoResults(t *testing.T) {
	dataDir := t.TempDir()

	if err := Run([]string{"search", "-data-dir", dataDir, "nothing-will-match-this"}); err != nil {
		t.Fatalf("Run(search no results) returned error: %v", err)
	}
}

func TestRunSearchPrintsFlatDocumentTable(t *testing.T) {
	dataDir := t.TempDir()
	inputPath := filepath.Join(t.TempDir(), "receipt.txt")

	if err := os.WriteFile(inputPath, []byte("invoice total paid"), 0o644); err != nil {
		t.Fatalf("write input file: %v", err)
	}

	captureStdout(t, func() {
		if err := Run([]string{"import", "-data-dir", dataDir, inputPath}); err != nil {
			t.Fatalf("import document: %v", err)
		}
	})

	output := captureStdout(t, func() {
		if err := Run([]string{"search", "-data-dir", dataDir, "-limit", "10", "invoice"}); err != nil {
			t.Fatalf("search document: %v", err)
		}
	})

	assertOutputContainsAll(t, output, []string{
		"ID",
		"NAME",
		"STATUS",
		"MIME",
		"IMPORTED",
		"receipt.txt",
		"imported",
		"text/plain",
	})
}

func TestRunSearchRespectsLimit(t *testing.T) {
	dataDir := t.TempDir()
	tmpDir := t.TempDir()

	files := []string{
		fileWithContent(t, tmpDir, "first.txt", "shared search term"),
		fileWithContent(t, tmpDir, "second.txt", "shared search term"),
		fileWithContent(t, tmpDir, "third.txt", "shared search term"),
	}

	for _, path := range files {
		captureStdout(t, func() {
			if err := Run([]string{"import", "-data-dir", dataDir, path}); err != nil {
				t.Fatalf("import %s: %v", path, err)
			}
		})
	}

	output := captureStdout(t, func() {
		if err := Run([]string{"search", "-data-dir", dataDir, "-limit", "2", "shared"}); err != nil {
			t.Fatalf("search document: %v", err)
		}
	})

	if got := strings.Count(output, "imported"); got != 2 {
		t.Fatalf("search returned %d rows, want 2:\n%s", got, output)
	}
}

func TestRunSearchDoesNotPrintSoftDeletedDocument(t *testing.T) {
	dataDir := t.TempDir()
	inputPath := fileWithContent(t, t.TempDir(), "private.txt", "hidden-after-delete")

	captureStdout(t, func() {
		if err := Run([]string{"import", "-data-dir", dataDir, inputPath}); err != nil {
			t.Fatalf("import document: %v", err)
		}
	})
	captureStdout(t, func() {
		if err := Run([]string{"delete", "-data-dir", dataDir, "1"}); err != nil {
			t.Fatalf("delete document: %v", err)
		}
	})

	output := captureStdout(t, func() {
		if err := Run([]string{"search", "-data-dir", dataDir, "hidden-after-delete"}); err != nil {
			t.Fatalf("search document: %v", err)
		}
	})
	if strings.TrimSpace(output) != "" {
		t.Fatalf("search output = %q, want deleted document hidden", output)
	}
}

func TestRunTagCommandsUpdateListAndSearch(t *testing.T) {
	dataDir := t.TempDir()
	inputPath := fileWithContent(t, t.TempDir(), "lab.txt", "spectrometer notes")

	captureStdout(t, func() {
		if err := Run([]string{"import", "-data-dir", dataDir, inputPath}); err != nil {
			t.Fatalf("import document: %v", err)
		}
	})

	captureStdout(t, func() {
		if err := Run([]string{"tag", "add", "-data-dir", dataDir, "1", "#Physics Lab"}); err != nil {
			t.Fatalf("tag add: %v", err)
		}
	})

	tagOutput := captureStdout(t, func() {
		if err := Run([]string{"tag", "list", "-data-dir", dataDir, "1"}); err != nil {
			t.Fatalf("tag list: %v", err)
		}
	})
	assertOutputContainsAll(t, tagOutput, []string{"physics-lab"})

	listOutput := captureStdout(t, func() {
		if err := Run([]string{"list", "-data-dir", dataDir, "--tag", "physics-lab"}); err != nil {
			t.Fatalf("list by tag: %v", err)
		}
	})
	assertOutputContainsAll(t, listOutput, []string{"lab.txt", "physics-lab"})

	searchOutput := captureStdout(t, func() {
		if err := Run([]string{"search", "-data-dir", dataDir, "physics-lab"}); err != nil {
			t.Fatalf("search by tag: %v", err)
		}
	})
	assertOutputContainsAll(t, searchOutput, []string{"lab.txt"})

	captureStdout(t, func() {
		if err := Run([]string{"tag", "remove", "-data-dir", dataDir, "1", "physics-lab"}); err != nil {
			t.Fatalf("tag remove: %v", err)
		}
	})

	searchOutput = captureStdout(t, func() {
		if err := Run([]string{"search", "-data-dir", dataDir, "physics-lab"}); err != nil {
			t.Fatalf("search after tag remove: %v", err)
		}
	})
	if strings.TrimSpace(searchOutput) != "" {
		t.Fatalf("search after tag remove output = %q, want empty", searchOutput)
	}
}

func fileWithContent(t *testing.T, dir string, name string, content string) string {
	t.Helper()

	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}

	return path
}

func assertOutputContainsAll(t *testing.T, output string, parts []string) {
	t.Helper()

	for _, part := range parts {
		if !strings.Contains(output, part) {
			t.Fatalf("output missing %q:\n%s", part, output)
		}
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
		os.Stdout = oldStdout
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
