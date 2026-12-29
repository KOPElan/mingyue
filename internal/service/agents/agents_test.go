package agents

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/KOPElan/mingyue/internal/events"
	"github.com/KOPElan/mingyue/internal/service/notify"
	"github.com/KOPElan/mingyue/internal/store"
)

// TestHelperCodexMockServer acts as a real stdio JSON-RPC 2.0 `codex app-server` when invoked by tests.
func TestHelperCodexMockServer(t *testing.T) {
	if os.Getenv("MINGYUE_CODEX_MOCK") != "1" {
		return
	}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	write := func(v any) {
		raw, _ := json.Marshal(v)
		fmt.Println(string(raw))
	}

	var activeThread string
	var approvalDecision string

	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var env rpcEnvelope
		if err := json.Unmarshal([]byte(line), &env); err != nil {
			continue
		}
		if env.Method == "" && len(env.ID) > 0 {
			// Approval response from client
			var res map[string]any
			_ = json.Unmarshal(env.Result, &res)
			approvalDecision = extractString(res, "decision")
			write(map[string]any{
				"jsonrpc": "2.0",
				"method":  "item/completed",
				"params": map[string]any{
					"item": map[string]any{
						"id":      "cmd_1",
						"type":    "commandExecution",
						"command": "go test ./...",
						"status":  "completed",
					},
				},
			})
			reply := fmt.Sprintf("Mock done (thread=%s, decision=%s)", activeThread, approvalDecision)
			write(map[string]any{
				"jsonrpc": "2.0",
				"method":  "item/agentMessage/delta",
				"params": map[string]any{
					"itemId": "msg_1",
					"delta":  reply,
				},
			})
			write(map[string]any{
				"jsonrpc": "2.0",
				"method":  "item/completed",
				"params": map[string]any{
					"item": map[string]any{
						"id":   "msg_1",
						"type": "agentMessage",
						"text": reply,
					},
				},
			})
			write(map[string]any{
				"jsonrpc": "2.0",
				"method":  "turn/completed",
				"params": map[string]any{
					"status": "completed",
				},
			})
			return
		}

		var params map[string]any
		_ = json.Unmarshal(env.Params, &params)

		switch env.Method {
		case "initialize":
			write(map[string]any{
				"jsonrpc": "2.0",
				"id":      json.RawMessage(env.ID),
				"result":  map[string]any{"userAgent": "codex-mock/1.0"},
			})
		case "initialized":
			// no response
		case "thread/start":
			activeThread = "thr_mock_001"
			write(map[string]any{
				"jsonrpc": "2.0",
				"id":      json.RawMessage(env.ID),
				"result":  map[string]any{"thread": map[string]any{"id": activeThread}},
			})
		case "thread/resume":
			activeThread = extractString(params, "threadId")
			write(map[string]any{
				"jsonrpc": "2.0",
				"id":      json.RawMessage(env.ID),
				"result":  map[string]any{"thread": map[string]any{"id": activeThread}},
			})
		case "turn/start":
			gotModel := extractString(params, "model")
			gotEffort := extractString(params, "effort")
			hasImage := false
			if arr, ok := params["input"].([]any); ok {
				for _, item := range arr {
					if m, ok := item.(map[string]any); ok && extractString(m, "type") == "localImage" {
						hasImage = true
					}
				}
			}
			write(map[string]any{
				"jsonrpc": "2.0",
				"id":      json.RawMessage(env.ID),
				"result":  map[string]any{"turn": map[string]any{"id": "turn_mock_1"}},
			})
			write(map[string]any{
				"jsonrpc": "2.0",
				"method":  "item/started",
				"params": map[string]any{
					"item": map[string]any{
						"id":      "cmd_1",
						"type":    "commandExecution",
						"command": "go test ./...",
					},
				},
			})
			if os.Getenv("MINGYUE_CODEX_MOCK_REQUIRE_APPROVAL") == "1" {
				write(map[string]any{
					"jsonrpc": "2.0",
					"id":      999,
					"method":  "item/commandExecution/requestApproval",
					"params": map[string]any{
						"command":            "go test ./...",
						"cwd":                extractString(params, "cwd"),
						"availableDecisions": []string{"accept", "acceptForSession", "decline"},
					},
				})
				continue
			}
			// Direct completion without approval prompt
			reply := fmt.Sprintf("Resumed reply on %s (model=%s, effort=%s, img=%v)", activeThread, gotModel, gotEffort, hasImage)
			write(map[string]any{
				"jsonrpc": "2.0",
				"method":  "item/agentMessage/delta",
				"params":  map[string]any{"itemId": "msg_2", "delta": reply},
			})
			write(map[string]any{
				"jsonrpc": "2.0",
				"method":  "turn/completed",
				"params":  map[string]any{"status": "completed"},
			})
			return
		}
	}
	os.Exit(0)
}

func mockCodexFactory(requireApproval bool) func(ctx context.Context, _ string, workDir string, env []string) *exec.Cmd {
	return func(ctx context.Context, _ string, workDir string, env []string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=TestHelperCodexMockServer")
		cmd.Dir = workDir
		extra := []string{"MINGYUE_CODEX_MOCK=1"}
		if requireApproval {
			extra = append(extra, "MINGYUE_CODEX_MOCK_REQUIRE_APPROVAL=1")
		}
		cmd.Env = append(env, extra...)
		return cmd
	}
}

func TestParseMentionedAgent(t *testing.T) {
	if got := ParseMentionedAgent("请 @{agent:codex} 帮我修复一下"); got != "codex" {
		t.Fatalf("expected codex, got %q", got)
	}
	if got := ParseMentionedAgent("@{agent:codex-arch} review this"); got != "codex-arch" {
		t.Fatalf("expected codex-arch, got %q", got)
	}
	// Plain @ should NOT trigger to prevent ambiguity with emails, SSH addresses, or annotations
	if got := ParseMentionedAgent("ssh elan@192.168.100.200 or @codex plain text"); got != "" {
		t.Fatalf("expected empty for plain @ text, got %q", got)
	}
	if got := RenderPromptText("请 @{agent:codex-arch} 检查"); got != "请 @codex-arch 检查" {
		t.Fatalf("unexpected rendered prompt: %q", got)
	}
}

func TestCodexApprovalAndResumeLifecycle(t *testing.T) {
	tmp := t.TempDir()
	workDir := filepath.Join(tmp, "repo")
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		t.Fatal(err)
	}

	st, err := store.Open(filepath.Join(tmp, "mingyue.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	hub := events.NewHub()
	notifier := notify.NewService(st, hub)
	mgr := NewManager(st, hub, notifier, tmp)
	defer mgr.Shutdown()

	codex := NewCodexAdapter()
	codex.cmdFactory = mockCodexFactory(true)
	mgr.RegisterAdapter(codex)

	ctx := context.Background()
	proj, err := st.CreateAgentProject(ctx, store.AgentProjectInput{
		Name:                "Demo",
		WorkDir:             workDir,
		DefaultAgent:        "codex",
		DefaultApprovalMode: store.AgentApprovalModeApproval,
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	// 1. Create task & auto-dispatch to @codex with approval mode
	task, entry1, err := mgr.CreateTask(ctx, store.AgentTaskInput{
		ProjectID: proj.ID,
		Title:     "Run verification",
		Body:      "Please run tests",
	}, "codex", nil)
	if err != nil {
		t.Fatalf("create task: %v", err)
	}
	if entry1 == nil {
		t.Fatalf("expected agent reply entry")
	}

	// Wait for pending approval to appear
	var appr ApprovalRequest
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		list := mgr.PendingApprovals(task.ID)
		if len(list) == 1 {
			appr = list[0]
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	if appr.ApprovalID == "" {
		t.Fatalf("timed out waiting for approval request")
	}
	if appr.Kind != "command" || appr.Command != "go test ./..." {
		t.Fatalf("unexpected approval payload: %+v", appr)
	}

	// Submit approval decision
	if err := mgr.SubmitApproval(ctx, task.ID, appr.ApprovalID, "accept"); err != nil {
		t.Fatalf("submit approval: %v", err)
	}

	// Wait for task to transition to in_review
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		tk, err := st.GetAgentTask(ctx, task.ID)
		if err == nil && tk.Status == store.AgentTaskStatusInReview {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	tkAfter, _ := st.GetAgentTask(ctx, task.ID)
	if tkAfter.Status != store.AgentTaskStatusInReview {
		t.Fatalf("expected task status in_review, got %q", tkAfter.Status)
	}

	reloadedEntry1, _ := st.GetAgentTaskEntry(ctx, entry1.ID)
	if !strings.Contains(reloadedEntry1.Content, "decision=accept") {
		t.Fatalf("unexpected entry1 content: %q", reloadedEntry1.Content)
	}

	// Verify persisted NDJSON replay log
	evts, err := mgr.ReadEntryEvents(ctx, entry1.ID, 0)
	if err != nil || len(evts) < 3 {
		t.Fatalf("expected persisted events, got %d (err=%v)", len(evts), err)
	}

	// Verify session saved for incremental resume
	sess, err := st.GetAgentTaskSession(ctx, task.ID, "codex")
	if err != nil || sess.ExternalSessionID != "thr_mock_001" {
		t.Fatalf("expected saved session thr_mock_001, got %+v (err=%v)", sess, err)
	}

	// Verify portal notifications were created (waiting_approval + completed)
	notifs, _, err := st.ListNotifications(ctx, 10)
	if err != nil || len(notifs) < 2 {
		t.Fatalf("expected at least 2 notifications, got %d (err=%v)", len(notifs), err)
	}

	// 2. Follow-up user review comment mentioning @{agent:codex} -> triggers thread/resume!
	codex.cmdFactory = mockCodexFactory(false)
	_, entry2, err := mgr.AddComment(ctx, task.ID, "@{agent:codex} 请再补一个边界用例", "", "", nil)
	if err != nil || entry2 == nil {
		t.Fatalf("add follow-up comment: err=%v entry=%+v", err, entry2)
	}

	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		e, err := st.GetAgentTaskEntry(ctx, entry2.ID)
		if err == nil && e.RunStatus == store.AgentRunStatusCompleted {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	reloadedEntry2, _ := st.GetAgentTaskEntry(ctx, entry2.ID)
	if !strings.Contains(reloadedEntry2.Content, "thr_mock_001") {
		t.Fatalf("expected resumed thread id thr_mock_001 in reply, got %q", reloadedEntry2.Content)
	}
}

func TestCodexUnattendedAutoApproves(t *testing.T) {
	tmp := t.TempDir()
	workDir := filepath.Join(tmp, "repo")
	_ = os.MkdirAll(workDir, 0o755)

	st, err := store.Open(filepath.Join(tmp, "mingyue.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	mgr := NewManager(st, nil, nil, tmp)
	defer mgr.Shutdown()

	codex := NewCodexAdapter()
	codex.cmdFactory = mockCodexFactory(true)
	mgr.RegisterAdapter(codex)

	ctx := context.Background()
	proj, err := st.CreateAgentProject(ctx, store.AgentProjectInput{
		Name:                "Auto",
		WorkDir:             workDir,
		DefaultApprovalMode: store.AgentApprovalModeUnattended,
	})
	if err != nil {
		t.Fatal(err)
	}

	task, entry, err := mgr.CreateTask(ctx, store.AgentTaskInput{
		ProjectID: proj.ID,
		Title:     "Unattended run",
		Body:      "Auto approve everything",
	}, "codex", nil)
	if err != nil || entry == nil {
		t.Fatalf("create unattended task: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		tk, _ := st.GetAgentTask(ctx, task.ID)
		if tk != nil && tk.Status == store.AgentTaskStatusInReview {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	e, _ := st.GetAgentTaskEntry(ctx, entry.ID)
	if e.RunStatus != store.AgentRunStatusCompleted || !strings.Contains(e.Content, "decision=accept") {
		t.Fatalf("expected auto-approved completion, got status=%q content=%q", e.RunStatus, e.Content)
	}
}

func TestDraftTaskDoesNotDispatchAndCustomProfileWithImageWorks(t *testing.T) {
	tmp := t.TempDir()
	workDir := filepath.Join(tmp, "repo")
	_ = os.MkdirAll(workDir, 0o755)

	st, err := store.Open(filepath.Join(tmp, "mingyue.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	mgr := NewManager(st, nil, nil, tmp)
	defer mgr.Shutdown()

	codex := NewCodexAdapter()
	codex.cmdFactory = mockCodexFactory(false)
	mgr.RegisterAdapter(codex)

	ctx := context.Background()
	proj, err := st.CreateAgentProject(ctx, store.AgentProjectInput{
		Name:                "DraftDemo",
		WorkDir:             workDir,
		DefaultApprovalMode: store.AgentApprovalModeUnattended,
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. Draft task with dispatchAgent="" must NOT dispatch (even though project default_agent is "codex")
	att, err := mgr.SaveAttachment(ctx, 1, "ui.png", strings.NewReader("\x89PNG\r\n\x1a\nfake-png-bytes"))
	if err != nil {
		t.Fatalf("save attachment: %v", err)
	}
	draft, entry, err := mgr.CreateTask(ctx, store.AgentTaskInput{
		ProjectID: proj.ID,
		Title:     "Half-baked idea",
		Body:      "Need to contact elan@192.168.100.200 later",
	}, "", &store.AttachmentSelection{OwnerID: 1, Uploads: []int64{att.ID}})
	if err != nil {
		t.Fatalf("draft task should not error: %v", err)
	}
	if entry != nil || draft.Status != store.AgentTaskStatusOpen || draft.ActiveAgent != "" {
		t.Fatalf("draft task must not dispatch: task=%+v entry=%+v", draft, entry)
	}

	// 2. Create custom profile with model & reasoning effort, then mention it via @{agent:codex-arch}
	_, err = st.CreateAgentProfile(ctx, store.AgentProfileInput{
		Slug:            "codex-arch",
		Name:            "架构师",
		CLIType:         "codex",
		Model:           "gpt-5.4",
		ReasoningEffort: "high",
	})
	if err != nil {
		t.Fatalf("create profile: %v", err)
	}

	_, agentEntry, err := mgr.AddComment(ctx, draft.ID, "请 @{agent:codex-arch} 看下这张截图", "", "", nil)
	if err != nil || agentEntry == nil {
		t.Fatalf("dispatch custom profile: err=%v entry=%+v", err, agentEntry)
	}

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		e, _ := st.GetAgentTaskEntry(ctx, agentEntry.ID)
		if e != nil && e.RunStatus == store.AgentRunStatusCompleted {
			var summary RunSummary
			if err := json.Unmarshal([]byte(e.SummaryJSON), &summary); err != nil || summary.Selection == nil || summary.Selection.Status != "accepted" || summary.Selection.Requested != "gpt-5.4" {
				t.Fatalf("missing CLI confirmation state: %s", e.SummaryJSON)
			}
			if !strings.Contains(e.Content, "model=gpt-5.4") || !strings.Contains(e.Content, "effort=high") || !strings.Contains(e.Content, "img=true") {
				t.Fatalf("expected model, effort, and localImage passed to codex, got: %q", e.Content)
			}
			return
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for custom profile run")
}

func TestDispatchTaskLatestOnly(t *testing.T) {
	tmp := t.TempDir()
	workDir := filepath.Join(tmp, "repo")
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		t.Fatal(err)
	}

	st, err := store.Open(filepath.Join(tmp, "mingyue.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	hub := events.NewHub()
	notifier := notify.NewService(st, hub)
	mgr := NewManager(st, hub, notifier, tmp)
	defer mgr.Shutdown()

	codex := NewCodexAdapter()
	codex.cmdFactory = mockCodexFactory(false)
	mgr.RegisterAdapter(codex)

	ctx := context.Background()
	proj, err := st.CreateAgentProject(ctx, store.AgentProjectInput{
		Name:                "DispatchDemo",
		WorkDir:             workDir,
		DefaultAgent:        "codex",
		DefaultApprovalMode: store.AgentApprovalModeUnattended,
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	// 1. Draft task (no replies yet): DispatchTask should dispatch from Floor #1.
	draft, entry, err := mgr.CreateTask(ctx, store.AgentTaskInput{
		ProjectID: proj.ID,
		Title:     "Draft waiting for assignment",
		Body:      "Initial requirement without mention",
	}, "", nil)
	if err != nil || entry != nil {
		t.Fatalf("expected clean draft task, err=%v entry=%+v", err, entry)
	}

	firstReply, err := mgr.DispatchTask(ctx, draft.ID, "codex", "")
	if err != nil || firstReply == nil {
		t.Fatalf("expected draft dispatch to succeed: err=%v entry=%+v", err, firstReply)
	}

	waitDone := func(entryID int64) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			e, _ := st.GetAgentTaskEntry(ctx, entryID)
			if e != nil && e.RunStatus == store.AgentRunStatusCompleted {
				return
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatalf("timed out waiting for entry %d to complete", entryID)
	}
	waitDone(firstReply.ID)

	// 2. Latest entry is now agent_reply: DispatchTask MUST be rejected.
	if _, err := mgr.DispatchTask(ctx, draft.ID, "codex", ""); err == nil {
		t.Fatalf("expected DispatchTask to fail when latest entry is agent_reply")
	}

	// 3. Add a plain user comment without @mention, then DispatchTask should succeed without creating an extra user_comment.
	userEntry, agentEntry, err := mgr.AddComment(ctx, draft.ID, "补充一个验收标准，先记下来", "", "", nil)
	if err != nil || userEntry == nil || agentEntry != nil {
		t.Fatalf("expected plain user comment without dispatch: err=%v user=%+v agent=%+v", err, userEntry, agentEntry)
	}

	secondReply, err := mgr.DispatchTask(ctx, draft.ID, "codex", "")
	if err != nil || secondReply == nil {
		t.Fatalf("expected DispatchTask on latest user_comment to succeed: err=%v entry=%+v", err, secondReply)
	}
	waitDone(secondReply.ID)

	entries, err := st.ListAgentTaskEntries(ctx, draft.ID)
	if err != nil {
		t.Fatalf("list entries: %v", err)
	}
	// Expect exactly 3 entries: agent_reply #1, user_comment, agent_reply #2
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}
}

func TestSummarizeNotificationText(t *testing.T) {
	raw := "bash -lc '\n  echo first line\n\n\techo second line   with spaces\n'"
	got := summarizeNotificationText(raw, 200)
	want := "bash -lc ' echo first line echo second line with spaces '"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}

	chinese := "这是一段包含非常长内容的测试命令输出用于验证中文字符按符文安全截断不会产生乱码"
	truncated := summarizeNotificationText(chinese, 10)
	if len([]rune(truncated)) != 11 || !strings.HasSuffix(truncated, "…") {
		t.Fatalf("expected 10 runes + ellipsis, got %q (len=%d)", truncated, len([]rune(truncated)))
	}
}
