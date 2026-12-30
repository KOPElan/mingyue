package api

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/KOPElan/mingyue/internal/store"
)

func TestCronSystemReadOnly(t *testing.T) {
	server, ts, st, _ := newMobileAuthTestServer(t)
	cookie := setupAdminCookie(t, ts.URL)
	request := func(method, path, body string) int {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://example.com")
		req.AddCookie(cookie)
		rec := httptest.NewRecorder()
		server.Router.ServeHTTP(rec, req)
		return rec.Code
	}
	list, err := st.ListCronTasks(t.Context())
	if err != nil || len(list) != 1 || list[0].SystemKey != store.AttachmentCleanupKey {
		t.Fatal("missing cleanup task", err)
	}
	const api = "/api/v1/ops/cron"
	path := fmt.Sprintf("%s/%d", api, list[0].ID)
	anon := httptest.NewRecorder()
	server.Router.ServeHTTP(anon, httptest.NewRequest("POST", path+"/run", nil))
	if anon.Code != 401 {
		t.Fatalf("unauthenticated run returned %d", anon.Code)
	}
	const user = `{"name":"附件清理","schedule":"@hourly","command":"echo test","kind":"shell","enabled":false}`
	for _, c := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", api, "", 200}, {"GET", path + "/runs", "", 200},
		{"PUT", path, user, 403}, {"DELETE", path, "", 403}, {"POST", path + "/run", "", 200},
		{"POST", api, user, 200},
	} {
		if got := request(c.method, c.path, c.body); got != c.status {
			t.Fatalf("%s %s got %d want %d", c.method, c.path, got, c.status)
		}
	}
	history, err := st.ListCronRuns(t.Context(), list[0].ID, 30)
	if err != nil || len(history) != 1 || history[0].Status != "success" || history[0].ExitCode != 0 {
		t.Fatalf("manual run missing from history: %+v, %v", history, err)
	}
	for _, body := range []string{strings.Replace(user, "shell", "internal", 1), strings.Replace(user, `"kind"`, `"system_key":"attachments.cleanup","kind"`, 1)} {
		if status := request("POST", api, body); status != 400 && status != 422 {
			t.Fatalf("forged system job: %d", status)
		}
	}
	list, err = st.ListCronTasks(t.Context())
	if err != nil || len(list) != 2 || !list[0].Enabled || list[0].Kind != "internal" || list[1].SystemKey != "" {
		t.Fatal("task protection failure", list, err)
	}
}
