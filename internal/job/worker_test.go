package job_test

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"koru/internal/blob"
	"koru/internal/document"
	"koru/internal/job"
	"koru/internal/ocr"
	"koru/internal/search"
	"koru/internal/store"
	"koru/internal/store/documents"
	"koru/internal/store/jobs"
)

// ---------------------------------------------------------------------------
// Fake OCR Extractor
// ---------------------------------------------------------------------------

type fakeExtractor struct {
	text string
	err  error
}

func (f *fakeExtractor) Extract(_ context.Context, _ ocr.ExtractRequest) (ocr.ExtractResult, error) {
	return ocr.ExtractResult{Text: f.text}, f.err
}

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := store.Open(context.Background(), store.Config{DataDir: t.TempDir()})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func insertTestDocument(t *testing.T, db *sql.DB, dataDir string) document.Document {
	t.Helper()
	ctx := context.Background()

	// Gerçek SHA256: sha256("fake") = b5d54c39...
	// Bunu önceden hesaplayıp sabit olarak kullanıyoruz.
	const fakeContent = "fake"
	const fakeHash = "b5d54c39e66671c9731b9f471e585d8262cd4f54963f0c93082d8dcf334d4c78"

	blobDir := filepath.Join(dataDir, "blobs", fakeHash[0:2], fakeHash[2:4])
	if err := os.MkdirAll(blobDir, 0o755); err != nil {
		t.Fatalf("mkdir blob dir: %v", err)
	}
	blobPath := filepath.Join(blobDir, fakeHash+".blob")
	if err := os.WriteFile(blobPath, []byte(fakeContent), 0o644); err != nil {
		t.Fatalf("write fake blob: %v", err)
	}

	docRepo := documents.New(db)
	now := time.Now().UTC()
	stored := blob.StoreResult{
		SourceSHA256:     fakeHash,
		StoredSHA256:     fakeHash,
		RelativePath:     filepath.Join(fakeHash[0:2], fakeHash[2:4], fakeHash+".blob"),
		OriginalSize:     int64(len(fakeContent)),
		StoredSize:       int64(len(fakeContent)),
		MimeType:         "image/png",
		Compression:      blob.CompressionNone,
		CompressionLevel: 0,
		Encryption:       blob.EncryptionNone,
	}
	doc := document.Document{
		Title:            "test.png",
		OriginalFilename: "test.png",
		DisplayName:      "test.png",
		Extension:        ".png",
		MimeType:         "image/png",
		Status:           document.StatusProcessing,
		CreatedAt:        now,
		UpdatedAt:        now,
		ImportedAt:       now,
	}
	saved, err := docRepo.SaveImport(ctx, doc, stored, nil)
	if err != nil {
		t.Fatalf("save import: %v", err)
	}
	return saved
}

func newWorker(db *sql.DB, dataDir string, extractor ocr.Extractor) *job.Worker {
	storage := blob.NewStorage(dataDir)
	docRepo := documents.New(db)
	jobRepo := jobs.New(db)
	searchIdx := search.NewSQLiteIndex(db)
	return job.NewWorker(jobRepo, docRepo, &storage, extractor, searchIdx, dataDir)
}

// ---------------------------------------------------------------------------
// Katman 4: Worker Tests
// ---------------------------------------------------------------------------

// TestWorkerGracefulShutdown — Worker başlatılır, context iptal edilir,
// goroutine kısa sürede temiz kapanır ve asılı kalmaz.
func TestWorkerGracefulShutdown(t *testing.T) {
	db := openTestDB(t)
	dataDir := t.TempDir()
	w := newWorker(db, dataDir, &fakeExtractor{text: "hello"})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		defer close(done)
		w.Start(ctx, 50*time.Millisecond)
	}()

	// Kısa süre çalışmasına izin ver.
	time.Sleep(100 * time.Millisecond)
	cancel()

	select {
	case <-done:
		// goroutine temiz kapandı — başarı.
	case <-time.After(2 * time.Second):
		t.Fatal("worker goroutine did not stop after context cancellation (dangling goroutine)")
	}
}

// TestWorkerSuccess — Fake extractor ile başarılı OCR akışı.
// queued → attempt 1 → done, doc ready, derived blob exists.
func TestWorkerSuccess(t *testing.T) {
	db := openTestDB(t)
	dataDir := t.TempDir()
	ctx := context.Background()

	doc := insertTestDocument(t, db, dataDir)
	jobRepo := jobs.New(db)
	j, err := jobRepo.CreateJob(ctx, doc.ID, jobs.KindOCR)
	if err != nil {
		t.Fatalf("create job: %v", err)
	}

	w := newWorker(db, dataDir, &fakeExtractor{text: "extracted text"})
	processed, err := w.ProcessNextJob(ctx)
	if err != nil {
		t.Fatalf("ProcessNextJob error: %v", err)
	}
	if !processed {
		t.Fatal("expected processed=true, got false")
	}

	// Job durumu done olmalı.
	var jobStatus string
	var attempts int
	err = db.QueryRowContext(ctx, "SELECT status, attempts FROM jobs WHERE id = ?", j.ID).Scan(&jobStatus, &attempts)
	if err != nil {
		t.Fatalf("query job: %v", err)
	}
	if jobStatus != "done" {
		t.Errorf("job status = %q, want done", jobStatus)
	}
	if attempts != 1 {
		t.Errorf("attempts = %d, want 1", attempts)
	}

	// Döküman durumu ready olmalı.
	var docStatus string
	err = db.QueryRowContext(ctx, "SELECT status FROM documents WHERE id = ?", doc.ID).Scan(&docStatus)
	if err != nil {
		t.Fatalf("query document: %v", err)
	}
	if docStatus != "ready" {
		t.Errorf("document status = %q, want ready", docStatus)
	}

	// derived_blobs kaydı oluşmuş olmalı.
	var derivedCount int
	err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM derived_blobs WHERE document_id = ?", doc.ID).Scan(&derivedCount)
	if err != nil {
		t.Fatalf("query derived_blobs: %v", err)
	}
	if derivedCount != 1 {
		t.Errorf("derived_blobs count = %d, want 1", derivedCount)
	}
}

// TestWorkerRetryOnError — Fake extractor hata verdiğinde retry sayacı artar,
// ilk iki denemede döküman hala processing, 3. denemede her ikisi de failed.
func TestWorkerRetryOnError(t *testing.T) {
	db := openTestDB(t)
	dataDir := t.TempDir()
	ctx := context.Background()

	doc := insertTestDocument(t, db, dataDir)
	jobRepo := jobs.New(db)
	j, err := jobRepo.CreateJob(ctx, doc.ID, jobs.KindOCR)
	if err != nil {
		t.Fatalf("create job: %v", err)
	}

	fakeErr := errors.New("extraction failed")
	w := newWorker(db, dataDir, &fakeExtractor{err: fakeErr})

	getJobRow := func() (status string, attempts int) {
		t.Helper()
		err := db.QueryRowContext(ctx, "SELECT status, attempts FROM jobs WHERE id = ?", j.ID).Scan(&status, &attempts)
		if err != nil {
			t.Fatalf("query job: %v", err)
		}
		return
	}
	getDocStatus := func() string {
		t.Helper()
		var s string
		err := db.QueryRowContext(ctx, "SELECT status FROM documents WHERE id = ?", doc.ID).Scan(&s)
		if err != nil {
			t.Fatalf("query document: %v", err)
		}
		return s
	}

	// Deneme 1 — job queued'a dönmeli, doc processing kalmalı.
	_, _ = w.ProcessNextJob(ctx)
	st, att := getJobRow()
	if st != "queued" {
		t.Errorf("after attempt 1: job status = %q, want queued", st)
	}
	if att != 1 {
		t.Errorf("after attempt 1: attempts = %d, want 1", att)
	}
	if ds := getDocStatus(); ds != "processing" {
		t.Errorf("after attempt 1: doc status = %q, want processing", ds)
	}

	// Deneme 2.
	_, _ = w.ProcessNextJob(ctx)
	st, att = getJobRow()
	if st != "queued" {
		t.Errorf("after attempt 2: job status = %q, want queued", st)
	}
	if att != 2 {
		t.Errorf("after attempt 2: attempts = %d, want 2", att)
	}
	if ds := getDocStatus(); ds != "processing" {
		t.Errorf("after attempt 2: doc status = %q, want processing", ds)
	}

	// Deneme 3 — final failure.
	_, _ = w.ProcessNextJob(ctx)
	st, att = getJobRow()
	if st != "failed" {
		t.Errorf("after attempt 3: job status = %q, want failed", st)
	}
	if att != 3 {
		t.Errorf("after attempt 3: attempts = %d, want 3", att)
	}
	if ds := getDocStatus(); ds != "failed" {
		t.Errorf("after attempt 3: doc status = %q, want failed", ds)
	}

	// last_error persist edilmiş olmalı.
	var lastErr sql.NullString
	if err := db.QueryRowContext(ctx, "SELECT last_error FROM jobs WHERE id = ?", j.ID).Scan(&lastErr); err != nil {
		t.Fatalf("query last_error: %v", err)
	}
	if !lastErr.Valid || lastErr.String == "" {
		t.Error("last_error should be set after final failure")
	}
}

// TestWorkerMissingExtractor — nil extractor capability error olarak davranır,
// job retry kuyruğuna girer (ilk deneme henüz limit değil).
func TestWorkerMissingExtractor(t *testing.T) {
	db := openTestDB(t)
	dataDir := t.TempDir()
	ctx := context.Background()

	doc := insertTestDocument(t, db, dataDir)
	jobRepo := jobs.New(db)
	j, err := jobRepo.CreateJob(ctx, doc.ID, jobs.KindOCR)
	if err != nil {
		t.Fatalf("create job: %v", err)
	}

	w := newWorker(db, dataDir, nil) // nil extractor
	_, _ = w.ProcessNextJob(ctx)

	var st string
	if err := db.QueryRowContext(ctx, "SELECT status FROM jobs WHERE id = ?", j.ID).Scan(&st); err != nil {
		t.Fatalf("query job: %v", err)
	}
	// 1. denemede retry kuyruğuna girmiş olmalı.
	if st != "queued" {
		t.Errorf("job status = %q, want queued (should retry)", st)
	}
}

// TestWorkerTempFileCleanup — İşlem sonrasında temp dosyalar diskte kalmaz.
func TestWorkerTempFileCleanup(t *testing.T) {
	db := openTestDB(t)
	dataDir := t.TempDir()
	ctx := context.Background()

	doc := insertTestDocument(t, db, dataDir)
	jobRepo := jobs.New(db)
	if _, err := jobRepo.CreateJob(ctx, doc.ID, jobs.KindOCR); err != nil {
		t.Fatalf("create job: %v", err)
	}

	tmpBefore, _ := filepath.Glob(filepath.Join(os.TempDir(), "koru-ocr-job-*"))

	w := newWorker(db, dataDir, &fakeExtractor{text: "hello"})
	_, _ = w.ProcessNextJob(ctx)

	tmpAfter, _ := filepath.Glob(filepath.Join(os.TempDir(), "koru-ocr-job-*"))

	// Yeni bir dosya kalmamalı.
	newFiles := len(tmpAfter) - len(tmpBefore)
	if newFiles > 0 {
		t.Errorf("temp file leak: %d koru-ocr-job-* files remain after job", newFiles)
	}
}

// TestWorkerEmptyQueue — Kuyruk boşken processed=false, hata yok.
func TestWorkerEmptyQueue(t *testing.T) {
	db := openTestDB(t)
	dataDir := t.TempDir()
	ctx := context.Background()

	w := newWorker(db, dataDir, &fakeExtractor{text: "hello"})
	processed, err := w.ProcessNextJob(ctx)
	if err != nil {
		t.Fatalf("unexpected error on empty queue: %v", err)
	}
	if processed {
		t.Error("expected processed=false on empty queue, got true")
	}
}
