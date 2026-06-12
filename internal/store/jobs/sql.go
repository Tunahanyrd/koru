package jobs

const (
	insertJobSQL = `
		INSERT INTO jobs (document_id, kind, status, attempts, last_error, created_at, updated_at)
		VALUES (?, ?, 'queued', 0, NULL, ?, ?)
		RETURNING id, document_id, kind, status, attempts, last_error, created_at, updated_at;
	`

	acquireNextQueuedJobSQL = `
		UPDATE jobs
		SET status = 'running', updated_at = ?
		WHERE id = (
			SELECT id
			FROM jobs
			WHERE status = 'queued' AND kind = ?
			ORDER BY created_at ASC
			LIMIT 1
		)
		AND status = 'queued'
		RETURNING id, document_id, kind, status, attempts, last_error, created_at, updated_at;
	`

	updateJobStatusSQL = `
		UPDATE jobs
		SET status = ?, last_error = ?, updated_at = ?
		WHERE id = ?;
	`

	incrementAttemptsSQL = `
		UPDATE jobs
		SET attempts = attempts + 1, last_error = ?, updated_at = ?
		WHERE id = ?;
	`

	cancelJobSQL = `
		UPDATE jobs
		SET status = 'interrupted', last_error = ?, updated_at = ?
		WHERE id = ?;
	`
)
