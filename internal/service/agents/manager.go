package agents

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/KOPElan/mingyue/internal/events"
	"github.com/KOPElan/mingyue/internal/service/notify"
	"github.com/KOPElan/mingyue/internal/store"
)

type activeRun struct {
	taskID    int64
	entryID   int64
	agentID   string
	workDir   string
	cancel    context.CancelFunc
	mu        sync.Mutex
	finished  bool
	pending   map[string]*pendingApproval
	steps     []ToolStepSummary
	stepIndex map[string]int
}

type pendingApproval struct {
	req ApprovalRequest
	ch  chan string
}

// Manager orchestrates asynchronous multi-agent task runs, live event replay, approvals, and notifications.
type Manager struct {
	store          *store.Store
	hub            *events.Hub
	notifier       *notify.Service
	runsDir        string
	attachmentsDir string

	adapters map[string]Adapter
	planned  []AgentInfo

	mu          sync.RWMutex
	activeByID  map[int64]*activeRun // taskID -> activeRun
	activeDirs  map[string]int64     // clean workDir -> taskID
	subscribers map[int64]map[chan Event]struct{}
}

// NewManager initializes the Agent orchestrator with the Codex adapter and planned placeholders.
func NewManager(st *store.Store, hub *events.Hub, notifier *notify.Service, dataDir string) *Manager {
	runsDir := filepath.Join(dataDir, "agents", "runs")
	attDir := filepath.Join(dataDir, "agents", "attachments")
	if dataDir == "" {
		runsDir = filepath.Join(os.TempDir(), "mingyue-agents-runs")
		attDir = filepath.Join(os.TempDir(), "mingyue-agents-attachments")
	}

	m := &Manager{
		store:          st,
		hub:            hub,
		notifier:       notifier,
		runsDir:        runsDir,
		attachmentsDir: attDir,
		adapters:       make(map[string]Adapter),
		activeByID:     make(map[int64]*activeRun),
		activeDirs:     make(map[string]int64),
		subscribers:    make(map[int64]map[chan Event]struct{}),
		planned:        nil,
	}
	m.RegisterAdapter(NewCodexAdapter())
	m.RegisterAdapter(NewAntigravityAdapter())
	m.RegisterAdapter(NewCopilotAdapter())
	return m
}

// RegisterAdapter registers (or overrides) an agent CLI adapter by its ID.
func (m *Manager) RegisterAdapter(adapter Adapter) {
	if adapter == nil {
		return
	}
	m.adapters[adapter.ID()] = adapter
}

// RecoverInterrupted reconciles orphaned running entries left over from a prior server shutdown.
func (m *Manager) RecoverInterrupted(ctx context.Context) (int64, error) {
	if m.store == nil {
		return 0, nil
	}
	return m.store.RecoverInterruptedAgentRuns(ctx)
}

// Shutdown cancels all currently running agent subprocesses cleanly.
func (m *Manager) Shutdown() {
	m.mu.RLock()
	cancels := make([]context.CancelFunc, 0, len(m.activeByID))
	for _, run := range m.activeByID {
		cancels = append(cancels, run.cancel)
	}
	m.mu.RUnlock()
	for _, cancel := range cancels {
		cancel()
	}
}

// DetectAgents probes all registered and planned CLIs on the host.
func (m *Manager) DetectAgents(ctx context.Context) []AgentInfo {
	cfg := store.AgentSettings{}
	if m.store != nil {
		if saved, err := m.store.GetAgentSettings(ctx); err == nil {
			cfg = saved
		}
	}

	out := make([]AgentInfo, 0, len(m.adapters)+len(m.planned))
	canonicalOrder := []string{"codex", "antigravity", "copilot"}
	seen := make(map[string]bool, len(canonicalOrder))
	for _, id := range canonicalOrder {
		if ad, ok := m.adapters[id]; ok {
			out = append(out, ad.Detect(ctx, cfg))
			seen[id] = true
		}
	}
	for id, ad := range m.adapters {
		if seen[id] {
			continue
		}
		out = append(out, ad.Detect(ctx, cfg))
	}
	out = append(out, m.planned...)
	return out
}

// SaveAttachment persists an uploaded file or image under <dataDir>/agents/attachments and records it in SQLite.
func (m *Manager) SaveAttachment(ctx context.Context, filename string, contentType string, r io.Reader) (*store.AgentAttachment, error) {
	if err := os.MkdirAll(m.attachmentsDir, 0o750); err != nil {
		return nil, fmt.Errorf("创建附件目录失败: %w", err)
	}
	baseName := filepath.Base(strings.TrimSpace(filename))
	if baseName == "" || baseName == "." || baseName == "/" {
		baseName = "attachment"
	}
	ext := strings.ToLower(filepath.Ext(baseName))
	if contentType == "" {
		contentType = mime.TypeByExtension(ext)
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	isImage := strings.HasPrefix(strings.ToLower(contentType), "image/") ||
		ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".gif" || ext == ".webp" || ext == ".bmp"

	safeName := uuid.NewString() + ext
	dstPath := filepath.Join(m.attachmentsDir, safeName)
	f, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return nil, fmt.Errorf("保存附件文件失败: %w", err)
	}
	const maxAttachBytes = 25 * 1024 * 1024 // 25 MiB per file
	n, err := io.Copy(f, io.LimitReader(r, maxAttachBytes+1))
	closeErr := f.Close()
	if err != nil {
		_ = os.Remove(dstPath)
		return nil, fmt.Errorf("写入附件失败: %w", err)
	}
	if closeErr != nil {
		_ = os.Remove(dstPath)
		return nil, closeErr
	}
	if n > maxAttachBytes {
		_ = os.Remove(dstPath)
		return nil, errors.New("单个附件大小不能超过 25 MB")
	}
	absPath, err := filepath.Abs(dstPath)
	if err != nil {
		absPath = dstPath
	}
	return m.store.CreateAgentAttachment(ctx, store.AgentAttachment{
		Filename:    baseName,
		MimeType:    contentType,
		SizeBytes:   n,
		StoragePath: absPath,
		IsImage:     isImage,
	})
}

// DeleteTaskWithCleanup cancels any active run, deletes task DB rows, and cleans up attachment files.
func (m *Manager) DeleteTaskWithCleanup(ctx context.Context, taskID int64) error {
	_ = m.CancelRun(taskID)
	paths, _ := m.store.DeleteAgentAttachmentsByTask(ctx, taskID)
	if err := m.store.DeleteAgentTask(ctx, taskID); err != nil {
		return err
	}
	for _, p := range paths {
		_ = os.Remove(p)
	}
	return nil
}

// CreateTask creates a new task, binds optional attachments, and dispatches ONLY if an agent was explicitly chosen or @{agent:slug} was inserted.
func (m *Manager) CreateTask(ctx context.Context, in store.AgentTaskInput, dispatchAgent string, attachmentIDs []int64) (*store.AgentTask, *store.AgentTaskEntry, error) {
	targetAgent := strings.ToLower(strings.TrimSpace(dispatchAgent))
	if targetAgent == "" {
		targetAgent = ParseMentionedAgent(in.Body)
	}
	// Do NOT inherit project default agent when user chose draft ("暂不派发").
	in.ActiveAgent = targetAgent

	task, err := m.store.CreateAgentTask(ctx, in)
	if err != nil {
		return nil, nil, err
	}
	if len(attachmentIDs) > 0 {
		_ = m.store.BindAgentAttachments(ctx, attachmentIDs, task.ID, 0)
	}

	var replyEntry *store.AgentTaskEntry
	if targetAgent != "" {
		entry, derr := m.dispatchLocked(ctx, task, targetAgent, task.ApprovalMode, 0)
		if derr != nil {
			// Task itself is persisted; return dispatch error so UI can inform user clearly.
			m.broadcastTaskSummary(ctx, task.ID)
			return task, nil, derr
		}
		replyEntry = entry
	}

	updatedTask, err := m.store.GetAgentTask(ctx, task.ID)
	if err == nil {
		task = updatedTask
	}
	m.broadcastTaskSummary(ctx, task.ID)
	return task, replyEntry, nil
}

// AddComment appends a user review comment (with optional attachments) and triggers an agent ONLY when explicitly requested or @{agent:slug} is present.
func (m *Manager) AddComment(ctx context.Context, taskID int64, content string, explicitAgent string, approvalMode string, attachmentIDs []int64) (*store.AgentTaskEntry, *store.AgentTaskEntry, error) {
	content = strings.TrimSpace(content)
	if content == "" && len(attachmentIDs) == 0 {
		return nil, nil, errors.New("评论内容与附件不能同时为空")
	}
	task, err := m.store.GetAgentTask(ctx, taskID)
	if err != nil {
		return nil, nil, err
	}

	targetAgent := strings.ToLower(strings.TrimSpace(explicitAgent))
	if targetAgent == "" {
		targetAgent = ParseMentionedAgent(content)
	}

	userEntry, err := m.store.CreateAgentTaskEntry(ctx, store.AgentTaskEntryInput{
		TaskID:         taskID,
		Kind:           store.AgentEntryKindUserComment,
		Author:         "user",
		MentionedAgent: targetAgent,
		Content:        content,
	})
	if err != nil {
		return nil, nil, err
	}
	if len(attachmentIDs) > 0 {
		_ = m.store.BindAgentAttachments(ctx, attachmentIDs, taskID, userEntry.ID)
	}

	var agentEntry *store.AgentTaskEntry
	if targetAgent != "" {
		mode := strings.TrimSpace(approvalMode)
		if mode == "" {
			mode = task.ApprovalMode
		}
		entry, derr := m.dispatchLocked(ctx, task, targetAgent, mode, userEntry.ID)
		if derr != nil {
			m.broadcastTaskSummary(ctx, taskID)
			return userEntry, nil, derr
		}
		agentEntry = entry
	}

	m.broadcastTaskSummary(ctx, taskID)
	return userEntry, agentEntry, nil
}

// DispatchTask triggers an agent run directly from the latest unassigned user message (either Floor #1 draft or the latest user_comment entry).
func (m *Manager) DispatchTask(ctx context.Context, taskID int64, agentSlug string, approvalMode string) (*store.AgentTaskEntry, error) {
	agentSlug = strings.ToLower(strings.TrimSpace(agentSlug))
	if agentSlug == "" {
		return nil, errors.New("请选择要指派的 Agent")
	}
	task, err := m.store.GetAgentTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task.Status == store.AgentTaskStatusClosed {
		return nil, errors.New("任务已关闭，请先重新打开后再指派")
	}
	entries, err := m.store.ListAgentTaskEntries(ctx, taskID)
	if err != nil {
		return nil, err
	}
	var triggerEntryID int64
	if len(entries) > 0 {
		last := entries[len(entries)-1]
		if last.Kind != store.AgentEntryKindUserComment {
			return nil, errors.New("仅可对最新一条未指派 Agent 的回复执行指派")
		}
		triggerEntryID = last.ID
	}
	mode := strings.TrimSpace(approvalMode)
	if mode == "" {
		mode = task.ApprovalMode
	}
	agentEntry, derr := m.dispatchLocked(ctx, task, agentSlug, mode, triggerEntryID)
	if derr != nil {
		m.broadcastTaskSummary(ctx, taskID)
		return nil, derr
	}
	m.broadcastTaskSummary(ctx, taskID)
	return agentEntry, nil
}

// PendingApprovals returns all currently waiting approval cards for a task (used on reconnect).
func (m *Manager) PendingApprovals(taskID int64) []ApprovalRequest {
	m.mu.RLock()
	run := m.activeByID[taskID]
	m.mu.RUnlock()
	if run == nil {
		return []ApprovalRequest{}
	}
	run.mu.Lock()
	defer run.mu.Unlock()
	out := make([]ApprovalRequest, 0, len(run.pending))
	for _, p := range run.pending {
		out = append(out, p.req)
	}
	return out
}

// SubmitApproval resolves only choices offered for this request.
func (m *Manager) SubmitApproval(ctx context.Context, taskID int64, approvalID string, decision string) error {
	decision = strings.TrimSpace(decision)
	m.mu.RLock()
	run := m.activeByID[taskID]
	m.mu.RUnlock()
	if run == nil {
		return errors.New("当前任务没有正在等待审批的运行")
	}

	run.mu.Lock()
	pa, ok := run.pending[approvalID]
	if !ok || run.finished {
		run.mu.Unlock()
		return errors.New("该审批请求已失效或已处理")
	}
	if len(pa.req.Options) > 0 {
		if decision != "cancel" && mapACPDecisionToOutcome(decision, pa.req.Options)["outcome"] != "selected" {
			run.mu.Unlock()
			return errors.New("该审批选项不可用，请刷新后重新选择")
		}
	} else if decision != "accept" && decision != "acceptForSession" && decision != "decline" && decision != "cancel" {
		run.mu.Unlock()
		return errors.New("不支持的审批决策")
	}
	// Do not wake a fast CLI until the final waiting -> running transition is durable.
	last := len(run.pending) == 1
	if last {
		if err := m.store.TransitionAgentRun(ctx, taskID, run.entryID, store.AgentRunStatusRunning, "", ""); err != nil {
			run.mu.Unlock()
			return err
		}
	}
	delete(run.pending, approvalID)
	pa.ch <- decision
	run.mu.Unlock()
	if last {
		m.broadcastTaskSummary(ctx, taskID)
	}
	return nil
}

// CancelRun interrupts an active agent execution on a task.
func (m *Manager) CancelRun(taskID int64) error {
	m.mu.RLock()
	run := m.activeByID[taskID]
	m.mu.RUnlock()
	if run == nil {
		return errors.New("当前任务没有正在运行的 Agent")
	}
	run.cancel()
	return nil
}

// SubscribeTask registers a live event channel for a specific task.
func (m *Manager) SubscribeTask(taskID int64) (<-chan Event, func()) {
	ch := make(chan Event, 64)
	m.mu.Lock()
	if m.subscribers[taskID] == nil {
		m.subscribers[taskID] = make(map[chan Event]struct{})
	}
	m.subscribers[taskID][ch] = struct{}{}
	m.mu.Unlock()

	unsub := func() {
		m.mu.Lock()
		if subs := m.subscribers[taskID]; subs != nil {
			delete(subs, ch)
			if len(subs) == 0 {
				delete(m.subscribers, taskID)
			}
		}
		m.mu.Unlock()
	}
	return ch, unsub
}

// ReadEntryEvents reads persisted NDJSON events from disk for reconnect replay or inspecting past runs.
func (m *Manager) ReadEntryEvents(ctx context.Context, entryID int64, limit int) ([]Event, error) {
	entry, err := m.store.GetAgentTaskEntry(ctx, entryID)
	if err != nil {
		return nil, err
	}
	if entry.LogPath == "" {
		return []Event{}, nil
	}
	return readEventsFile(entry.LogPath, limit)
}

// GetTaskDiff performs a read-only git status & diff inspection on the task's project directory.
func (m *Manager) GetTaskDiff(ctx context.Context, taskID int64) (*TaskDiffResult, error) {
	task, err := m.store.GetAgentTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	return inspectGitDiff(ctx, task.WorkDir), nil
}

func (m *Manager) dispatchLocked(ctx context.Context, task *store.AgentTask, profileSlug string, approvalMode string, triggerEntryID int64) (*store.AgentTaskEntry, error) {
	profileSlug = strings.ToLower(strings.TrimSpace(profileSlug))
	profile, err := m.store.GetAgentProfileBySlug(ctx, profileSlug)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, fmt.Errorf("未找到名为 @%s 的 Agent，请先在「系统设置 → AI Agent 设置」中创建", profileSlug)
		}
		return nil, err
	}
	if !profile.Enabled {
		return nil, fmt.Errorf("Agent 「%s (@%s)」当前已停用", profile.Name, profile.Slug)
	}

	adapter, ok := m.adapters[profile.CLIType]
	if !ok {
		return nil, fmt.Errorf("Agent 「%s」绑定的 CLI 引擎 %q 暂未启用（当前已支持: codex / antigravity / copilot）", profile.Name, profile.CLIType)
	}
	if _, err := os.Stat(task.WorkDir); err != nil {
		return nil, fmt.Errorf("项目工作目录不可访问 (%s): %w", task.WorkDir, err)
	}

	cleanDir := filepath.Clean(task.WorkDir)
	m.mu.Lock()
	if _, busy := m.activeByID[task.ID]; busy {
		m.mu.Unlock()
		return nil, errors.New("当前任务已有 Agent 正在执行，请等待完成或先停止当前运行")
	}
	if otherTaskID, dirBusy := m.activeDirs[cleanDir]; dirBusy {
		m.mu.Unlock()
		return nil, fmt.Errorf("工作目录 %s 当前正由任务 #%d 占用，为防止文件冲突请等待其完成", cleanDir, otherTaskID)
	}

	runCtx, cancel := context.WithCancel(context.Background())
	run := &activeRun{
		taskID:    task.ID,
		agentID:   profile.Slug,
		workDir:   cleanDir,
		cancel:    cancel,
		pending:   make(map[string]*pendingApproval),
		stepIndex: make(map[string]int),
	}
	m.activeByID[task.ID] = run
	m.activeDirs[cleanDir] = task.ID
	m.mu.Unlock()

	release := func() {
		cancel()
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.activeByID[task.ID] != run {
			return
		}
		delete(m.activeByID, task.ID)
		if m.activeDirs[cleanDir] == task.ID {
			delete(m.activeDirs, cleanDir)
		}
	}

	if err := os.MkdirAll(m.runsDir, 0o750); err != nil {
		release()
		return nil, fmt.Errorf("创建运行日志目录失败: %w", err)
	}

	entry, err := m.store.CreateAgentTaskEntry(ctx, store.AgentTaskEntryInput{
		TaskID:         task.ID,
		Kind:           store.AgentEntryKindAgentReply,
		Author:         profile.Slug,
		MentionedAgent: profile.Slug,
		RunStatus:      store.AgentRunStatusRunning,
	})
	if err != nil {
		release()
		return nil, err
	}
	run.entryID = entry.ID

	logPath := filepath.Join(m.runsDir, fmt.Sprintf("entry-%d.jsonl", entry.ID))
	entry, _ = m.store.UpdateAgentTaskEntry(ctx, entry.ID, "", store.AgentRunStatusRunning, "{}", logPath)
	_, _ = m.store.UpdateAgentTaskStatus(ctx, task.ID, store.AgentTaskStatusRunning, profile.Slug, approvalMode)

	// Build prompt, collect relevant attachments, and resolve session resume vs fresh Context Brief
	req, lastSyncedID := m.buildPromptForAgent(ctx, task, profile, entry.ID, triggerEntryID)
	settings, _ := m.store.GetAgentSettings(ctx)

	go m.executeRun(runCtx, release, run, adapter, profile, task, entry, req, lastSyncedID, approvalMode, settings, logPath)
	return entry, nil
}

func (m *Manager) executeRun(
	runCtx context.Context,
	release func(),
	run *activeRun,
	adapter Adapter,
	profile *store.AgentProfile,
	task *store.AgentTask,
	entry *store.AgentTaskEntry,
	req TurnRequest,
	lastSyncedID int64,
	approvalMode string,
	settings store.AgentSettings,
	logPath string,
) {
	defer release()
	startedAt := time.Now()

	logFile, _ := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
	var logMu sync.Mutex
	var seq atomic.Int64

	emit := func(ev Event) {
		ev.Seq = seq.Add(1)
		ev.EntryID = entry.ID
		ev.TaskID = task.ID
		if ev.Timestamp == "" {
			ev.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
		}

		// Track compact step summaries for entry metadata
		if ev.Type == EventTypeItemStarted || ev.Type == EventTypeItemCompleted {
			run.mu.Lock()
			key := ev.ItemID
			if key == "" {
				key = fmt.Sprintf("step-%d", ev.Seq)
			}
			if idx, ok := run.stepIndex[key]; ok {
				if ev.Status != "" {
					run.steps[idx].Status = ev.Status
				}
				if ev.Title != "" {
					run.steps[idx].Title = ev.Title
				}
			} else if len(run.steps) < 50 {
				run.stepIndex[key] = len(run.steps)
				run.steps = append(run.steps, ToolStepSummary{
					ItemID:  key,
					Kind:    ev.ItemKind,
					Title:   ev.Title,
					Command: ev.Command,
					Status:  ev.Status,
				})
			}
			run.mu.Unlock()
		}

		if logFile != nil {
			if raw, err := json.Marshal(ev); err == nil {
				logMu.Lock()
				_, _ = logFile.Write(append(raw, '\n'))
				logMu.Unlock()
			}
		}
		m.publishTaskEvent(task.ID, ev)
	}

	defer func() {
		if logFile != nil {
			_ = logFile.Close()
		}
	}()

	emit(Event{
		Type:   EventTypeStatus,
		Status: store.AgentRunStatusRunning,
		Title:  fmt.Sprintf("@%s (%s) 已开始执行", profile.Slug, profile.Name),
	})

	waitApproval := func(wctx context.Context, req ApprovalRequest) (string, error) {
		pa := &pendingApproval{
			req: req,
			ch:  make(chan string, 1),
		}
		bgCtx := context.Background()
		run.mu.Lock()
		if run.finished || wctx.Err() != nil {
			run.mu.Unlock()
			return "cancel", context.Canceled
		}
		if len(run.pending) == 0 {
			if err := m.store.TransitionAgentRun(bgCtx, task.ID, entry.ID, store.AgentRunStatusWaitingApproval, "", ""); err != nil {
				run.mu.Unlock()
				return "cancel", err
			}
		}
		run.pending[req.ApprovalID] = pa
		run.mu.Unlock()
		emit(Event{
			Type:     EventTypeApprovalRequest,
			Title:    req.Title,
			Command:  req.Command,
			Cwd:      req.Cwd,
			Approval: &req,
		})
		m.broadcastTaskSummary(bgCtx, task.ID)

		if m.notifier != nil {
			summary := summarizeNotificationText(firstNonEmpty(req.Command, req.Title), 80)
			_, _ = m.notifier.EmitWithLink(
				bgCtx,
				"warning",
				"agent",
				fmt.Sprintf("任务 #%d 等待审批", task.SeqNo),
				fmt.Sprintf("项目「%s」中的 @%s 请求执行：%s", task.ProjectName, profile.Name, summary),
				"agents",
				fmt.Sprintf("/apps/agents?task=%d", task.ID),
			)
		}

		select {
		case <-wctx.Done():
			run.mu.Lock()
			delete(run.pending, req.ApprovalID)
			run.mu.Unlock()
			emit(Event{
				Type:     EventTypeApprovalResolved,
				Decision: "cancel",
				Approval: &req,
			})
			return "cancel", wctx.Err()
		case decision := <-pa.ch:
			emit(Event{
				Type:     EventTypeApprovalResolved,
				Decision: decision,
				Approval: &req,
			})
			return decision, nil
		}
	}

	req.TaskID, req.EntryID, req.WorkDir = task.ID, entry.ID, task.WorkDir
	req.ApprovalMode, req.Model, req.ReasoningEffort = approvalMode, profile.Model, profile.ReasoningEffort
	req.Settings, req.WaitApproval = settings, waitApproval
	res, err := adapter.RunTurn(runCtx, req, emit)

	bgCtx := context.Background()
	durationMs := time.Since(startedAt).Milliseconds()

	finalStatus := store.AgentRunStatusCompleted
	finalText := ""
	errMsg := ""
	sessionID := req.ExternalSessionID

	if res != nil {
		if res.ExternalSessionID != "" {
			sessionID = res.ExternalSessionID
		}
		finalText = res.FinalText
		if res.Status != "" {
			finalStatus = res.Status
		}
		errMsg = res.ErrorMessage
	}
	if err != nil {
		if errors.Is(err, context.Canceled) {
			finalStatus = store.AgentRunStatusCancelled
		} else {
			finalStatus = store.AgentRunStatusFailed
			if errMsg == "" {
				errMsg = err.Error()
			}
		}
	}

	if finalText == "" {
		switch finalStatus {
		case store.AgentRunStatusCancelled:
			finalText = "_本次执行已被手动中止。_"
		case store.AgentRunStatusFailed:
			finalText = fmt.Sprintf("执行失败：%s", firstNonEmpty(errMsg, "未知错误"))
		default:
			finalText = "_执行已完成，未产生额外文本回复。_"
		}
	}

	run.mu.Lock()
	run.finished = true
	clear(run.pending)
	stepsCopy := append([]ToolStepSummary(nil), run.steps...)
	run.mu.Unlock()

	sumBytes, _ := json.Marshal(RunSummary{
		DurationMs:      durationMs,
		SessionID:       sessionID,
		ProfileName:     profile.Name,
		CLIType:         profile.CLIType,
		Model:           profile.Model,
		ReasoningEffort: profile.ReasoningEffort,
		Steps:           stepsCopy,
		Error:           errMsg,
	})

	if sessionID != "" && err == nil && finalStatus == store.AgentRunStatusCompleted {
		syncID := entry.ID
		if lastSyncedID > syncID {
			syncID = lastSyncedID
		}
		_, _ = m.store.UpsertAgentTaskSession(bgCtx, task.ID, profile.Slug, sessionID, syncID)
	}

	// A client observing completion can immediately dispatch a follow-up.
	// Keep the registry and the terminal database transition in sync.
	m.mu.Lock()
	finishErr := m.store.TransitionAgentRun(bgCtx, task.ID, entry.ID, finalStatus, finalText, string(sumBytes))
	delete(m.activeByID, task.ID)
	delete(m.activeDirs, run.workDir)
	m.mu.Unlock()
	if finishErr != nil {
		finalStatus = store.AgentRunStatusFailed
		errMsg = "保存执行结果失败：" + finishErr.Error()
	}
	emit(Event{
		Type:   EventTypeStatus,
		Status: finalStatus,
		Text:   errMsg,
	})
	m.broadcastTaskSummary(bgCtx, task.ID)

	if m.notifier != nil {
		taskLink := fmt.Sprintf("/apps/agents?task=%d", task.ID)
		switch finalStatus {
		case store.AgentRunStatusCompleted:
			_, _ = m.notifier.EmitWithLink(
				bgCtx,
				"info",
				"agent",
				fmt.Sprintf("任务 #%d 已完成待验收", task.SeqNo),
				fmt.Sprintf("项目「%s」中的任务「%s」已由 @%s 执行完成，请前往验收。", task.ProjectName, summarizeNotificationText(task.Title, 60), profile.Name),
				"agents",
				taskLink,
			)
		case store.AgentRunStatusFailed:
			_, _ = m.notifier.EmitWithLink(
				bgCtx,
				"error",
				"agent",
				fmt.Sprintf("任务 #%d 执行失败", task.SeqNo),
				fmt.Sprintf("项目「%s」中的 @%s 执行出错：%s", task.ProjectName, profile.Name, summarizeNotificationText(firstNonEmpty(errMsg, "请查看运行日志"), 80)),
				"agents",
				taskLink,
			)
		}
	}
}

func (m *Manager) buildPromptForAgent(ctx context.Context, task *store.AgentTask, profile *store.AgentProfile, currentEntryID int64, triggerEntryID int64) (TurnRequest, int64) {
	entries, _ := m.store.ListAgentTaskEntries(ctx, task.ID)
	allAtts, _ := m.store.ListAgentAttachmentsByTask(ctx, task.ID)
	sess, err := m.store.GetAgentTaskSession(ctx, task.ID, profile.Slug)

	appendAttachmentNotes := func(sb *strings.Builder, atts []store.AgentAttachment) {
		if len(atts) == 0 {
			return
		}
		sb.WriteString("\n## 随附文件与图片\n")
		for _, a := range atts {
			if a.IsImage {
				sb.WriteString(fmt.Sprintf("- [图片] %s (本机路径: `%s`)\n", a.Filename, a.StoragePath))
			} else {
				sb.WriteString(fmt.Sprintf("- [附件] %s (本机路径: `%s`，请按需直接读取)\n", a.Filename, a.StoragePath))
			}
		}
		sb.WriteString("\n")
	}

	// Capture the same history cutoff for both paths. Only materialize the
	// full brief if a new session is actually needed.
	fresh := func() (string, []store.AgentAttachment) {
		var sb strings.Builder
		if strings.TrimSpace(profile.SystemPrompt) != "" {
			sb.WriteString("## 角色与执行要求\n")
			sb.WriteString(strings.TrimSpace(profile.SystemPrompt))
			sb.WriteString("\n\n")
		}
		sb.WriteString(fmt.Sprintf("# 任务 #%d: %s\n\n", task.SeqNo, task.Title))
		if strings.TrimSpace(task.Body) != "" {
			sb.WriteString("## 原始需求\n")
			sb.WriteString(RenderPromptText(task.Body))
			sb.WriteString("\n\n")
		}

		hasHistory := false
		for _, e := range entries {
			if e.ID >= currentEntryID || strings.TrimSpace(e.Content) == "" {
				continue
			}
			if !hasHistory {
				sb.WriteString("## 历史讨论与进展\n")
				hasHistory = true
			}
			sb.WriteString(fmt.Sprintf("### %s\n%s\n\n", formatAuthorLabel(e), RenderPromptText(e.Content)))
		}

		relevantAtts := make([]store.AgentAttachment, 0, len(allAtts))
		for _, a := range allAtts {
			if a.EntryID == 0 || a.EntryID < currentEntryID {
				relevantAtts = append(relevantAtts, a)
			}
		}
		appendAttachmentNotes(&sb, relevantAtts)
		return strings.TrimSpace(sb.String()), relevantAtts
	}
	// Case 1: Same agent profile resuming its own session -> send only new floors & attachments since lastSyncedEntryID.
	if err == nil && sess != nil && sess.ExternalSessionID != "" {
		var sb strings.Builder
		sb.WriteString("以下是任务后续新增的反馈与讨论，请基于当前上下文继续处理：\n\n")
		count := 0
		for _, e := range entries {
			if e.ID >= currentEntryID || e.ID <= sess.LastSyncedEntryID {
				continue
			}
			if strings.TrimSpace(e.Content) == "" {
				continue
			}
			sb.WriteString(fmt.Sprintf("[%s]:\n%s\n\n", formatAuthorLabel(e), RenderPromptText(e.Content)))
			count++
		}
		if count == 0 && triggerEntryID > 0 {
			if trig, terr := m.store.GetAgentTaskEntry(ctx, triggerEntryID); terr == nil && strings.TrimSpace(trig.Content) != "" {
				sb.WriteString(RenderPromptText(trig.Content))
			}
		}

		newAtts := make([]store.AgentAttachment, 0)
		for _, a := range allAtts {
			if a.EntryID > sess.LastSyncedEntryID && a.EntryID < currentEntryID {
				newAtts = append(newAtts, a)
			}
		}
		appendAttachmentNotes(&sb, newAtts)
		return TurnRequest{Prompt: strings.TrimSpace(sb.String()), ExternalSessionID: sess.ExternalSessionID, Attachments: newAtts, FreshContext: fresh}, sess.LastSyncedEntryID
	}

	prompt, atts := fresh()
	return TurnRequest{Prompt: prompt, Attachments: atts}, 0
}

func (m *Manager) publishTaskEvent(taskID int64, ev Event) {
	m.mu.RLock()
	subs := m.subscribers[taskID]
	if len(subs) == 0 {
		m.mu.RUnlock()
		return
	}
	chans := make([]chan Event, 0, len(subs))
	for ch := range subs {
		chans = append(chans, ch)
	}
	m.mu.RUnlock()

	for _, ch := range chans {
		select {
		case ch <- ev:
		default:
		}
	}
}

func (m *Manager) broadcastTaskSummary(ctx context.Context, taskID int64) {
	if m.hub == nil || m.hub.SubscriberCount() == 0 {
		return
	}
	if sum, err := m.store.GetAgentSummary(ctx); err == nil {
		m.hub.Publish("agent.summary.updated", sum)
	}
	if task, err := m.store.GetAgentTask(ctx, taskID); err == nil {
		m.hub.Publish("agent.task.updated", task)
	}
}

func readEventsFile(path string, limit int) ([]Event, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []Event{}, nil
		}
		return nil, err
	}
	defer f.Close()

	out := make([]Event, 0, 64)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var ev Event
		if err := json.Unmarshal([]byte(line), &ev); err == nil {
			out = append(out, ev)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out, sc.Err()
}

func inspectGitDiff(ctx context.Context, workDir string) *TaskDiffResult {
	res := &TaskDiffResult{Files: []GitDiffFile{}}
	tctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	chk := exec.CommandContext(tctx, "git", "-C", workDir, "rev-parse", "--is-inside-work-tree")
	out, err := chk.Output()
	if err != nil || strings.TrimSpace(string(out)) != "true" {
		res.IsGitRepo = false
		return res
	}
	res.IsGitRepo = true

	if br, err := exec.CommandContext(tctx, "git", "-C", workDir, "rev-parse", "--abbrev-ref", "HEAD").Output(); err == nil {
		res.Branch = strings.TrimSpace(string(br))
	}

	if stOut, err := exec.CommandContext(tctx, "git", "-C", workDir, "status", "--porcelain").Output(); err == nil {
		for _, line := range strings.Split(strings.TrimRight(string(stOut), "\r\n"), "\n") {
			if len(line) < 4 {
				continue
			}
			code := strings.TrimSpace(line[:2])
			path := strings.TrimSpace(line[3:])
			res.Files = append(res.Files, GitDiffFile{Status: code, Path: path})
		}
	}

	diffOut, err := exec.CommandContext(tctx, "git", "-C", workDir, "diff", "HEAD").Output()
	if err != nil {
		// Repository might have no initial commit yet; fallback to unstaged diff.
		diffOut, _ = exec.CommandContext(tctx, "git", "-C", workDir, "diff").Output()
	}
	const maxDiffBytes = 256 * 1024
	if len(diffOut) > maxDiffBytes {
		res.Diff = string(diffOut[:maxDiffBytes])
		res.Truncated = true
	} else {
		res.Diff = string(diffOut)
	}
	return res
}

func formatAuthorLabel(e store.AgentTaskEntry) string {
	if e.Kind == store.AgentEntryKindUserComment {
		return "用户评论"
	}
	return "@" + e.Author
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func summarizeNotificationText(raw string, maxRunes int) string {
	collapsed := strings.Join(strings.Fields(raw), " ")
	if maxRunes <= 0 || collapsed == "" {
		return collapsed
	}
	runes := []rune(collapsed)
	if len(runes) <= maxRunes {
		return collapsed
	}
	return strings.TrimSpace(string(runes[:maxRunes])) + "…"
}
