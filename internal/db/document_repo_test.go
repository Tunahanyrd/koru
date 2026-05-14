package db

import (
	"context"
	"testing"
	"time"

	"koru/internal/blob"
	"koru/internal/document"
)

func TestListWithFolderPaths(t *testing.T) {
	ctx := context.Background()
	database, err := Open(ctx, Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer database.Close()

	const now = "2026-05-09T12:00:00Z"
	if _, err := database.ExecContext(ctx, `
		INSERT INTO blobs (
			id,
			source_sha256,
			stored_sha256,
			relative_path,
			original_size,
			stored_size,
			mime_type,
			compression,
			compression_level,
			encryption,
			created_at
		) VALUES
			(1, 'source-1', 'stored-1', 'blobs/1.blob', 10, 8, 'text/plain', 'zstd', 3, 'none', ?),
			(2, 'source-2', 'stored-2', 'blobs/2.blob', 10, 8, 'text/plain', 'zstd', 3, 'none', ?);

		INSERT INTO folders (id, parent_id, name, created_at, updated_at) VALUES
			(1, NULL, 'Okul', ?, ?),
			(2, 1, 'Lab', ?, ?);

		INSERT INTO documents (
			id,
			blob_id,
			folder_id,
			title,
			original_filename,
			display_name,
			extension,
			mime_type,
			status,
			created_at,
			updated_at,
			imported_at
		) VALUES
			(1, 1, NULL, 'README', 'README.md', 'README.md', '.md', 'text/plain', 'imported', ?, ?, ?),
			(2, 2, 2, 'Report', 'report.txt', 'report.txt', '.txt', 'text/plain', 'imported', ?, ?, ?);
	`, now, now, now, now, now, now, now, now, now, now, now, now); err != nil {
		t.Fatalf("seed database: %v", err)
	}

	repo := NewDocumentRepository(database)
	entries, err := repo.ListWithFolderPaths(ctx, document.ListFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ListWithFolderPaths returned error: %v", err)
	}

	if len(entries) != 2 {
		t.Fatalf("len(entries) = %d, want 2", len(entries))
	}
	if entries[0].Document.DisplayName != "README.md" || entries[0].FolderPath != "" {
		t.Fatalf("root entry = (%q, %q), want README.md at root", entries[0].Document.DisplayName, entries[0].FolderPath)
	}
	if entries[1].Document.DisplayName != "report.txt" || entries[1].FolderPath != "Okul/Lab" {
		t.Fatalf("folder entry = (%q, %q), want report.txt in Okul/Lab", entries[1].Document.DisplayName, entries[1].FolderPath)
	}
}

func TestSaveImportResolvesDuplicateDisplayNames(t *testing.T) {
	ctx := context.Background()
	database, err := Open(ctx, Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer database.Close()

	repo := NewDocumentRepository(database)
	storedBlob := blob.StoreResult{
		SourceSHA256:     "source-duplicate",
		StoredSHA256:     "stored-duplicate",
		RelativePath:     "so/ur/source-duplicate.blob",
		OriginalSize:     10,
		StoredSize:       8,
		MimeType:         "text/plain",
		Compression:      blob.CompressionZstd,
		CompressionLevel: 3,
		Encryption:       blob.EncryptionNone,
	}

	var names []string
	for i := 0; i < 3; i++ {
		doc := testDocument("file.txt")
		saved, err := repo.SaveImport(ctx, doc, storedBlob)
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

func testDocument(displayName string) document.Document {
	now := time.Date(2026, 5, 14, 12, 0, 0, 0, time.UTC)
	return document.Document{
		Title:            "file",
		OriginalFilename: displayName,
		DisplayName:      displayName,
		Extension:        ".txt",
		MimeType:         "text/plain",
		Status:           document.StatusImported,
		CreatedAt:        now,
		UpdatedAt:        now,
		ImportedAt:       now,
	}
}
