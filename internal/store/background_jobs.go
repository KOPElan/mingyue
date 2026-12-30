package store

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"time"
)

// BackgroundJob exposes only machine identifiers and counters. Job output,
// filesystem paths, command lines and the owner are never part of this record.
type BackgroundJob struct {
	ID        int64  `json:"id"`
	Kind      string `json:"kind"`
	Target    string `json:"target"`
	Status    string `json:"status"`
	Stage     string `json:"stage"`
	Total     int    `json:"total"`
	Completed int    `json:"completed"`
	Failed    int    `json:"failed"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

const backgroundJobColumns = `id, kind, target, status, stage, total, completed, failed, created_at, updated_at`
const backgroundJobHistory = 30

var jobIdentifier = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9._-]{0,63}$`)

func backgroundJobTime() string {
	// Fixed-width UTC timestamps keep SQLite's text ordering chronological.
	return time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z")
}

func (s *Store) CreateBackgroundJob(ctx context.Context, owner int64, job BackgroundJob) (BackgroundJob, error) {
	if !jobIdentifier.MatchString(job.Kind) || !jobIdentifier.MatchString(job.Stage) ||
		(job.Target != "" && !jobIdentifier.MatchString(job.Target)) {
		return BackgroundJob{}, errors.New("invalid background job identifier")
	}
	job.Status = "running"
	job.CreatedAt = backgroundJobTime()
	job.UpdatedAt = job.CreatedAt
	err := s.db.QueryRowContext(ctx, `INSERT INTO background_jobs
		(owner_id, kind, target, status, stage, total, completed, failed, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING id`,
		owner, job.Kind, job.Target, job.Status, job.Stage, job.Total, job.Completed, job.Failed,
		job.CreatedAt, job.UpdatedAt).Scan(&job.ID)
	if err != nil {
		return BackgroundJob{}, err
	}
	return job, nil
}

// UpdateBackgroundJob atomically claims a progress or terminal transition.
// A lost race, duplicate, or stale counter is a no-op without a notification.
func (s *Store) UpdateBackgroundJob(ctx context.Context, owner int64, job BackgroundJob) (bool, error) {
	if !jobIdentifier.MatchString(job.Stage) {
		return false, errors.New("invalid background job stage")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE background_jobs
		SET status=:status, stage=:stage, completed=:completed, failed=:failed, updated_at=:now
		WHERE owner_id=:owner AND id=:id AND status='running'
		  AND completed <= :completed AND failed <= :failed
		  AND (status <> :status OR stage <> :stage OR completed <> :completed OR failed <> :failed)`,
		sql.Named("status", job.Status), sql.Named("stage", job.Stage),
		sql.Named("completed", job.Completed), sql.Named("failed", job.Failed),
		sql.Named("now", backgroundJobTime()), sql.Named("owner", owner), sql.Named("id", job.ID))
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	if err != nil || n == 0 {
		return false, err
	}
	if job.Status != "running" {
		if err := trimBackgroundJobs(ctx, tx, &owner); err != nil {
			return false, err
		}
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

// ListBackgroundJobs returns all active jobs before this owner's retained history.
func (s *Store) ListBackgroundJobs(ctx context.Context, owner int64) ([]BackgroundJob, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+backgroundJobColumns+` FROM background_jobs
		WHERE owner_id=? ORDER BY (status='running') DESC, updated_at DESC, id DESC`, owner)
	if err != nil {
		return nil, err
	}
	return collectBackgroundJobs(rows)
}

// InterruptBackgroundJobs is invoked by server startup only. Concurrent callers
// cannot both claim the same jobs. Return even those evicted by this transition.
func (s *Store) InterruptBackgroundJobs(ctx context.Context) ([]BackgroundJob, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `UPDATE background_jobs SET status='interrupted', updated_at=?
		WHERE status='running' RETURNING `+backgroundJobColumns, backgroundJobTime())
	if err != nil {
		return nil, err
	}
	jobs, err := collectBackgroundJobs(rows)
	if err != nil {
		return nil, err
	}
	if len(jobs) > 0 {
		if err := trimBackgroundJobs(ctx, tx, nil); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return jobs, nil
}

func collectBackgroundJobs(rows *sql.Rows) ([]BackgroundJob, error) {
	defer rows.Close()
	jobs := make([]BackgroundJob, 0)
	for rows.Next() {
		var job BackgroundJob
		if err := rows.Scan(&job.ID, &job.Kind, &job.Target, &job.Status, &job.Stage,
			&job.Total, &job.Completed, &job.Failed, &job.CreatedAt, &job.UpdatedAt); err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}

// A nil owner is used after recovery, which may affect several owners at once.
func trimBackgroundJobs(ctx context.Context, tx *sql.Tx, owner *int64) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM background_jobs WHERE id IN (
		SELECT id FROM (
			SELECT id, row_number() OVER (PARTITION BY owner_id ORDER BY updated_at DESC, id DESC) AS rank
			FROM background_jobs WHERE status <> 'running' AND (?1 IS NULL OR owner_id = ?1)
		) WHERE rank > ?2
	)`, owner, backgroundJobHistory)
	return err
}
