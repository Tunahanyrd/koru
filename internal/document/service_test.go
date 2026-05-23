package document

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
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


