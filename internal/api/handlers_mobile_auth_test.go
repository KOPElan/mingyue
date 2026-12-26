package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/KOPElan/mingyue/internal/audit"
	"github.com/KOPElan/mingyue/internal/config"
	"github.com/KOPElan/mingyue/internal/service/files"
	"github.com/KOPElan/mingyue/internal/store"
)

func newMobileAuthTestServer(t *testing.T) (*Server, *httptest.Server, *store.Store, string) {
	t.Helper()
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
	t.Cleanup(func() { _ = st.Close() })

	fm := files.NewManager(tmp)
	srv, err := NewServer(Dependencies{
		Paths:       paths,
		Store:       st,
		AuditLogger: audit.NewFileLogger(paths.AuditLogPath),
		FileManager: fm,
	})
	if err != nil {
		t.Fatal(err)
	}

	ts := httptest.NewServer(srv.Router)
	t.Cleanup(ts.Close)
	return srv, ts, st, tmp
}

func setupAdminCookie(t *testing.T, baseURL string) *http.Cookie {
	t.Helper()
	body := `{"username":"elan","display_name":"Elan","password":"SuperSecretPassword!","portal_title":"明月家庭云"}`
	resp, err := http.Post(baseURL+"/api/v1/auth/setup", "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("setup expected 200, got %d: %s", resp.StatusCode, string(b))
	}
	for _, c := range resp.Cookies() {
		if c.Name == sessionCookieName {
			return c
		}
	}
	t.Fatal("missing session cookie after setup")
	return nil
}

func TestMobileAuthHealthIdentity(t *testing.T) {
	_, ts, _, _ := newMobileAuthTestServer(t)

	// Before setup: still returns stable server_id.
	resp1, err := http.Get(ts.URL + "/api/v1/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp1.Body.Close()
	var h1 struct {
		Status      string `json:"status"`
		ServerID    string `json:"server_id"`
		PortalTitle string `json:"portal_title"`
	}
	if err := json.NewDecoder(resp1.Body).Decode(&h1); err != nil {
		t.Fatal(err)
	}
	if h1.Status != "ok" || h1.ServerID == "" {
		t.Fatalf("unexpected health response before setup: %+v", h1)
	}

	_ = setupAdminCookie(t, ts.URL)

	resp2, err := http.Get(ts.URL + "/api/v1/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	var h2 struct {
		ServerID    string `json:"server_id"`
		PortalTitle string `json:"portal_title"`
	}
	if err := json.NewDecoder(resp2.Body).Decode(&h2); err != nil {
		t.Fatal(err)
	}
	if h2.ServerID != h1.ServerID {
		t.Fatalf("expected stable server_id %q, got %q", h1.ServerID, h2.ServerID)
	}
	if h2.PortalTitle != "明月家庭云" {
		t.Fatalf("expected portal_title 明月家庭云, got %q", h2.PortalTitle)
	}
}

func TestMobileAuthDeviceLogin(t *testing.T) {
	_, ts, _, _ := newMobileAuthTestServer(t)
	_ = setupAdminCookie(t, ts.URL)

	// Wrong password -> 401.
	badBody := `{"username":"elan","password":"WrongPassword!","device_name":"Pixel 9"}`
	badResp, err := http.Post(ts.URL+"/api/v1/auth/device-login", "application/json", bytes.NewBufferString(badBody))
	if err != nil {
		t.Fatal(err)
	}
	badResp.Body.Close()
	if badResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on invalid password, got %d", badResp.StatusCode)
	}

	// Valid credentials -> 200 with my_pat_ token.
	okBody := `{"username":"elan","password":"SuperSecretPassword!","device_name":"Pixel 9","scope":"full"}`
	okResp, err := http.Post(ts.URL+"/api/v1/auth/device-login", "application/json", bytes.NewBufferString(okBody))
	if err != nil {
		t.Fatal(err)
	}
	defer okResp.Body.Close()
	if okResp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(okResp.Body)
		t.Fatalf("device-login expected 200, got %d: %s", okResp.StatusCode, string(b))
	}

	var data struct {
		RawToken    string `json:"raw_token"`
		ServerID    string `json:"server_id"`
		PortalTitle string `json:"portal_title"`
		Token       struct {
			Name  string `json:"name"`
			Scope string `json:"scope"`
		} `json:"token"`
	}
	if err := json.NewDecoder(okResp.Body).Decode(&data); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(data.RawToken, "my_pat_") || data.ServerID == "" || data.Token.Name != "Pixel 9" || data.Token.Scope != "full" {
		t.Fatalf("unexpected device-login payload: %+v", data)
	}

	// Issued PAT can access /api/v1/portal/home.
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/portal/home", nil)
	req.Header.Set("Authorization", "Bearer "+data.RawToken)
	homeResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	homeResp.Body.Close()
	if homeResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 with PAT on /api/v1/portal/home, got %d", homeResp.StatusCode)
	}
}

func TestMobileAuthQRPairing(t *testing.T) {
	t.Setenv("MINGYUE_PUBLIC_URL", "")
	_, ts, st, _ := newMobileAuthTestServer(t)
	cookie := setupAdminCookie(t, ts.URL)

	u, err := st.Authenticate(context.Background(), "elan", "SuperSecretPassword!")
	if err != nil {
		t.Fatal(err)
	}
	pat, err := st.CreateAPIToken(context.Background(), u.ID, "Existing Phone", "full", 0)
	if err != nil {
		t.Fatal(err)
	}

	// PAT must NOT be allowed to create pair codes -> 403.
	patReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/auth/pair-codes", bytes.NewBufferString(`{"scope":"full"}`))
	patReq.Header.Set("Content-Type", "application/json")
	patReq.Header.Set("Authorization", "Bearer "+pat.RawToken)
	patResp, err := http.DefaultClient.Do(patReq)
	if err != nil {
		t.Fatal(err)
	}
	patResp.Body.Close()
	if patResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 when PAT calls pair-codes, got %d", patResp.StatusCode)
	}

	// Browser Cookie -> 200 with code, pair_uri, server_id.
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/auth/pair-codes", bytes.NewBufferString(`{"scope":"full","expire_days":30}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(cookie)
	req.Host = "portal.example.test:9988"
	req.Header.Set("X-Forwarded-Host", "untrusted.test")
	req.Header.Set("X-Forwarded-Proto", "https")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("pair-codes expected 200, got %d: %s", resp.StatusCode, string(b))
	}
	var pc struct {
		Code     string `json:"code"`
		PairURI  string `json:"pair_uri"`
		ServerID string `json:"server_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&pc); err != nil {
		t.Fatal(err)
	}
	if pc.Code == "" || pc.ServerID == "" || !strings.HasPrefix(pc.PairURI, "mingyue://pair?") {
		t.Fatalf("unexpected pair-code response: %+v", pc)
	}

	uri, err := url.Parse(pc.PairURI)
	if err != nil || strings.Split(uri.Query().Get("urls"), ",")[0] != "http://portal.example.test:9988" {
		t.Fatal("actual request host missing from QR")
	}
	// First exchange succeeds.
	exBody, _ := json.Marshal(map[string]string{
		"code":        pc.Code,
		"device_name": "Xiaomi 15",
	})
	exResp1, err := http.Post(ts.URL+"/api/v1/auth/pair-exchange", "application/json", bytes.NewBuffer(exBody))
	if err != nil {
		t.Fatal(err)
	}
	defer exResp1.Body.Close()
	if exResp1.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(exResp1.Body)
		t.Fatalf("pair-exchange expected 200, got %d: %s", exResp1.StatusCode, string(b))
	}
	var exData struct {
		RawToken string `json:"raw_token"`
		ServerID string `json:"server_id"`
	}
	if err := json.NewDecoder(exResp1.Body).Decode(&exData); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(exData.RawToken, "my_pat_") || exData.ServerID != pc.ServerID {
		t.Fatalf("unexpected pair-exchange response: %+v", exData)
	}

	// Replay fails -> 401.
	exResp2, err := http.Post(ts.URL+"/api/v1/auth/pair-exchange", "application/json", bytes.NewBuffer(exBody))
	if err != nil {
		t.Fatal(err)
	}
	exResp2.Body.Close()
	if exResp2.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on replayed pair code, got %d", exResp2.StatusCode)
	}
}

func TestMobileAuthMediaTicket(t *testing.T) {
	srv, ts, st, tmp := newMobileAuthTestServer(t)
	_ = setupAdminCookie(t, ts.URL)

	u, err := st.Authenticate(context.Background(), "elan", "SuperSecretPassword!")
	if err != nil {
		t.Fatal(err)
	}
	fullPAT, err := st.CreateAPIToken(context.Background(), u.ID, "Full Device", "full", 0)
	if err != nil {
		t.Fatal(err)
	}

	// Write a sample file inside FileManager's home directory (tmp).
	samplePath := filepath.Join(tmp, "sample.txt")
	if err := os.WriteFile(samplePath, []byte("hello-mingyue-media"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Full PAT mints media ticket.
	mtReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/auth/media-ticket", bytes.NewBufferString(`{"ttl_seconds":120}`))
	mtReq.Header.Set("Content-Type", "application/json")
	mtReq.Header.Set("Authorization", "Bearer "+fullPAT.RawToken)
	mtResp, err := http.DefaultClient.Do(mtReq)
	if err != nil {
		t.Fatal(err)
	}
	defer mtResp.Body.Close()
	if mtResp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(mtResp.Body)
		t.Fatalf("media-ticket expected 200, got %d: %s", mtResp.StatusCode, string(b))
	}
	var mt struct {
		Ticket string `json:"ticket"`
	}
	if err := json.NewDecoder(mtResp.Body).Decode(&mt); err != nil {
		t.Fatal(err)
	}
	if mt.Ticket == "" {
		t.Fatal("expected non-empty media ticket")
	}

	// Access /api/v1/files/raw with ?ticket= only (no cookie/header).
	rawURL := ts.URL + "/api/v1/files/raw?path=" + url.QueryEscape(samplePath) + "&ticket=" + url.QueryEscape(mt.Ticket)
	rawResp, err := http.Get(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	defer rawResp.Body.Close()
	body, _ := io.ReadAll(rawResp.Body)
	if rawResp.StatusCode != http.StatusOK || string(body) != "hello-mingyue-media" {
		t.Fatalf("expected 200 and file body with media ticket, got %d: %q", rawResp.StatusCode, string(body))
	}

	// Ticket must NOT authenticate non-media endpoints.
	portalResp, err := http.Get(ts.URL + "/api/v1/portal/home?ticket=" + url.QueryEscape(mt.Ticket))
	if err != nil {
		t.Fatal(err)
	}
	portalResp.Body.Close()
	if portalResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 when using media ticket on /api/v1/portal/home, got %d", portalResp.StatusCode)
	}

	// Anydrop-scoped media ticket must be rejected (403) on /api/v1/files/raw.
	anydropTicket, _, err := srv.mobileAuth.createMediaTicket(*u, "anydrop", 2*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	deniedURL := ts.URL + "/api/v1/files/raw?path=" + url.QueryEscape(samplePath) + "&ticket=" + url.QueryEscape(anydropTicket)
	deniedResp, err := http.Get(deniedURL)
	if err != nil {
		t.Fatal(err)
	}
	deniedResp.Body.Close()
	if deniedResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for anydrop-scoped media ticket on /api/v1/files/raw, got %d", deniedResp.StatusCode)
	}
}

func TestMobileAuthWebViewBridge(t *testing.T) {
	_, ts, st, _ := newMobileAuthTestServer(t)
	_ = setupAdminCookie(t, ts.URL)

	u, err := st.Authenticate(context.Background(), "elan", "SuperSecretPassword!")
	if err != nil {
		t.Fatal(err)
	}
	roPAT, err := st.CreateAPIToken(context.Background(), u.ID, "RO Device", "readonly", 0)
	if err != nil {
		t.Fatal(err)
	}
	fullPAT, err := st.CreateAPIToken(context.Background(), u.ID, "Full Device", "full", 0)
	if err != nil {
		t.Fatal(err)
	}

	// Readonly PAT -> 403.
	roReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/auth/webview-session", bytes.NewBufferString(`{"next":"/apps/disks"}`))
	roReq.Header.Set("Content-Type", "application/json")
	roReq.Header.Set("Authorization", "Bearer "+roPAT.RawToken)
	roResp, err := http.DefaultClient.Do(roReq)
	if err != nil {
		t.Fatal(err)
	}
	roResp.Body.Close()
	if roResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for readonly PAT on webview-session, got %d", roResp.StatusCode)
	}

	// Open redirect attempts -> 400.
	for _, badNext := range []string{"https://evil.com", "//evil.com"} {
		badBody, _ := json.Marshal(map[string]string{"next": badNext})
		badReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/auth/webview-session", bytes.NewBuffer(badBody))
		badReq.Header.Set("Content-Type", "application/json")
		badReq.Header.Set("Authorization", "Bearer "+fullPAT.RawToken)
		badResp, err := http.DefaultClient.Do(badReq)
		if err != nil {
			t.Fatal(err)
		}
		badResp.Body.Close()
		if badResp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 for bad next=%q, got %d", badNext, badResp.StatusCode)
		}
	}

	// Valid next -> 200 with enter_url.
	okReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/auth/webview-session", bytes.NewBufferString(`{"next":"/apps/disks"}`))
	okReq.Header.Set("Content-Type", "application/json")
	okReq.Header.Set("Authorization", "Bearer "+fullPAT.RawToken)
	okResp, err := http.DefaultClient.Do(okReq)
	if err != nil {
		t.Fatal(err)
	}
	defer okResp.Body.Close()
	if okResp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(okResp.Body)
		t.Fatalf("webview-session expected 200, got %d: %s", okResp.StatusCode, string(b))
	}
	var wv struct {
		EnterURL string `json:"enter_url"`
	}
	if err := json.NewDecoder(okResp.Body).Decode(&wv); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(wv.EnterURL, "/api/v1/auth/webview-enter?code=") {
		t.Fatalf("unexpected enter_url: %q", wv.EnterURL)
	}

	noRedirectClient := &http.Client{
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	enterResp, err := noRedirectClient.Get(ts.URL + wv.EnterURL)
	if err != nil {
		t.Fatal(err)
	}
	enterResp.Body.Close()
	if enterResp.StatusCode != http.StatusFound {
		t.Fatalf("expected 302 on webview-enter, got %d", enterResp.StatusCode)
	}
	if loc := enterResp.Header.Get("Location"); loc != "/apps/disks" {
		t.Fatalf("expected Location /apps/disks, got %q", loc)
	}
	var wvCookie *http.Cookie
	for _, c := range enterResp.Cookies() {
		if c.Name == sessionCookieName {
			wvCookie = c
		}
	}
	if wvCookie == nil || !wvCookie.HttpOnly {
		t.Fatalf("expected HttpOnly session cookie from webview-enter, got %+v", wvCookie)
	}

	// Cookie authenticates /api/v1/auth/status.
	stReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/auth/status", nil)
	stReq.AddCookie(wvCookie)
	stResp, err := http.DefaultClient.Do(stReq)
	if err != nil {
		t.Fatal(err)
	}
	defer stResp.Body.Close()
	var authStatus struct {
		Authenticated bool `json:"authenticated"`
	}
	if err := json.NewDecoder(stResp.Body).Decode(&authStatus); err != nil {
		t.Fatal(err)
	}
	if !authStatus.Authenticated {
		t.Fatal("expected authenticated=true using webview-enter session cookie")
	}

	// Replay fails -> 401.
	replayResp, err := noRedirectClient.Get(ts.URL + wv.EnterURL)
	if err != nil {
		t.Fatal(err)
	}
	replayResp.Body.Close()
	if replayResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on replayed webview-enter code, got %d", replayResp.StatusCode)
	}
}

func TestMobilePairOrigins(t *testing.T) {
	t.Setenv("MINGYUE_PUBLIC_URL", "")
	for _, tc := range []struct {
		host   string
		secure bool
		want   string
	}{
		{"example.test", true, "https://example.test,https://10.0.0.9"},
		{"[2001:db8::1]:9090", true, "https://[2001:db8::1]:9090,https://10.0.0.9:9090"},
		{"127.0.0.1:9888", false, "http://10.0.0.9:9888"},
		{"10.0.0.9:7777", false, "http://10.0.0.9:7777"},
		{"bad,host", false, "http://10.0.0.9:7070"},
	} {
		got := strings.Join(buildPairCandidateURLs(tc.host, tc.secure, []string{"10.0.0.9"}), ",")
		if got != tc.want {
			t.Errorf("host %q: %q want %q", tc.host, got, tc.want)
		}
	}
	t.Setenv("MINGYUE_PUBLIC_URL", "https://public.example:9443/")
	if got := buildPairCandidateURLs("internal:7070", false, nil); len(got) != 1 || got[0] != "https://public.example:9443" {
		t.Errorf("configured origin: %v", got)
	}
}
