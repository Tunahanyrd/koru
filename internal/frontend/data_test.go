package frontend

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"koru/internal/blob"
	"koru/internal/document"
	"koru/internal/search"
	"koru/internal/store"
	"koru/internal/store/documents"
	"koru/internal/store/jobs"
	"koru/internal/zstdutil"
)

func TestLoadSnapshotEmptyWorkspace(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()

	snapshot, err := LoadSnapshot(ctx, Config{DataDir: dataDir})
	if err != nil {
		t.Fatalf("load snapshot: %v", err)
	}
	if snapshot.DataDir != dataDir {
		t.Fatalf("data dir = %q, want %q", snapshot.DataDir, dataDir)
	}
	if len(snapshot.Documents) != 0 {
		t.Fatalf("documents = %d, want 0", len(snapshot.Documents))
	}
	if len(snapshot.Trash) != 0 {
		t.Fatalf("trash = %d, want 0", len(snapshot.Trash))
	}
	if len(snapshot.Backups) != 0 {
		t.Fatalf("backups = %d, want 0", len(snapshot.Backups))
	}
	if snapshot.Settings.ActiveWorkers <= 0 {
		t.Fatalf("active workers = %d, want positive default", snapshot.Settings.ActiveWorkers)
	}
}

func TestLoadSnapshotImportedDocument(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	input := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(input, []byte("koru gio frontend test document"), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}

	db, err := store.Open(ctx, store.Config{DataDir: dataDir, File: "koru.db"})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	storage := blob.NewStorage(dataDir)
	repo := documents.New(db)
	searchIndex := search.NewSQLiteIndex(db)
	jobsRepo := jobs.New(db)
	service := document.NewService(&storage, repo, nil, searchIndex, jobsRepo)
	result, err := service.Import(ctx, document.ImportRequest{
		Path:             input,
		Compression:      blob.CompressionAuto,
		CompressionLevel: 3,
		Encryption:       blob.EncryptionNone,
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	db.Close()

	snapshot, err := LoadSnapshot(ctx, Config{DataDir: dataDir})
	if err != nil {
		t.Fatalf("load snapshot: %v", err)
	}
	if len(snapshot.Documents) != 1 {
		t.Fatalf("documents = %d, want 1", len(snapshot.Documents))
	}
	if snapshot.Documents[0].Document.ID != result.Document.ID {
		t.Fatalf("document id = %d, want %d", snapshot.Documents[0].Document.ID, result.Document.ID)
	}
	if snapshot.Documents[0].Document.DisplayName != "note.txt" {
		t.Fatalf("display name = %q", snapshot.Documents[0].Document.DisplayName)
	}
	if snapshot.Documents[0].StoredObject.RelativePath == "" {
		t.Fatalf("stored object path is empty")
	}
	if snapshot.Documents[0].SearchPreview != "koru gio frontend test document" {
		t.Fatalf("search preview = %q", snapshot.Documents[0].SearchPreview)
	}
}

func TestLoadSnapshotSeparatesTrashDocuments(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	input := filepath.Join(t.TempDir(), "trashed.txt")
	if err := os.WriteFile(input, []byte("trash preview text"), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}

	db, err := store.Open(ctx, store.Config{DataDir: dataDir, File: "koru.db"})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	storage := blob.NewStorage(dataDir)
	repo := documents.New(db)
	searchIndex := search.NewSQLiteIndex(db)
	jobsRepo := jobs.New(db)
	service := document.NewService(&storage, repo, nil, searchIndex, jobsRepo)
	result, err := service.Import(ctx, document.ImportRequest{
		Path:             input,
		Compression:      blob.CompressionAuto,
		CompressionLevel: 3,
		Encryption:       blob.EncryptionNone,
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if err := repo.SoftDelete(ctx, result.Document.ID); err != nil {
		t.Fatalf("soft delete: %v", err)
	}
	db.Close()

	snapshot, err := LoadSnapshot(ctx, Config{DataDir: dataDir})
	if err != nil {
		t.Fatalf("load snapshot: %v", err)
	}
	if len(snapshot.Documents) != 0 {
		t.Fatalf("documents = %d, want 0", len(snapshot.Documents))
	}
	if len(snapshot.Trash) != 1 {
		t.Fatalf("trash = %d, want 1", len(snapshot.Trash))
	}
	card := snapshot.Trash[0]
	if card.Document.ID != result.Document.ID {
		t.Fatalf("trash id = %d, want %d", card.Document.ID, result.Document.ID)
	}
	if card.Document.DeletedAt == nil {
		t.Fatalf("trash document missing deleted_at")
	}
	if card.StoredObject.RelativePath == "" {
		t.Fatalf("trash stored object path is empty")
	}
	if card.SearchPreview != "trash preview text" {
		t.Fatalf("trash search preview = %q", card.SearchPreview)
	}
}

func TestLoadSnapshotReadsOCRPreviewFromDerivedCache(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	input := filepath.Join(t.TempDir(), "scan.txt")
	if err := os.WriteFile(input, []byte("source document"), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}

	db, err := store.Open(ctx, store.Config{DataDir: dataDir, File: "koru.db"})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	storage := blob.NewStorage(dataDir)
	repo := documents.New(db)
	searchIndex := search.NewSQLiteIndex(db)
	jobsRepo := jobs.New(db)
	service := document.NewService(&storage, repo, nil, searchIndex, jobsRepo)
	result, err := service.Import(ctx, document.ImportRequest{
		Path:             input,
		Compression:      blob.CompressionAuto,
		CompressionLevel: 3,
		Encryption:       blob.EncryptionNone,
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}

	ocrText := "first line\n\nsecond line with derived cache text"
	compressed, err := zstdutil.Compress([]byte(ocrText))
	if err != nil {
		t.Fatalf("compress: %v", err)
	}
	sum := sha256.Sum256(compressed)
	relative := filepath.Join("derived", "ocr", "preview.zst")
	fullPath := filepath.Join(dataDir, relative)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("mkdir derived: %v", err)
	}
	if err := os.WriteFile(fullPath, compressed, 0o644); err != nil {
		t.Fatalf("write derived: %v", err)
	}
	now := time.Now().UTC()
	if err := repo.SaveDerivedBlob(ctx, document.DerivedBlob{
		DocumentID:   result.Document.ID,
		Kind:         document.DerivedOCRText,
		RelativePath: relative,
		SHA256:       hex.EncodeToString(sum[:]),
		Size:         int64(len(compressed)),
		MimeType:     "text/plain",
		CreatedAt:    now,
		UpdatedAt:    now,
	}); err != nil {
		t.Fatalf("save derived: %v", err)
	}
	db.Close()

	snapshot, err := LoadSnapshot(ctx, Config{DataDir: dataDir})
	if err != nil {
		t.Fatalf("load snapshot: %v", err)
	}
	if got := snapshot.Documents[0].OCRPreview; got != "first line second line with derived cache text" {
		t.Fatalf("ocr preview = %q", got)
	}
}
