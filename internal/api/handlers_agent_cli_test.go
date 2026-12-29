package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/KOPElan/mingyue/internal/bootstrap"
)

func TestAgentCLIInstallGuards(t *testing.T) {
	srv, ts, _, _ := newMobileAuthTestServer(t)
	cookie := setupAdminCookie(t, ts.URL)
	post := func(body string, auth bool, want int) {
		t.Helper()
		req, err := http.NewRequest("POST", ts.URL+"/api/v1/agents/install", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if auth {
			req.AddCookie(cookie)
		}
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("%s got %d want %d", body, resp.StatusCode, want)
		}
	}
	valid := `{"cli_type":"codex","confirm":true}`
	post(valid, false, 401)
	post(valid, true, 403)
	if err := bootstrap.SetFeatureEnabled(srv.deps.Paths.FeaturesFile, "agents", true, "test"); err != nil {
		t.Fatal(err)
	}
	post(`{"cli_type":"codex","confirm":false}`, true, 400)
	post(`{"cli_type":"custom","confirm":true}`, true, 422)
	post(`{"cli_type":"copilot","confirm":false,"command":"bad"}`, true, 422)
}
