//go:build linux

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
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

func agentFileCaller(t *testing.T, ts *httptest.Server, cookie *http.Cookie) func(string, string, any, string, int) []byte {
	return func(method, route string, body any, auth string, code int) []byte {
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

	call := agentFileCaller(t, ts, cookie)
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

func TestAgentFileReferences(t *testing.T) {
	srv, ts, st, home := newMobileAuthTestServer(t)
	cookie := setupAdminCookie(t, ts.URL)
	call := agentFileCaller(t, ts, cookie)
	ctx := t.Context()
	defer srv.deps.AgentManager.Shutdown()
	user, err := st.ValidateSession(ctx, cookie.Value)
	if err != nil {
		t.Fatal(err)
	}
	project, err := st.CreateAgentProject(ctx, store.AgentProjectInput{Name: "Demo", WorkDir: home})
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(home, "private-dir")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "report.png")
	commentFile := filepath.Join(dir, "reply.txt")
	editFile := filepath.Join(dir, "updated.md")
	for _, path := range []string{file, commentFile, editFile} {
		if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(file, file+".link"); err != nil {
		t.Fatal(err)
	}
	const tasks = "/agents/tasks"
	input := map[string]any{"project_id": project.ID, "title": "Live", "body": "", "server_paths": []string{file}}
	call("POST", tasks, input, "", 401)
	call("POST", tasks, input, "session", 403)
	if err := bootstrap.SetFeatureEnabled(srv.deps.Paths.FeaturesFile, "agents", true, "test"); err != nil {
		t.Fatal(err)
	}
	readonly, err := st.CreateAPIToken(ctx, user.ID, "limited", "readonly", 1)
	if err != nil {
		t.Fatal(err)
	}
	call("POST", tasks, input, readonly.RawToken, 403)
	input["server_paths"] = make([]string, 65)
	call("POST", tasks, input, "session", 422)
	for _, invalid := range []string{"", dir, file + ".link", file + ".missing", "/etc/hosts"} {
		input["server_paths"] = []string{file, invalid}
		call("POST", tasks, input, "session", 400)
	}
	if rows, err := st.ListAgentTasks(ctx, store.AgentTaskFilter{}); err != nil || len(rows) != 0 {
		t.Fatal("partial task persisted", rows, err)
	}
	upload, err := st.StageAgentFile(ctx, user.ID, "upload.txt", "text/plain", []byte("upload"))
	if err != nil {
		t.Fatal(err)
	}
	input["server_paths"] = []string{file, file}
	input["attachment_ids"] = []int64{upload.ID}
	var created AgentTaskCreateOutput
	if err := json.Unmarshal(call("POST", tasks, input, "session", 200), &created.Body); err != nil {
		t.Fatal(err)
	}
	task := created.Body.Task.ID
	target := fmt.Sprintf("%s/%d", tasks, task)
	call("PUT", target, map[string]any{"title": "Changed", "body": "", "server_paths": []string{file, editFile}}, "session", 200)
	call("POST", target+"/comments", map[string]any{"content": "", "server_paths": []string{commentFile}}, "session", 200)
	var out AgentTaskDetailOutput
	raw := call("GET", target, nil, "session", 200)
	if err := json.Unmarshal(raw, &out.Body); err != nil || bytes.Contains(raw, []byte(dir)) || len(out.Body.Attachments) != 4 {
		t.Fatalf("unexpected detail: %s %v", raw, err)
	}
	atts := out.Body.Attachments
	if atts[0].IsReference || !atts[1].IsReference || atts[1].IsImage || atts[1].Filename != "report.png" ||
		!atts[2].IsReference || atts[2].EntryID != 0 || !atts[3].IsReference || atts[3].EntryID == 0 {
		t.Fatal(atts)
	}
	if err := os.WriteFile(file, []byte("latest contents"), 0600); err != nil {
		t.Fatal(err)
	}
	call("GET", atts[1].URL, nil, "", 401)
	call("HEAD", atts[1].URL, nil, "", 401)
	call("HEAD", atts[1].URL, nil, "session", 200)
	if string(call("GET", atts[1].URL, nil, "session", 200)) != "latest contents" {
		t.Fatal("raw URL served a stale copy")
	}
	if err := os.Truncate(file, store.MaxAgentFileBytes+1); err != nil {
		t.Fatal(err)
	}
	call("GET", atts[1].URL, nil, "session", 404)
	input["server_paths"] = []string{file}
	call("POST", tasks, input, "session", 400)
	if err := os.WriteFile(file, []byte("live"), 0600); err != nil {
		t.Fatal(err)
	}
	link := func(task, id int64) string { return fmt.Sprintf("%s/%d/references/%d", tasks, task, id) }
	call("DELETE", link(task, upload.ID), nil, "session", 404)
	call("DELETE", link(task+1, atts[3].ID), nil, "session", 404)
	call("DELETE", link(task, atts[3].ID), nil, readonly.RawToken, 403)
	call("DELETE", link(task, atts[3].ID), nil, "session", 200)
	call("GET", atts[3].URL, nil, "session", 404)
	call("GET", upload.URL, nil, "session", 200)
	call("DELETE", target, nil, "session", 200)
	call("GET", atts[1].URL, nil, "session", 404)
	if _, err := st.CleanAttachments(ctx, time.Now().Add(2*store.AttachmentGrace)); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{file: "live", commentFile: "original", editFile: "original"} {
		if b, err := os.ReadFile(path); err != nil || string(b) != want {
			t.Fatal("cleanup changed original", path, err)
		}
	}
}

type referenceAdapter struct {
	stubCodexAdapter
	turn    chan agents.TurnRequest
	release chan struct{}
}

func (a *referenceAdapter) RunTurn(ctx context.Context, req agents.TurnRequest, _ func(agents.Event)) (*agents.TurnResult, error) {
	a.turn <- req
	select {
	case <-a.release:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return &agents.TurnResult{Status: store.AgentRunStatusCompleted, FinalText: "ok", ExternalSessionID: "live"}, nil
}

func TestAgentReferenceRun(t *testing.T) {
	srv, ts, st, home := newMobileAuthTestServer(t)
	call := agentFileCaller(t, ts, setupAdminCookie(t, ts.URL))
	ctx := t.Context()
	mgr := srv.deps.AgentManager
	defer mgr.Shutdown()
	adapter := &referenceAdapter{turn: make(chan agents.TurnRequest, 2), release: make(chan struct{})}
	mgr.RegisterAdapter(adapter)
	if err := bootstrap.SetFeatureEnabled(srv.deps.Paths.FeaturesFile, "agents", true, "test"); err != nil {
		t.Fatal(err)
	}
	project, err := st.CreateAgentProject(ctx, store.AgentProjectInput{Name: "Demo", WorkDir: home})
	if err != nil {
		t.Fatal(err)
	}
	fm := srv.deps.FileManager
	fm.SetAllowSystemDirs(true)
	file := filepath.Join(t.TempDir(), "live.txt")
	if err := os.WriteFile(file, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	var created AgentTaskCreateOutput
	body := map[string]any{"project_id": project.ID, "title": "Live", "body": "", "server_paths": []string{file}}
	if err := json.Unmarshal(call("POST", "/agents/tasks", body, "session", 200), &created.Body); err != nil {
		t.Fatal(err)
	}
	id := created.Body.Task.ID
	atts, err := st.ListAgentAttachmentsByTask(ctx, id)
	if err != nil || len(atts) != 1 || atts[0].StoragePath != "" || atts[0].ReferencePath != file {
		t.Fatal(atts, err)
	}
	target := fmt.Sprintf("/agents/tasks/%d", id)
	remove := fmt.Sprintf("%s/references/%d", target, atts[0].ID)
	wait := func(entryID int64, status string) {
		t.Helper()
		until := time.Now().Add(4 * time.Second)
		for time.Now().Before(until) {
			entry, err := st.GetAgentTaskEntry(ctx, entryID)
			if err == nil && entry.RunStatus == status {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("entry %d did not reach %s", entryID, status)
	}
	const updated = "\x89PNG\r\n\x1a\nupdated"
	if err := os.WriteFile(file, []byte(updated), 0600); err != nil {
		t.Fatal(err)
	}
	entry, err := mgr.DispatchTask(ctx, id, "codex", "")
	if err != nil {
		t.Fatal(err)
	}
	select {
	case req := <-adapter.turn:
		if len(req.Attachments) != 1 || strings.Contains(req.Prompt, file) {
			t.Fatalf("unexpected prompt: %s", req.Prompt)
		}
		a := req.Attachments[0]
		if !a.IsReference || !a.IsImage || a.ReferencePath != "" || a.StoragePath == file || !strings.Contains(req.Prompt, a.StoragePath) {
			t.Fatal(a)
		}
		if data, err := os.ReadFile(a.StoragePath); err != nil || string(data) != updated {
			t.Fatal("stale working copy", err)
		}
		if err := os.Chmod(a.StoragePath, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(a.StoragePath, []byte("CLI changed its copy"), 0600); err != nil {
			t.Fatal(err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("missing turn")
	}
	call("DELETE", remove, nil, "session", 409)
	close(adapter.release)
	wait(entry.ID, store.AgentRunStatusCompleted)
	if b, err := os.ReadFile(file); err != nil || string(b) != updated {
		t.Fatal("original was changed", err)
	}
	fm.SetAllowSystemDirs(false)
	call("GET", atts[0].URL, nil, "session", 404)
	_, entry, err = mgr.AddComment(ctx, id, "follow-up", "codex", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	wait(entry.ID, store.AgentRunStatusFailed)
	if len(adapter.turn) != 0 {
		t.Fatal("launched CLI after permission was revoked")
	}
	call("DELETE", remove, nil, "session", 200)
	if b, err := os.ReadFile(file); err != nil || string(b) != updated {
		t.Fatal("removing unavailable reference changed the file", err)
	}
}
