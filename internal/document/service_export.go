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
		file *os.File
		err  error
	)

	if err := s.validate(); err != nil {
		return err
	}

	doc, obj, err := s.repository.GetWithStoredObject(ctx, documentID)
	if err != nil {
		return err
	}

	if strings.TrimSpace(outDir) == "" {
		outDir = "."
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("create export dir: %w", err)
	}

	outPath := filepath.Join(outDir, doc.DisplayName)

	if overwrite {
		file, err = os.OpenFile(
			outPath,
			os.O_CREATE|os.O_WRONLY|os.O_TRUNC,
			0o644,
		)
	} else {
		file, err = os.OpenFile(
			outPath,
			os.O_CREATE|os.O_EXCL|os.O_WRONLY,
			0o644,
		)
	}
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s (use --overwrite to replace it)", apperrors.ErrExportDestinationExists, outPath)
		}
		return fmt.Errorf("open export destination %s: %w", outPath, err)
	}

	_, err = s.storage.Extract(ctx, obj, file)
	if err != nil {
		_ = file.Close()
		_ = os.Remove(outPath)

		if errors.Is(err, apperrors.ErrStoredHashMismatch) || errors.Is(err, apperrors.ErrSourceHashMismatch) {
			return fmt.Errorf("export integrity check failed for document %d: %w", documentID, err)
		}
		return err
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close exported document: %w", err)
	}

	return nil
}
