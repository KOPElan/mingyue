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

// TestHelperACPMockServer acts as a fake ACP stdio JSON-RPC 2.0 server when MINGYUE_ACP_MOCK=1 is set.
func TestHelperACPMockServer(t *testing.T) {
	if os.Getenv("MINGYUE_ACP_MOCK") != "1" {
		return
	}

	write := func(v any) {
		raw, _ := json.Marshal(v)
		_, _ = os.Stdout.Write(append(raw, '\n'))
	}

	mode := os.Getenv("MINGYUE_MOCK_MODE")
	reader := bufio.NewReader(os.Stdin)
	var sessionID = "acp-sess-1"
	var gotModel, gotEffort string
	var sawImage bool
	var pendingPerm bool
	var gotOutcomeOption string
	var loadedSession bool

	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			os.Exit(0)
		}
		trimmed := strings.TrimSpace(string(line))
		if trimmed == "" {
			continue
		}
		var env rpcEnvelope
		if json.Unmarshal([]byte(trimmed), &env) != nil {
			continue
		}

		// Permission response from client
		if env.Method == "" && pendingPerm && normalizeJSONID(env.ID) == "501" {
			pendingPerm = false
			var res struct {
				Outcome struct {
					Outcome  string `json:"outcome"`
					OptionID string `json:"optionId"`
				} `json:"outcome"`
			}
			_ = json.Unmarshal(env.Result, &res)
			gotOutcomeOption = res.Outcome.OptionID
			if res.Outcome.Outcome != "selected" || gotOutcomeOption == "" {
				write(map[string]any{
					"jsonrpc": "2.0",
					"id":      999,
					"error":   map[string]any{"code": -32000, "message": "unexpected permission outcome"},
				})
				os.Exit(1)
			}
			write(map[string]any{
				"jsonrpc": "2.0",
				"method":  "session/update",
				"params": map[string]any{
					"sessionId": sessionID,
					"update": map[string]any{
						"sessionUpdate": "tool_call_update",
						"toolCallId":    "tc_1",
						"status":        "completed",
						"content":       []map[string]any{{"type": "content", "content": map[string]any{"type": "text", "text": "ok"}}},
					},
				},
			})
			reply := fmt.Sprintf("ACP done (model=%s, effort=%s, img=%v, opt=%s, loaded=%v)", gotModel, gotEffort, sawImage, gotOutcomeOption, loadedSession)
			write(map[string]any{
				"jsonrpc": "2.0",
				"method":  "session/update",
				"params": map[string]any{
					"sessionId": sessionID,
					"update": map[string]any{
						"sessionUpdate": "agent_message_chunk",
						"content":       map[string]any{"type": "text", "text": reply},
					},
				},
			})
			write(map[string]any{
				"jsonrpc": "2.0",
				"id":      json.RawMessage(pendingPromptID),
				"result":  map[string]any{"stopReason": "end_turn"},
			})
			os.Exit(0)
		}

		var params map[string]any
		_ = json.Unmarshal(env.Params, &params)

		switch env.Method {
		case "initialize":
			write(map[string]any{
				"jsonrpc": "2.0",
				"id":      json.RawMessage(env.ID),
				"result": map[string]any{
					"protocolVersion": 1,
					"agentCapabilities": map[string]any{
						"loadSession": true,
						"promptCapabilities": map[string]any{
							"image": true,
						},
					},
				},
			})
		case "session/new":
			write(map[string]any{
				"jsonrpc": "2.0",
				"id":      json.RawMessage(env.ID),
				"result": map[string]any{
					"sessionId": sessionID,
					"configOptions": []map[string]any{
						{"id": "cfg-model", "category": "model"},
						{"id": "cfg-effort", "category": "thought_level"},
					},
				},
			})
		case "session/load":
			loadedSession = true
			sessionID = extractString(params, "sessionId")
			// Emit historical replay chunk BEFORE responding to session/load!
			// Client MUST suppress this during history replay.
			write(map[string]any{
				"jsonrpc": "2.0",
				"method":  "session/update",
				"params": map[string]any{
					"sessionId": sessionID,
					"update": map[string]any{
						"sessionUpdate": "agent_message_chunk",
						"content":       map[string]any{"type": "text", "text": "STALE_REPLAY_TEXT"},
					},
				},
			})
			write(map[string]any{
				"jsonrpc": "2.0",
				"id":      json.RawMessage(env.ID),
				"result": map[string]any{
					"configOptions": []map[string]any{
						{"id": "cfg-model", "category": "model"},
						{"id": "cfg-effort", "category": "thought_level"},
					},
				},
			})
		case "session/set_config_option":
			cfgID := extractString(params, "configId")
			val := extractString(params, "value")
			if cfgID == "cfg-model" {
				gotModel = val
			} else if cfgID == "cfg-effort" {
				gotEffort = val
			}
			write(map[string]any{
				"jsonrpc": "2.0",
				"id":      json.RawMessage(env.ID),
				"result":  map[string]any{},
			})
		case "session/cancel":
			if mode == "stall" {
				time.Sleep(10 * time.Second)
			}
			_ = os.WriteFile("cancelled", []byte("ok"), 0600)
			write(map[string]any{"jsonrpc": "2.0", "id": pendingPromptID, "result": map[string]any{"stopReason": "cancelled"}})
		case "session/prompt":
			pendingPromptID = append([]byte(nil), env.ID...)
			if mode == "cancel" || mode == "stall" {
				write(map[string]any{"jsonrpc": "2.0", "method": "session/update", "params": map[string]any{"sessionId": sessionID, "update": map[string]any{"sessionUpdate": "agent_message_chunk", "content": map[string]any{"type": "text", "text": "ready"}}}})
				continue
			}
			if blocks, ok := params["prompt"].([]any); ok {
				for _, b := range blocks {
					if bm, ok := b.(map[string]any); ok && extractString(bm, "type") == "image" && extractString(bm, "data") != "" {
						sawImage = true
					}
				}
			}
			write(map[string]any{
				"jsonrpc": "2.0",
				"method":  "session/update",
				"params": map[string]any{
					"sessionId": sessionID,
					"update": map[string]any{
						"sessionUpdate": "agent_thought_chunk",
						"content":       map[string]any{"type": "text", "text": "Thinking..."},
					},
				},
			})
			write(map[string]any{
				"jsonrpc": "2.0",
				"method":  "session/update",
				"params": map[string]any{
					"sessionId": sessionID,
					"update": map[string]any{
						"sessionUpdate": "tool_call",
						"toolCallId":    "tc_1",
						"kind":          "execute",
						"title":         "Run go test",
						"rawInput":      map[string]any{"command": "go test ./..."},
					},
				},
			})
			pendingPerm = true
			write(map[string]any{
				"jsonrpc": "2.0",
				"id":      501,
				"method":  "session/request_permission",
				"params": map[string]any{
					"sessionId": sessionID,
					"toolCall": map[string]any{
						"toolCallId": "tc_1",
						"kind":       "execute",
						"title":      "Run go test",
						"rawInput":   map[string]any{"command": "go test ./..."},
					},
					"options": []map[string]any{
						{"optionId": "allow_once", "name": "Allow once", "kind": "allow_once"},
						{"optionId": "allow_always", "name": "Allow always", "kind": "allow_always"},
						{"optionId": "reject_once", "name": "Reject once", "kind": "reject_once"},
					},
				},
			})
			if mode == "disconnect" {
				for n := 0; n < 500; n++ {
					if _, err := os.Stat("waiting"); err == nil {
						break
					}
					time.Sleep(5 * time.Millisecond)
				}
				_ = os.Stdout.Close()
				return
			}
		}
	}
}

var pendingPromptID json.RawMessage

func mockACPFactory() func(ctx context.Context, _ string, _ []string, workDir string, env []string) *exec.Cmd {
	return func(ctx context.Context, _ string, _ []string, workDir string, env []string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=TestHelperACPMockServer")
		cmd.Dir = workDir
		cmd.Env = append(env, "MINGYUE_ACP_MOCK=1")
		return cmd
	}
}

func TestACPAntigravityApprovalAndResumeSuppressesReplay(t *testing.T) {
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

	agy := NewAntigravityAdapter()
	agy.cmdFactory = mockACPFactory()
	mgr.RegisterAdapter(agy)

	ctx := context.Background()
	proj, err := st.CreateAgentProject(ctx, store.AgentProjectInput{
		Name:                "ACPDemo",
		WorkDir:             workDir,
		DefaultAgent:        "antigravity",
		DefaultApprovalMode: store.AgentApprovalModeApproval,
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	// Custom Antigravity profile with model & reasoning effort
	_, err = st.CreateAgentProfile(ctx, store.AgentProfileInput{
		Slug:            "agy-neon",
		Name:            "Neon 架构师",
		CLIType:         "antigravity",
		Model:           "gemini-4-neon",
		ReasoningEffort: "high",
	})
	if err != nil {
		t.Fatalf("create profile: %v", err)
	}

	att, err := mgr.SaveAttachment(ctx, "screen.png", "image/png", strings.NewReader("fake-png"))
	if err != nil {
		t.Fatalf("save attachment: %v", err)
	}

	// 1. Create task & dispatch to agy-neon with approval required
	task, entry1, err := mgr.CreateTask(ctx, store.AgentTaskInput{
		ProjectID: proj.ID,
		Title:     "ACP test",
		Body:      "Inspect screenshot",
	}, "agy-neon", []int64{att.ID})
	if err != nil || entry1 == nil {
		t.Fatalf("create task failed: err=%v entry=%+v", err, entry1)
	}

	// Wait for permission approval request
	var appr ApprovalRequest
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		list := mgr.PendingApprovals(task.ID)
		if len(list) == 1 {
			appr = list[0]
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if appr.ApprovalID == "" {
		t.Fatalf("timed out waiting for ACP permission request")
	}

	if err := mgr.SubmitApproval(ctx, task.ID, appr.ApprovalID, "accept"); err != nil {
		t.Fatalf("submit approval failed: %v", err)
	}

	waitCompleted := func(entryID int64) *store.AgentTaskEntry {
		t.Helper()
		dl := time.Now().Add(5 * time.Second)
		for time.Now().Before(dl) {
			e, _ := st.GetAgentTaskEntry(ctx, entryID)
			if e != nil && (e.RunStatus == store.AgentRunStatusCompleted || e.RunStatus == store.AgentRunStatusFailed) {
				return e
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatalf("timed out waiting for entry %d", entryID)
		return nil
	}

	e1 := waitCompleted(entry1.ID)
	if e1.RunStatus != store.AgentRunStatusCompleted {
		t.Fatalf("expected completed, got %s content=%q summary=%s", e1.RunStatus, e1.Content, e1.SummaryJSON)
	}
	if !strings.Contains(e1.Content, "model=gemini-4-neon") || !strings.Contains(e1.Content, "effort=high") || !strings.Contains(e1.Content, "img=true") || !strings.Contains(e1.Content, "opt=allow_once") || !strings.Contains(e1.Content, "loaded=false") {
		t.Fatalf("unexpected turn 1 output: %q", e1.Content)
	}

	// 2. Follow-up comment resumes via session/load and MUST suppress replayed history text.
	_, entry2, err := mgr.AddComment(ctx, task.ID, "继续处理", "agy-neon", "", nil)
	if err != nil || entry2 == nil {
		t.Fatalf("follow-up comment failed: err=%v entry=%+v", err, entry2)
	}
	var appr2 ApprovalRequest
	deadline2 := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline2) {
		list := mgr.PendingApprovals(task.ID)
		if len(list) == 1 {
			appr2 = list[0]
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if appr2.ApprovalID == "" {
		t.Fatalf("timed out waiting for turn 2 ACP permission request")
	}
	if len(appr2.Options) != 3 || appr2.Options[1].Name != "Allow always" {
		t.Fatalf("missing option names: %+v", appr2)
	}
	for _, bad := range []string{"acceptForSession", "acp:unknown"} {
		if err := mgr.SubmitApproval(ctx, task.ID, appr2.ApprovalID, bad); err == nil {
			t.Fatal("unexpected approval", bad)
		}
	}
	if err := mgr.SubmitApproval(ctx, task.ID, appr2.ApprovalID, "acp:allow_always"); err != nil {
		t.Fatalf("submit turn 2 approval failed: %v", err)
	}
	e2 := waitCompleted(entry2.ID)
	if e2.RunStatus != store.AgentRunStatusCompleted {
		t.Fatalf("expected turn 2 completed, got %s summary=%s", e2.RunStatus, e2.SummaryJSON)
	}
	if strings.Contains(e2.Content, "STALE_REPLAY_TEXT") {
		t.Fatalf("turn 2 leaked replayed history text: %q", e2.Content)
	}
	if !strings.Contains(e2.Content, "loaded=true") || !strings.Contains(e2.Content, "opt=allow_always") {
		t.Fatalf("expected turn 2 to resume via session/load with allow_always, got: %q", e2.Content)
	}
}

func TestACPCopilotUnattendedAutoApprove(t *testing.T) {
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

	copilot := NewCopilotAdapter()
	copilot.cmdFactory = mockACPFactory()
	mgr.RegisterAdapter(copilot)

	ctx := context.Background()
	proj, err := st.CreateAgentProject(ctx, store.AgentProjectInput{
		Name:                "CopilotDemo",
		WorkDir:             workDir,
		DefaultAgent:        "copilot",
		DefaultApprovalMode: store.AgentApprovalModeUnattended,
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	_, entry, err := mgr.CreateTask(ctx, store.AgentTaskInput{
		ProjectID: proj.ID,
		Title:     "Copilot unattended test",
		Body:      "Run checks automatically",
	}, "copilot", nil)
	if err != nil || entry == nil {
		t.Fatalf("create copilot task failed: err=%v entry=%+v", err, entry)
	}

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		e, _ := st.GetAgentTaskEntry(ctx, entry.ID)
		if e != nil && (e.RunStatus == store.AgentRunStatusCompleted || e.RunStatus == store.AgentRunStatusFailed) {
			if e.RunStatus != store.AgentRunStatusCompleted || !strings.Contains(e.Content, "opt=allow_once") {
				t.Fatalf("unexpected copilot result: status=%s content=%q summary=%s", e.RunStatus, e.Content, e.SummaryJSON)
			}
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for copilot unattended run")
}

func TestACPApprovalScope(t *testing.T) {
	once := ApprovalOption{"one", "Just once", "allow_once"}
	always := ApprovalOption{"remember", "Remember directory", "allow_always"}
	reject := ApprovalOption{"no", "No", "reject_once"}
	for _, tc := range []struct {
		decision string
		options  []ApprovalOption
		want     string
	}{
		{"accept", nil, ""}, {"accept", []ApprovalOption{always}, ""}, {"acceptForSession", []ApprovalOption{always}, ""},
		{"accept", []ApprovalOption{reject, always, once}, "one"}, {"decline", []ApprovalOption{reject, once}, "no"},
		{"acp:remember", []ApprovalOption{always}, "remember"}, {"acp:one", []ApprovalOption{once, once}, ""},
		{"acp:x", []ApprovalOption{{"x", "Unknown", "other"}}, ""}, {"cancel", []ApprovalOption{once}, ""},
	} {
		got := mapACPDecisionToOutcome(tc.decision, tc.options)
		if tc.want == "" && got["outcome"] != "cancelled" || tc.want != "" && got["optionId"] != tc.want {
			t.Errorf("%+v: %v", tc, got)
		}
	}
}

func TestACPCancelAndDisconnect(t *testing.T) {
	for _, mode := range []string{"cancel", "stall", "disconnect"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			adapter := NewCopilotAdapter()
			adapter.cmdFactory = mockACPFactory()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			done := make(chan struct{})
			req := TurnRequest{WorkDir: dir, Settings: store.AgentSettings{CustomEnv: map[string]string{"MINGYUE_MOCK_MODE": mode}},
				WaitApproval: func(ctx context.Context, _ ApprovalRequest) (string, error) {
					defer close(done)
					if err := os.WriteFile(filepath.Join(dir, "waiting"), nil, 0600); err != nil {
						t.Error(err)
					}
					<-ctx.Done()
					return "cancel", ctx.Err()
				}}
			result, err := adapter.RunTurn(ctx, req, func(e Event) {
				if e.Text == "ready" {
					cancel()
				}
			})
			if mode == "disconnect" {
				if err == nil {
					t.Fatal("expected connection failure")
				}
				select {
				case <-done:
				default:
					t.Fatal("approval callback outlived RunTurn")
				}
				return
			}
			if ctx.Err() != context.Canceled || err != nil || result.Status != store.AgentRunStatusCancelled {
				t.Fatalf("cancel: %+v %v ctx=%v", result, err, ctx.Err())
			}
			if mode == "cancel" {
				if _, err := os.Stat(filepath.Join(dir, "cancelled")); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
