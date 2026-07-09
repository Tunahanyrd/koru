package frontend

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fakeExplorer struct {
	files     []io.ReadCloser
	createFor string
	writer    io.WriteCloser
	err       error
}

func (f *fakeExplorer) ChooseFile(extensions ...string) (io.ReadCloser, error) {
	if f.err != nil {
		return nil, f.err
	}
	if len(f.files) == 0 {
		return nil, ErrDialogCanceled
	}
	return f.files[0], nil
}

func (f *fakeExplorer) ChooseFiles(extensions ...string) ([]io.ReadCloser, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.files, nil
}

func (f *fakeExplorer) CreateFile(name string) (io.WriteCloser, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.createFor = name
	return f.writer, nil
}

type namedReadCloser struct {
	*strings.Reader
	name string
}

func (r namedReadCloser) Close() error { return nil }
func (r namedReadCloser) Name() string { return r.name }

func TestNativeDialogsStagesExplorerImportFiles(t *testing.T) {
	dataDir := t.TempDir()
	dialogs := NativeDialogs{
		Explorer: &fakeExplorer{files: []io.ReadCloser{
			namedReadCloser{Reader: strings.NewReader("alpha"), name: "/home/user/alpha.txt"},
			namedReadCloser{Reader: strings.NewReader("beta"), name: "/home/user/beta.txt"},
		}},
		DataDir: dataDir,
		Now: func() time.Time {
			return time.Date(2026, 7, 9, 13, 20, 0, 123, time.UTC)
		},
	}

	paths, err := dialogs.SelectImportFiles(context.Background())
	if err != nil {
		t.Fatalf("SelectImportFiles: %v", err)
	}
	if len(paths) != 2 {
		t.Fatalf("paths = %d, want 2", len(paths))
	}
	for _, path := range paths {
		if filepath.Dir(filepath.Dir(path)) != filepath.Join(dataDir, "tmp", "import") {
			t.Fatalf("staged path %q outside import temp dir", path)
		}
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("staged file stat %q: %v", path, err)
		}
	}
	content, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatalf("read staged file: %v", err)
	}
	if string(content) != "alpha" {
		t.Fatalf("content = %q, want alpha", content)
	}
}

func TestNativeDialogsCreateExportFileUsesSafeName(t *testing.T) {
	writer := nopWriteCloser{Writer: io.Discard}
	explorer := &fakeExplorer{writer: writer}
	dialogs := NativeDialogs{Explorer: explorer}

	out, err := dialogs.CreateExportFile(context.Background(), "/tmp/report.txt")
	if err != nil {
		t.Fatalf("CreateExportFile: %v", err)
	}
	if out != writer {
		t.Fatalf("writer mismatch")
	}
	if explorer.createFor != "report.txt" {
		t.Fatalf("create name = %q, want report.txt", explorer.createFor)
	}
}

type nopWriteCloser struct {
	io.Writer
}

func (n nopWriteCloser) Close() error { return nil }
