package frontend

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gioui.org/x/explorer"
)

type NativeDialogs struct {
	Explorer FileExplorer
	DataDir  string
	Now      func() time.Time
}

func (d NativeDialogs) Available() bool {
	return d.Explorer != nil
}

func (d NativeDialogs) SelectImportFiles(ctx context.Context) ([]string, error) {
	if d.Explorer == nil {
		return nil, ErrDialogUnavailable
	}
	files, err := d.Explorer.ChooseFiles()
	if err != nil {
		return nil, dialogErr(err)
	}
	return d.stageReaders(ctx, "import", files)
}

func (d NativeDialogs) SelectBackupFile(ctx context.Context) (string, error) {
	if d.Explorer == nil {
		return "", ErrDialogUnavailable
	}
	file, err := d.Explorer.ChooseFile(".tar.gz", ".tgz", ".gz")
	if err != nil {
		return "", dialogErr(err)
	}
	paths, err := d.stageReaders(ctx, "restore", []io.ReadCloser{file})
	if err != nil {
		return "", err
	}
	if len(paths) == 0 {
		return "", ErrDialogCanceled
	}
	return paths[0], nil
}

func (d NativeDialogs) CreateExportFile(ctx context.Context, name string) (io.WriteCloser, error) {
	if d.Explorer == nil {
		return nil, ErrDialogUnavailable
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	writer, err := d.Explorer.CreateFile(safeDialogFileName(name, "document"))
	if err != nil {
		return nil, dialogErr(err)
	}
	return writer, nil
}

func (d NativeDialogs) SelectExportDirectory(ctx context.Context) (string, error) {
	return "", ErrDialogUnavailable
}

func (d NativeDialogs) SelectRestoreDirectory(ctx context.Context) (string, error) {
	return "", ErrDialogUnavailable
}

func (d NativeDialogs) SelectDataDirectoryTarget(ctx context.Context) (string, error) {
	return "", ErrDialogUnavailable
}

func (d NativeDialogs) PromptTag(ctx context.Context, card DocumentCard) (string, error) {
	return "", ErrDialogUnavailable
}

func (d NativeDialogs) ConfirmDelete(ctx context.Context, card DocumentCard) (bool, error) {
	return false, ErrDialogUnavailable
}

func (d NativeDialogs) ConfirmOverwrite(ctx context.Context, path string) (bool, error) {
	return false, ErrDialogUnavailable
}

func (d NativeDialogs) ConfirmDataDirectoryMove(ctx context.Context, from, to string) (bool, error) {
	return false, ErrDialogUnavailable
}

func dialogErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, explorer.ErrUserDecline) || errors.Is(err, context.Canceled) {
		return ErrDialogCanceled
	}
	if errors.Is(err, explorer.ErrNotAvailable) {
		return ErrDialogUnavailable
	}
	return err
}

func (d NativeDialogs) stageReaders(ctx context.Context, kind string, readers []io.ReadCloser) ([]string, error) {
	if len(readers) == 0 {
		return nil, ErrDialogCanceled
	}
	dir := filepath.Join(d.dataDir(), "tmp", kind, d.timestamp())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		closeReaders(readers)
		return nil, err
	}
	paths := make([]string, 0, len(readers))
	for index, reader := range readers {
		if err := ctx.Err(); err != nil {
			closeReaders(readers[index:])
			return nil, err
		}
		path, err := copyReaderToStagedFile(dir, index, reader)
		if err != nil {
			closeReaders(readers[index+1:])
			return nil, err
		}
		paths = append(paths, path)
	}
	return paths, nil
}

func (d NativeDialogs) dataDir() string {
	if strings.TrimSpace(d.DataDir) != "" {
		return d.DataDir
	}
	return ".koru"
}

func (d NativeDialogs) timestamp() string {
	now := d.Now
	if now == nil {
		now = time.Now
	}
	return now().Format("20060102-150405.000000000")
}

func copyReaderToStagedFile(dir string, index int, reader io.ReadCloser) (string, error) {
	defer reader.Close()
	name := "selected"
	if named, ok := reader.(interface{ Name() string }); ok {
		name = safeDialogFileName(named.Name(), name)
	}
	if name == "selected" {
		name = fmt.Sprintf("selected-%d", index+1)
	}
	path := filepath.Join(dir, name)
	if index > 0 {
		path = uniqueStagedPath(path, index)
	}
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	defer out.Close()
	if _, err := io.Copy(out, reader); err != nil {
		return "", err
	}
	return path, nil
}

func safeDialogFileName(value, fallback string) string {
	value = strings.TrimSpace(filepath.Base(value))
	if value == "." || value == string(filepath.Separator) || value == "" {
		value = fallback
	}
	value = strings.ReplaceAll(value, "\x00", "")
	if value == "" {
		return fallback
	}
	return value
}

func uniqueStagedPath(path string, index int) string {
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	return fmt.Sprintf("%s-%d%s", base, index+1, ext)
}

func closeReaders(readers []io.ReadCloser) {
	for _, reader := range readers {
		if reader != nil {
			_ = reader.Close()
		}
	}
}
