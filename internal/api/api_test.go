package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/KOPElan/mingyue/internal/audit"
	"github.com/KOPElan/mingyue/internal/config"
	"github.com/KOPElan/mingyue/internal/store"
)

func TestEndToEndSetupAuthPortalAndSystemAPI(t *testing.T) {
	tmp := t.TempDir()
	paths := config.Paths{
		DataDir:      tmp,
		DBPath:       filepath.Join(tmp, "mingyue.db"),
		ConfigDir:    tmp,
		FeaturesFile: filepath.Join(tmp, "features.json"),
		HelperSocket: filepath.Join(tmp, "helper.sock"),
		AuditLogPath: filepath.Join(tmp, "audit.log"),
	}

	st, err := store.Open(paths.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	srv, err := NewServer(Dependencies{
		Paths:       paths,
		Store:       st,
		AuditLogger: audit.NewFileLogger(paths.AuditLogPath),
	})
	if err != nil {
		t.Fatal(err)
	}

	ts := httptest.NewServer(srv.Router)
	defer ts.Close()

	// 1) Protected route before setup/login must return 401.
	resp, err := http.Get(ts.URL + "/api/v1/portal/home")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 before login, got %d", resp.StatusCode)
	}

	// 2) Setup wizard creates owner and returns session cookie.
	setupBody := `{"username":"elan","display_name":"Elan","password":"SuperSecretPassword!","portal_title":"明月家庭云"}`
	resp, err = http.Post(ts.URL+"/api/v1/auth/setup", "application/json", bytes.NewBufferString(setupBody))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("setup expected 200, got %d", resp.StatusCode)
	}

	var sessionCookie *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == sessionCookieName {
			sessionCookie = c
		}
	}
	if sessionCookie == nil || !sessionCookie.HttpOnly {
		t.Fatalf("expected HttpOnly mingyue_session cookie, got %+v", sessionCookie)
	}

	// 3) Authenticated GET /api/v1/portal/home returns seeded apps & settings.
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/portal/home", nil)
	req.AddCookie(sessionCookie)
	homeResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer homeResp.Body.Close()
	if homeResp.StatusCode != http.StatusOK {
		t.Fatalf("portal/home expected 200, got %d", homeResp.StatusCode)
	}
	var homeData struct {
		Settings store.PortalSettings `json:"settings"`
		Apps     []store.PortalApp    `json:"apps"`
	}
	if err := json.NewDecoder(homeResp.Body).Decode(&homeData); err != nil {
		t.Fatal(err)
	}
	if homeData.Settings.Title != "明月家庭云" || len(homeData.Apps) == 0 {
		t.Fatalf("unexpected portal home payload: %+v", homeData)
	}

	// 4) Cross-site CSRF attempt with cookie must be rejected with 403.
	csrfReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/auth/logout", nil)
	csrfReq.AddCookie(sessionCookie)
	csrfReq.Header.Set("Origin", "https://evil.example.com")
	csrfResp, err := http.DefaultClient.Do(csrfReq)
	if err != nil {
		t.Fatal(err)
	}
	csrfResp.Body.Close()
	if csrfResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 on cross-origin CSRF attempt, got %d", csrfResp.StatusCode)
	}

	// 5) OpenAPI 3.1 JSON spec is served at /openapi.json.
	oaResp, err := http.Get(ts.URL + "/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	defer oaResp.Body.Close()
	if oaResp.StatusCode != http.StatusOK {
		t.Fatalf("expected /openapi.json 200, got %d", oaResp.StatusCode)
	}
}
