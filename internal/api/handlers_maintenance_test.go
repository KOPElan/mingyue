package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type releaseTransport func(*http.Request) (*http.Response, error)

func (f releaseTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestCheckRelease(t *testing.T) {
	for _, tt := range []struct {
		current, tag string
		code         int
		status       string
	}{
		{"1.2.9", "v1.2.10", 200, "available"},
		{"v1.2.1", "v1.2.10", 200, "available"},
		{"1.2.10", "v1.2.9", 200, "ahead"},
		{"1.2.10", "v1.2.1", 200, "ahead"},
		{"1.3.0", "v1.2.10", 200, "ahead"},
		{"1.2.10-rc.1", "v1.2.10", 200, "available"},
		{"1.2.10-rc.2", "v1.2.10-rc.10", 200, "available"},
		{"1.2.10", "v1.2.10-rc.1", 200, "ahead"},
		{" V1.2.10+build.3 ", "v1.2.10", 200, "current"},
		{"v1.2.10", "1.2.10", 200, "current"},
		{"3.0.0-dev", "", 0, "development"},
		{"v1.2.5-dev.1+build", "", 0, "development"},
		{"(devel)", "", 0, "development"},
		{"unknown", "", 0, "unknown"},
		{"1.2", "", 0, "unknown"},
		{"", "", 0, "unknown"},
		{"1.2.10", "", 404, "no_release"},
		{"1.2.10", "", 503, "unavailable"},
		{"1.2.10", "", -1, "unavailable"},
		{"1.2.10", "broken-json", 200, "invalid_release"},
		{"1.2.10", "latest", 200, "invalid_release"},
		{"1.2.10", "", 200, "invalid_release"},
	} {
		t.Run(fmt.Sprintf("%s/%s/%d", tt.current, tt.tag, tt.code), func(t *testing.T) {
			client := &http.Client{Transport: releaseTransport(func(req *http.Request) (*http.Response, error) {
				if _, ok := req.Context().Deadline(); !ok || tt.code == 0 || req.URL.String() != mingyueLatestAPIURL {
					t.Fatal("unexpected release request")
				}
				if tt.code == -1 {
					return nil, errors.New("offline")
				}
				body := fmt.Sprintf(`{"tag_name":%q,"body":%q}`, tt.tag, strings.Repeat("更新", 301))
				if tt.tag == "broken-json" {
					body = "{"
				}
				return &http.Response{StatusCode: tt.code, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}
			got := checkRelease(context.Background(), client, tt.current).Body
			if got.CheckStatus != tt.status || got.HasUpdate != (tt.status == "available") || got.CurrentVersion != tt.current || got.ReleaseURL == "" {
				t.Fatalf("unexpected result: %+v", got)
			}
			switch tt.status {
			case "available", "current", "ahead":
				if got.CheckError != "" || got.LatestVersion != tt.tag || got.Notes != strings.Repeat("更新", 300)+"..." {
					t.Fatal("missing release information")
				}
			default:
				if got.CheckError == "" {
					t.Fatal("missing reason for older clients")
				}
			}
		})
	}
}

func TestMaintenanceBackupAPI(t *testing.T) {
	_, ts, st, _ := newMobileAuthTestServer(t)
	cookie := setupAdminCookie(t, ts.URL)
	ctx := context.Background()
	const localURL = "https://example.invalid/alerts?key=local-credential"
	if err := st.SetSetting(ctx, "alerts.webhook_url", localURL); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/system/backup/export", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(cookie)
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != 200 || resp.Header.Get("Cache-Control") != "no-store" || bytes.Contains(raw, []byte("local-credential")) {
		t.Fatalf("export: status=%d err=%v", resp.StatusCode, err)
	}
	var snapshot BackupRestoreInput
	if err := json.Unmarshal(raw, &snapshot.Body); err != nil {
		t.Fatal(err)
	}
	want := len(snapshot.Body.Settings)
	if want == 0 {
		t.Fatal("missing settings")
	}
	snapshot.Body.Settings["alerts.webhook_url"] = "https://example.invalid/obsolete"
	snapshot.Body.Settings["agents.config"] = "{}"
	data, err := json.Marshal(snapshot.Body)
	if err != nil {
		t.Fatal(err)
	}
	req, err = http.NewRequest(http.MethodPost, ts.URL+"/api/v1/system/backup/restore", bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(cookie)
	resp, err = ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err = io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("restore: %d %s %v", resp.StatusCode, raw, err)
	}
	var result BackupRestoreOutput
	if err := json.Unmarshal(raw, &result.Body); err != nil || result.Body.RestoredSettings != want || result.Body.RestoredApps != len(snapshot.Body.PortalApps) {
		t.Fatalf("wrong restore counts: %s", raw)
	}
	if v, _, err := st.GetSetting(ctx, "alerts.webhook_url"); err != nil || v != localURL {
		t.Fatalf("destination URL overwritten: %v", err)
	}
}
