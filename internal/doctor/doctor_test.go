package doctor

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"koru/internal/blob"
	"koru/internal/store"

	_ "modernc.org/sqlite"
)

// Helper to open an in-memory SQLite DB and run migrations.
func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	// Create tables
	if _, err := db.Exec(store.InitialSchema); err != nil {
		db.Close()
		t.Fatalf("create schema: %v", err)
	}

	return db
}

func TestDoctor_CheckDocumentIntegrity(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	dataDir := t.TempDir()
	engine := NewDiagnosticEngine(db, dataDir)
	ctx := context.Background()

	// 1. Initially healthy (empty DB)
	report, err := engine.RunDiagnostics(ctx, DoctorOptions{})
	if err != nil {
		t.Fatalf("RunDiagnostics: %v", err)
	}
	if len(report.Issues) != 0 {
		t.Errorf("expected 0 issues, got %d", len(report.Issues))
	}

	// 2. Insert orphan document (no corresponding blob)
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = db.Exec(`
		INSERT INTO documents (id, blob_id, title, original_filename, display_name, extension, mime_type, status, created_at, updated_at, imported_at)
		VALUES (1, 999, 'orphan.pdf', 'orphan.pdf', 'orphan.pdf', '.pdf', 'application/pdf', 'processing', ?, ?, ?)`,
		now, now, now,
	)
	if err != nil {
		t.Fatalf("insert orphan doc: %v", err)
	}

	report, err = engine.RunDiagnostics(ctx, DoctorOptions{})
	if err != nil {
		t.Fatalf("RunDiagnostics: %v", err)
	}

	if len(report.Issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(report.Issues))
	}

	issue := report.Issues[0]
	if issue.Code != CodeOrphanDocument {
		t.Errorf("expected code %s, got %s", CodeOrphanDocument, issue.Code)
	}
	if issue.Severity != SeverityError {
		t.Errorf("expected severity %s, got %s", SeverityError, issue.Severity)
	}
	if issue.Fixable {
		t.Errorf("orphan documents should not be auto-fixable")
	}
}

func TestDoctor_CheckBlobConsistency(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	dataDir := t.TempDir()
	engine := NewDiagnosticEngine(db, dataDir)
	ctx := context.Background()

	now := time.Now().UTC().Format(time.RFC3339)
	const fakeHash = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824" // sha256("hello")
	relPath := blob.PathForSHA256(fakeHash)

	// Insert blob record
	_, err := db.Exec(`
		INSERT INTO blobs (id, source_sha256, stored_sha256, relative_path, original_size, stored_size, mime_type, compression, created_at)
		VALUES (1, ?, ?, ?, 5, 5, 'text/plain', 'none', ?)`,
		fakeHash, fakeHash, relPath, now,
	)
	if err != nil {
		t.Fatalf("insert blob: %v", err)
	}

	// 1. Check missing file
	report, err := engine.RunDiagnostics(ctx, DoctorOptions{})
	if err != nil {
		t.Fatalf("RunDiagnostics: %v", err)
	}
	if len(report.Issues) != 1 || report.Issues[0].Code != CodeMissingBlobFile {
		t.Fatalf("expected missing file issue, got: %+v", report.Issues)
	}

	// Create physical file with wrong size
	fullPath := filepath.Join(dataDir, "blobs", relPath)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(fullPath, []byte("hello-longer"), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	// 2. Check size mismatch
	report, err = engine.RunDiagnostics(ctx, DoctorOptions{})
	if err != nil {
		t.Fatalf("RunDiagnostics: %v", err)
	}
	if len(report.Issues) != 1 || report.Issues[0].Code != CodeBlobSizeMismatch {
		t.Fatalf("expected size mismatch, got: %+v", report.Issues)
	}

	// Write file with correct size but wrong content (hash mismatch)
	if err := os.WriteFile(fullPath, []byte("world"), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	// 3. Check hash mismatch
	report, err = engine.RunDiagnostics(ctx, DoctorOptions{})
	if err != nil {
		t.Fatalf("RunDiagnostics: %v", err)
	}
	if len(report.Issues) != 1 || report.Issues[0].Code != CodeBlobHashMismatch {
		t.Fatalf("expected hash mismatch, got: %+v", report.Issues)
	}

	// 4. Verification in QuickScan Mode (Hash mismatch should be skipped!)
	quickReport, err := engine.RunDiagnostics(ctx, DoctorOptions{QuickScan: true})
	if err != nil {
		t.Fatalf("RunDiagnostics QuickScan: %v", err)
	}
	if len(quickReport.Issues) != 0 {
		t.Errorf("expected 0 issues in QuickScan mode since size matches, got: %+v", quickReport.Issues)
	}

	// Write correct content
	if err := os.WriteFile(fullPath, []byte("hello"), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	// 5. Healthy now!
	report, err = engine.RunDiagnostics(ctx, DoctorOptions{})
	if err != nil {
		t.Fatalf("RunDiagnostics: %v", err)
	}
	if len(report.Issues) != 0 {
		t.Errorf("expected 0 issues, got %d: %+v", len(report.Issues), report.Issues)
	}
}

func TestDoctor_CheckDerivedConsistencyAndFix(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	dataDir := t.TempDir()
	engine := NewDiagnosticEngine(db, dataDir)
	ctx := context.Background()

	now := time.Now().UTC().Format(time.RFC3339)

	// Create a document and its referenced blob.
	const dummySHA = "cd00e292c5970d3c5e2f0ffa5171e555bc46bfc4faddfb4a418b6840b86e79a3"
	const dummyRelPath = "some/path.blob"

	_, err := db.Exec(`
		INSERT INTO blobs (id, source_sha256, stored_sha256, relative_path, original_size, stored_size, mime_type, compression, created_at)
		VALUES (1, ?, ?, ?, 100, 100, 'image/png', 'none', ?)`,
		dummySHA, dummySHA, dummyRelPath, now,
	)
	if err != nil {
		t.Fatalf("insert blob: %v", err)
	}

	blobPath := filepath.Join(dataDir, "blobs", dummyRelPath)
	if err := os.MkdirAll(filepath.Dir(blobPath), 0755); err != nil {
		t.Fatalf("mkdir blob: %v", err)
	}
	if err := os.WriteFile(blobPath, make([]byte, 100), 0644); err != nil {
		t.Fatalf("write blob: %v", err)
	}

	_, err = db.Exec(`
		INSERT INTO documents (id, blob_id, title, original_filename, display_name, extension, mime_type, status, created_at, updated_at, imported_at)
		VALUES (1, 1, 'img.png', 'img.png', 'img.png', '.png', 'image/png', 'ready', ?, ?, ?)`,
		now, now, now,
	)
	if err != nil {
		t.Fatalf("insert doc: %v", err)
	}

	// Insert derived blob record pointing to missing file on disk
	_, err = db.Exec(`
		INSERT INTO derived_blobs (id, document_id, kind, relative_path, sha256, size, mime_type, created_at, updated_at)
		VALUES (10, 1, 'ocr_text', 'derived/ocr/fake.txt', 'fakesha', 10, 'text/plain', ?, ?)`,
		now, now,
	)
	if err != nil {
		t.Fatalf("insert derived: %v", err)
	}

	// 1. Verify missing derived file flagged
	report, err := engine.RunDiagnostics(ctx, DoctorOptions{})
	if err != nil {
		t.Fatalf("RunDiagnostics: %v", err)
	}
	if len(report.Issues) != 1 || report.Issues[0].Code != CodeMissingDerivedFile {
		t.Fatalf("expected missing derived file, got: %+v", report.Issues)
	}

	issue := report.Issues[0]
	if !issue.Fixable {
		t.Fatalf("missing derived files must be auto-fixable")
	}

	// 2. Execute auto-repair action via dispatcher
	if err := engine.ApplyFix(ctx, issue); err != nil {
		t.Fatalf("ApplyFix error: %v", err)
	}

	// 3. Verify healed state:
	var derivedCount int
	db.QueryRow(`SELECT COUNT(*) FROM derived_blobs`).Scan(&derivedCount)
	if derivedCount != 0 {
		t.Errorf("expected derived_blobs row to be deleted, got count %d", derivedCount)
	}

	var docStatus string
	db.QueryRow(`SELECT status FROM documents WHERE id = 1`).Scan(&docStatus)
	if docStatus != "processing" {
		t.Errorf("expected doc status to be 'processing', got %q", docStatus)
	}

	var jobCount int
	db.QueryRow(`SELECT COUNT(*) FROM jobs WHERE document_id = 1 AND kind = 'ocr' AND status = 'queued'`).Scan(&jobCount)
	if jobCount != 1 {
		t.Errorf("expected 1 queued ocr job, got %d", jobCount)
	}
}

func TestDoctor_CheckOrphansAndPrune(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	dataDir := t.TempDir()
	engine := NewDiagnosticEngine(db, dataDir)
	ctx := context.Background()

	blobDir := filepath.Join(dataDir, "blobs")
	if err := os.MkdirAll(blobDir, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	recentOrphan := filepath.Join(blobDir, "recent.blob")
	if err := os.WriteFile(recentOrphan, []byte("recent"), 0644); err != nil {
		t.Fatalf("write recent: %v", err)
	}

	oldOrphan := filepath.Join(blobDir, "old.blob")
	if err := os.WriteFile(oldOrphan, []byte("old"), 0644); err != nil {
		t.Fatalf("write old: %v", err)
	}

	oldTime := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(oldOrphan, oldTime, oldTime); err != nil {
		t.Fatalf("chtimes: %v", err)
	}

	// Run Diagnostics
	report, err := engine.RunDiagnostics(ctx, DoctorOptions{})
	if err != nil {
		t.Fatalf("RunDiagnostics: %v", err)
	}

	if len(report.Issues) != 2 {
		t.Fatalf("expected 2 orphan issues, got %d: %+v", len(report.Issues), report.Issues)
	}

	var recentIssue, oldIssue Issue
	for _, issue := range report.Issues {
		if filepath.Base(issue.FilePath) == "recent.blob" {
			recentIssue = issue
		} else if filepath.Base(issue.FilePath) == "old.blob" {
			oldIssue = issue
		}
	}

	if recentIssue.Fixable {
		t.Errorf("recent orphan file (inside 24h window) must NOT be marked fixable")
	}

	if !oldIssue.Fixable {
		t.Fatalf("old orphan file must be fixable (safe to prune)")
	}

	// Execute prune action on old.blob via dispatcher
	if err := engine.ApplyFix(ctx, oldIssue); err != nil {
		t.Fatalf("Prune action failed: %v", err)
	}

	// Verify old.blob is deleted, recent.blob remains untouched
	if _, err := os.Stat(oldOrphan); !os.IsNotExist(err) {
		t.Errorf("expected old.blob to be pruned from disk")
	}
	if _, err := os.Stat(recentOrphan); err != nil {
		t.Errorf("recent.blob must remain on disk: %v", err)
	}
}

func TestDoctor_CheckStuckJobsAndReset(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	dataDir := t.TempDir()
	engine := NewDiagnosticEngine(db, dataDir)
	ctx := context.Background()

	stuckTime := time.Now().UTC().Add(-35 * time.Minute).Format(time.RFC3339)

	// Create documents and jobs
	activeTime := time.Now().UTC().Add(-5 * time.Minute).Format(time.RFC3339)
	_, err := db.Exec(`
		INSERT INTO jobs (id, document_id, kind, status, attempts, created_at, updated_at)
		VALUES (1, 100, 'ocr', 'running', 1, ?, ?)`,
		activeTime, activeTime,
	)
	if err != nil {
		t.Fatalf("insert active job: %v", err)
	}

	_, err = db.Exec(`
		INSERT INTO jobs (id, document_id, kind, status, attempts, created_at, updated_at)
		VALUES (2, 200, 'ocr', 'running', 3, ?, ?)`,
		stuckTime, stuckTime,
	)
	if err != nil {
		t.Fatalf("insert stuck job: %v", err)
	}

	// Run Diagnostics
	report, err := engine.RunDiagnostics(ctx, DoctorOptions{})
	if err != nil {
		t.Fatalf("RunDiagnostics: %v", err)
	}

	if len(report.Issues) != 1 || report.Issues[0].Code != CodeStuckJob {
		t.Fatalf("expected 1 stuck job issue, got: %+v", report.Issues)
	}

	issue := report.Issues[0]
	if !issue.Fixable {
		t.Fatalf("stuck job issue must be fixable")
	}

	// Repair: reset stuck job via dispatcher
	if err := engine.ApplyFix(ctx, issue); err != nil {
		t.Fatalf("stuck job repair failed: %v", err)
	}

	var status string
	var attempts int
	err = db.QueryRow("SELECT status, attempts FROM jobs WHERE id = 2").Scan(&status, &attempts)
	if err != nil {
		t.Fatalf("query job 2: %v", err)
	}

	if status != "queued" {
		t.Errorf("expected job status reset to 'queued', got %q", status)
	}
	if attempts != 3 {
		t.Errorf("expected job attempts retry history to be preserved as 3, got %d", attempts)
	}

	// Verify job 1 remains untouched
	err = db.QueryRow("SELECT status, attempts FROM jobs WHERE id = 1").Scan(&status, &attempts)
	if err != nil {
		t.Fatalf("query job 1: %v", err)
	}
	if status != "running" || attempts != 1 {
		t.Errorf("active job must not be touched")
	}
}
