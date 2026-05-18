package documents

import (
	"context"
	"testing"
	"time"

	"koru/internal/blob"
	"koru/internal/document"
	"koru/internal/store"
)

func TestListWithTags(t *testing.T) {
	ctx := context.Background()
	database, err := store.Open(ctx, store.Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer database.Close()

	const now = "2026-05-09T12:00:00Z"
	if _, err := database.ExecContext(ctx, `
		INSERT INTO blobs (id, source_sha256, stored_sha256, relative_path, original_size, stored_size, mime_type, compression, compression_level, encryption, created_at) VALUES
			(1, 'source-1', 'stored-1', 'blobs/1.blob', 10, 8, 'text/plain', 'zstd', 3, 'none', ?),
			(2, 'source-2', 'stored-2', 'blobs/2.blob', 10, 8, 'text/plain', 'zstd', 3, 'none', ?);
		INSERT INTO tags (id, name, created_at) VALUES (1, 'okul', ?), (2, 'lab', ?);
		INSERT INTO documents (id, blob_id, title, original_filename, display_name, extension, mime_type, status, created_at, updated_at, imported_at) VALUES
			(1, 1, 'README', 'README.md', 'README.md', '.md', 'text/plain', 'imported', ?, ?, ?),
			(2, 2, 'Report', 'report.txt', 'report.txt', '.txt', 'text/plain', 'imported', ?, ?, ?);
		INSERT INTO document_tags (document_id, tag_id) VALUES (2, 1), (2, 2);
	`, now, now, now, now, now, now, now, now, now, now); err != nil {
		t.Fatalf("seed database: %v", err)
	}

	repo := New(database)
	entries, err := repo.ListWithTags(ctx, document.ListFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ListWithTags returned error: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("len(entries) = %d, want 2", len(entries))
	}

	tagsByName := make(map[string]string, len(entries))
	for _, entry := range entries {
		tagsByName[entry.Document.DisplayName] = entry.Tags
	}
	if got := tagsByName["README.md"]; got != "" {
		t.Fatalf("README.md tags = %q, want empty", got)
	}
	if got := tagsByName["report.txt"]; got != "lab, okul" {
		t.Fatalf("report.txt tags = %q, want \"lab, okul\"", got)
	}
}

func TestSaveImportResolvesDuplicateDisplayNames(t *testing.T) {
	ctx := context.Background()
	database, err := store.Open(ctx, store.Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer database.Close()

	repo := New(database)
	storedBlob := blob.StoreResult{
		SourceSHA256: "source-duplicate", StoredSHA256: "stored-duplicate",
		RelativePath: "so/ur/source-duplicate.blob", OriginalSize: 10, StoredSize: 8,
		MimeType: "text/plain", Compression: blob.CompressionZstd,
		CompressionLevel: 3, Encryption: blob.EncryptionNone,
	}

	var names []string
	for i := 0; i < 3; i++ {
		doc := testDocument("file.txt")
		saved, err := repo.SaveImport(ctx, doc, storedBlob, nil)
		if err != nil {
			t.Fatalf("SaveImport %d returned error: %v", i, err)
		}
		names = append(names, saved.DisplayName)
	}

	want := []string{"file.txt", "file (1).txt", "file (2).txt"}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("names[%d] = %q, want %q; all names: %+v", i, names[i], want[i], names)
		}
	}
}

func TestSaveImportWithTags(t *testing.T) {
	ctx := context.Background()
	database, err := store.Open(ctx, store.Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer database.Close()

	const now = "2026-05-15T12:00:00Z"
	if _, err := database.ExecContext(ctx, `
		INSERT INTO tags (id, name, created_at) VALUES (1, 'fizik', ?), (2, 'deney', ?);
	`, now, now); err != nil {
		t.Fatalf("seed tags: %v", err)
	}

	repo := New(database)
	storedBlob := blob.StoreResult{
		SourceSHA256: "source-tags", StoredSHA256: "stored-tags",
		RelativePath: "so/ur/source-tags.blob", OriginalSize: 10, StoredSize: 8,
		MimeType: "text/plain", Compression: blob.CompressionZstd,
		CompressionLevel: 3, Encryption: blob.EncryptionNone,
	}

	doc := testDocument("rapor.pdf")
	saved, err := repo.SaveImport(ctx, doc, storedBlob, []int64{1, 2})
	if err != nil {
		t.Fatalf("SaveImport returned error: %v", err)
	}

	entries, err := repo.ListWithTags(ctx, document.ListFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ListWithTags returned error: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("len(entries) = %d, want 1", len(entries))
	}

	entry := entries[0]
	if entry.Document.ID != saved.ID {
		t.Fatalf("document ID = %d, want %d", entry.Document.ID, saved.ID)
	}
	if entry.Tags != "deney, fizik" {
		t.Fatalf("tags = %q, want \"deney, fizik\"", entry.Tags)
	}
}

func testDocument(displayName string) document.Document {
	now := time.Date(2026, 5, 14, 12, 0, 0, 0, time.UTC)
	return document.Document{
		Title: "file", OriginalFilename: displayName, DisplayName: displayName,
		Extension: ".txt", MimeType: "text/plain", Status: document.StatusImported,
		CreatedAt: now, UpdatedAt: now, ImportedAt: now,
	}
}
