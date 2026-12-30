package store

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const AttachmentCleanupKey = "attachments.cleanup"

// The stable key is the only link between a persisted task and server code.
// Handlers receive no command, URL, or other arguments from the database.
var systemTasks = map[string]struct {
	name       string
	schedule   string
	timeoutSec int
	run        func(context.Context, *Store, time.Time) (string, error)
}{
	AttachmentCleanupKey: {
		name:       "附件清理",
		schedule:   "17 3 * * *",
		timeoutSec: 120,
		run:        runAttachmentCleanup,
	},
}

func runAttachmentCleanup(ctx context.Context, s *Store, started time.Time) (string, error) {
	result, err := s.CleanAttachments(ctx, started)
	output := fmt.Sprintf("expired_refs=%d removed_objects=%d freed_bytes=%d", result.Expired, result.Removed, result.Bytes)
	if err != nil {
		output += " (cleanup incomplete, retry next run)"
	}
	return output, err
}

// RunnableSystemTask validates both manual and scheduled requests against
// server registrations. No command or parameter can be supplied by the caller.
func (t CronTask) RunnableSystemTask() bool {
	_, registered := systemTasks[t.SystemKey]
	return registered && t.Kind == "internal" && t.Enabled &&
		t.Command == "" && t.WorkDir == "" && t.WebhookURL == ""
}

// RunSystemTask dispatches only registered internal jobs. Unknown or malformed
// jobs must fail without falling back to a user command or webhook.
func (s *Store) RunSystemTask(ctx context.Context, task CronTask, started time.Time) (string, error) {
	if !task.RunnableSystemTask() {
		return "", errors.New("无效的系统任务")
	}
	return systemTasks[task.SystemKey].run(ctx, s, started)
}

func (s *Store) registerSystemTasks(ctx context.Context) error {
	if err := s.ensureColumn(ctx, "cron_tasks", "system_key", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `CREATE UNIQUE INDEX IF NOT EXISTS cron_system_key ON cron_tasks(system_key) WHERE system_key<>''`); err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for key, def := range systemTasks {
		if key == "" || def.name == "" || def.schedule == "" || def.timeoutSec <= 0 || def.run == nil {
			return fmt.Errorf("无效的系统任务定义 %q", key)
		}
		// Skip unchanged rows. Reconcile upgraded definitions in place to keep
		// the task ID, creation time, latest status and all linked run history.
		_, err := s.db.ExecContext(ctx, `INSERT INTO cron_tasks
			(system_key,name,schedule,kind,timeout_sec,enabled,created_at,updated_at)
			SELECT ?, ?, ?, 'internal', ?, 1, ?, ?
			WHERE NOT EXISTS (
				SELECT 1 FROM cron_tasks WHERE system_key=? AND name=? AND schedule=? AND timeout_sec=?
				AND kind='internal' AND enabled=1 AND command='' AND work_dir='' AND webhook_url='' AND webhook_method='POST'
			)
			ON CONFLICT(system_key) WHERE system_key<>'' DO UPDATE SET
				name=excluded.name, schedule=excluded.schedule, timeout_sec=excluded.timeout_sec,
				kind=excluded.kind, enabled=excluded.enabled, command='', work_dir='', webhook_url='',
				webhook_method=excluded.webhook_method, updated_at=excluded.updated_at`,
			key, def.name, def.schedule, def.timeoutSec, now, now,
			key, def.name, def.schedule, def.timeoutSec)
		if err != nil {
			return fmt.Errorf("登记系统任务 %q: %w", key, err)
		}
	}
	return nil
}
