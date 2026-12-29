package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// AgentQueueInfo identifies a pending dispatch, not just its task. A stale
// cancel or resume must never affect a later dispatch of the same task.
type AgentQueueInfo struct {
	EntryID         int64  `json:"entry_id"`
	Position        int    `json:"position"`
	PreviousTaskID  int64  `json:"previous_task_id,omitempty"`
	PreviousSeqNo   int64  `json:"previous_seq_no,omitempty"`
	PreviousProject string `json:"previous_project,omitempty"`
	PauseReason     string `json:"pause_reason,omitempty"`
}

type AgentDispatch struct {
	EntryID, TaskID, TriggerEntryID, ProfileID int64
	WorkDir, CLIType, PauseReason              string
}

// Compute positions across projects, even when the caller only requested one.
// Position counts pending turns; the first can be behind a running task.
func (s *Store) fillAgentQueues(ctx context.Context, tasks map[int64]*AgentTask) error {
	rows, err := s.db.QueryContext(ctx, `SELECT d.work_dir,d.entry_id,d.pause_reason,t.id,t.seq_no,p.name,t.status
		FROM agent_dispatches d JOIN agent_tasks t ON t.id=d.task_id
		JOIN agent_projects p ON p.id=t.project_id ORDER BY d.work_dir,d.entry_id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var lastDir, prevProject string
	var prevID, prevSeq int64
	position := 0
	for rows.Next() {
		var dir, reason, project, status string
		var taskID, entryID, seq int64
		if err := rows.Scan(&dir, &entryID, &reason, &taskID, &seq, &project, &status); err != nil {
			return err
		}
		if dir != lastDir {
			lastDir, prevID, prevSeq, prevProject, position = dir, 0, 0, "", 0
		}
		if status == AgentTaskStatusQueued {
			position++
			if t := tasks[taskID]; t != nil {
				t.Queue = &AgentQueueInfo{EntryID: entryID, Position: position, PreviousTaskID: prevID, PreviousSeqNo: prevSeq, PreviousProject: prevProject, PauseReason: reason}
			}
		}
		prevID, prevSeq, prevProject = taskID, seq, project
	}
	return rows.Err()
}

// EnqueueAgentRun persists the pending reply and the task state together. The
// reply ID is also the FIFO sequence and freezes the prompt history cutoff.
func (s *Store) EnqueueAgentRun(ctx context.Context, task *AgentTask, profile *AgentProfile, dir, mode string, triggerID int64) (*AgentTaskEntry, error) {
	mode, err := normalizeApprovalMode(mode, task.ApprovalMode)
	if err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.ExecContext(ctx, `INSERT INTO agent_task_entries(task_id,kind,author,mentioned_agent,run_status,created_at,updated_at)
		VALUES(?,?,?,?,?,?,?)`, task.ID, AgentEntryKindAgentReply, profile.Slug, profile.Slug, AgentRunStatusQueued, now, now)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	res, err = tx.ExecContext(ctx, `INSERT INTO agent_dispatches(entry_id,task_id,work_dir,profile_id,cli_type,trigger_entry_id,previous_status,previous_agent,previous_mode)
		SELECT ?,id,?,?,?,?,status,active_agent,approval_mode FROM agent_tasks WHERE id=? AND status IN ('open','in_review')`, id, dir, profile.ID, profile.CLIType, triggerID, task.ID)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return nil, errors.New("任务已关闭、正在执行或已排队")
	}
	if _, err = tx.ExecContext(ctx, `UPDATE agent_tasks SET status='queued',active_agent=?,approval_mode=?,updated_at=? WHERE id=?`, profile.Slug, mode, now, task.ID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &AgentTaskEntry{ID: id, TaskID: task.ID, Kind: AgentEntryKindAgentReply, Author: profile.Slug, MentionedAgent: profile.Slug, RunStatus: AgentRunStatusQueued, SummaryJSON: "{}", CreatedAt: now, UpdatedAt: now}, nil
}

func (s *Store) FirstAgentDispatch(ctx context.Context, dir string) (*AgentDispatch, error) {
	var d AgentDispatch
	err := s.db.QueryRowContext(ctx, `SELECT entry_id,task_id,trigger_entry_id,profile_id,work_dir,cli_type,pause_reason FROM agent_dispatches
		WHERE work_dir=? ORDER BY entry_id LIMIT 1`, dir).Scan(&d.EntryID, &d.TaskID, &d.TriggerEntryID, &d.ProfileID, &d.WorkDir, &d.CLIType, &d.PauseReason)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// Starting a turn must claim the exact queued reply, and only at the head.
func (s *Store) StartQueuedAgentRun(ctx context.Context, d *AgentDispatch, logPath string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.ExecContext(ctx, `UPDATE agent_task_entries SET run_status='running',log_path=?,updated_at=?
		WHERE id=? AND task_id=? AND run_status='queued'
		AND id=(SELECT entry_id FROM agent_dispatches WHERE work_dir=? ORDER BY entry_id LIMIT 1)`, logPath, now, d.EntryID, d.TaskID, d.WorkDir)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errors.New("排队状态已变化")
	}
	res, err = tx.ExecContext(ctx, `UPDATE agent_tasks SET status='running',updated_at=? WHERE id=? AND status='queued'`, now, d.TaskID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errors.New("任务已不在队列中")
	}
	if _, err = tx.ExecContext(ctx, `UPDATE agent_dispatches SET pause_reason='' WHERE entry_id=?`, d.EntryID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) PauseAgentDispatch(ctx context.Context, entryID int64, reason string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE agent_dispatches SET pause_reason=? WHERE entry_id=? AND
		EXISTS (SELECT 1 FROM agent_task_entries WHERE id=? AND run_status='queued')`, reason, entryID, entryID)
	return err
}

// CancelQueuedAgentRun removes only the empty placeholder. The original
// requirement, comments and attachments remain available for reassignment.
func (s *Store) CancelQueuedAgentRun(ctx context.Context, taskID, entryID int64) (string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var dir, st, agent, mode string
	err = tx.QueryRowContext(ctx, `SELECT d.work_dir,d.previous_status,d.previous_agent,d.previous_mode FROM agent_dispatches d
		JOIN agent_task_entries e ON e.id=d.entry_id WHERE d.task_id=? AND d.entry_id=? AND e.run_status='queued'`, taskID, entryID).Scan(&dir, &st, &agent, &mode)
	if errors.Is(err, sql.ErrNoRows) {
		return "", errors.New("任务已不在队列中，请刷新")
	}
	if err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM agent_task_entries WHERE id=?`, entryID); err != nil {
		return "", err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE agent_tasks SET status=?,active_agent=?,approval_mode=?,updated_at=? WHERE id=?`, st, agent, mode, time.Now().UTC().Format(time.RFC3339), taskID); err != nil {
		return "", err
	}
	return dir, tx.Commit()
}

func (s *Store) QueuedAgentDirectory(ctx context.Context, entryID int64) (string, error) {
	var dir string
	err := s.db.QueryRowContext(ctx, `SELECT work_dir FROM agent_dispatches WHERE entry_id=?`, entryID).Scan(&dir)
	return dir, err
}
