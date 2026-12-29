package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	AgentApprovalModeApproval   = "approval"
	AgentApprovalModeUnattended = "unattended"

	AgentTaskStatusOpen            = "open"
	AgentTaskStatusQueued          = "queued"
	AgentTaskStatusRunning         = "running"
	AgentTaskStatusWaitingApproval = "waiting_approval"
	AgentTaskStatusInReview        = "in_review"
	AgentTaskStatusClosed          = "closed"

	AgentEntryKindUserComment = "user_comment"
	AgentEntryKindAgentReply  = "agent_reply"
	AgentEntryKindSystemEvent = "system_event"

	AgentRunStatusQueued          = "queued"
	AgentRunStatusRunning         = "running"
	AgentRunStatusWaitingApproval = "waiting_approval"
	AgentRunStatusCompleted       = "completed"
	AgentRunStatusFailed          = "failed"
	AgentRunStatusCancelled       = "cancelled"
	AgentRunStatusInterrupted     = "interrupted"
)

// AgentProject binds a host working directory to an AI Agent task workspace.
type AgentProject struct {
	ID                  int64  `json:"id"`
	Name                string `json:"name"`
	Description         string `json:"description"`
	WorkDir             string `json:"work_dir"`
	DefaultAgent        string `json:"default_agent"`
	DefaultApprovalMode string `json:"default_approval_mode"`
	Archived            bool   `json:"archived"`
	OpenTaskCount       int    `json:"open_task_count"`
	RunningTaskCount    int    `json:"running_task_count"`
	CreatedAt           string `json:"created_at"`
	UpdatedAt           string `json:"updated_at"`
}

// AgentProjectInput carries create/update fields for an AgentProject.
type AgentProjectInput struct {
	Name                string `json:"name"`
	Description         string `json:"description,omitempty"`
	WorkDir             string `json:"work_dir"`
	DefaultAgent        string `json:"default_agent,omitempty"`
	DefaultApprovalMode string `json:"default_approval_mode,omitempty"`
}

// AgentTask represents an asynchronous requirement-driven task thread inside a project.
type AgentTask struct {
	Queue        *AgentQueueInfo `json:"queue,omitempty"`
	ID           int64           `json:"id"`
	ProjectID    int64           `json:"project_id"`
	ProjectName  string          `json:"project_name,omitempty"`
	WorkDir      string          `json:"work_dir,omitempty"`
	SeqNo        int64           `json:"seq_no"`
	Title        string          `json:"title"`
	Body         string          `json:"body"`
	Status       string          `json:"status"`
	ApprovalMode string          `json:"approval_mode"`
	ActiveAgent  string          `json:"active_agent"`
	EntryCount   int             `json:"entry_count"`
	CreatedAt    string          `json:"created_at"`
	UpdatedAt    string          `json:"updated_at"`
	ClosedAt     string          `json:"closed_at,omitempty"`
}

// AgentTaskInput carries creation fields for an AgentTask.
type AgentTaskInput struct {
	ProjectID    int64  `json:"project_id"`
	Title        string `json:"title"`
	Body         string `json:"body"`
	ApprovalMode string `json:"approval_mode,omitempty"`
	ActiveAgent  string `json:"active_agent,omitempty"`
}

// AgentTaskFilter filters tasks across projects or within one project.
type AgentTaskFilter struct {
	ProjectID int64
	Status    string // "" (all) | open_group (non-closed) | open | queued | running | waiting_approval | in_review | closed
	InboxOnly bool   // true -> queued, running, waiting_approval, in_review
}

// AgentTaskEntry represents one timeline floor inside a task (user comment, agent reply, or system event).
type AgentTaskEntry struct {
	ID             int64  `json:"id"`
	TaskID         int64  `json:"task_id"`
	Kind           string `json:"kind"`
	Author         string `json:"author"`
	MentionedAgent string `json:"mentioned_agent,omitempty"`
	Content        string `json:"content"`
	RunStatus      string `json:"run_status,omitempty"`
	SummaryJSON    string `json:"summary_json"`
	LogPath        string `json:"log_path,omitempty"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

// AgentTaskEntryInput creates a new timeline entry.
type AgentTaskEntryInput struct {
	TaskID         int64
	Kind           string
	Author         string
	MentionedAgent string
	Content        string
	RunStatus      string
	SummaryJSON    string
	LogPath        string
}

// AgentTaskSession maps (task_id, agent_id) to an external CLI thread/session ID for incremental resume.
type AgentTaskSession struct {
	ID                int64  `json:"id"`
	TaskID            int64  `json:"task_id"`
	AgentID           string `json:"agent_id"`
	ExternalSessionID string `json:"external_session_id"`
	LastSyncedEntryID int64  `json:"last_synced_entry_id"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
}

// AgentSummary holds lightweight counters for the inbox and portal widget.
type AgentSummary struct {
	QueuedCount          int `json:"queued_count"`
	ProjectCount         int `json:"project_count"`
	OpenCount            int `json:"open_count"`
	RunningCount         int `json:"running_count"`
	WaitingApprovalCount int `json:"waiting_approval_count"`
	InReviewCount        int `json:"in_review_count"`
	ClosedCount          int `json:"closed_count"`
}

// AgentSettings stores host-level agent CLI binary overrides and PATH extensions.
type AgentSettings struct {
	CodexBin            string            `json:"codex_bin"`
	AntigravityBin      string            `json:"antigravity_bin"`
	CopilotBin          string            `json:"copilot_bin"`
	ExtraPaths          []string          `json:"extra_paths"`
	DefaultProjectsDir  string            `json:"default_projects_dir"`
	DefaultApprovalMode string            `json:"default_approval_mode"`
	CustomEnv           map[string]string `json:"custom_env,omitempty"`
}

// AgentProfile represents a user-configured named AI Agent backed by a host CLI engine.
type AgentProfile struct {
	ID              int64  `json:"id"`
	Slug            string `json:"slug"`
	Name            string `json:"name"`
	CLIType         string `json:"cli_type"`         // codex | antigravity | copilot
	Model           string `json:"model"`            // empty -> CLI default
	ReasoningEffort string `json:"reasoning_effort"` // "" | low | medium | high | xhigh
	SystemPrompt    string `json:"system_prompt"`
	IsDefault       bool   `json:"is_default"`
	Enabled         bool   `json:"enabled"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

// AgentProfileInput carries create/update fields for an AgentProfile.
type AgentProfileInput struct {
	Slug            string `json:"slug"`
	Name            string `json:"name"`
	CLIType         string `json:"cli_type"`
	Model           string `json:"model,omitempty"`
	ReasoningEffort string `json:"reasoning_effort,omitempty"`
	SystemPrompt    string `json:"system_prompt,omitempty"`
	Enabled         *bool  `json:"enabled,omitempty"`
}

// AgentAttachment stores metadata for an image or file attached to a task or timeline comment.
type AgentAttachment struct {
	ID          int64  `json:"id"`
	TaskID      int64  `json:"task_id"`
	EntryID     int64  `json:"entry_id"` // 0 means attached to task floor #1
	Filename    string `json:"filename"`
	MimeType    string `json:"mime_type"`
	SizeBytes   int64  `json:"size_bytes"`
	StoragePath string `json:"-"`
	IsImage     bool   `json:"is_image"`
	URL         string `json:"url"`
	CreatedAt   string `json:"created_at"`
}

const agentSettingsKey = "agents.config"

func normalizeApprovalMode(raw string, fallback string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(raw))
	if v == "" {
		v = fallback
	}
	switch v {
	case AgentApprovalModeApproval, AgentApprovalModeUnattended:
		return v, nil
	default:
		return "", errors.New("审批模式仅支持 approval 或 unattended")
	}
}

func normalizeAgentID(raw string, fallback string) string {
	v := strings.ToLower(strings.TrimSpace(raw))
	if v == "" {
		return fallback
	}
	return v
}

func normalizeAgentProjectInput(in AgentProjectInput) (AgentProjectInput, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	in.WorkDir = strings.TrimSpace(in.WorkDir)
	in.DefaultAgent = normalizeAgentID(in.DefaultAgent, "codex")

	if in.Name == "" {
		return in, errors.New("项目名称不能为空")
	}
	if len([]rune(in.Name)) > 80 {
		return in, errors.New("项目名称不能超过 80 个字符")
	}
	if in.WorkDir == "" {
		return in, errors.New("项目工作目录不能为空")
	}
	in.WorkDir = filepath.Clean(in.WorkDir)
	mode, err := normalizeApprovalMode(in.DefaultApprovalMode, AgentApprovalModeApproval)
	if err != nil {
		return in, err
	}
	in.DefaultApprovalMode = mode
	return in, nil
}

func defaultAgentProjectsDir() string {
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		return filepath.Join(home, "projects")
	}
	return ""
}

func expandHomePath(raw string) string {
	p := strings.TrimSpace(raw)
	if p == "" {
		return ""
	}
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			if p == "~" {
				p = home
			} else {
				p = filepath.Join(home, p[2:])
			}
		}
	}
	return filepath.Clean(p)
}

// GetAgentSettings reads saved CLI path overrides and default settings.
func (s *Store) GetAgentSettings(ctx context.Context) (AgentSettings, error) {
	defDir := defaultAgentProjectsDir()
	def := AgentSettings{
		ExtraPaths:          []string{},
		DefaultProjectsDir:  defDir,
		DefaultApprovalMode: AgentApprovalModeApproval,
		CustomEnv:           map[string]string{},
	}
	var raw string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, agentSettingsKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return def, nil
	}
	if err != nil {
		return def, err
	}
	var cfg AgentSettings
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return def, nil
	}
	if cfg.ExtraPaths == nil {
		cfg.ExtraPaths = []string{}
	}
	if cfg.CustomEnv == nil {
		cfg.CustomEnv = map[string]string{}
	}
	if strings.TrimSpace(cfg.DefaultProjectsDir) == "" {
		cfg.DefaultProjectsDir = defDir
	}
	if mode, err := normalizeApprovalMode(cfg.DefaultApprovalMode, AgentApprovalModeApproval); err == nil {
		cfg.DefaultApprovalMode = mode
	} else {
		cfg.DefaultApprovalMode = AgentApprovalModeApproval
	}
	return cfg, nil
}

// SaveAgentSettings validates and persists agent CLI settings.
func (s *Store) SaveAgentSettings(ctx context.Context, cfg AgentSettings) (AgentSettings, error) {
	cfg.CodexBin = strings.TrimSpace(cfg.CodexBin)
	cfg.AntigravityBin = strings.TrimSpace(cfg.AntigravityBin)
	cfg.CopilotBin = strings.TrimSpace(cfg.CopilotBin)
	cfg.DefaultProjectsDir = expandHomePath(cfg.DefaultProjectsDir)
	mode, err := normalizeApprovalMode(cfg.DefaultApprovalMode, AgentApprovalModeApproval)
	if err != nil {
		return cfg, err
	}
	cfg.DefaultApprovalMode = mode

	cleanPaths := make([]string, 0, len(cfg.ExtraPaths))
	seen := make(map[string]bool)
	for _, p := range cfg.ExtraPaths {
		p = strings.TrimSpace(p)
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		cleanPaths = append(cleanPaths, p)
	}
	cfg.ExtraPaths = cleanPaths

	// Nil means the caller did not edit the environment. An explicit
	// empty object clears it.
	if cfg.CustomEnv == nil {
		current, err := s.GetAgentSettings(ctx)
		if err != nil {
			return cfg, err
		}
		cfg.CustomEnv = current.CustomEnv
	}
	cleanEnv := make(map[string]string)
	for k, v := range cfg.CustomEnv {
		k = strings.TrimSpace(k)
		if k != "" {
			cleanEnv[k] = v
		}
	}
	cfg.CustomEnv = cleanEnv

	raw, err := json.Marshal(cfg)
	if err != nil {
		return cfg, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		agentSettingsKey, string(raw), now,
	)
	return cfg, err
}

// ListAgentProjects returns all projects along with live task counters.
func (s *Store) ListAgentProjects(ctx context.Context) ([]AgentProject, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT p.id, p.name, p.description, p.work_dir, p.default_agent, p.default_approval_mode, p.archived,
		        COALESCE(SUM(CASE WHEN t.status != 'closed' THEN 1 ELSE 0 END), 0) AS open_cnt,
		        COALESCE(SUM(CASE WHEN t.status IN ('running', 'waiting_approval') THEN 1 ELSE 0 END), 0) AS running_cnt,
		        p.created_at, p.updated_at
		 FROM agent_projects p
		 LEFT JOIN agent_tasks t ON t.project_id = p.id
		 GROUP BY p.id
		 ORDER BY p.archived ASC, p.id ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]AgentProject, 0)
	for rows.Next() {
		var p AgentProject
		var archived int
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.WorkDir, &p.DefaultAgent, &p.DefaultApprovalMode, &archived,
			&p.OpenTaskCount, &p.RunningTaskCount, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		p.Archived = archived != 0
		out = append(out, p)
	}
	return out, rows.Err()
}

// GetAgentProject loads a single project by ID.
func (s *Store) GetAgentProject(ctx context.Context, id int64) (*AgentProject, error) {
	var p AgentProject
	var archived int
	err := s.db.QueryRowContext(ctx,
		`SELECT p.id, p.name, p.description, p.work_dir, p.default_agent, p.default_approval_mode, p.archived,
		        COALESCE(SUM(CASE WHEN t.status != 'closed' THEN 1 ELSE 0 END), 0) AS open_cnt,
		        COALESCE(SUM(CASE WHEN t.status IN ('running', 'waiting_approval') THEN 1 ELSE 0 END), 0) AS running_cnt,
		        p.created_at, p.updated_at
		 FROM agent_projects p
		 LEFT JOIN agent_tasks t ON t.project_id = p.id
		 WHERE p.id = ?
		 GROUP BY p.id`,
		id,
	).Scan(
		&p.ID, &p.Name, &p.Description, &p.WorkDir, &p.DefaultAgent, &p.DefaultApprovalMode, &archived,
		&p.OpenTaskCount, &p.RunningTaskCount, &p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	p.Archived = archived != 0
	return &p, nil
}

// CreateAgentProject creates a new workspace project bound to a host directory.
func (s *Store) CreateAgentProject(ctx context.Context, in AgentProjectInput) (*AgentProject, error) {
	norm, err := normalizeAgentProjectInput(in)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO agent_projects (name, description, work_dir, default_agent, default_approval_mode, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		norm.Name, norm.Description, norm.WorkDir, norm.DefaultAgent, norm.DefaultApprovalMode, now, now,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, errors.New("该工作目录已绑定到其他项目")
		}
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetAgentProject(ctx, id)
}

// UpdateAgentProject modifies project metadata and defaults.
func (s *Store) UpdateAgentProject(ctx context.Context, id int64, in AgentProjectInput) (*AgentProject, error) {
	norm, err := normalizeAgentProjectInput(in)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`UPDATE agent_projects
		 SET name = ?, description = ?, work_dir = ?, default_agent = ?, default_approval_mode = ?, updated_at = ?
		 WHERE id = ?`,
		norm.Name, norm.Description, norm.WorkDir, norm.DefaultAgent, norm.DefaultApprovalMode, now, id,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, errors.New("该工作目录已绑定到其他项目")
		}
		return nil, err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, ErrNotFound
	}
	return s.GetAgentProject(ctx, id)
}

// SetAgentProjectArchived toggles whether a project is archived/collapsed in the sidebar.
func (s *Store) SetAgentProjectArchived(ctx context.Context, id int64, archived bool) (*AgentProject, error) {
	val := 0
	if archived {
		val = 1
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`UPDATE agent_projects SET archived = ?, updated_at = ? WHERE id = ?`,
		val, now, id,
	)
	if err != nil {
		return nil, err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return nil, ErrNotFound
	}
	return s.GetAgentProject(ctx, id)
}

// DeleteAgentProject deletes a project and cascades to all its tasks and entries.
func (s *Store) DeleteAgentProject(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM agent_projects WHERE id = ?`, id)
	if err != nil {
		return err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return ErrNotFound
	}
	return nil
}

// CreateAgentTask creates a task inside a project with an atomic project-scoped seq_no.
func (s *Store) CreateAgentTask(ctx context.Context, in AgentTaskInput) (*AgentTask, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Body = strings.TrimSpace(in.Body)
	if in.ProjectID <= 0 {
		return nil, errors.New("必须指定所属项目")
	}
	if in.Title == "" {
		return nil, errors.New("任务标题不能为空")
	}
	if len([]rune(in.Title)) > 160 {
		return nil, errors.New("任务标题不能超过 160 个字符")
	}

	proj, err := s.GetAgentProject(ctx, in.ProjectID)
	if err != nil {
		return nil, err
	}

	mode := strings.TrimSpace(in.ApprovalMode)
	if mode != "" {
		mode, err = normalizeApprovalMode(mode, proj.DefaultApprovalMode)
		if err != nil {
			return nil, err
		}
	} else {
		mode = proj.DefaultApprovalMode
	}

	// Only record active_agent when explicitly specified; draft tasks stay blank until dispatched.
	activeAgent := normalizeAgentID(in.ActiveAgent, "")

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var nextSeq int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(seq_no), 0) + 1 FROM agent_tasks WHERE project_id = ?`, in.ProjectID).Scan(&nextSeq); err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.ExecContext(ctx,
		`INSERT INTO agent_tasks (project_id, seq_no, title, body, status, approval_mode, active_agent, created_at, updated_at, closed_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, '')`,
		in.ProjectID, nextSeq, in.Title, in.Body, AgentTaskStatusOpen, mode, activeAgent, now, now,
	)
	if err != nil {
		return nil, err
	}
	taskID, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetAgentTask(ctx, taskID)
}

// GetAgentTask returns a task with project metadata and entry count.
func (s *Store) GetAgentTask(ctx context.Context, id int64) (*AgentTask, error) {
	var t AgentTask
	err := s.db.QueryRowContext(ctx,
		`SELECT t.id, t.project_id, p.name, p.work_dir, t.seq_no, t.title, t.body, t.status,
		        t.approval_mode, t.active_agent,
		        (SELECT COUNT(1) FROM agent_task_entries e WHERE e.task_id = t.id) AS entry_cnt,
		        t.created_at, t.updated_at, t.closed_at
		 FROM agent_tasks t
		 JOIN agent_projects p ON p.id = t.project_id
		 WHERE t.id = ?`,
		id,
	).Scan(
		&t.ID, &t.ProjectID, &t.ProjectName, &t.WorkDir, &t.SeqNo, &t.Title, &t.Body, &t.Status,
		&t.ApprovalMode, &t.ActiveAgent, &t.EntryCount, &t.CreatedAt, &t.UpdatedAt, &t.ClosedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if t.Status == AgentTaskStatusQueued {
		if err := s.fillAgentQueues(ctx, map[int64]*AgentTask{t.ID: &t}); err != nil {
			return nil, err
		}
	}
	return &t, nil
}

// ListAgentTasks queries tasks ordered by most recently updated.
func (s *Store) ListAgentTasks(ctx context.Context, filter AgentTaskFilter) ([]AgentTask, error) {
	where := make([]string, 0, 3)
	args := make([]any, 0, 3)

	if filter.ProjectID > 0 {
		where = append(where, "t.project_id = ?")
		args = append(args, filter.ProjectID)
	}
	if filter.InboxOnly {
		where = append(where, "t.status IN ('queued', 'running', 'waiting_approval', 'in_review')")
	} else if st := strings.ToLower(strings.TrimSpace(filter.Status)); st != "" {
		switch st {
		case "open_group", "active":
			where = append(where, "t.status != 'closed'")
		case AgentTaskStatusOpen, AgentTaskStatusQueued, AgentTaskStatusRunning, AgentTaskStatusWaitingApproval, AgentTaskStatusInReview, AgentTaskStatusClosed:
			where = append(where, "t.status = ?")
			args = append(args, st)
		}
	}

	q := `SELECT t.id, t.project_id, p.name, p.work_dir, t.seq_no, t.title, t.body, t.status,
	             t.approval_mode, t.active_agent,
	             (SELECT COUNT(1) FROM agent_task_entries e WHERE e.task_id = t.id) AS entry_cnt,
	             t.created_at, t.updated_at, t.closed_at
	      FROM agent_tasks t
	      JOIN agent_projects p ON p.id = t.project_id`
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	q += " ORDER BY CASE t.status WHEN 'waiting_approval' THEN 0 WHEN 'running' THEN 1 WHEN 'queued' THEN 2 WHEN 'in_review' THEN 3 WHEN 'open' THEN 4 ELSE 5 END, CASE WHEN t.status='queued' THEN (SELECT entry_id FROM agent_dispatches WHERE task_id=t.id) END, t.updated_at DESC, t.id DESC"

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]AgentTask, 0)
	for rows.Next() {
		var t AgentTask
		if err := rows.Scan(
			&t.ID, &t.ProjectID, &t.ProjectName, &t.WorkDir, &t.SeqNo, &t.Title, &t.Body, &t.Status,
			&t.ApprovalMode, &t.ActiveAgent, &t.EntryCount, &t.CreatedAt, &t.UpdatedAt, &t.ClosedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	queued := make(map[int64]*AgentTask)
	for i := range out {
		if out[i].Status == AgentTaskStatusQueued {
			queued[out[i].ID] = &out[i]
		}
	}
	if len(queued) > 0 {
		if err := s.fillAgentQueues(ctx, queued); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// UpdateAgentTask modifies a task's title, body, and optional approval_mode (used for editing drafts/requirements).
func (s *Store) UpdateAgentTask(ctx context.Context, id int64, title, body, approvalMode string) (*AgentTask, error) {
	existing, err := s.GetAgentTask(ctx, id)
	if err != nil {
		return nil, err
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, errors.New("任务标题不能为空")
	}
	if len([]rune(title)) > 160 {
		return nil, errors.New("任务标题不能超过 160 个字符")
	}
	body = strings.TrimSpace(body)
	nextMode := existing.ApprovalMode
	if strings.TrimSpace(approvalMode) != "" {
		m, err := normalizeApprovalMode(approvalMode, existing.ApprovalMode)
		if err != nil {
			return nil, err
		}
		nextMode = m
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`UPDATE agent_tasks SET title = ?, body = ?, approval_mode = ?, updated_at = ? WHERE id = ? AND status != 'queued'`,
		title, body, nextMode, now, id,
	)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return nil, errors.New("请先取消排队再编辑任务")
	}
	return s.GetAgentTask(ctx, id)
}

// UpdateAgentTaskStatus updates task status (and optional active_agent / approval_mode) atomically.
func (s *Store) UpdateAgentTaskStatus(ctx context.Context, id int64, status string, activeAgent string, approvalMode string) (*AgentTask, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	switch status {
	case AgentTaskStatusOpen, AgentTaskStatusRunning, AgentTaskStatusWaitingApproval, AgentTaskStatusInReview, AgentTaskStatusClosed:
	default:
		return nil, errors.New("无效的任务状态")
	}

	existing, err := s.GetAgentTask(ctx, id)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	closedAt := existing.ClosedAt
	if status == AgentTaskStatusClosed {
		if closedAt == "" {
			closedAt = now
		}
	} else {
		closedAt = ""
	}

	nextAgent := existing.ActiveAgent
	if strings.TrimSpace(activeAgent) != "" {
		nextAgent = normalizeAgentID(activeAgent, existing.ActiveAgent)
	}
	nextMode := existing.ApprovalMode
	if strings.TrimSpace(approvalMode) != "" {
		m, err := normalizeApprovalMode(approvalMode, existing.ApprovalMode)
		if err != nil {
			return nil, err
		}
		nextMode = m
	}

	_, err = s.db.ExecContext(ctx,
		`UPDATE agent_tasks SET status = ?, active_agent = ?, approval_mode = ?, closed_at = ?, updated_at = ? WHERE id = ?`,
		status, nextAgent, nextMode, closedAt, now, id,
	)
	if err != nil {
		return nil, err
	}
	return s.GetAgentTask(ctx, id)
}

// DeleteAgentTask deletes a task and all its timeline entries and sessions.
func (s *Store) DeleteAgentTask(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM agent_tasks WHERE id = ?`, id)
	if err != nil {
		return err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return ErrNotFound
	}
	return nil
}

// GetAgentSummary aggregates global task counts for the portal widget and sidebar badges.
func (s *Store) GetAgentSummary(ctx context.Context) (AgentSummary, error) {
	var sum AgentSummary
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM agent_projects`).Scan(&sum.ProjectCount); err != nil {
		return sum, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT status, COUNT(1) FROM agent_tasks GROUP BY status`)
	if err != nil {
		return sum, err
	}
	defer rows.Close()
	for rows.Next() {
		var st string
		var cnt int
		if err := rows.Scan(&st, &cnt); err != nil {
			return sum, err
		}
		switch st {
		case AgentTaskStatusOpen:
			sum.OpenCount = cnt
		case AgentTaskStatusQueued:
			sum.QueuedCount = cnt
		case AgentTaskStatusRunning:
			sum.RunningCount = cnt
		case AgentTaskStatusWaitingApproval:
			sum.WaitingApprovalCount = cnt
		case AgentTaskStatusInReview:
			sum.InReviewCount = cnt
		case AgentTaskStatusClosed:
			sum.ClosedCount = cnt
		}
	}
	return sum, rows.Err()
}

// CreateAgentTaskEntry appends a new timeline floor to a task and bumps task.updated_at.
func (s *Store) CreateAgentTaskEntry(ctx context.Context, in AgentTaskEntryInput) (*AgentTaskEntry, error) {
	if in.TaskID <= 0 {
		return nil, errors.New("task_id 不能为空")
	}
	if strings.TrimSpace(in.SummaryJSON) == "" {
		in.SummaryJSON = "{}"
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO agent_task_entries (task_id, kind, author, mentioned_agent, content, run_status, summary_json, log_path, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.TaskID, in.Kind, in.Author, in.MentionedAgent, in.Content, in.RunStatus, in.SummaryJSON, in.LogPath, now, now,
	)
	if err != nil {
		return nil, err
	}
	_, _ = s.db.ExecContext(ctx, `UPDATE agent_tasks SET updated_at = ? WHERE id = ?`, now, in.TaskID)

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetAgentTaskEntry(ctx, id)
}

// GetAgentTaskEntry returns a single timeline floor by ID.
func (s *Store) GetAgentTaskEntry(ctx context.Context, id int64) (*AgentTaskEntry, error) {
	var e AgentTaskEntry
	err := s.db.QueryRowContext(ctx,
		`SELECT id, task_id, kind, author, mentioned_agent, content, run_status, summary_json, log_path, created_at, updated_at
		 FROM agent_task_entries WHERE id = ?`,
		id,
	).Scan(
		&e.ID, &e.TaskID, &e.Kind, &e.Author, &e.MentionedAgent, &e.Content,
		&e.RunStatus, &e.SummaryJSON, &e.LogPath, &e.CreatedAt, &e.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// ListAgentTaskEntries lists all timeline floors of a task in chronological order.
func (s *Store) ListAgentTaskEntries(ctx context.Context, taskID int64) ([]AgentTaskEntry, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, task_id, kind, author, mentioned_agent, content, run_status, summary_json, log_path, created_at, updated_at
		 FROM agent_task_entries WHERE task_id = ? ORDER BY id ASC`,
		taskID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]AgentTaskEntry, 0)
	for rows.Next() {
		var e AgentTaskEntry
		if err := rows.Scan(
			&e.ID, &e.TaskID, &e.Kind, &e.Author, &e.MentionedAgent, &e.Content,
			&e.RunStatus, &e.SummaryJSON, &e.LogPath, &e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// UpdateAgentTaskEntry updates content, run_status, summary_json, and log_path of a timeline entry.
func (s *Store) UpdateAgentTaskEntry(ctx context.Context, id int64, content, runStatus, summaryJSON, logPath string) (*AgentTaskEntry, error) {
	existing, err := s.GetAgentTaskEntry(ctx, id)
	if err != nil {
		return nil, err
	}
	if summaryJSON == "" {
		summaryJSON = existing.SummaryJSON
	}
	if logPath == "" {
		logPath = existing.LogPath
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = s.db.ExecContext(ctx,
		`UPDATE agent_task_entries
		 SET content = ?, run_status = ?, summary_json = ?, log_path = ?, updated_at = ?
		 WHERE id = ?`,
		content, runStatus, summaryJSON, logPath, now, id,
	)
	if err != nil {
		return nil, err
	}
	_, _ = s.db.ExecContext(ctx, `UPDATE agent_tasks SET updated_at = ? WHERE id = ?`, now, existing.TaskID)
	return s.GetAgentTaskEntry(ctx, id)
}

// TransitionAgentRun updates both rows atomically. Approval transitions are
// status-only, and cannot reopen a terminal entry even if a callback is late.
func (s *Store) TransitionAgentRun(ctx context.Context, taskID, entryID int64, status, text, summary string) error {
	var taskStatus string
	switch status {
	case AgentRunStatusWaitingApproval:
		taskStatus = AgentTaskStatusWaitingApproval
	case AgentRunStatusRunning:
		taskStatus = AgentTaskStatusRunning
	case AgentRunStatusCompleted:
		taskStatus = AgentTaskStatusInReview
	case AgentRunStatusCancelled, AgentRunStatusFailed, AgentRunStatusInterrupted:
		taskStatus = AgentTaskStatusOpen
	default:
		return errors.New("无效的执行状态")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().UTC().Format(time.RFC3339)
	var result sql.Result
	if status == AgentRunStatusRunning || status == AgentRunStatusWaitingApproval {
		from := AgentRunStatusRunning
		if status == AgentRunStatusRunning {
			from = AgentRunStatusWaitingApproval
		}
		result, err = tx.ExecContext(ctx, `UPDATE agent_task_entries SET run_status=?, updated_at=?
   WHERE id=? AND task_id=? AND run_status=?`, status, now, entryID, taskID, from)
	} else {
		result, err = tx.ExecContext(ctx, `UPDATE agent_task_entries SET run_status=?, content=?, summary_json=?, updated_at=?
   WHERE id=? AND task_id=? AND run_status IN ('running','waiting_approval')`, status, text, summary, now, entryID, taskID)
	}
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return errors.New("执行状态已变化")
	}
	if status != AgentRunStatusRunning && status != AgentRunStatusWaitingApproval {
		if _, err = tx.ExecContext(ctx, `DELETE FROM agent_dispatches WHERE entry_id=?`, entryID); err != nil {
			return err
		}
	}
	if _, err = tx.ExecContext(ctx, `UPDATE agent_tasks SET status=?,updated_at=? WHERE id=? AND status!='closed'`, taskStatus, now, taskID); err != nil {
		return err
	}
	return tx.Commit()
}

// GetAgentTaskSession returns the persisted external CLI session for (taskID, agentID).
func (s *Store) GetAgentTaskSession(ctx context.Context, taskID int64, agentID string) (*AgentTaskSession, error) {
	var sess AgentTaskSession
	err := s.db.QueryRowContext(ctx,
		`SELECT id, task_id, agent_id, external_session_id, last_synced_entry_id, created_at, updated_at
		 FROM agent_task_sessions WHERE task_id = ? AND agent_id = ?`,
		taskID, normalizeAgentID(agentID, ""),
	).Scan(
		&sess.ID, &sess.TaskID, &sess.AgentID, &sess.ExternalSessionID,
		&sess.LastSyncedEntryID, &sess.CreatedAt, &sess.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &sess, nil
}

// ListAgentTaskSessions returns all bound CLI sessions for a task.
func (s *Store) ListAgentTaskSessions(ctx context.Context, taskID int64) ([]AgentTaskSession, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, task_id, agent_id, external_session_id, last_synced_entry_id, created_at, updated_at
		 FROM agent_task_sessions WHERE task_id = ? ORDER BY id ASC`,
		taskID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]AgentTaskSession, 0)
	for rows.Next() {
		var sess AgentTaskSession
		if err := rows.Scan(
			&sess.ID, &sess.TaskID, &sess.AgentID, &sess.ExternalSessionID,
			&sess.LastSyncedEntryID, &sess.CreatedAt, &sess.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, sess)
	}
	return out, rows.Err()
}

// UpsertAgentTaskSession stores or updates the external CLI session mapping for (taskID, agentID).
func (s *Store) UpsertAgentTaskSession(ctx context.Context, taskID int64, agentID, externalSessionID string, lastSyncedEntryID int64) (*AgentTaskSession, error) {
	agentID = normalizeAgentID(agentID, "")
	externalSessionID = strings.TrimSpace(externalSessionID)
	if taskID <= 0 || agentID == "" || externalSessionID == "" {
		return nil, errors.New("无效的 Agent 会话映射参数")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO agent_task_sessions (task_id, agent_id, external_session_id, last_synced_entry_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(task_id, agent_id) DO UPDATE
		 SET external_session_id = excluded.external_session_id,
		     last_synced_entry_id = excluded.last_synced_entry_id,
		     updated_at = excluded.updated_at`,
		taskID, agentID, externalSessionID, lastSyncedEntryID, now, now,
	)
	if err != nil {
		return nil, err
	}
	return s.GetAgentTaskSession(ctx, taskID, agentID)
}

// RecoverInterruptedAgentRuns reconciles orphaned running/waiting runs left over from a prior server restart.
func (s *Store) RecoverInterruptedAgentRuns(ctx context.Context) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	now := time.Now().UTC().Format(time.RFC3339)
	// No process or outstanding approval survives a server restart. Keep
	// unstarted work in FIFO order, but require explicit confirmation.
	res, err := tx.ExecContext(ctx,
		`UPDATE agent_task_entries SET run_status=?, updated_at=?
		 WHERE run_status IN ('running','waiting_approval')`, AgentRunStatusInterrupted, now)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM agent_dispatches WHERE entry_id NOT IN
		(SELECT id FROM agent_task_entries WHERE run_status='queued')`); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE agent_dispatches SET pause_reason='restart' WHERE pause_reason=''`); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE agent_tasks SET status=?, updated_at=?
		WHERE status IN ('running','waiting_approval')`, AgentTaskStatusOpen, now); err != nil {
		return 0, err
	}
	return n, tx.Commit()
}

var agentSlugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)

func ValidReasoningEffort(e string) bool {
	switch e {
	case "", "none", "minimal", "low", "medium", "high", "xhigh", "extra", "max", "ultra":
		return true
	}
	return false
}

func normalizeAgentProfileInput(in AgentProfileInput) (AgentProfileInput, error) {
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	in.Name = strings.TrimSpace(in.Name)
	in.CLIType = strings.ToLower(strings.TrimSpace(in.CLIType))
	in.Model = strings.TrimSpace(in.Model)
	in.ReasoningEffort = strings.ToLower(strings.TrimSpace(in.ReasoningEffort))
	in.SystemPrompt = strings.TrimSpace(in.SystemPrompt)

	if in.Name == "" {
		return in, errors.New("Agent 昵称不能为空")
	}
	if len([]rune(in.Name)) > 48 {
		return in, errors.New("Agent 昵称不能超过 48 个字符")
	}
	if !agentSlugPattern.MatchString(in.Slug) {
		return in, errors.New("Agent 标识 (slug) 仅支持 1-32 位小写字母、数字、连字符或下划线，且须以字母或数字开头")
	}
	switch in.CLIType {
	case "codex", "antigravity", "copilot":
	default:
		return in, errors.New("不支持的 CLI 类型，目前支持 codex / antigravity / copilot")
	}
	if !ValidReasoningEffort(in.ReasoningEffort) {
		return in, errors.New("无效的思考强度")
	}
	return in, nil
}

// ListAgentProfiles returns all configured agent profiles (default profiles first).
func (s *Store) ListAgentProfiles(ctx context.Context) ([]AgentProfile, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, slug, name, cli_type, model, reasoning_effort, system_prompt, is_default, enabled, created_at, updated_at
		 FROM agent_profiles
		 ORDER BY is_default DESC, id ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]AgentProfile, 0)
	for rows.Next() {
		var p AgentProfile
		var isDef, enabled int
		if err := rows.Scan(
			&p.ID, &p.Slug, &p.Name, &p.CLIType, &p.Model, &p.ReasoningEffort,
			&p.SystemPrompt, &isDef, &enabled, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		p.IsDefault = isDef != 0
		p.Enabled = enabled != 0
		out = append(out, p)
	}
	return out, rows.Err()
}

// GetAgentProfileByID loads a profile by numeric ID.
func (s *Store) GetAgentProfileByID(ctx context.Context, id int64) (*AgentProfile, error) {
	var p AgentProfile
	var isDef, enabled int
	err := s.db.QueryRowContext(ctx,
		`SELECT id, slug, name, cli_type, model, reasoning_effort, system_prompt, is_default, enabled, created_at, updated_at
		 FROM agent_profiles WHERE id = ?`,
		id,
	).Scan(
		&p.ID, &p.Slug, &p.Name, &p.CLIType, &p.Model, &p.ReasoningEffort,
		&p.SystemPrompt, &isDef, &enabled, &p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	p.IsDefault = isDef != 0
	p.Enabled = enabled != 0
	return &p, nil
}

// GetAgentProfileBySlug loads a profile by its unique @slug handle.
func (s *Store) GetAgentProfileBySlug(ctx context.Context, slug string) (*AgentProfile, error) {
	var p AgentProfile
	var isDef, enabled int
	err := s.db.QueryRowContext(ctx,
		`SELECT id, slug, name, cli_type, model, reasoning_effort, system_prompt, is_default, enabled, created_at, updated_at
		 FROM agent_profiles WHERE slug = ?`,
		strings.ToLower(strings.TrimSpace(slug)),
	).Scan(
		&p.ID, &p.Slug, &p.Name, &p.CLIType, &p.Model, &p.ReasoningEffort,
		&p.SystemPrompt, &isDef, &enabled, &p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	p.IsDefault = isDef != 0
	p.Enabled = enabled != 0
	return &p, nil
}

// CreateAgentProfile creates a new custom agent profile.
func (s *Store) CreateAgentProfile(ctx context.Context, in AgentProfileInput) (*AgentProfile, error) {
	norm, err := normalizeAgentProfileInput(in)
	if err != nil {
		return nil, err
	}
	enabled := 1
	if in.Enabled != nil && !*in.Enabled {
		enabled = 0
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO agent_profiles (slug, name, cli_type, model, reasoning_effort, system_prompt, is_default, enabled, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?, ?)`,
		norm.Slug, norm.Name, norm.CLIType, norm.Model, norm.ReasoningEffort, norm.SystemPrompt, enabled, now, now,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, errors.New("该 Agent 标识 (slug) 已存在")
		}
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetAgentProfileByID(ctx, id)
}

// UpdateAgentProfile updates an existing profile (default profiles preserve their canonical slug and cli_type).
func (s *Store) UpdateAgentProfile(ctx context.Context, id int64, in AgentProfileInput) (*AgentProfile, error) {
	existing, err := s.GetAgentProfileByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing.IsDefault {
		in.Slug = existing.Slug
		in.CLIType = existing.CLIType
	}
	norm, err := normalizeAgentProfileInput(in)
	if err != nil {
		return nil, err
	}
	enabled := 1
	if existing.Enabled {
		enabled = 1
	} else {
		enabled = 0
	}
	if in.Enabled != nil {
		if *in.Enabled {
			enabled = 1
		} else {
			enabled = 0
		}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = s.db.ExecContext(ctx,
		`UPDATE agent_profiles
		 SET slug = ?, name = ?, cli_type = ?, model = ?, reasoning_effort = ?, system_prompt = ?, enabled = ?, updated_at = ?
		 WHERE id = ?`,
		norm.Slug, norm.Name, norm.CLIType, norm.Model, norm.ReasoningEffort, norm.SystemPrompt, enabled, now, id,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, errors.New("该 Agent 标识 (slug) 已被占用")
		}
		return nil, err
	}
	return s.GetAgentProfileByID(ctx, id)
}

// DeleteAgentProfile removes a custom agent profile (built-in default profiles cannot be deleted).
func (s *Store) DeleteAgentProfile(ctx context.Context, id int64) error {
	existing, err := s.GetAgentProfileByID(ctx, id)
	if err != nil {
		return err
	}
	if existing.IsDefault {
		return errors.New("内置默认 Agent 不能删除，你可以编辑它的模型或思考强度")
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM agent_profiles WHERE id = ?`, id)
	return err
}

// CreateAgentAttachment inserts a newly uploaded attachment record.
func (s *Store) CreateAgentAttachment(ctx context.Context, att AgentAttachment) (*AgentAttachment, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	isImg := 0
	if att.IsImage {
		isImg = 1
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO agent_attachments (task_id, entry_id, filename, mime_type, size_bytes, storage_path, is_image, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		att.TaskID, att.EntryID, att.Filename, att.MimeType, att.SizeBytes, att.StoragePath, isImg, now,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetAgentAttachment(ctx, id)
}

// GetAgentAttachment loads a single attachment by ID.
func (s *Store) GetAgentAttachment(ctx context.Context, id int64) (*AgentAttachment, error) {
	var a AgentAttachment
	var isImg int
	err := s.db.QueryRowContext(ctx,
		`SELECT id, task_id, entry_id, filename, mime_type, size_bytes, storage_path, is_image, created_at
		 FROM agent_attachments WHERE id = ?`,
		id,
	).Scan(&a.ID, &a.TaskID, &a.EntryID, &a.Filename, &a.MimeType, &a.SizeBytes, &a.StoragePath, &isImg, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	a.IsImage = isImg != 0
	a.URL = "/api/v1/agents/attachments/" + formatInt64(a.ID) + "/raw"
	return &a, nil
}

// ListAgentAttachmentsByTask returns all attachments belonging to a task (across floor #1 and comments).
func (s *Store) ListAgentAttachmentsByTask(ctx context.Context, taskID int64) ([]AgentAttachment, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, task_id, entry_id, filename, mime_type, size_bytes, storage_path, is_image, created_at
		 FROM agent_attachments WHERE task_id = ? ORDER BY id ASC`,
		taskID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]AgentAttachment, 0)
	for rows.Next() {
		var a AgentAttachment
		var isImg int
		if err := rows.Scan(&a.ID, &a.TaskID, &a.EntryID, &a.Filename, &a.MimeType, &a.SizeBytes, &a.StoragePath, &isImg, &a.CreatedAt); err != nil {
			return nil, err
		}
		a.IsImage = isImg != 0
		a.URL = "/api/v1/agents/attachments/" + formatInt64(a.ID) + "/raw"
		out = append(out, a)
	}
	return out, rows.Err()
}

// BindAgentAttachments associates uploaded attachment IDs with a task (and optional comment entryID).
func (s *Store) BindAgentAttachments(ctx context.Context, ids []int64, taskID int64, entryID int64) error {
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, err := s.db.ExecContext(ctx,
			`UPDATE agent_attachments SET task_id = ?, entry_id = ? WHERE id = ? AND (task_id = 0 OR task_id = ?)`,
			taskID, entryID, id, taskID,
		); err != nil {
			return err
		}
	}
	return nil
}

// DeleteAgentAttachmentsByTask deletes attachment DB rows for a deleted task and returns their storage paths for disk cleanup.
func (s *Store) DeleteAgentAttachmentsByTask(ctx context.Context, taskID int64) ([]string, error) {
	atts, err := s.ListAgentAttachmentsByTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(atts))
	for _, a := range atts {
		if a.StoragePath != "" {
			paths = append(paths, a.StoragePath)
		}
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM agent_attachments WHERE task_id = ?`, taskID)
	return paths, err
}

func formatInt64(v int64) string {
	// lightweight decimal conversion without importing strconv unnecessarily
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [24]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
