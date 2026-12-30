package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/store"
)

func TestSearchRecordsAPI(t *testing.T) {
	app, server, db, _ := newMobileAuthTestServer(t)
	cookie := setupAdminCookie(t, server.URL)
	ctx := t.Context()
	user, err := db.ValidateSession(ctx, cookie.Value)
	if err != nil {
		t.Fatal(err)
	}
	search := func(query string, auth bool, status int) SearchRecordsOutput {
		t.Helper()
		body, err := json.Marshal(map[string]string{"query": query})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/search", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if auth {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		app.Router.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("expected %d, got %d: %s", status, w.Code, w.Body)
		}
		var out SearchRecordsOutput
		if status == http.StatusOK {
			if !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
				t.Fatal("search results could be cached")
			}
			if bytes.Contains(w.Body.Bytes(), []byte("PRIVATE")) || bytes.Contains(w.Body.Bytes(), []byte("work_dir")) {
				t.Fatalf("search returned private metadata: %s", w.Body)
			}
			if err := json.Unmarshal(w.Body.Bytes(), &out.Body); err != nil || out.Body.Items == nil {
				t.Fatalf("invalid search response: %s, %v", w.Body, err)
			}
		}
		return out
	}
	search("Moon", false, 401)
	for _, query := range []string{"", "   ", "x\x00y", strings.Repeat("月", 65)} {
		search(query, true, 422)
	}
	search(strings.Repeat("月", 64), true, 200)
	search(strings.Repeat("x", 4096), true, 413)

	const noteID = "0123456789abcdef0123456789abcdef"
	if _, err := db.SaveNote(ctx, user.ID, noteID, store.NoteInput{
		Title: "MoonBean", Archived: true, Blocks: []store.NoteBlock{{Kind: "check", Text: "发布"}},
	}); err != nil {
		t.Fatal(err)
	}
	p, err := db.CreateAgentProject(ctx, store.AgentProjectInput{Name: "SDK", Description: "MoonBean SDK", WorkDir: "/srv/PRIVATE"})
	if err != nil {
		t.Fatal(err)
	}
	upload, err := db.StageAgentFile(ctx, user.ID, "PRIVATE.txt", "text/plain", []byte("PRIVATE"))
	if err != nil {
		t.Fatal(err)
	}
	task, err := db.CreateAgentTask(ctx, store.AgentTaskInput{
		ProjectID: p.ID, Title: "发布说明", Body: "验证 MoonBean",
		Files: &store.AttachmentSelection{OwnerID: user.ID, Uploads: []int64{upload.ID}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.CreateAgentTaskEntry(ctx, store.AgentTaskEntryInput{
		TaskID: task.ID, Kind: store.AgentEntryKindAgentReply, Content: "PRIVATE output", LogPath: "/PRIVATE.log",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.SetAgentProjectArchived(ctx, p.ID, true); err != nil {
		t.Fatal(err)
	}

	for _, enabled := range []bool{false, true, false} {
		if err := bootstrap.SetFeatureEnabled(app.deps.Paths.FeaturesFile, "agents", enabled, "test"); err != nil {
			t.Fatal(err)
		}
		got := search("moon", true, 200).Body
		want := 1
		if enabled {
			want = 3
		}
		if got.AgentsEnabled != enabled || len(got.Items) != want {
			t.Fatalf("enabled=%t: %+v", enabled, got)
		}
		if note := got.Items[0]; note.Kind != store.SearchNote || note.ID != noteID || !note.Archived {
			t.Fatalf("bad note target: %+v", note)
		}
		if enabled {
			project, hit := got.Items[1], got.Items[2]
			if project.Kind != store.SearchAgentProject || project.ID != strconv.FormatInt(p.ID, 10) ||
				project.Title != p.Name || !project.Archived || project.Snippet != p.Description {
				t.Fatalf("bad project target: %+v", project)
			}
			if hit.Kind != store.SearchAgentTask || hit.ID != strconv.FormatInt(task.ID, 10) ||
				hit.Title != task.Title || hit.Project != p.Name || !hit.Archived || hit.Snippet != task.Body {
				t.Fatalf("bad task target: %+v", hit)
			}
			if items := search("PRIVATE", true, 200).Body.Items; len(items) != 0 {
				t.Fatalf("matched hidden fields: %+v", items)
			}
		}
	}
}
