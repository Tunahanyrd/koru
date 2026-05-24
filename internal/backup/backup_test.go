package backup

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"koru/internal/store"

	_ "modernc.org/sqlite"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if _, err := db.Exec(store.InitialSchema); err != nil {
		db.Close()
		t.Fatalf("create schema: %v", err)
	}
	return db
}

func TestBackupRestore_ArchiveAndLocal(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	srcDataDir := t.TempDir()
	ctx := context.Background()

	// Seed database
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.Exec(`
		INSERT INTO blobs (id, source_sha256, stored_sha256, relative_path, original_size, stored_size, mime_type, compression, created_at)
		VALUES (1, 'hash1', 'hash1', 'blobs/a/b.blob', 12, 12, 'text/plain', 'none', ?)`,
		now,
	)
	if err != nil {
		t.Fatalf("seed blob: %v", err)
	}

	_, err = db.Exec(`
		INSERT INTO documents (id, blob_id, title, original_filename, display_name, extension, mime_type, status, created_at, updated_at, imported_at)
		VALUES (1, 1, 'test.txt', 'test.txt', 'test.txt', '.txt', 'text/plain', 'ready', ?, ?, ?)`,
		now, now, now,
	)
	if err != nil {
		t.Fatalf("seed doc: %v", err)
	}

	// Create storage files on disk
	blobPath := filepath.Join(srcDataDir, "blobs", "a", "b.blob")
	if err := os.MkdirAll(filepath.Dir(blobPath), 0755); err != nil {
		t.Fatalf("mkdir blobs: %v", err)
	}
	if err := os.WriteFile(blobPath, []byte("hello-backup"), 0644); err != nil {
		t.Fatalf("write blob: %v", err)
	}

	derivedPath := filepath.Join(srcDataDir, "derived", "ocr", "doc1.txt")
	if err := os.MkdirAll(filepath.Dir(derivedPath), 0755); err != nil {
		t.Fatalf("mkdir derived: %v", err)
	}
	if err := os.WriteFile(derivedPath, []byte("ocr-text-extracted"), 0644); err != nil {
		t.Fatalf("write derived: %v", err)
	}

	destBackupDir := t.TempDir()
	archiveFile := filepath.Join(destBackupDir, "backup.tar.gz")
	localBackupDir := filepath.Join(destBackupDir, "local_backup")

	// 1. Test ARCHIVE mode backup
	manifest, err := CreateBackup(ctx, db, srcDataDir, archiveFile, BackupModeArchive, "1.2.3", "v99")
	if err != nil {
		t.Fatalf("CreateBackup Archive: %v", err)
	}
	if manifest.DocumentCount != 1 {
		t.Errorf("expected 1 doc, got %d", manifest.DocumentCount)
	}
	if manifest.KoruVersion != "1.2.3" || manifest.SchemaVersion != "v99" {
		t.Errorf("manifest versions mismatch: %+v", manifest)
	}

	// 2. Read and verify archive manifest separately
	readManifest, err := ReadBackupManifest(archiveFile)
	if err != nil {
		t.Fatalf("ReadBackupManifest Archive: %v", err)
	}
	if readManifest.DocumentCount != 1 || readManifest.KoruVersion != "1.2.3" {
		t.Errorf("read manifest mismatch: %+v", readManifest)
	}

	// 3. Test LOCAL mode backup
	localManifest, err := CreateBackup(ctx, db, srcDataDir, localBackupDir, BackupModeLocal, "1.2.3", "v99")
	if err != nil {
		t.Fatalf("CreateBackup Local: %v", err)
	}
	if localManifest.DocumentCount != 1 {
		t.Errorf("expected 1 doc, got %d", localManifest.DocumentCount)
	}

	// 4. Test RESTORE from Archive into a fresh directory
	restoreDir1 := t.TempDir()
	restoreManifest1, err := RestoreBackup(ctx, archiveFile, restoreDir1, false)
	if err != nil {
		t.Fatalf("RestoreBackup Archive: %v", err)
	}
	if restoreManifest1.DocumentCount != 1 {
		t.Errorf("expected 1 restored doc count in manifest, got %d", restoreManifest1.DocumentCount)
	}

	// Open restored DB and check contents
	restoredDB1, err := sql.Open("sqlite", filepath.Join(restoreDir1, "koru.db"))
	if err != nil {
		t.Fatalf("open restored db: %v", err)
	}
	defer restoredDB1.Close()

	var docTitle string
	err = restoredDB1.QueryRow("SELECT title FROM documents WHERE id = 1").Scan(&docTitle)
	if err != nil {
		t.Fatalf("query restored db doc: %v", err)
	}
	if docTitle != "test.txt" {
		t.Errorf("expected 'test.txt', got %q", docTitle)
	}

	// Verify physical storage files restored
	restoredBlobContent1, err := os.ReadFile(filepath.Join(restoreDir1, "blobs", "a", "b.blob"))
	if err != nil {
		t.Fatalf("read restored blob: %v", err)
	}
	if string(restoredBlobContent1) != "hello-backup" {
		t.Errorf("expected restored blob content 'hello-backup', got %q", string(restoredBlobContent1))
	}

	restoredOCRContent1, err := os.ReadFile(filepath.Join(restoreDir1, "derived", "ocr", "doc1.txt"))
	if err != nil {
		t.Fatalf("read restored derived: %v", err)
	}
	if string(restoredOCRContent1) != "ocr-text-extracted" {
		t.Errorf("expected restored OCR content 'ocr-text-extracted', got %q", string(restoredOCRContent1))
	}

	// 5. Test RESTORE from Local directory clone
	restoreDir2 := t.TempDir()
	restoreManifest2, err := RestoreBackup(ctx, localBackupDir, restoreDir2, false)
	if err != nil {
		t.Fatalf("RestoreBackup Local: %v", err)
	}
	if restoreManifest2.DocumentCount != 1 {
		t.Errorf("expected 1 restored doc count in manifest, got %d", restoreManifest2.DocumentCount)
	}

	restoredBlobContent2, err := os.ReadFile(filepath.Join(restoreDir2, "blobs", "a", "b.blob"))
	if err != nil {
		t.Fatalf("read restored blob 2: %v", err)
	}
	if string(restoredBlobContent2) != "hello-backup" {
		t.Errorf("expected restored blob content 'hello-backup', got %q", string(restoredBlobContent2))
	}
}

func TestSafeArchiveTargetPathRejectsTraversal(t *testing.T) {
	root := t.TempDir()

	badEntries := []string{
		"../evil.txt",
		"/absolute/evil.txt",
		".",
	}
	for _, entry := range badEntries {
		t.Run(entry, func(t *testing.T) {
			if _, err := safeArchiveTargetPath(root, entry); err == nil {
				t.Fatalf("expected %q to be rejected", entry)
			}
		})
	}

	target, err := safeArchiveTargetPath(root, "blobs/a/b.blob")
	if err != nil {
		t.Fatalf("expected safe path: %v", err)
	}
	if target != filepath.Join(root, "blobs", "a", "b.blob") {
		t.Fatalf("unexpected target path: %s", target)
	}
}
