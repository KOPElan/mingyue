package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

const AttachmentCleanupKey = "attachments.cleanup"

var ErrSystemTask = errors.New("系统任务只读")

// Register by stable key, preserving the task ID and run history across upgrades.
// Only server code can set a system key. User tasks may have the same display name.
func (s *Store) registerSystemTasks(ctx context.Context) error {
	if err := s.ensureColumn(ctx, "cron_tasks", "system_key", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `CREATE UNIQUE INDEX IF NOT EXISTS cron_system_key ON cron_tasks(system_key) WHERE system_key<>''`); err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, `INSERT INTO cron_tasks (system_key,name,schedule,kind,timeout_sec,enabled,created_at,updated_at)
		SELECT ?, '附件清理', '17 * * * *', 'internal', 120, 1, ?, ?
		WHERE NOT EXISTS (SELECT 1 FROM cron_tasks WHERE system_key=?)
		ON CONFLICT DO NOTHING`, AttachmentCleanupKey, now, now, AttachmentCleanupKey)
	return err
}

// CronTask represents a scheduled job executed under the regular MingYue user.
type CronTask struct {
	SystemKey      string `json:"system_key,omitempty"`
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Schedule       string `json:"schedule"`
	Kind           string `json:"kind"` // shell | webhook | internal
	Command        string `json:"command"`
	WorkDir        string `json:"work_dir"`
	WebhookURL     string `json:"webhook_url"`
	WebhookMethod  string `json:"webhook_method"`
	TimeoutSec     int    `json:"timeout_sec"`
	Enabled        bool   `json:"enabled"`
	LastStatus     string `json:"last_status"`
	LastRunAt      string `json:"last_run_at"`
	LastDurationMs int64  `json:"last_duration_ms"`
	NextRunAt      string `json:"next_run_at,omitempty"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

// CronTaskInput carries create/update fields for a scheduled task.
type CronTaskInput struct {
	Name          string `json:"name"`
	Schedule      string `json:"schedule"`
	Kind          string `json:"kind"` // shell | webhook
	Command       string `json:"command,omitempty"`
	WorkDir       string `json:"work_dir,omitempty"`
	WebhookURL    string `json:"webhook_url,omitempty"`
	WebhookMethod string `json:"webhook_method,omitempty"`
	TimeoutSec    int    `json:"timeout_sec,omitempty"`
	Enabled       bool   `json:"enabled"`
}

// CronRun stores one execution attempt of a CronTask.
type CronRun struct {
	ID         int64  `json:"id"`
	TaskID     int64  `json:"task_id"`
	Status     string `json:"status"` // success | failed
	ExitCode   int    `json:"exit_code"`
	Output     string `json:"output"`
	DurationMs int64  `json:"duration_ms"`
	StartedAt  string `json:"started_at"`
	FinishedAt string `json:"finished_at"`
}

func normalizeCronTaskInput(in CronTaskInput) (CronTaskInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Schedule = strings.TrimSpace(in.Schedule)
	in.Kind = strings.ToLower(strings.TrimSpace(in.Kind))
	in.Command = strings.TrimSpace(in.Command)
	in.WorkDir = strings.TrimSpace(in.WorkDir)
	in.WebhookURL = strings.TrimSpace(in.WebhookURL)
	in.WebhookMethod = strings.ToUpper(strings.TrimSpace(in.WebhookMethod))

	if in.Name == "" {
		return in, errors.New("任务名称不能为空")
	}
	if len(in.Name) > 80 {
		return in, errors.New("任务名称不能超过 80 个字符")
	}
	if in.Schedule == "" {
		return in, errors.New("Cron 表达式不能为空")
	}
	if in.Kind == "" {
		in.Kind = "shell"
	}
	switch in.Kind {
	case "shell":
		if in.Command == "" {
			return in, errors.New("Shell 命令不能为空")
		}
	case "webhook":
		if !strings.HasPrefix(in.WebhookURL, "http://") && !strings.HasPrefix(in.WebhookURL, "https://") {
			return in, errors.New("Webhook URL 必须以 http:// 或 https:// 开头")
		}
		if in.WebhookMethod == "" {
			in.WebhookMethod = "POST"
		}
		switch in.WebhookMethod {
		case "GET", "POST", "PUT", "DELETE", "PATCH":
		default:
			return in, errors.New("不支持的 Webhook HTTP 方法")
		}
	default:
		return in, errors.New("任务类型仅支持 shell 或 webhook")
	}

	if in.TimeoutSec <= 0 {
		in.TimeoutSec = 300
	}
	if in.TimeoutSec < 5 {
		in.TimeoutSec = 5
	}
	if in.TimeoutSec > 1800 {
		in.TimeoutSec = 1800
	}
	return in, nil
}

// ListCronTasks returns all scheduled tasks ordered by creation time.
func (s *Store) ListCronTasks(ctx context.Context) ([]CronTask, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, system_key, name, schedule, kind, command, work_dir, webhook_url, webhook_method, timeout_sec,
		        enabled, last_status, last_run_at, last_duration_ms, created_at, updated_at
		 FROM cron_tasks
		 ORDER BY id ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]CronTask, 0)
	for rows.Next() {
		var t CronTask
		var enabled int
		if err := rows.Scan(
			&t.ID, &t.SystemKey, &t.Name, &t.Schedule, &t.Kind, &t.Command, &t.WorkDir, &t.WebhookURL, &t.WebhookMethod,
			&t.TimeoutSec, &enabled, &t.LastStatus, &t.LastRunAt, &t.LastDurationMs, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		t.Enabled = enabled != 0
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

// GetCronTask fetches a single scheduled task by ID.
func (s *Store) GetCronTask(ctx context.Context, id int64) (*CronTask, error) {
	var t CronTask
	var enabled int
	err := s.db.QueryRowContext(ctx,
		`SELECT id, system_key, name, schedule, kind, command, work_dir, webhook_url, webhook_method, timeout_sec,
		        enabled, last_status, last_run_at, last_duration_ms, created_at, updated_at
		 FROM cron_tasks WHERE id = ?`,
		id,
	).Scan(
		&t.ID, &t.SystemKey, &t.Name, &t.Schedule, &t.Kind, &t.Command, &t.WorkDir, &t.WebhookURL, &t.WebhookMethod,
		&t.TimeoutSec, &enabled, &t.LastStatus, &t.LastRunAt, &t.LastDurationMs, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	t.Enabled = enabled != 0
	return &t, nil
}

// CreateCronTask persists a new scheduled task.
func (s *Store) CreateCronTask(ctx context.Context, raw CronTaskInput) (*CronTask, error) {
	in, err := normalizeCronTaskInput(raw)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	enabled := 0
	if in.Enabled {
		enabled = 1
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO cron_tasks (name, schedule, kind, command, work_dir, webhook_url, webhook_method, timeout_sec, enabled, last_status, last_run_at, last_duration_ms, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, '', '', 0, ?, ?)`,
		in.Name, in.Schedule, in.Kind, in.Command, in.WorkDir, in.WebhookURL, in.WebhookMethod, in.TimeoutSec, enabled, now, now,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return s.GetCronTask(ctx, id)
}

// UpdateCronTask modifies an existing scheduled task.
func (s *Store) UpdateCronTask(ctx context.Context, id int64, raw CronTaskInput) (*CronTask, error) {
	in, err := normalizeCronTaskInput(raw)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	enabled := 0
	if in.Enabled {
		enabled = 1
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE cron_tasks
		 SET name = ?, schedule = ?, kind = ?, command = ?, work_dir = ?, webhook_url = ?, webhook_method = ?,
		     timeout_sec = ?, enabled = ?, updated_at = ?
		 WHERE id = ? AND system_key = ''`,
		in.Name, in.Schedule, in.Kind, in.Command, in.WorkDir, in.WebhookURL, in.WebhookMethod, in.TimeoutSec, enabled, now, id,
	)
	if err != nil {
		return nil, err
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return nil, s.cronWriteError(ctx, id)
	}
	return s.GetCronTask(ctx, id)
}

// DeleteCronTask removes a scheduled task and cascades its run history.
func (s *Store) DeleteCronTask(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM cron_tasks WHERE id = ? AND system_key = ''`, id)
	if err != nil {
		return err
	}
	if aff, _ := res.RowsAffected(); aff == 0 {
		return s.cronWriteError(ctx, id)
	}
	return nil
}

func (s *Store) cronWriteError(ctx context.Context, id int64) error {
	t, err := s.GetCronTask(ctx, id)
	if err != nil {
		return err
	}
	if t.SystemKey != "" {
		return ErrSystemTask
	}
	return ErrNotFound
}

// MarkCronTaskRunning marks a task as currently running.
func (s *Store) MarkCronTaskRunning(ctx context.Context, taskID int64) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE cron_tasks SET last_status = 'running', updated_at = ? WHERE id = ?`,
		time.Now().UTC().Format(time.RFC3339), taskID,
	)
	return err
}

// RecordCronRun stores a completed task run, updates summary fields, and keeps latest 30 runs per task.
func (s *Store) RecordCronRun(ctx context.Context, run CronRun) (*CronRun, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO cron_runs (task_id, status, exit_code, output, duration_ms, started_at, finished_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		run.TaskID, run.Status, run.ExitCode, run.Output, run.DurationMs, run.StartedAt, run.FinishedAt,
	)
	if err != nil {
		return nil, err
	}
	run.ID, _ = res.LastInsertId()

	_, _ = s.db.ExecContext(ctx,
		`UPDATE cron_tasks
		 SET last_status = ?, last_run_at = ?, last_duration_ms = ?, updated_at = ?
		 WHERE id = ?`,
		run.Status, run.FinishedAt, run.DurationMs, time.Now().UTC().Format(time.RFC3339), run.TaskID,
	)

	// Retain at most 30 history entries per task to keep SQLite compact.
	_, _ = s.db.ExecContext(ctx,
		`DELETE FROM cron_runs
		 WHERE task_id = ? AND id NOT IN (
		     SELECT id FROM cron_runs WHERE task_id = ? ORDER BY id DESC LIMIT 30
		 )`,
		run.TaskID, run.TaskID,
	)
	return &run, nil
}

// ListCronRuns returns recent run history for a task (newest first).
func (s *Store) ListCronRuns(ctx context.Context, taskID int64, limit int) ([]CronRun, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, task_id, status, exit_code, output, duration_ms, started_at, finished_at
		 FROM cron_runs
		 WHERE task_id = ?
		 ORDER BY id DESC
		 LIMIT ?`,
		taskID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	runs := make([]CronRun, 0)
	for rows.Next() {
		var r CronRun
		if err := rows.Scan(&r.ID, &r.TaskID, &r.Status, &r.ExitCode, &r.Output, &r.DurationMs, &r.StartedAt, &r.FinishedAt); err != nil {
			return nil, err
		}
		runs = append(runs, r)
	}
	return runs, rows.Err()
}
