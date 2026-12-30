package agents

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/KOPElan/mingyue/internal/store"
)

// SetDispatchGuard lets the server recheck its live feature lock at handoff.
func (m *Manager) SetDispatchGuard(allowed func() bool) {
	m.dispatchMu.Lock()
	defer m.dispatchMu.Unlock()
	m.dispatchAllowed = allowed
}

func canonicalWorkDir(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	dir, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("项目路径不是目录")
	}
	return dir, nil
}

// All launch paths, including comment mentions, reserve the same FIFO.
// Once accepted the dispatch belongs to the server, not the HTTP request.
func (m *Manager) schedule(ctx context.Context, task *store.AgentTask, slug, mode string, triggerID int64) (*store.AgentTaskEntry, error) {
	m.dispatchMu.Lock()
	defer m.dispatchMu.Unlock()
	if m.stopping {
		return nil, errors.New("Agent 服务正在关闭")
	}
	current, err := m.store.GetAgentTask(ctx, task.ID)
	if err != nil {
		return nil, err
	}
	if current.Status == store.AgentTaskStatusClosed {
		return nil, errors.New("任务已关闭，请先重新打开")
	}
	if current.Status == store.AgentTaskStatusQueued {
		return nil, errors.New("当前任务已在队列中")
	}
	if current.Status == store.AgentTaskStatusRunning || current.Status == store.AgentTaskStatusWaitingApproval {
		return nil, errors.New("当前任务已有 Agent 正在执行，请等待完成或先停止当前运行")
	}
	// Another client may have dispatched this same draft or comment while
	// the caller was reading its timeline, even if the CLI has since finished.
	if triggerID == 0 && current.EntryCount > 0 {
		return nil, errors.New("任务记录已变化，请刷新后重试")
	}
	if triggerID > 0 {
		entries, err := m.store.ListAgentTaskEntries(ctx, current.ID)
		if err != nil {
			return nil, err
		}
		if len(entries) == 0 || entries[len(entries)-1].ID != triggerID {
			return nil, errors.New("任务记录已变化，请刷新后重试")
		}
	}
	if current.WorkDir != task.WorkDir {
		return nil, errors.New("项目工作目录已变更，请刷新后重试")
	}
	slug = strings.ToLower(strings.TrimSpace(slug))
	profile, err := m.store.GetAgentProfileBySlug(ctx, slug)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, fmt.Errorf("未找到名为 @%s 的 Agent，请先在「系统设置 → AI Agent 设置」中创建", slug)
		}
		return nil, err
	}
	if !profile.Enabled || m.adapters[profile.CLIType] == nil {
		return nil, fmt.Errorf("Agent 「%s (@%s)」或其 CLI 引擎当前未启用", profile.Name, slug)
	}
	dir, err := canonicalWorkDir(current.WorkDir)
	if err != nil {
		return nil, fmt.Errorf("项目工作目录不可访问 (%s): %w", current.WorkDir, err)
	}
	entry, err := m.store.EnqueueAgentRun(ctx, current, profile, dir, mode, triggerID)
	if err != nil {
		return nil, err
	}
	started, _ := m.advanceLocked(dir, 0)
	if started != nil && started.ID == entry.ID {
		return started, nil
	}
	return entry, nil
}

// Only the first unpaused turn can start. An interrupted queue requires
// explicit confirmation of each saved turn. Recheck after waiting, never
// silently switch working directories, profiles, engines or approval policy.
func (m *Manager) advanceLocked(dir string, resumeID int64) (*store.AgentTaskEntry, error) {
	if m.stopping || m.activeDirs[dir] != 0 {
		return nil, nil
	}
	ctx := context.Background()
	d, err := m.store.FirstAgentDispatch(ctx, dir)
	if err != nil || d == nil {
		return nil, err
	}
	if (resumeID != 0 && resumeID != d.EntryID) || (d.PauseReason != "" && resumeID == 0) {
		return nil, nil
	}
	pause := func(reason string) (*store.AgentTaskEntry, error) {
		if err := m.store.PauseAgentDispatch(ctx, d.EntryID, reason); err != nil {
			return nil, err
		}
		m.broadcastTaskSummary(ctx, d.TaskID)
		return nil, errors.New("排队任务启动条件已变化，请检查后重试")
	}
	if m.dispatchAllowed != nil && !m.dispatchAllowed() {
		return pause("feature")
	}
	task, err := m.store.GetAgentTask(ctx, d.TaskID)
	if err != nil || task.Status != store.AgentTaskStatusQueued {
		return pause("task")
	}
	project, err := m.store.GetAgentProject(ctx, task.ProjectID)
	if err != nil || project.Archived {
		return pause("project")
	}
	if current, err := canonicalWorkDir(project.WorkDir); err != nil || current != dir {
		return pause("directory")
	}
	profile, err := m.store.GetAgentProfileByID(ctx, d.ProfileID)
	if err != nil || !profile.Enabled || profile.Slug != task.ActiveAgent || profile.CLIType != d.CLIType || m.adapters[profile.CLIType] == nil {
		return pause("profile")
	}
	settings, err := m.store.GetAgentSettings(ctx)
	if err != nil {
		return pause("profile")
	}
	entry, err := m.store.GetAgentTaskEntry(ctx, d.EntryID)
	if err != nil || entry.RunStatus != store.AgentRunStatusQueued {
		return pause("task")
	}
	if err := os.MkdirAll(m.runsDir, 0o750); err != nil {
		return pause("storage")
	}
	task.WorkDir = dir
	attachments, err := m.store.ListAgentAttachmentsByTask(ctx, task.ID)
	if err != nil {
		return pause("storage")
	}
	inputs := attachments[:0]
	for _, a := range attachments {
		if a.EntryID < entry.ID {
			inputs = append(inputs, a)
		}
	}
	logPath := filepath.Join(m.runsDir, fmt.Sprintf("entry-%d.jsonl", entry.ID))
	if err := m.store.StartQueuedAgentRun(ctx, d, logPath); err != nil {
		return pause("storage")
	}
	entry.RunStatus, entry.LogPath = store.AgentRunStatusRunning, logPath
	runCtx, cancel := context.WithCancel(context.Background())
	run := &activeRun{taskID: task.ID, entryID: entry.ID, agentID: profile.Slug, workDir: dir, cancel: cancel,
		pending: make(map[string]*pendingApproval), stepIndex: make(map[string]int)}
	m.activeDirs[dir] = task.ID
	m.mu.Lock()
	m.activeByID[task.ID] = run
	m.mu.Unlock()
	adapter := m.adapters[profile.CLIType]
	m.runs.Go(func() {
		m.executeRun(runCtx, run, adapter, profile, task, entry, inputs, d.TriggerEntryID, task.ApprovalMode, settings, logPath)
	})
	m.broadcastTaskSummary(ctx, task.ID)
	return entry, nil
}

// ChangeQueue targets a specific pending entry. A late click after a handoff
// must not stop a live CLI, or cancel a newly queued turn of the same task.
func (m *Manager) ChangeQueue(ctx context.Context, taskID, entryID int64, action string) error {
	m.dispatchMu.Lock()
	defer m.dispatchMu.Unlock()
	task, err := m.store.GetAgentTask(ctx, taskID)
	if err != nil {
		return err
	}
	q := task.Queue
	if q == nil || q.EntryID != entryID {
		return errors.New("排队状态已变化，请刷新后重试")
	}
	switch action {
	case "cancel":
		dir, err := m.store.CancelQueuedAgentRun(ctx, taskID, entryID)
		if err != nil {
			return err
		}
		m.advanceLocked(dir, 0)
		m.broadcastTaskSummary(context.Background(), taskID)
	case "resume":
		if q.PreviousTaskID != 0 || q.Position != 1 {
			return errors.New("请先处理前序任务")
		}
		dir, err := m.store.QueuedAgentDirectory(ctx, entryID)
		if err != nil {
			return err
		}
		started, err := m.advanceLocked(dir, entryID)
		if err != nil {
			return err
		}
		if started == nil || started.ID != entryID {
			return errors.New("排队状态已变化，请刷新后重试")
		}
	default:
		return errors.New("无效的队列操作")
	}
	return nil
}

func (m *Manager) stopOrDequeueLocked(ctx context.Context, taskID int64) (string, error) {
	task, err := m.store.GetAgentTask(ctx, taskID)
	if err != nil {
		return "", err
	}
	if task.Queue != nil {
		return m.store.CancelQueuedAgentRun(ctx, taskID, task.Queue.EntryID)
	}
	_ = m.CancelRun(taskID)
	return "", nil
}

// SetTaskStatus prevents manual status changes from bypassing the scheduler.
func (m *Manager) SetTaskStatus(ctx context.Context, taskID int64, status string) (*store.AgentTask, error) {
	m.dispatchMu.Lock()
	defer m.dispatchMu.Unlock()
	var dir string
	switch status {
	case store.AgentTaskStatusClosed:
		var err error
		dir, err = m.stopOrDequeueLocked(ctx, taskID)
		if err != nil {
			return nil, err
		}
	case store.AgentTaskStatusOpen:
		current, err := m.store.GetAgentTask(ctx, taskID)
		if err != nil {
			return nil, err
		}
		if current.Status != store.AgentTaskStatusClosed {
			return nil, errors.New("只能重新打开已关闭的任务")
		}
	default:
		return nil, errors.New("只允许关闭或重新打开任务")
	}
	task, err := m.store.UpdateAgentTaskStatus(ctx, taskID, status, "", "")
	if dir != "" {
		m.advanceLocked(dir, 0)
	}
	return task, err
}

// DeleteProject serializes cascading deletion with handoffs. A surviving
// queue that shares a directory through an alias must not get stranded.
func (m *Manager) DeleteProject(ctx context.Context, projectID int64) error {
	m.dispatchMu.Lock()
	defer m.dispatchMu.Unlock()
	tasks, err := m.store.ListAgentTasks(ctx, store.AgentTaskFilter{ProjectID: projectID, Status: "active"})
	if err != nil {
		return err
	}
	dirs := make(map[string]bool)
	for _, t := range tasks {
		if t.Queue != nil {
			dir, err := m.store.QueuedAgentDirectory(ctx, t.Queue.EntryID)
			if err != nil {
				return err
			}
			dirs[dir] = true
		}
	}
	if err := m.store.DeleteAgentProject(ctx, projectID); err != nil {
		return err
	}
	for _, t := range tasks {
		_ = m.CancelRun(t.ID)
	}
	for dir := range dirs {
		m.advanceLocked(dir, 0)
	}
	return nil
}
