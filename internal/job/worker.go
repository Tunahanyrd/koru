package job

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"koru/internal/apperrors"
	"koru/internal/blob"
	"koru/internal/document"
	"koru/internal/ocr"
	"koru/internal/search"
	"koru/internal/store/jobs"
	"koru/internal/zstdutil"
)

type Worker struct {
	jobRepo      jobs.Repository
	docRepo      document.Repository
	storage      *blob.Storage
	ocrExtractor ocr.Extractor
	searchIndex  search.Index
	dataDir      string
}

func NewWorker(
	jobRepo jobs.Repository,
	docRepo document.Repository,
	storage *blob.Storage,
	ocrExtractor ocr.Extractor,
	searchIndex search.Index,
	dataDir string,
) *Worker {
	return &Worker{
		jobRepo:      jobRepo,
		docRepo:      docRepo,
		storage:      storage,
		ocrExtractor: ocrExtractor,
		searchIndex:  searchIndex,
		dataDir:      dataDir,
	}
}

func (w *Worker) Start(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Println("Starting Koru background job worker...")

	for {
		select {
		case <-ctx.Done():
			log.Println("Stopping Koru background job worker...")
			return
		case <-ticker.C:
			// Drain queue loop: process jobs as fast as possible until there are none left
			for {
				processed, err := w.ProcessNextJob(ctx)
				if err != nil {
					log.Printf("Worker error processing job: %v\n", err)
				}
				if !processed {
					break // Queue is empty, wait for next tick
				}
				if ctx.Err() != nil {
					return
				}
			}
		}
	}
}

func (w *Worker) ProcessNextJob(ctx context.Context) (bool, error) {
	job, err := w.jobRepo.AcquireNextJob(ctx, jobs.KindOCR)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("acquire next job: %w", err)
	}

	currentAttempt := job.Attempts + 1
	log.Printf("Acquired OCR job %d for document %d (attempt %d)\n", job.ID, job.DocumentID, currentAttempt)

	if err := w.processOCRJob(ctx, job); err != nil {
		if handleErr := w.handleOCRFailure(ctx, job, err); handleErr != nil {
			log.Printf("Failed to handle OCR failure for job %d: %v\n", job.ID, handleErr)
		}
		return true, err
	}

	if err := w.finalizeOCRJob(ctx, job); err != nil {
		return true, fmt.Errorf("finalize ocr job: %w", err)
	}

	return true, nil
}

func (w *Worker) processOCRJob(ctx context.Context, job jobs.Job) error {
	if err := w.docRepo.UpdateStatus(ctx, job.DocumentID, document.StatusProcessing); err != nil {
		return fmt.Errorf("update status to processing: %w", err)
	}

	if err := w.jobRepo.IncrementAttempts(ctx, job.ID, ""); err != nil {
		return fmt.Errorf("increment attempts: %w", err)
	}

	doc, obj, err := w.docRepo.GetWithStoredObject(ctx, job.DocumentID)
	if err != nil {
		return fmt.Errorf("get document stored object: %w", err)
	}

	tmpPath, err := w.extractDocumentToTempFile(ctx, obj)
	if err != nil {
		return err
	}
	defer os.Remove(tmpPath)

	ocrRes, err := w.runOCR(ctx, doc, tmpPath)
	if err != nil {
		return err
	}

	_, err = w.storeDerivedOCRText(ctx, job.DocumentID, ocrRes.Text)
	if err != nil {
		return err
	}

	if err := w.indexOCRText(ctx, doc, ocrRes.Text); err != nil {
		log.Printf("Warning: failed to index OCR text for document %d in FTS: %v\n", doc.ID, err)
	}

	return nil
}

func (w *Worker) extractDocumentToTempFile(ctx context.Context, obj blob.StoredObject) (string, error) {
	tmpFile, err := os.CreateTemp("", "koru-ocr-job-*.tmp")
	if err != nil {
		return "", fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()

	if _, err := w.storage.Extract(ctx, obj, tmpFile); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
		return "", fmt.Errorf("extract document to temp file: %w", err)
	}
	_ = tmpFile.Close()
	return tmpPath, nil
}

func (w *Worker) runOCR(ctx context.Context, doc document.Document, tmpPath string) (ocr.ExtractResult, error) {
	if w.ocrExtractor == nil {
		return ocr.ExtractResult{}, apperrors.ErrMissingOCRExtractor
	}

	res, err := w.ocrExtractor.Extract(ctx, ocr.ExtractRequest{
		Path:     tmpPath,
		MimeType: doc.MimeType,
		Options: ocr.Options{
			Language:    "tur+eng",
			PageSegMode: "6",
			DPI:         350,
			UseOtsu:     true,
		},
		PDF: ocr.PDFOptions{
			DPI:             350,
			Language:        "tur+eng",
			PageSegMode:     "6",
			UseOtsu:         true,
			PreferTextLayer: true,
		},
	})
	if err != nil {
		return ocr.ExtractResult{}, fmt.Errorf("ocr extraction: %w", err)
	}
	return res, nil
}

func (w *Worker) storeDerivedOCRText(ctx context.Context, docID int64, text string) (document.DerivedBlob, error) {
	compressedBytes, err := zstdutil.Compress([]byte(text))
	if err != nil {
		return document.DerivedBlob{}, fmt.Errorf("compress ocr text: %w", err)
	}
	storedHashVal := sha256.Sum256(compressedBytes)
	storedSHA256Str := hex.EncodeToString(storedHashVal[:])

	relativePath := filepath.Join("derived", "ocr", blob.PathForSHA256(storedSHA256Str))
	fullPath := filepath.Join(w.dataDir, relativePath)

	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		return document.DerivedBlob{}, fmt.Errorf("create derived ocr directory: %w", err)
	}

	if err := os.WriteFile(fullPath, compressedBytes, 0o644); err != nil {
		return document.DerivedBlob{}, fmt.Errorf("write compressed ocr file: %w", err)
	}

	now := time.Now().UTC()
	dblob := document.DerivedBlob{
		DocumentID:   docID,
		Kind:         document.DerivedOCRText,
		RelativePath: relativePath,
		SHA256:       storedSHA256Str,
		Size:         int64(len(compressedBytes)),
		MimeType:     "text/plain",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := w.docRepo.SaveDerivedBlob(ctx, dblob); err != nil {
		_ = os.Remove(fullPath)
		return document.DerivedBlob{}, fmt.Errorf("save derived blob metadata: %w", err)
	}

	return dblob, nil
}

func (w *Worker) indexOCRText(ctx context.Context, doc document.Document, text string) error {
	if w.searchIndex == nil {
		return nil
	}

	tags, err := w.docRepo.GetTagsString(ctx, doc.ID)
	if err != nil {
		log.Printf("Warning: failed to load tags for document %d: %v\n", doc.ID, err)
	}

	return w.searchIndex.Index(ctx, search.IndexedDocument{
		DocumentID:       doc.ID,
		Title:            doc.Title,
		OriginalFilename: doc.OriginalFilename,
		DisplayName:      doc.DisplayName,
		Tags:             tags,
		TextContent:      text,
	})
}

func (w *Worker) finalizeOCRJob(ctx context.Context, job jobs.Job) error {
	if err := w.jobRepo.UpdateJobStatus(ctx, job.ID, jobs.StatusDone, ""); err != nil {
		return fmt.Errorf("failed to update job status to done: %w", err)
	}
	if err := w.docRepo.UpdateStatus(ctx, job.DocumentID, document.StatusReady); err != nil {
		return fmt.Errorf("failed to update document status to ready: %w", err)
	}
	log.Printf("Successfully completed OCR job %d for document %d\n", job.ID, job.DocumentID)
	return nil
}

func (w *Worker) handleOCRFailure(ctx context.Context, job jobs.Job, ocrErr error) error {
	currentAttempt := job.Attempts + 1
	log.Printf("OCR job %d failed on attempt %d: %v\n", job.ID, currentAttempt, ocrErr)

	if currentAttempt < 3 {
		// Requeue again for retry
		if err := w.jobRepo.UpdateJobStatus(ctx, job.ID, jobs.StatusQueued, ocrErr.Error()); err != nil {
			return fmt.Errorf("failed to requeue job: %w", err)
		}
		// Keep document status as Processing (or pending_ocr) rather than setting to Failed during retries
		if err := w.docRepo.UpdateStatus(ctx, job.DocumentID, document.StatusProcessing); err != nil {
			return fmt.Errorf("failed to keep doc status as processing: %w", err)
		}
	} else {
		// Final failure
		if err := w.jobRepo.UpdateJobStatus(ctx, job.ID, jobs.StatusFailed, ocrErr.Error()); err != nil {
			return fmt.Errorf("failed to update job status to failed: %w", err)
		}
		if err := w.docRepo.UpdateStatus(ctx, job.DocumentID, document.StatusFailed); err != nil {
			return fmt.Errorf("failed to update document status to failed: %w", err)
		}
	}
	return nil
}
