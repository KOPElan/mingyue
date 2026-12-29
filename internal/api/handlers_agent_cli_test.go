package api

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/service/agents"
	"github.com/KOPElan/mingyue/internal/store"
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

func TestAgentModelsAPI(t *testing.T) {
	srv, ts, st, tmp := newMobileAuthTestServer(t)
	cookie := setupAdminCookie(t, ts.URL)
	get := func(cli string, auth bool, code int) agents.ModelCatalog {
		t.Helper()
		req, err := http.NewRequest("GET", ts.URL+"/api/v1/agents/models?cli_type="+cli, nil)
		if err != nil {
			t.Fatal(err)
		}
		if auth {
			req.AddCookie(cookie)
		}
		r, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		if r.StatusCode != code {
			t.Fatalf("%s got %d want %d", cli, r.StatusCode, code)
		}
		var v agents.ModelCatalog
		if code == 200 {
			if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
				t.Fatal(err)
			}
			if r.Header.Get("Cache-Control") != "no-store" {
				t.Fatal("catalog should not be shared")
			}
		}
		return v
	}
	get("codex", false, 401)
	get("codex", true, 403)
	if err := bootstrap.SetFeatureEnabled(srv.deps.Paths.FeaturesFile, "agents", true, "test"); err != nil {
		t.Fatal(err)
	}
	get("anything", true, 422)
	path := filepath.Join(tmp, "test-cli")
	if err := os.WriteFile(path, []byte(`#!/bin/sh
read -r hello
echo '{"id":1,"result":{}}'
read -r ready
read -r request
echo '{"id":2,"result":{"data":[{"model":"demo","displayName":"Demo","supportedReasoningEfforts":[{"reasoningEffort":"ultra"}]}]}}'
`), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SaveAgentSettings(context.Background(), store.AgentSettings{CodexBin: path}); err != nil {
		t.Fatal(err)
	}
	if c := get("codex", true, 200); c.Source != "cli" || len(c.Models) != 1 || len(c.Models[0].Efforts) != 1 || c.Models[0].Efforts[0] != "ultra" {
		t.Fatalf("%+v", c)
	}
	if c := get("codex", true, 200); c.Source != "cache" {
		t.Fatalf("%+v", c)
	}
}
