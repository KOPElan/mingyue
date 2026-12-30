package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/config"
	"github.com/KOPElan/mingyue/internal/service/agents"
	"github.com/KOPElan/mingyue/internal/store"
)

type stubCodexAdapter struct{}

func (s *stubCodexAdapter) ID() string { return "codex" }
func (s *stubCodexAdapter) Info() agents.AgentInfo {
	return agents.AgentInfo{ID: "codex", Name: "Codex CLI", Supported: true, Installed: true, Version: "codex-test 1.0"}
}
func (s *stubCodexAdapter) Detect(_ context.Context, _ store.AgentSettings) agents.AgentInfo {
	return s.Info()
}
func (s *stubCodexAdapter) RunTurn(_ context.Context, req agents.TurnRequest, emit func(agents.Event)) (*agents.TurnResult, error) {
	emit(agents.Event{Type: agents.EventTypeTextDelta, Text: "Stub reply for: " + req.Prompt})
	return &agents.TurnResult{
		ExternalSessionID: "stub_thread_1",
		FinalText:         "Stub reply done",
		Status:            store.AgentRunStatusCompleted,
	}, nil
}

func TestAgentsAPILifecycle(t *testing.T) {
	tmp := t.TempDir()
	workDir := filepath.Join(tmp, "project-a")
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		t.Fatal(err)
	}

	paths := config.ResolvePaths(true, filepath.Join(tmp, "data"), filepath.Join(tmp, "features.json"), filepath.Join(tmp, "helper.sock"))
	st, err := store.Open(paths.DBPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	// Initialize admin user & session
	u, err := st.InitializeSetup(context.Background(), store.SetupParams{
		Username:    "admin",
		DisplayName: "Admin",
		Password:    "password123",
		PortalTitle: "MingYue Test",
	})
	if err != nil {
		t.Fatalf("init system: %v", err)
	}
	rawTok, _, err := st.CreateSession(context.Background(), u.ID, "test", "127.0.0.1", time.Hour)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	mgr := agents.NewManager(st, nil, nil, paths.DataDir)
	mgr.RegisterAdapter(&stubCodexAdapter{})

	srv, err := NewServer(Dependencies{
		Paths:        paths,
		Store:        st,
		AgentManager: mgr,
	})
	if err != nil {
		t.Fatalf("new server: %v", err)
	}

	doJSON := func(method, path string, body any) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, path, &buf)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://example.com")
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: rawTok})
		rec := httptest.NewRecorder()
		srv.Router.ServeHTTP(rec, req)
		return rec
	}

	// 1. Locked by default -> POST project returns 403
	rec := doJSON(http.MethodPost, "/api/v1/agents/projects", map[string]any{
		"name":     "Project A",
		"work_dir": workDir,
	})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when agents feature disabled, got %d: %s", rec.Code, rec.Body.String())
	}

	// 2. Enable feature -> create project succeeds
	if err := bootstrap.SetFeatureEnabled(paths.FeaturesFile, "agents", true, "test"); err != nil {
		t.Fatal(err)
	}
	saveSettings := func(body map[string]any) store.AgentSettings {
		t.Helper()
		rec := doJSON(http.MethodPut, "/api/v1/agents/settings", body)
		if rec.Code != http.StatusOK {
			t.Fatalf("settings: HTTP %d", rec.Code)
		}
		cfg, err := st.GetAgentSettings(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	saveSettings(map[string]any{"copilot_bin": "/test/copilot", "antigravity_bin": "/test/agy", "custom_env": map[string]string{"LABEL": "test"}})
	cfg := saveSettings(map[string]any{"codex_bin": "codex"})
	if cfg.CustomEnv["LABEL"] != "test" || cfg.AntigravityBin != "/test/agy" || cfg.CopilotBin != "/test/copilot" {
		t.Fatal("partial save erased omitted settings")
	}
	cfg = saveSettings(map[string]any{"custom_env": map[string]string{}, "antigravity_bin": ""})
	if len(cfg.CustomEnv) != 0 || cfg.AntigravityBin != "" || cfg.CopilotBin != "/test/copilot" {
		t.Fatal("explicit reset not respected")
	}

	rec = doJSON(http.MethodPost, "/api/v1/agents/projects", map[string]any{
		"name":                  "Project A",
		"work_dir":              workDir,
		"default_agent":         "codex",
		"default_approval_mode": "unattended",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 creating project, got %d: %s", rec.Code, rec.Body.String())
	}
	var proj store.AgentProject
	if err := json.Unmarshal(rec.Body.Bytes(), &proj); err != nil || proj.ID == 0 {
		t.Fatalf("decode project: %v (%s)", err, rec.Body.String())
	}

	// 2b. Creating a project with a brand-new directory automatically creates it on disk
	newProjDir := filepath.Join(tmp, "auto-created-project")
	rec = doJSON(http.MethodPost, "/api/v1/agents/projects", map[string]any{
		"name":     "Auto Dir Project",
		"work_dir": newProjDir,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 auto-creating project dir, got %d: %s", rec.Code, rec.Body.String())
	}
	if stInfo, err := os.Stat(newProjDir); err != nil || !stInfo.IsDir() {
		t.Fatalf("expected directory %s to be auto-created", newProjDir)
	}

	// 3. Create task & dispatch to stub codex
	rec = doJSON(http.MethodPost, "/api/v1/agents/tasks", map[string]any{
		"project_id":     proj.ID,
		"title":          "Test API task",
		"body":           "Verify end-to-end API",
		"dispatch_agent": "codex",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 creating task, got %d: %s", rec.Code, rec.Body.String())
	}
	var created struct {
		Task          store.AgentTask       `json:"task"`
		Entry         *store.AgentTaskEntry `json:"entry"`
		DispatchError string                `json:"dispatch_error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create task: %v", err)
	}
	if created.DispatchError != "" || created.Task.ID == 0 || created.Entry == nil {
		t.Fatalf("unexpected create task result: %+v", created)
	}

	// 4. Status & profiles endpoint works + create custom profile
	rec = doJSON(http.MethodGet, "/api/v1/agents/status", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on status, got %d", rec.Code)
	}
	rec = doJSON(http.MethodPost, "/api/v1/agents/profiles", map[string]any{
		"slug":             "codex-fast",
		"name":             "快速 Codex",
		"cli_type":         "codex",
		"model":            "gpt-5.4-mini",
		"reasoning_effort": "low",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 creating profile, got %d: %s", rec.Code, rec.Body.String())
	}

	// 5. Draft task (no dispatch_agent) stays open without running CLI + can be edited
	rec = doJSON(http.MethodPost, "/api/v1/agents/tasks", map[string]any{
		"project_id": proj.ID,
		"title":      "Draft idea",
		"body":       "Still thinking...",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 creating draft task, got %d: %s", rec.Code, rec.Body.String())
	}
	var draftRes struct {
		Task          store.AgentTask       `json:"task"`
		Entry         *store.AgentTaskEntry `json:"entry"`
		DispatchError string                `json:"dispatch_error"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &draftRes)
	if draftRes.Entry != nil || draftRes.DispatchError != "" || draftRes.Task.ActiveAgent != "" {
		t.Fatalf("draft task should not dispatch: %+v", draftRes)
	}
	rec = doJSON(http.MethodPut, "/api/v1/agents/tasks/2", map[string]any{
		"title": "Draft idea updated",
		"body":  "Added details",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 updating draft task, got %d: %s", rec.Code, rec.Body.String())
	}

	// Handoff a private note file to a draft without uploading it again.
	file, err := st.StageNoteFile(t.Context(), u.ID, "plan.txt", "text/plain", []byte("release plan"))
	if err != nil {
		t.Fatal(err)
	}
	create := func(id int64) *httptest.ResponseRecorder {
		return doJSON(http.MethodPost, "/api/v1/agents/tasks", map[string]any{
			"project_id": proj.ID, "title": "Handoff", "body": "",
			"attachment_refs": []store.AttachmentRef{{Source: "note", ID: id}},
		})
	}
	if rec = create(file.ID + 999); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid reference: %d %s", rec.Code, rec.Body.String())
	}
	if rec = create(file.ID); rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &draftRes) != nil {
		t.Fatalf("handoff: %d %s", rec.Code, rec.Body.String())
	}
	links, err := st.ListAgentAttachmentsByTask(t.Context(), draftRes.Task.ID)
	if err != nil || len(links) != 1 {
		t.Fatalf("handoff links: %+v %v", links, err)
	}
	rec = doJSON(http.MethodGet, links[0].URL, nil)
	if rec.Code != http.StatusOK || rec.Body.String() != "release plan" || rec.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("handoff download: %d %s", rec.Code, rec.Body.String())
	}

	// 6. Archive & unarchive project + close task
	rec = doJSON(http.MethodPost, "/api/v1/agents/projects/1/archive", map[string]any{"archived": true})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 archiving project, got %d: %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(http.MethodPost, "/api/v1/agents/tasks/1/status", map[string]any{"status": "closed"})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 closing task, got %d: %s", rec.Code, rec.Body.String())
	}
}

type queuedAPIAdapter struct {
	stubCodexAdapter
	stop chan struct{}
}

func (s *queuedAPIAdapter) RunTurn(ctx context.Context, req agents.TurnRequest, emit func(agents.Event)) (*agents.TurnResult, error) {
	select {
	case <-s.stop:
		return &agents.TurnResult{FinalText: "completed"}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestAgentsQueueAPI(t *testing.T) {
	srv, ts, st, tmp := newMobileAuthTestServer(t)
	cookie := setupAdminCookie(t, ts.URL)
	if err := bootstrap.SetFeatureEnabled(srv.deps.Paths.FeaturesFile, "agents", true, "test"); err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	mgr := srv.deps.AgentManager
	mgr.RegisterAdapter(&queuedAPIAdapter{stop: stop})
	defer mgr.Shutdown()
	project, err := st.CreateAgentProject(context.Background(), store.AgentProjectInput{Name: "API", WorkDir: tmp})
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, path string, body any, code int) []byte {
		t.Helper()
		data, _ := json.Marshal(body)
		req, err := http.NewRequest(method, ts.URL+"/api/v1/agents/tasks"+path, bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		req.AddCookie(cookie)
		req.Header.Set("Content-Type", "application/json")
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		buf := new(bytes.Buffer)
		if _, err := buf.ReadFrom(resp.Body); err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != code {
			t.Fatalf("%s %s: %d %s", method, path, resp.StatusCode, buf)
		}
		return buf.Bytes()
	}
	create := func(name string) store.AgentTask {
		raw := request("POST", "", map[string]any{"project_id": project.ID, "title": name, "body": name, "dispatch_agent": "codex"}, 200)
		var res AgentTaskCreateOutput
		if err := json.Unmarshal(raw, &res.Body); err != nil || res.Body.DispatchError != "" || res.Body.Entry == nil {
			t.Fatalf("unexpected task: %s", raw)
		}
		return res.Body.Task
	}
	first := create("run")
	second := create("wait")
	if second.Queue == nil || second.Queue.PreviousTaskID != first.ID {
		t.Fatalf("missing predecessor: %+v", second)
	}
	raw := request("GET", "?inbox=true", nil, 200)
	var inbox AgentTasksListOutput
	if err := json.Unmarshal(raw, &inbox.Body); err != nil || inbox.Body.Summary.QueuedCount != 1 || len(inbox.Body.Tasks) != 2 {
		t.Fatalf("inbox: %s", raw)
	}
	action := fmt.Sprintf("/%d/queue", second.ID)
	request("POST", action, map[string]any{"entry_id": second.Queue.EntryID, "action": "resume"}, 409)
	request("POST", action, map[string]any{"entry_id": second.Queue.EntryID, "action": "cancel"}, 200)
	request("POST", action, map[string]any{"entry_id": second.Queue.EntryID, "action": "cancel"}, 409)
	request("POST", fmt.Sprintf("/%d/status", second.ID), map[string]any{"status": "running"}, 400)
	third := create("pause")
	if err := bootstrap.SetFeatureEnabled(srv.deps.Paths.FeaturesFile, "agents", false, "test"); err != nil {
		t.Fatal(err)
	}
	close(stop)
	retry := fmt.Sprintf("/%d/queue", third.ID)
	resume := map[string]any{"entry_id": third.Queue.EntryID, "action": "resume"}
	request("POST", retry, resume, 403)
	wait := func(status, reason string) {
		t.Helper()
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond * 5) {
			got, e := st.GetAgentTask(context.Background(), third.ID)
			if e == nil && got.Status == status && (reason == "" || got.Queue != nil && got.Queue.PauseReason == reason) {
				return
			}
		}
		t.Fatalf("expected %s/%s", status, reason)
	}
	wait("queued", "feature")
	if err := bootstrap.SetFeatureEnabled(srv.deps.Paths.FeaturesFile, "agents", true, "test"); err != nil {
		t.Fatal(err)
	}
	request("POST", retry, resume, 200)
	wait("in_review", "")
}

func TestAgentsWidgetSummary(t *testing.T) {
	srv, ts, st, home := newMobileAuthTestServer(t)
	cookie := setupAdminCookie(t, ts.URL)
	ctx := t.Context()
	get := func(latest, auth bool, code int) AgentsSummaryOutput {
		t.Helper()
		req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/agents/summary?include_latest=%t", ts.URL, latest), nil)
		if err != nil {
			t.Fatal(err)
		}
		if auth {
			req.AddCookie(cookie)
		}
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != code {
			t.Fatalf("unexpected response %d", resp.StatusCode)
		}
		var out AgentsSummaryOutput
		if code == 200 {
			var raw json.RawMessage
			if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(raw, []byte("PRIVATE")) || bytes.Contains(raw, []byte("work_dir")) {
				t.Fatalf("unnecessary task fields: %s", raw)
			}
			if err := json.Unmarshal(raw, &out.Body); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	get(true, false, 401)
	project, err := st.CreateAgentProject(ctx, store.AgentProjectInput{Name: "Demo", WorkDir: home})
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for _, title := range []string{"First", "Latest"} {
		task, err := st.CreateAgentTask(ctx, store.AgentTaskInput{ProjectID: project.ID, Title: title, Body: "PRIVATE"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = st.UpdateAgentTaskStatus(ctx, task.ID, store.AgentTaskStatusWaitingApproval, "codex", ""); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, task.ID)
	}
	if out := get(true, true, 200).Body; out.Enabled || out.LatestWaiting != nil {
		t.Fatal("disabled module exposed task")
	}
	if err := bootstrap.SetFeatureEnabled(srv.deps.Paths.FeaturesFile, "agents", true, "test"); err != nil {
		t.Fatal(err)
	}
	if out := get(false, true, 200).Body; out.LatestWaiting != nil || out.Summary.WaitingApprovalCount != 2 {
		t.Fatal("unexpected default summary")
	}
	for i := 1; i >= 0; i-- {
		out := get(true, true, 200).Body
		task := out.LatestWaiting
		if task == nil || task.ID != ids[i] || task.SeqNo != int64(i+1) || task.ProjectName != "Demo" || task.Title == "" || out.Summary.WaitingApprovalCount != i+1 {
			t.Fatalf("unexpected summary: %+v / %+v", out, task)
		}
		if _, err = st.UpdateAgentTaskStatus(ctx, ids[i], store.AgentTaskStatusRunning, "codex", ""); err != nil {
			t.Fatal(err)
		}
	}
	if out := get(true, true, 200).Body; out.Summary.WaitingApprovalCount != 0 || out.LatestWaiting != nil {
		t.Fatal("stale approval")
	}
}

func TestAgentTaskDeletionEvents(t *testing.T) {
	srv, ts, st, home := newMobileAuthTestServer(t)
	cookie := setupAdminCookie(t, ts.URL)
	if err := bootstrap.SetFeatureEnabled(srv.deps.Paths.FeaturesFile, "agents", true, "test"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	project, err := st.CreateAgentProject(ctx, store.AgentProjectInput{Name: "Demo", WorkDir: home})
	if err != nil {
		t.Fatal(err)
	}
	create := func(title string) int64 {
		t.Helper()
		task, err := st.CreateAgentTask(ctx, store.AgentTaskInput{ProjectID: project.ID, Title: title})
		if err != nil {
			t.Fatal(err)
		}
		return task.ID
	}
	closed := create("Closed")
	if _, err := st.UpdateAgentTaskStatus(ctx, closed, store.AgentTaskStatusClosed, "", ""); err != nil {
		t.Fatal(err)
	}
	task := create("Delete directly")
	create("Active")

	request := func(method, path string, status int) *http.Response {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, method, ts.URL+"/api/v1"+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.AddCookie(cookie)
		res, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != status {
			res.Body.Close()
			t.Fatalf("%s %s: got %d, want %d", method, path, res.StatusCode, status)
		}
		return res
	}
	res := request("GET", "/events", http.StatusOK)
	defer res.Body.Close()
	stream := bufio.NewScanner(res.Body)
	verify := func(key string, id int64, want store.AgentSummary) {
		t.Helper()
		var sum store.AgentSummary
		if err := json.Unmarshal([]byte(nextSyncEvent(t, stream, "agent.summary.updated")), &sum); err != nil || sum != want {
			t.Fatalf("unexpected post-delete summary: %+v, %v", sum, err)
		}
		raw := nextSyncEvent(t, stream, "agent.task.deleted")
		var target map[string]int64
		if err := json.Unmarshal([]byte(raw), &target); err != nil || len(target) != 1 || target[key] != id {
			t.Fatalf("expected only %s=%d, got %s", key, id, raw)
		}
	}
	path := fmt.Sprintf("/agents/tasks/%d", task)
	request("DELETE", path, http.StatusOK).Body.Close()
	verify("id", task, store.AgentSummary{ProjectCount: 1, OpenCount: 1, ClosedCount: 1})
	// The rejected deletion must not publish an extra summary or deletion.
	request("DELETE", path, http.StatusNotFound).Body.Close()
	request("DELETE", fmt.Sprintf("/agents/projects/%d", project.ID), http.StatusOK).Body.Close()
	verify("project_id", project.ID, store.AgentSummary{})
}
