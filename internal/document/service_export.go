package document

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"koru/internal/apperrors"
)

func (s *Service) Export(ctx context.Context, documentID int64, outDir string, overwrite bool) error {
	var (
		file       *os.File
		err        error
		stagedPath string
		published  bool
	)

	if err := s.validate(); err != nil {
		return err
	}

	doc, obj, err := s.repository.GetWithStoredObject(ctx, documentID)
	if err != nil {
		return err
	}
	if err := validateExportDisplayName(doc.DisplayName); err != nil {
		return fmt.Errorf("unsafe export name for document %d: %w", documentID, err)
	}

	if strings.TrimSpace(outDir) == "" {
		outDir = "."
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("create export dir: %w", err)
	}

	outPath := filepath.Join(outDir, doc.DisplayName)
	stagedPath = outPath

	if overwrite {
		file, err = os.CreateTemp(outDir, "."+filepath.Base(outPath)+".koru-export-*")
		if err == nil {
			stagedPath = file.Name()
			err = file.Chmod(0o644)
		}
	} else {
		file, err = os.OpenFile(
			outPath,
			os.O_CREATE|os.O_EXCL|os.O_WRONLY,
			0o644,
		)
	}
	if err != nil {
		if file != nil {
			_ = file.Close()
			_ = os.Remove(file.Name())
		}
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s (use --overwrite to replace it)", apperrors.ErrExportDestinationExists, outPath)
		}
		return fmt.Errorf("open export destination %s: %w", outPath, err)
	}
	defer func() {
		_ = file.Close()
		if !published {
			_ = os.Remove(stagedPath)
		}
	}()

	_, err = s.storage.Extract(ctx, obj, file)
	if err != nil {
		if errors.Is(err, apperrors.ErrStoredHashMismatch) || errors.Is(err, apperrors.ErrSourceHashMismatch) {
			return fmt.Errorf("export integrity check failed for document %d: %w", documentID, err)
		}
		return err
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("export canceled: %w", err)
	}
	if err := file.Sync(); err != nil {
		return fmt.Errorf("sync exported document: %w", err)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close exported document: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("export canceled: %w", err)
	}

	if overwrite {
		if err := replaceFile(stagedPath, outPath); err != nil {
			return fmt.Errorf("replace export destination %s: %w", outPath, err)
		}
	}
	published = true

	return nil
}

func validateExportDisplayName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("display name is empty")
	}
	// Treat both separator styles as unsafe so a vault created on one OS
	// cannot become a traversal primitive after being restored on another.
	if filepath.IsAbs(name) || filepath.Base(name) != name || strings.ContainsAny(name, `/\\`) || name == "." || name == ".." {
		return fmt.Errorf("display name must be a single file name: %q", name)
	}
	// Keep names portable across supported vault restores. In particular, a
	// colon is NTFS alternate-data-stream syntax and Windows device basenames
	// remain reserved even when an extension is present.
	if strings.TrimRight(name, " .") != name {
		return fmt.Errorf("display name must not end with a space or dot: %q", name)
	}
	for _, r := range name {
		if r < 0x20 || strings.ContainsRune(`<>:"|?*`, r) {
			return fmt.Errorf("display name contains a Windows-reserved character: %q", name)
		}
	}
	base := name
	if dot := strings.IndexByte(base, '.'); dot >= 0 {
		base = base[:dot]
	}
	base = strings.ToUpper(strings.TrimRight(base, " ."))
	if base == "CON" || base == "PRN" || base == "AUX" || base == "NUL" ||
		(len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && base[3] >= '1' && base[3] <= '9') {
		return fmt.Errorf("display name uses a Windows-reserved device name: %q", name)
	}
	return nil
}
