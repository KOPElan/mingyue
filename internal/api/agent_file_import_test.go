//go:build linux

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/service/agents"
	"github.com/KOPElan/mingyue/internal/store"
)

// Inspect a run while its private input directory still exists.
type snapshotAdapter struct {
	stubCodexAdapter
	got chan string
}

func (a *snapshotAdapter) RunTurn(_ context.Context, req agents.TurnRequest, _ func(agents.Event)) (*agents.TurnResult, error) {
	result := "missing private input"
	if len(req.Attachments) == 1 {
		path := req.Attachments[0].StoragePath
		data, err := os.ReadFile(path)
		if err == nil && strings.Contains(path, ".inputs-") && strings.Contains(req.Prompt, path) {
			result = string(data)
		}
	}
	a.got <- result
	return &agents.TurnResult{Status: store.AgentRunStatusCompleted, FinalText: "ok"}, nil
}

func TestAgentFileImport(t *testing.T) {
	srv, ts, st, home := newMobileAuthTestServer(t)
	cookie := setupAdminCookie(t, ts.URL)
	ctx := t.Context()
	mgr := srv.deps.AgentManager
	defer mgr.Shutdown()
	adapter := &snapshotAdapter{got: make(chan string, 1)}
	mgr.RegisterAdapter(adapter)

	const endpoint = "/agents/attachments/import"
	const content = "original project notes"
	path := filepath.Join(home, "report.png") // deliberately mislabeled
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	call := func(method, route string, body any, auth string, code int) []byte {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatal(err)
			}
		}
		req, err := http.NewRequest(method, ts.URL+"/api/v1"+strings.TrimPrefix(route, "/api/v1"), &buf)
		if err != nil {
			t.Fatal(err)
		}
		switch auth {
		case "session":
			req.AddCookie(cookie)
		case "":
		default:
			req.Header.Set("Authorization", "Bearer "+auth)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != code {
			t.Fatalf("%s %s: want %d, got %d (%v): %s", method, route, code, resp.StatusCode, err, data)
		}
		return data
	}
	var listing FileListOutput
	if err := json.Unmarshal(call("GET", "/files/list", nil, "session", 200), &listing.Body); err != nil {
		t.Fatal(err)
	}
	var meta map[string]any
	for _, file := range listing.Body.Entries {
		if file.Path == path {
			meta = map[string]any{"path": file.Path, "size": file.Size, "mod_time": file.ModTime, "version": file.Version}
		}
	}
	if meta == nil || meta["version"] == "" {
		t.Fatal("missing file version")
	}
	call("POST", endpoint, meta, "", 401)
	call("POST", endpoint, meta, "session", 403)
	if err := bootstrap.SetFeatureEnabled(srv.deps.Paths.FeaturesFile, "agents", true, "test"); err != nil {
		t.Fatal(err)
	}
	user, err := st.ValidateSession(ctx, cookie.Value)
	if err != nil {
		t.Fatal(err)
	}
	for _, scope := range []string{"readonly", "anydrop"} {
		token, err := st.CreateAPIToken(ctx, user.ID, "limited", scope, 1)
		if err != nil {
			t.Fatal(err)
		}
		call("POST", endpoint, meta, token.RawToken, 403)
	}
	meta["size"] = store.MaxAgentFileBytes + 1
	call("POST", endpoint, meta, "session", 422)
	meta["size"] = len(content)
	meta["path"] = "/etc/hosts"
	call("POST", endpoint, meta, "session", 400)
	meta["path"] = path
	stage := func() store.AgentAttachment {
		t.Helper()
		raw := call("POST", endpoint, meta, "session", 200)
		var out AgentFileImportOutput
		if err := json.Unmarshal(raw, &out.Body); err != nil {
			t.Fatal(err)
		}
		att := out.Body.Attachment
		if att.ID <= 0 || att.TaskID != 0 || att.Filename != "report.png" || att.IsImage || !strings.HasPrefix(att.MimeType, "text/plain") || bytes.Contains(raw, []byte(home)) {
			t.Fatalf("unexpected staged file %s", raw)
		}
		return att
	}
	cancelled, draft, run := stage(), stage(), stage()
	if tasks, err := st.ListAgentTasks(ctx, store.AgentTaskFilter{}); err != nil || len(tasks) != 0 {
		t.Fatalf("implicit task: %v %v", tasks, err)
	}
	if _, f, err := st.OpenAgentDownload(ctx, draft.ID, user.ID+1); err == nil {
		f.Close()
		t.Fatal("unbound file available to another account")
	}
	if err := os.WriteFile(path, []byte("different"), 0600); err != nil {
		t.Fatal(err)
	}
	call("POST", endpoint, meta, "session", 409)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	call("POST", endpoint, meta, "session", 409)
	project, err := st.CreateAgentProject(ctx, store.AgentProjectInput{Name: "Demo", WorkDir: home})
	if err != nil {
		t.Fatal(err)
	}
	input := map[string]any{"project_id": project.ID, "title": "Review", "body": "", "attachment_ids": []int64{draft.ID}}
	var task AgentTaskCreateOutput
	if err := json.Unmarshal(call("POST", "/agents/tasks", input, "session", 200), &task.Body); err != nil || task.Body.Entry != nil || task.Body.Task.ID <= 0 {
		t.Fatal("draft did not remain a draft")
	}
	call("POST", "/agents/tasks", input, "session", 400)
	if tasks, err := st.ListAgentTasks(ctx, store.AgentTaskFilter{}); err != nil || len(tasks) != 1 {
		t.Fatal("duplicate attachment submission created another task")
	}
	input["attachment_ids"] = []int64{run.ID}
	input["dispatch_agent"] = "codex"
	call("POST", "/agents/tasks", input, "session", 200)
	select {
	case data := <-adapter.got:
		if data != content {
			t.Fatalf("wrong run input: %s", data)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("agent never received the snapshot")
	}
	if _, err := st.CleanAttachments(ctx, time.Now().Add(2*store.AttachmentGrace)); err != nil {
		t.Fatal(err)
	}
	call("GET", cancelled.URL, nil, "session", 404)
	if string(call("GET", draft.URL, nil, "session", 200)) != content {
		t.Fatal("bound copy changed after cleanup")
	}
}
