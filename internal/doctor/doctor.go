package doctor

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"koru/internal/store"
)

type Severity string

const (
	SeverityWarning Severity = "WARNING"
	SeverityError   Severity = "ERROR"
)

// Issue represents a diagnostic finding.
type Issue struct {
	Code        IssueCode `json:"code"`
	Severity    Severity  `json:"severity"`
	Description string    `json:"description"`
	FilePath    string    `json:"file_path,omitempty"`
	Fixable     bool      `json:"fixable"`

	DocumentID int64 `json:"document_id,omitempty"`
	BlobID     int64 `json:"blob_id,omitempty"`
	DerivedID  int64 `json:"derived_id,omitempty"`
	JobID      int64 `json:"job_id,omitempty"`
}

// HealthReport contains the results of a doctor scan.
type HealthReport struct {
	CheckedDocs    int     `json:"checked_docs"`
	CheckedBlobs   int     `json:"checked_blobs"`
	CheckedDerived int     `json:"checked_derived"`
	CheckedJobs    int     `json:"checked_jobs"`
	Issues         []Issue `json:"issues"`
}

// DoctorOptions configures the diagnostic run.
type DoctorOptions struct {
	QuickScan      bool // If true, skip expensive SHA-256 disk hash computations.
	MaxConcurrency int  // Maximum concurrent file checks. Defaults to store.DefaultDoctorMaxConcurrency.
}

// DiagnosticEngine runs health checks and repairs.
type DiagnosticEngine struct {
	db      *sql.DB
	dataDir string
}

// NewDiagnosticEngine creates a new engine instance.
func NewDiagnosticEngine(db *sql.DB, dataDir string) *DiagnosticEngine {
	return &DiagnosticEngine{
		db:      db,
		dataDir: dataDir,
	}
}

// CheckDocumentIntegrity checks if all documents point to a valid blob.
func (e *DiagnosticEngine) CheckDocumentIntegrity(ctx context.Context) ([]Issue, error) {
	var issues []Issue

	rows, err := e.db.QueryContext(ctx, `
		SELECT d.id, d.title, d.blob_id
		FROM documents d
		LEFT JOIN blobs b ON d.blob_id = b.id
		WHERE b.id IS NULL
	`)
	if err != nil {
		return nil, fmt.Errorf("query document integrity: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var docID, blobID int64
		var title string
		if err := rows.Scan(&docID, &title, &blobID); err != nil {
			return nil, err
		}

		issues = append(issues, Issue{
			Code:        CodeOrphanDocument,
			Severity:    SeverityError,
			Description: fmt.Sprintf("Document %d (%q) points to non-existent blob ID %d", docID, title, blobID),
			Fixable:     false,
			DocumentID:  docID,
			BlobID:      blobID,
		})
	}

	return issues, nil
}

// CheckBlobConsistency checks file existence, size, and hash for active blobs.
func (e *DiagnosticEngine) CheckBlobConsistency(ctx context.Context, quick bool) ([]Issue, error) {
	return e.CheckBlobConsistencyWithConcurrency(ctx, quick, 0)
}

// CheckBlobConsistencyWithConcurrency checks file existence, size, and hash for active blobs.
func (e *DiagnosticEngine) CheckBlobConsistencyWithConcurrency(ctx context.Context, quick bool, maxConcurrency int) ([]Issue, error) {
	rows, err := e.db.QueryContext(ctx, `
		SELECT id, stored_sha256, relative_path, stored_size
		FROM blobs
	`)
	if err != nil {
		return nil, fmt.Errorf("query blob consistency: %w", err)
	}
	defer rows.Close()

	blobDir := filepath.Join(e.dataDir, "blobs")
	var jobs []fileVerificationJob

	for rows.Next() {
		var id, storedSize int64
		var sha, relPath string
		if err := rows.Scan(&id, &sha, &relPath, &storedSize); err != nil {
			return nil, err
		}

		fullPath := filepath.Join(blobDir, relPath)
		jobs = append(jobs, fileVerificationJob{
			index:       len(jobs),
			id:          id,
			sha:         sha,
			relPath:     relPath,
			fullPath:    fullPath,
			storedSize:  storedSize,
			missingCode: CodeMissingBlobFile,
			sizeCode:    CodeBlobSizeMismatch,
			hashCode:    CodeBlobHashMismatch,
			severity:    SeverityError,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return verifyFiles(ctx, jobs, quick, maxConcurrency, blobIssueFromResult)
}

// CheckDerivedConsistency checks file existence, size, and hash for derived blobs.
func (e *DiagnosticEngine) CheckDerivedConsistency(ctx context.Context, quick bool) ([]Issue, error) {
	return e.CheckDerivedConsistencyWithConcurrency(ctx, quick, 0)
}

// CheckDerivedConsistencyWithConcurrency checks file existence, size, and hash for derived blobs.
func (e *DiagnosticEngine) CheckDerivedConsistencyWithConcurrency(ctx context.Context, quick bool, maxConcurrency int) ([]Issue, error) {
	rows, err := e.db.QueryContext(ctx, `
		SELECT id, document_id, relative_path, sha256, size
		FROM derived_blobs
	`)
	if err != nil {
		return nil, fmt.Errorf("query derived consistency: %w", err)
	}
	defer rows.Close()

	var jobs []fileVerificationJob
	for rows.Next() {
		var id, docID, size int64
		var relPath, sha string
		if err := rows.Scan(&id, &docID, &relPath, &sha, &size); err != nil {
			return nil, err
		}

		fullPath := filepath.Join(e.dataDir, relPath)
		jobs = append(jobs, fileVerificationJob{
			index:       len(jobs),
			id:          id,
			documentID:  docID,
			sha:         sha,
			relPath:     relPath,
			fullPath:    fullPath,
			storedSize:  size,
			missingCode: CodeMissingDerivedFile,
			sizeCode:    CodeDerivedSizeMismatch,
			hashCode:    CodeDerivedHashMismatch,
			severity:    SeverityWarning,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return verifyFiles(ctx, jobs, quick, maxConcurrency, derivedIssueFromResult)
}

func (e *DiagnosticEngine) CheckOrphans(ctx context.Context) ([]Issue, error) {
	var issues []Issue

	blobPaths := make(map[string]bool)
	rows, err := e.db.QueryContext(ctx, "SELECT relative_path FROM blobs")
	if err != nil {
		return nil, fmt.Errorf("query registered blobs: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		blobPaths[filepath.Clean(p)] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	derivedPaths := make(map[string]bool)
	rows2, err := e.db.QueryContext(ctx, "SELECT relative_path FROM derived_blobs")
	if err != nil {
		return nil, fmt.Errorf("query registered derived: %w", err)
	}
	defer rows2.Close()
	for rows2.Next() {
		var p string
		if err := rows2.Scan(&p); err != nil {
			return nil, err
		}
		derivedPaths[filepath.Clean(p)] = true
	}
	if err := rows2.Err(); err != nil {
		return nil, err
	}

	cutoff := time.Now().Add(-24 * time.Hour)

	blobDir := filepath.Join(e.dataDir, "blobs")
	if _, err := os.Stat(blobDir); err == nil {
		err = filepath.Walk(blobDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				return nil
			}

			rel, err := filepath.Rel(blobDir, path)
			if err != nil {
				return err
			}

			if !blobPaths[filepath.Clean(rel)] {
				isSafeToPrune := info.ModTime().Before(cutoff)
				issues = append(issues, Issue{
					Code:        CodeOrphanBlobFile,
					Severity:    SeverityWarning,
					Description: fmt.Sprintf("Orphan blob file on disk: blobs/%s (Safe to prune: %t)", rel, isSafeToPrune),
					FilePath:    path,
					Fixable:     isSafeToPrune,
				})
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("walk blobs: %w", err)
		}
	}

	derivedDir := filepath.Join(e.dataDir, "derived")
	if _, err := os.Stat(derivedDir); err == nil {
		err = filepath.Walk(derivedDir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() {
				return nil
			}

			rel, err := filepath.Rel(e.dataDir, path)
			if err != nil {
				return err
			}

			if !derivedPaths[filepath.Clean(rel)] {
				isSafeToPrune := info.ModTime().Before(cutoff)
				issues = append(issues, Issue{
					Code:        CodeOrphanDerivedFile,
					Severity:    SeverityWarning,
					Description: fmt.Sprintf("Orphan derived file on disk: %s (Safe to prune: %t)", rel, isSafeToPrune),
					FilePath:    path,
					Fixable:     isSafeToPrune,
				})
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("walk derived: %w", err)
		}
	}

	return issues, nil
}

// CheckStuckJobs identifies running jobs that haven't been updated for 30 minutes.
func (e *DiagnosticEngine) CheckStuckJobs(ctx context.Context) ([]Issue, error) {
	var issues []Issue

	cutoff := time.Now().UTC().Add(-30 * time.Minute).Format(time.RFC3339)

	rows, err := e.db.QueryContext(ctx, `
		SELECT id, document_id, kind, attempts, updated_at
		FROM jobs
		WHERE status = 'running' AND updated_at < ?
	`, cutoff)
	if err != nil {
		return nil, fmt.Errorf("query stuck jobs: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, docID, attempts int64
		var kind, updatedAt string
		if err := rows.Scan(&id, &docID, &kind, &attempts, &updatedAt); err != nil {
			return nil, err
		}

		issues = append(issues, Issue{
			Code:        CodeStuckJob,
			Severity:    SeverityWarning,
			Description: fmt.Sprintf("Job %d (kind: %s) for document %d has been stuck in 'running' since %s", id, kind, docID, updatedAt),
			Fixable:     true,
			DocumentID:  docID,
			JobID:       id,
		})
	}

	return issues, nil
}

// RunDiagnostics executes all health checks and returns a HealthReport.
func (e *DiagnosticEngine) RunDiagnostics(ctx context.Context, opts DoctorOptions) (HealthReport, error) {
	var report HealthReport

	docIssues, err := e.CheckDocumentIntegrity(ctx)
	if err != nil {
		return report, err
	}
	report.Issues = append(report.Issues, docIssues...)
	if err := e.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM documents").Scan(&report.CheckedDocs); err != nil {
		return report, fmt.Errorf("count checked documents: %w", err)
	}

	blobIssues, err := e.CheckBlobConsistencyWithConcurrency(ctx, opts.QuickScan, opts.MaxConcurrency)
	if err != nil {
		return report, err
	}
	report.Issues = append(report.Issues, blobIssues...)
	if err := e.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM blobs").Scan(&report.CheckedBlobs); err != nil {
		return report, fmt.Errorf("count checked blobs: %w", err)
	}

	derivedIssues, err := e.CheckDerivedConsistencyWithConcurrency(ctx, opts.QuickScan, opts.MaxConcurrency)
	if err != nil {
		return report, err
	}
	report.Issues = append(report.Issues, derivedIssues...)
	if err := e.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM derived_blobs").Scan(&report.CheckedDerived); err != nil {
		return report, fmt.Errorf("count checked derived blobs: %w", err)
	}

	stuckIssues, err := e.CheckStuckJobs(ctx)
	if err != nil {
		return report, err
	}
	report.Issues = append(report.Issues, stuckIssues...)
	if err := e.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM jobs").Scan(&report.CheckedJobs); err != nil {
		return report, fmt.Errorf("count checked jobs: %w", err)
	}

	orphanIssues, err := e.CheckOrphans(ctx)
	if err != nil {
		return report, err
	}
	report.Issues = append(report.Issues, orphanIssues...)

	return report, nil
}

// ApplyFix executes the safe auto-repair logic for a given fixable issue.
func (e *DiagnosticEngine) ApplyFix(ctx context.Context, issue Issue) error {
	if !issue.Fixable {
		return fmt.Errorf("issue of type %s is not fixable", issue.Code)
	}

	switch issue.Code {
	case CodeMissingDerivedFile:
		tx, err := e.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()

		if _, err := tx.ExecContext(ctx, "DELETE FROM derived_blobs WHERE id = ?", issue.DerivedID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE documents SET status = 'processing', updated_at = ? WHERE id = ?", time.Now().UTC().Format(time.RFC3339), issue.DocumentID); err != nil {
			return err
		}

		var count int
		err = tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM jobs WHERE document_id = ? AND status IN ('queued', 'running')", issue.DocumentID).Scan(&count)
		if err != nil {
			return err
		}

		if count == 0 {
			nowStr := time.Now().UTC().Format(time.RFC3339)
			_, err = tx.ExecContext(ctx, `
				INSERT INTO jobs (document_id, kind, status, attempts, created_at, updated_at)
				VALUES (?, 'ocr', 'queued', 0, ?, ?)`,
				issue.DocumentID, nowStr, nowStr,
			)
			if err != nil {
				return err
			}
		}
		return tx.Commit()

	case CodeOrphanBlobFile, CodeOrphanDerivedFile:
		if issue.FilePath == "" {
			return fmt.Errorf("missing file path for orphan prune action")
		}
		return os.Remove(issue.FilePath)

	case CodeStuckJob:
		nowStr := time.Now().UTC().Format(time.RFC3339)
		_, err := e.db.ExecContext(ctx, `
			UPDATE jobs
			SET status = 'queued', updated_at = ?
			WHERE id = ?`,
			nowStr, issue.JobID,
		)
		return err

	default:
		return fmt.Errorf("unsupported fix for issue code: %s", issue.Code)
	}
}

func computeSHA256(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

type fileVerificationJob struct {
	index       int
	id          int64
	documentID  int64
	sha         string
	relPath     string
	fullPath    string
	storedSize  int64
	missingCode IssueCode
	sizeCode    IssueCode
	hashCode    IssueCode
	severity    Severity
}

type fileVerificationResult struct {
	job      fileVerificationJob
	issue    Issue
	hasIssue bool
	err      error
}

func verifyStoredFile(path string, expectedSize int64, quick bool) (int64, string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, "", err
	}
	if info.Size() != expectedSize || quick {
		return info.Size(), "", nil
	}

	diskHash, err := computeSHA256(path)
	if err != nil {
		return info.Size(), "", err
	}
	return info.Size(), diskHash, nil
}

func verifyFiles(
	ctx context.Context,
	jobs []fileVerificationJob,
	quick bool,
	maxConcurrency int,
	buildIssue func(fileVerificationJob, int64, string, error) (Issue, bool),
) ([]Issue, error) {
	if len(jobs) == 0 {
		return nil, nil
	}
	maxConcurrency = effectiveMaxConcurrency(maxConcurrency)
	if maxConcurrency > len(jobs) {
		maxConcurrency = len(jobs)
	}

	jobCh := make(chan fileVerificationJob)
	resultCh := make(chan fileVerificationResult, len(jobs))

	var wg sync.WaitGroup
	for i := 0; i < maxConcurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobCh {
				if err := ctx.Err(); err != nil {
					resultCh <- fileVerificationResult{job: job, err: err}
					continue
				}

				diskSize, diskHash, err := verifyStoredFile(job.fullPath, job.storedSize, quick)
				issue, hasIssue := buildIssue(job, diskSize, diskHash, err)
				resultCh <- fileVerificationResult{
					job:      job,
					issue:    issue,
					hasIssue: hasIssue,
					err:      err,
				}
			}
		}()
	}

	for _, job := range jobs {
		jobCh <- job
	}
	close(jobCh)
	wg.Wait()
	close(resultCh)

	var issues []Issue
	for result := range resultCh {
		if result.err != nil && !os.IsNotExist(result.err) {
			return nil, fmt.Errorf("verify file %s: %w", result.job.fullPath, result.err)
		}
		if result.hasIssue {
			issues = append(issues, result.issue)
		}
	}

	slices.SortFunc(issues, func(a, b Issue) int {
		if a.FilePath != b.FilePath {
			return strings.Compare(a.FilePath, b.FilePath)
		}
		return strings.Compare(string(a.Code), string(b.Code))
	})

	return issues, nil
}

func effectiveMaxConcurrency(configured int) int {
	if configured <= 0 {
		return store.DefaultDoctorMaxConcurrency
	}
	return configured
}

func blobIssueFromResult(job fileVerificationJob, diskSize int64, diskHash string, err error) (Issue, bool) {
	if os.IsNotExist(err) {
		return Issue{
			Code:        job.missingCode,
			Severity:    job.severity,
			Description: fmt.Sprintf("Blob %d: physical file missing at %s", job.id, job.relPath),
			FilePath:    job.fullPath,
			Fixable:     false,
			BlobID:      job.id,
		}, true
	}
	if err != nil {
		return Issue{}, false
	}
	if diskSize != job.storedSize {
		return Issue{
			Code:        job.sizeCode,
			Severity:    job.severity,
			Description: fmt.Sprintf("Blob %d: file size mismatch (db: %d bytes, disk: %d bytes)", job.id, job.storedSize, diskSize),
			FilePath:    job.fullPath,
			Fixable:     false,
			BlobID:      job.id,
		}, true
	}
	if diskHash != "" && diskHash != job.sha {
		return Issue{
			Code:        job.hashCode,
			Severity:    job.severity,
			Description: fmt.Sprintf("Blob %d: checksum mismatch (db: %s, disk: %s)", job.id, job.sha, diskHash),
			FilePath:    job.fullPath,
			Fixable:     false,
			BlobID:      job.id,
		}, true
	}
	return Issue{}, false
}

func derivedIssueFromResult(job fileVerificationJob, diskSize int64, diskHash string, err error) (Issue, bool) {
	if os.IsNotExist(err) {
		return Issue{
			Code:        job.missingCode,
			Severity:    job.severity,
			Description: fmt.Sprintf("Derived OCR %d for document %d: file missing at %s", job.id, job.documentID, job.relPath),
			FilePath:    job.fullPath,
			Fixable:     true,
			DocumentID:  job.documentID,
			DerivedID:   job.id,
		}, true
	}
	if err != nil {
		return Issue{}, false
	}
	if diskSize != job.storedSize {
		return Issue{
			Code:        job.sizeCode,
			Severity:    job.severity,
			Description: fmt.Sprintf("Derived OCR %d: size mismatch (db: %d bytes, disk: %d bytes)", job.id, job.storedSize, diskSize),
			FilePath:    job.fullPath,
			Fixable:     false,
			DerivedID:   job.id,
		}, true
	}
	if diskHash != "" && diskHash != job.sha {
		return Issue{
			Code:        job.hashCode,
			Severity:    job.severity,
			Description: fmt.Sprintf("Derived OCR %d: checksum mismatch (db: %s, disk: %s)", job.id, job.sha, diskHash),
			FilePath:    job.fullPath,
			Fixable:     false,
			DerivedID:   job.id,
		}, true
	}
	return Issue{}, false
}
