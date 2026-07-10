package document

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"koru/internal/apperrors"
	"koru/internal/blob"
)

func TestExportRefusesExistingDestinationWithoutOverwrite(t *testing.T) {
	ctx := context.Background()
	service, doc, _, content := newExportTestService(t)
	outDir := t.TempDir()
	outPath := filepath.Join(outDir, doc.DisplayName)
	if err := os.WriteFile(outPath, []byte("existing"), 0o644); err != nil {
		t.Fatalf("write existing destination: %v", err)
	}

	err := service.Export(ctx, doc.ID, outDir, false)
	if !errors.Is(err, apperrors.ErrExportDestinationExists) {
		t.Fatalf("Export error = %v, want ErrExportDestinationExists", err)
	}

	got, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read destination: %v", err)
	}
	if string(got) != "existing" {
		t.Fatalf("destination was changed to %q", got)
	}
	if bytes.Equal(got, content) {
		t.Fatalf("destination was overwritten without overwrite=true")
	}
}

func TestExportOverwritesExistingDestination(t *testing.T) {
	ctx := context.Background()
	service, doc, _, content := newExportTestService(t)
	outDir := t.TempDir()
	outPath := filepath.Join(outDir, doc.DisplayName)
	if err := os.WriteFile(outPath, []byte("existing"), 0o644); err != nil {
		t.Fatalf("write existing destination: %v", err)
	}

	if err := service.Export(ctx, doc.ID, outDir, true); err != nil {
		t.Fatalf("Export returned error: %v", err)
	}

	got, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read destination: %v", err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("exported content = %q, want %q", got, content)
	}
}

func TestExportOverwritePreservesExistingDestinationWhenIntegrityCheckFails(t *testing.T) {
	ctx := context.Background()
	service, doc, repo, _ := newExportTestService(t)
	repo.obj.SourceSHA256 = "not-the-original-hash"
	outDir := t.TempDir()
	outPath := filepath.Join(outDir, doc.DisplayName)
	const existing = "existing destination must survive"
	if err := os.WriteFile(outPath, []byte(existing), 0o644); err != nil {
		t.Fatalf("write existing destination: %v", err)
	}

	err := service.Export(ctx, doc.ID, outDir, true)
	if !errors.Is(err, apperrors.ErrSourceHashMismatch) {
		t.Fatalf("Export error = %v, want ErrSourceHashMismatch", err)
	}

	got, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read existing destination: %v", err)
	}
	if string(got) != existing {
		t.Fatalf("existing destination changed to %q", got)
	}
	if matches, err := filepath.Glob(filepath.Join(outDir, ".*.koru-export-*")); err != nil || len(matches) != 0 {
		t.Fatalf("staged export files = %v, glob error = %v", matches, err)
	}
}

func TestExportOverwritePreservesExistingDestinationWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	service, doc, _, _ := newExportTestService(t)
	outDir := t.TempDir()
	outPath := filepath.Join(outDir, doc.DisplayName)
	const existing = "existing destination must survive cancellation"
	if err := os.WriteFile(outPath, []byte(existing), 0o644); err != nil {
		t.Fatalf("write existing destination: %v", err)
	}

	err := service.Export(ctx, doc.ID, outDir, true)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Export error = %v, want context.Canceled", err)
	}

	got, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read existing destination: %v", err)
	}
	if string(got) != existing {
		t.Fatalf("existing destination changed to %q", got)
	}
}

func TestExportRemovesPartialFileWhenSourceHashFails(t *testing.T) {
	ctx := context.Background()
	service, doc, repo, _ := newExportTestService(t)
	repo.obj.SourceSHA256 = "not-the-original-hash"
	outDir := t.TempDir()
	outPath := filepath.Join(outDir, doc.DisplayName)

	err := service.Export(ctx, doc.ID, outDir, false)
	if !errors.Is(err, apperrors.ErrSourceHashMismatch) {
		t.Fatalf("Export error = %v, want ErrSourceHashMismatch", err)
	}
	if _, err := os.Stat(outPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("partial export stat error = %v, want not exist", err)
	}
}

func TestExportRejectsDisplayNameTraversal(t *testing.T) {
	for _, name := range []string{"../outside.txt", `..\\outside.txt`, "/absolute.txt", ".", ".."} {
		t.Run(name, func(t *testing.T) {
			service, _, repo, _ := newExportTestService(t)
			repo.doc.DisplayName = name
			outDir := t.TempDir()
			err := service.Export(context.Background(), repo.doc.ID, outDir, true)
			if err == nil || !strings.Contains(err.Error(), "unsafe export name") {
				t.Fatalf("Export error = %v, want unsafe export name", err)
			}
			if _, statErr := os.Stat(filepath.Join(filepath.Dir(outDir), "outside.txt")); !errors.Is(statErr, os.ErrNotExist) {
				t.Fatalf("outside path stat error = %v, want not exist", statErr)
			}
		})
	}
}

func TestValidateExportDisplayNameIsPortableToWindows(t *testing.T) {
	for _, name := range []string{
		"report:stream.pdf",
		"report?.pdf",
		"CON",
		"con.txt",
		"LPT9.log",
		"trailing.",
		"trailing ",
		"control\x1f.txt",
	} {
		t.Run(name, func(t *testing.T) {
			if err := validateExportDisplayName(name); err == nil {
				t.Fatalf("validateExportDisplayName(%q) returned nil", name)
			}
		})
	}

	for _, name := range []string{"report.final.pdf", "sözleşme 2026.pdf", "computer-notes.txt"} {
		t.Run("valid_"+name, func(t *testing.T) {
			if err := validateExportDisplayName(name); err != nil {
				t.Fatalf("validateExportDisplayName(%q) returned %v", name, err)
			}
		})
	}
}

func newExportTestService(t *testing.T) (*Service, Document, *exportTestRepository, []byte) {
	t.Helper()

	ctx := context.Background()
	content := []byte("export test document bytes")
	storage := blob.NewStorage(t.TempDir())
	stored, err := storage.Store(ctx, blob.StoreRequest{
		Source:      bytes.NewReader(content),
		MimeType:    "text/plain",
		Compression: blob.CompressionNone,
		Encryption:  blob.EncryptionNone,
	})
	if err != nil {
		t.Fatalf("Store returned error: %v", err)
	}

	now := time.Date(2026, 5, 14, 12, 0, 0, 0, time.UTC)
	doc := Document{
		ID:               1,
		BlobID:           1,
		Title:            "export",
		OriginalFilename: "export.txt",
		DisplayName:      "export.txt",
		Extension:        ".txt",
		MimeType:         "text/plain",
		Status:           StatusImported,
		CreatedAt:        now,
		UpdatedAt:        now,
		ImportedAt:       now,
	}
	repo := &exportTestRepository{
		doc: doc,
		obj: blob.StoredObject{
			RelativePath: stored.RelativePath,
			SourceSHA256: stored.SourceSHA256,
			StoredSHA256: stored.StoredSHA256,
			StoredSize:   stored.StoredSize,
			Compression:  stored.Compression,
			Encryption:   stored.Encryption,
		},
	}
	return NewService(&storage, repo, nil, nil, nil), doc, repo, content
}

type exportTestRepository struct {
	doc Document
	obj blob.StoredObject
}

func (r *exportTestRepository) SaveImport(context.Context, Document, blob.StoreResult, []int64) (Document, error) {
	return Document{}, errors.New("not implemented")
}

func (r *exportTestRepository) Get(context.Context, int64) (Document, error) {
	return r.doc, nil
}

func (r *exportTestRepository) GetWithStoredObject(context.Context, int64) (Document, blob.StoredObject, error) {
	return r.doc, r.obj, nil
}

func (r *exportTestRepository) List(context.Context, ListFilter) ([]Document, error) {
	return nil, errors.New("not implemented")
}

func (r *exportTestRepository) SoftDelete(context.Context, int64) error {
	return errors.New("not implemented")
}

func (r *exportTestRepository) Restore(ctx context.Context, id int64) error {
	return errors.New("not implemented")
}

func (r *exportTestRepository) UpdateStatus(ctx context.Context, id int64, status Status) error {
	return errors.New("not implemented")
}

func (r *exportTestRepository) SaveDerivedBlob(ctx context.Context, dblob DerivedBlob) error {
	return errors.New("not implemented")
}

func (r *exportTestRepository) GetDerivedBlob(ctx context.Context, documentID int64, kind DerivedKind) (DerivedBlob, error) {
	return DerivedBlob{}, errors.New("not implemented")
}

func (r *exportTestRepository) GetTagsString(ctx context.Context, documentID int64) (string, error) {
	return "", nil
}

func (r *exportTestRepository) GetIndexableDocuments(ctx context.Context) ([]IndexableDocument, error) {
	return nil, nil
}
