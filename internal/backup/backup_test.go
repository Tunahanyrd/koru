package backup

import (
	"context"
	"database/sql"
	"errors"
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

func TestCreateBackupRejectsArchiveDestinationInsideLiveData(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	dataDir := t.TempDir()
	for _, relativePath := range []string{"koru.db", filepath.Join("blobs", "live.blob"), filepath.Join("derived", "live.txt")} {
		t.Run(relativePath, func(t *testing.T) {
			destination := filepath.Join(dataDir, relativePath)
			if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
				t.Fatalf("create destination parent: %v", err)
			}
			const sentinel = "live data must not be truncated"
			if err := os.WriteFile(destination, []byte(sentinel), 0o600); err != nil {
				t.Fatalf("write live sentinel: %v", err)
			}

			_, err := CreateBackup(context.Background(), db, dataDir, destination, BackupModeArchive, "test", "test")
			if !errors.Is(err, ErrBackupDestinationConflict) {
				t.Fatalf("CreateBackup error = %v, want ErrBackupDestinationConflict", err)
			}

			got, err := os.ReadFile(destination)
			if err != nil {
				t.Fatalf("read live sentinel: %v", err)
			}
			if string(got) != sentinel {
				t.Fatalf("live data changed to %q", got)
			}
		})
	}
}

func TestCreateBackupAllowsArchiveInVaultBackupsDirectory(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	dataDir := t.TempDir()
	backupDir := filepath.Join(dataDir, "backups")
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		t.Fatalf("create backups directory: %v", err)
	}
	destination := filepath.Join(backupDir, "koru-backup.tar.gz")
	if _, err := CreateBackup(context.Background(), db, dataDir, destination, BackupModeArchive, "test", "test"); err != nil {
		t.Fatalf("CreateBackup returned error: %v", err)
	}
	if _, err := ReadBackupManifest(destination); err != nil {
		t.Fatalf("ReadBackupManifest returned error: %v", err)
	}
}

func TestCreateBackupRejectsOverlappingLocalClone(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	parent := t.TempDir()
	dataDir := filepath.Join(parent, "vault")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatalf("create data dir: %v", err)
	}

	for _, destination := range []string{dataDir, filepath.Join(dataDir, "blobs", "backup"), filepath.Join(dataDir, "derived", "backup"), parent} {
		_, err := CreateBackup(context.Background(), db, dataDir, destination, BackupModeLocal, "test", "test")
		if !errors.Is(err, ErrBackupDestinationConflict) {
			t.Fatalf("CreateBackup(%q) error = %v, want ErrBackupDestinationConflict", destination, err)
		}
	}

	safeDestination := filepath.Join(dataDir, "backups", "local")
	if _, err := CreateBackup(context.Background(), db, dataDir, safeDestination, BackupModeLocal, "test", "test"); err != nil {
		t.Fatalf("CreateBackup safe local destination returned error: %v", err)
	}
}

func TestCreateBackupRejectsSymlinkIntoLiveData(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	root := t.TempDir()
	dataDir := filepath.Join(root, "vault")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatalf("create data dir: %v", err)
	}
	blobDir := filepath.Join(dataDir, "blobs")
	if err := os.MkdirAll(blobDir, 0o755); err != nil {
		t.Fatalf("create blob dir: %v", err)
	}
	alias := filepath.Join(root, "blobs-alias")
	if err := os.Symlink(blobDir, alias); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	_, err := CreateBackup(context.Background(), db, dataDir, filepath.Join(alias, "backup.tar.gz"), BackupModeArchive, "test", "test")
	if !errors.Is(err, ErrBackupDestinationConflict) {
		t.Fatalf("CreateBackup error = %v, want ErrBackupDestinationConflict", err)
	}
}

func TestCreateArchiveReplacesHardLinkWithoutChangingLiveData(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	root := t.TempDir()
	dataDir := filepath.Join(root, "vault")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		t.Fatalf("create data dir: %v", err)
	}
	liveDB := filepath.Join(dataDir, "koru.db")
	const sentinel = "live database inode must not be overwritten"
	if err := os.WriteFile(liveDB, []byte(sentinel), 0o600); err != nil {
		t.Fatalf("write live sentinel: %v", err)
	}

	destination := filepath.Join(root, "backup.tar.gz")
	if err := os.Link(liveDB, destination); err != nil {
		t.Skipf("hard links unavailable: %v", err)
	}
	before, err := os.Stat(liveDB)
	if err != nil {
		t.Fatalf("stat live database: %v", err)
	}

	if _, err := CreateBackup(context.Background(), db, dataDir, destination, BackupModeArchive, "test", "test"); err != nil {
		t.Fatalf("CreateBackup returned error: %v", err)
	}

	got, err := os.ReadFile(liveDB)
	if err != nil {
		t.Fatalf("read live database: %v", err)
	}
	if string(got) != sentinel {
		t.Fatalf("live database changed to %q", got)
	}
	afterDestination, err := os.Stat(destination)
	if err != nil {
		t.Fatalf("stat archive destination: %v", err)
	}
	if os.SameFile(before, afterDestination) {
		t.Fatal("archive destination still aliases the live database inode")
	}
	if _, err := ReadBackupManifest(destination); err != nil {
		t.Fatalf("ReadBackupManifest returned error: %v", err)
	}
}

func TestPathWithinCanModelCaseInsensitiveFilesystems(t *testing.T) {
	root := filepath.Join(string(os.PathSeparator), "Vault", "Blobs")
	candidate := filepath.Join(string(os.PathSeparator), "vault", "blobs", "object.bin")
	if pathWithinCase(root, candidate, false) {
		t.Fatal("case-sensitive comparison unexpectedly treated differently cased paths as identical")
	}
	if !pathWithinCase(root, candidate, true) {
		t.Fatal("case-insensitive comparison did not detect the protected descendant")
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
