//go:build linux

package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAnydropReferences(t *testing.T) {
	srv, ts, st, home := newMobileAuthTestServer(t)
	cookie := setupAdminCookie(t, ts.URL)
	ctx := t.Context()
	user, err := st.ValidateSession(ctx, cookie.Value)
	if err != nil {
		t.Fatal(err)
	}
	token, err := st.CreateAPIToken(ctx, user.ID, "shortcut", "anydrop", 1)
	if err != nil {
		t.Fatal(err)
	}
	ticket, _, err := srv.mobileAuth.createMediaTicket(*user, "anydrop", time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	source := filepath.Join(home, "private-report.txt")
	second := filepath.Join(t.TempDir(), "empty.png")
	if err := os.WriteFile(source, []byte("first"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, nil, 0600); err != nil {
		t.Fatal(err)
	}
	request := func(method, route, auth string, body any, code int) *httptest.ResponseRecorder {
		t.Helper()
		var b bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&b).Encode(body); err != nil {
				t.Fatal(err)
			}
		}
		req := httptest.NewRequest(method, "/api/v1/anydrop"+route, &b)
		req.Header.Set("Content-Type", "application/json")
		switch auth {
		case "session":
			req.AddCookie(cookie)
		case "anydrop":
			req.Header.Set("Authorization", "Bearer "+token.RawToken)
		}
		if code == http.StatusPartialContent {
			req.Header.Set("Range", "bytes=1-3")
		}
		w := httptest.NewRecorder()
		srv.Router.ServeHTTP(w, req)
		if w.Code != code || strings.Contains(w.Body.String(), source) || strings.Contains(w.Body.String(), second) {
			t.Fatalf("%s %s (%s): want %d without source paths, got %d: %s", method, route, auth, code, w.Code, w.Body)
		}
		return w
	}
	send := func(auth string, topic int, code int, paths ...string) *httptest.ResponseRecorder {
		t.Helper()
		return request("POST", "/references", auth, map[string]any{"topic_id": topic, "paths": paths}, code)
	}
	send("", 1, 401, source)
	send("anydrop", 1, 403, source)
	send("session", 99, 404, source)
	send("session", 1, 422)
	send("session", 1, 422, source, source)
	send("session", 1, 422, source, home)
	send("session", 1, 422, source, filepath.Join(home, "missing"))
	srv.deps.FileManager.SetAllowSystemDirs(false)
	send("session", 1, 422, source, second)
	if msgs, err := st.ListAnydropMessages(ctx, 1, "all", "", false, 10); err != nil || len(msgs) != 0 {
		t.Fatalf("failed submission left partial messages: %v, %v", msgs, err)
	}

	srv.deps.FileManager.SetAnydropDir(filepath.Dir(second))
	sent := send("session", 1, 200, source, second)
	var output AnydropReferencesOutput
	if err := json.Unmarshal(sent.Body.Bytes(), &output.Body); err != nil || len(output.Body.Messages) != 2 {
		t.Fatalf("unexpected response: %s, %v", sent.Body, err)
	}
	first := output.Body.Messages[0]
	if !first.IsReference || first.FileName != filepath.Base(source) || first.FileSize != 5 || first.FilePath != "" || first.Kind != "file" {
		t.Fatalf("unexpected reference metadata: %+v", first)
	}
	list := request("GET", "/messages?kind=file&q=private", "anydrop", nil, 200)
	if !strings.Contains(list.Body.String(), `"is_reference":true`) {
		t.Fatal("missing reference marker in file search")
	}
	alerts, _, err := st.ListNotifications(ctx, 10)
	if err != nil || len(alerts) != 1 || alerts[0].Source != "anydrop" ||
		strings.Contains(fmt.Sprint(alerts), "private-report") || strings.Contains(fmt.Sprint(alerts), home) {
		t.Fatalf("expected one generic alert: %+v, %v", alerts, err)
	}

	raw := fmt.Sprintf("/messages/%d/raw", first.ID)
	other := fmt.Sprintf("/messages/%d/raw", output.Body.Messages[1].ID)
	request("GET", other, "session", nil, 200)
	srv.deps.FileManager.SetAnydropDir(home)
	request("GET", other, "session", nil, 404)
	request("GET", raw, "", nil, 401)
	request("GET", raw, "anydrop", nil, 403)
	request("HEAD", raw, "anydrop", nil, 403)
	request("HEAD", raw, "session", nil, 200)
	request("GET", raw+"?ticket="+url.QueryEscape(ticket), "", nil, 403)
	partial := request("GET", raw+"?download=1", "session", nil, 206)
	if partial.Body.String() != "irs" || !strings.Contains(partial.Header().Get("Cache-Control"), "no-store") ||
		!strings.HasPrefix(partial.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("unexpected range response: %s, %v", partial.Body, partial.Header())
	}
	if err := os.WriteFile(source, []byte("replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	if data := request("GET", raw, "session", nil, 200).Body.String(); data != "replacement" {
		t.Fatalf("expected current file, got %q", data)
	}
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}
	request("GET", raw, "session", nil, 404)
	if err := os.Symlink(second, source); err != nil {
		t.Fatal(err)
	}
	request("GET", raw, "session", nil, 404)
}
