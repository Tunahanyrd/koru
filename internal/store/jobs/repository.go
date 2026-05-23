package jobs

import (
	"context"
	"database/sql"
	"time"

	"koru/internal/store"
)

type Repository interface {
	CreateJob(ctx context.Context, documentID int64, kind JobKind) (Job, error)
	AcquireNextJob(ctx context.Context, kind JobKind) (Job, error)
	UpdateJobStatus(ctx context.Context, jobID int64, status JobStatus, lastError string) error
	IncrementAttempts(ctx context.Context, jobID int64, lastError string) error
	CancelJob(ctx context.Context, jobID int64, reason string) error
}

type JobRepository struct {
	db *sql.DB
}

var _ Repository = (*JobRepository)(nil)

func New(db *sql.DB) *JobRepository {
	return &JobRepository{db: db}
}

func (r *JobRepository) CreateJob(ctx context.Context, documentID int64, kind JobKind) (Job, error) {
	now := time.Now().UTC()
	timeStr := store.FormatDBTime(now)

	row := r.db.QueryRowContext(ctx, insertJobSQL, documentID, string(kind), timeStr, timeStr)

	return scanJob(row)
}

func (r *JobRepository) AcquireNextJob(ctx context.Context, kind JobKind) (Job, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Job{}, err
	}
	defer tx.Rollback()

	var j Job
	row := tx.QueryRowContext(ctx, selectNextQueuedJobSQL, string(kind))
	j, err = scanJob(row)
	if err != nil {
		return Job{}, err
	}

	now := time.Now().UTC()
	timeStr := store.FormatDBTime(now)
	_, err = tx.ExecContext(ctx, "UPDATE jobs SET status = 'running', updated_at = ? WHERE id = ?", timeStr, j.ID)
	if err != nil {
		return Job{}, err
	}

	if err := tx.Commit(); err != nil {
		return Job{}, err
	}

	j.Status = StatusRunning
	j.UpdatedAt = now
	return j, nil
}

func (r *JobRepository) UpdateJobStatus(ctx context.Context, jobID int64, status JobStatus, lastError string) error {
	now := time.Now().UTC()
	timeStr := store.FormatDBTime(now)

	var errStr *string
	if lastError != "" {
		errStr = &lastError
	}

	_, err := r.db.ExecContext(ctx, updateJobStatusSQL, string(status), errStr, timeStr, jobID)
	if err != nil {
		return err
	}

	return nil
}

func (r *JobRepository) IncrementAttempts(ctx context.Context, jobID int64, lastError string) error {
	now := time.Now().UTC()
	timeStr := store.FormatDBTime(now)

	_, err := r.db.ExecContext(ctx, incrementAttemptsSQL, lastError, timeStr, jobID)
	return err
}

func (r *JobRepository) CancelJob(ctx context.Context, jobID int64, reason string) error {
	now := time.Now().UTC()
	timeStr := store.FormatDBTime(now)

	var errStr *string
	if reason != "" {
		errStr = &reason
	}

	_, err := r.db.ExecContext(ctx, cancelJobSQL, errStr, timeStr, jobID)
	if err != nil {
		return err
	}

	return nil
}

func scanJob(row interface{ Scan(dest ...any) error }) (Job, error) {
	var (
		j         Job
		kindStr   string
		statusStr string
		lastErr   sql.NullString
		createdAt string
		updatedAt string
	)

	err := row.Scan(&j.ID, &j.DocumentID, &kindStr, &statusStr, &j.Attempts, &lastErr, &createdAt, &updatedAt)
	if err != nil {
		return Job{}, err
	}

	j.Kind = JobKind(kindStr)
	j.Status = JobStatus(statusStr)
	if lastErr.Valid {
		j.LastError = lastErr.String
	}

	j.CreatedAt, _ = store.ParseDBTime(createdAt)
	j.UpdatedAt, _ = store.ParseDBTime(updatedAt)

	return j, nil
}
