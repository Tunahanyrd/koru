package jobs

import (
	"time"
)

type JobKind string
type JobStatus string

const (
	KindOCR       JobKind = "ocr"
	KindThumbnail JobKind = "thumbnail"

	StatusQueued      JobStatus = "queued"
	StatusRunning     JobStatus = "running"
	StatusDone        JobStatus = "done"
	StatusFailed      JobStatus = "failed"
	StatusInterrupted JobStatus = "interrupted"
)

type Job struct {
	ID         int64
	DocumentID int64
	Kind       JobKind
	Status     JobStatus
	Attempts   int
	LastError  string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
