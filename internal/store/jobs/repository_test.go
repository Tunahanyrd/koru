package jobs_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"koru/internal/store"
	"koru/internal/store/jobs"
)

// ---------------------------------------------------------------------------
// Helper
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

func insertDummyDocument(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	ctx := context.Background()
	now := store.FormatDBTime(time.Now().UTC())

	// Önce blob satırı oluştur (FK kısıtlaması için).
	blobRes, err := db.ExecContext(ctx, `
		INSERT INTO blobs
			(source_sha256, stored_sha256, relative_path, original_size, stored_size, mime_type, compression, compression_level, encryption, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"fakehash", "fakehash", "fa/ke/fakehash.blob", 4, 4, "image/png", "none", 0, "none", now,
	)
	if err != nil {
		t.Fatalf("insert dummy blob: %v", err)
	}
	blobID, _ := blobRes.LastInsertId()

	res, err := db.ExecContext(ctx, `
		INSERT INTO documents
			(blob_id, title, original_filename, display_name, extension, mime_type, status, created_at, updated_at, imported_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		blobID, "test.png", "test.png", "test.png", ".png", "image/png", "processing", now, now, now,
	)
	if err != nil {
		t.Fatalf("insert dummy document: %v", err)
	}
	id, _ := res.LastInsertId()
	return id
}

// ---------------------------------------------------------------------------
// Katman 2: Job Repository State-Machine Tests
// ---------------------------------------------------------------------------

// TestJobEnqueueAndAcquire — CreateJob → queued, AcquireNextJob → running.
func TestJobEnqueueAndAcquire(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	docID := insertDummyDocument(t, db)
	repo := jobs.New(db)

	j, err := repo.CreateJob(ctx, docID, jobs.KindOCR)
	if err != nil {
		t.Fatalf("CreateJob: %v", err)
	}
	if j.Status != jobs.StatusQueued {
		t.Errorf("created job status = %q, want queued", j.Status)
	}
	if j.Attempts != 0 {
		t.Errorf("created job attempts = %d, want 0", j.Attempts)
	}

	acquired, err := repo.AcquireNextJob(ctx, jobs.KindOCR)
	if err != nil {
		t.Fatalf("AcquireNextJob: %v", err)
	}
	if acquired.ID != j.ID {
		t.Errorf("acquired job id = %d, want %d", acquired.ID, j.ID)
	}
	if acquired.Status != jobs.StatusRunning {
		t.Errorf("acquired job status = %q, want running", acquired.Status)
	}
}

// TestAcquireNextJobExclusive — Aynı job iki kez acquire edilemez.
func TestAcquireNextJobExclusive(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	docID := insertDummyDocument(t, db)
	repo := jobs.New(db)

	if _, err := repo.CreateJob(ctx, docID, jobs.KindOCR); err != nil {
		t.Fatalf("CreateJob: %v", err)
	}

	// İlk acquire başarılı.
	if _, err := repo.AcquireNextJob(ctx, jobs.KindOCR); err != nil {
		t.Fatalf("first AcquireNextJob: %v", err)
	}

	// İkinci acquire kuyrukta başka job olmadığı için ErrNoRows dönmeli.
	_, err := repo.AcquireNextJob(ctx, jobs.KindOCR)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("second AcquireNextJob error = %v, want sql.ErrNoRows", err)
	}
}

// TestJobStateMachine_ThreeFailures — queued→running→queued (attempt artar)
// 3 kez tekrar edilince job=failed, retry şansı bitmeli.
func TestJobStateMachine_ThreeFailures(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	docID := insertDummyDocument(t, db)
	repo := jobs.New(db)

	j, err := repo.CreateJob(ctx, docID, jobs.KindOCR)
	if err != nil {
		t.Fatalf("CreateJob: %v", err)
	}

	for attempt := 1; attempt <= 3; attempt++ {
		// Acquire
		acquired, err := repo.AcquireNextJob(ctx, jobs.KindOCR)
		if err != nil {
			t.Fatalf("attempt %d AcquireNextJob: %v", attempt, err)
		}

		// Attempt artır
		if err := repo.IncrementAttempts(ctx, acquired.ID, "extraction failed"); err != nil {
			t.Fatalf("attempt %d IncrementAttempts: %v", attempt, err)
		}

		if attempt < 3 {
			// Tekrar kuyruğa al
			if err := repo.UpdateJobStatus(ctx, acquired.ID, jobs.StatusQueued, "extraction failed"); err != nil {
				t.Fatalf("attempt %d UpdateJobStatus(queued): %v", attempt, err)
			}
		} else {
			// Final failure
			if err := repo.UpdateJobStatus(ctx, acquired.ID, jobs.StatusFailed, "extraction failed"); err != nil {
				t.Fatalf("attempt 3 UpdateJobStatus(failed): %v", err)
			}
		}
	}

	// Final state doğrula.
	var status string
	var attempts int
	var lastErr sql.NullString
	err = db.QueryRowContext(ctx, "SELECT status, attempts, last_error FROM jobs WHERE id = ?", j.ID).
		Scan(&status, &attempts, &lastErr)
	if err != nil {
		t.Fatalf("query final job state: %v", err)
	}
	if status != "failed" {
		t.Errorf("final job status = %q, want failed", status)
	}
	if attempts != 3 {
		t.Errorf("final attempts = %d, want 3", attempts)
	}
	if !lastErr.Valid || lastErr.String == "" {
		t.Error("last_error should be set after final failure")
	}

	// Artık acquire edilememeli.
	_, err = repo.AcquireNextJob(ctx, jobs.KindOCR)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("failed job should not be acquirable, got: %v", err)
	}
}

// TestDoneJobNotReacquired — done/failed job tekrar acquire edilemez.
func TestDoneJobNotReacquired(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	docID := insertDummyDocument(t, db)
	repo := jobs.New(db)

	for _, finalStatus := range []jobs.JobStatus{jobs.StatusDone, jobs.StatusFailed} {
		j, err := repo.CreateJob(ctx, docID, jobs.KindOCR)
		if err != nil {
			t.Fatalf("CreateJob: %v", err)
		}
		if _, err := repo.AcquireNextJob(ctx, jobs.KindOCR); err != nil {
			t.Fatalf("AcquireNextJob: %v", err)
		}
		if err := repo.UpdateJobStatus(ctx, j.ID, finalStatus, ""); err != nil {
			t.Fatalf("UpdateJobStatus(%s): %v", finalStatus, err)
		}

		_, err = repo.AcquireNextJob(ctx, jobs.KindOCR)
		if !errors.Is(err, sql.ErrNoRows) {
			t.Errorf("status=%s: expected ErrNoRows, got: %v", finalStatus, err)
		}
	}
}

// TestJobAttemptsIncrement — IncrementAttempts her çağrıda attempts'ı 1 artırır.
func TestJobAttemptsIncrement(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	docID := insertDummyDocument(t, db)
	repo := jobs.New(db)

	j, err := repo.CreateJob(ctx, docID, jobs.KindOCR)
	if err != nil {
		t.Fatalf("CreateJob: %v", err)
	}
	if _, err := repo.AcquireNextJob(ctx, jobs.KindOCR); err != nil {
		t.Fatalf("AcquireNextJob: %v", err)
	}

	for i := 1; i <= 3; i++ {
		if err := repo.IncrementAttempts(ctx, j.ID, ""); err != nil {
			t.Fatalf("IncrementAttempts (call %d): %v", i, err)
		}
		var att int
		if err := db.QueryRowContext(ctx, "SELECT attempts FROM jobs WHERE id = ?", j.ID).Scan(&att); err != nil {
			t.Fatalf("scan attempts (call %d): %v", i, err)
		}
		if att != i {
			t.Errorf("after call %d: attempts = %d, want %d", i, att, i)
		}
	}
}
