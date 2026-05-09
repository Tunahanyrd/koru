package db

import (
	"context"
	"testing"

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
