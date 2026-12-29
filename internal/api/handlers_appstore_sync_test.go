package api

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/KOPElan/mingyue/internal/appstore"
)

func TestAppStoreRefreshDue(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		age time.Duration
		due bool
	}{{0, false}, {24 * time.Hour, false}, {24*time.Hour + time.Nanosecond, true}} {
		st := sourceStatus{lastSyncedAt: now.Add(-tc.age)}
		if st.refreshDue(now) != tc.due {
			t.Errorf("age %s: expected due=%t", tc.age, tc.due)
		}
	}
	if !(sourceStatus{}).refreshDue(now) || (sourceStatus{syncing: true}).refreshDue(now) {
		t.Fatal("missing cache should trigger exactly one download")
	}
}

func storeArchive(t *testing.T, version string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, data := range map[string]string{
		"app.json":           `{"name":{"en_us":"Example"},"version":"` + version + `"}`,
		"docker-compose.yml": "services: {}",
	} {
		if err := tw.WriteHeader(&tar.Header{Name: "main/apps/demo/" + name, Size: int64(len(data)), Mode: 0644}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(tw, data); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestAppStoreIndependentRefresh(t *testing.T) {
	_, server, db, tmp := newMobileAuthTestServer(t)
	session := setupAdminCookie(t, server.URL)
	v1, v2 := storeArchive(t, "1"), storeArchive(t, "2")
	var downloads, slowDownloads atomic.Int32
	slow := make(chan struct{})
	unblock := sync.OnceFunc(func() { close(slow) })
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/slow.tgz":
			slowDownloads.Add(1)
			<-slow
			http.Error(w, "offline", http.StatusServiceUnavailable)
		case "/official.tgz":
			switch downloads.Add(1) {
			case 1, 2:
				_, _ = w.Write(v1)
			case 3:
				_, _ = w.Write(v2)
			default:
				http.Error(w, "offline", http.StatusServiceUnavailable)
			}
		default:
			t.Errorf("unexpected download: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	previous := http.DefaultTransport
	http.DefaultTransport = upstream.Client().Transport
	t.Cleanup(func() { unblock(); upstream.Close(); http.DefaultTransport = previous })
	sources := []appstore.Source{
		{ID: "slow", Enabled: true, Adapter: "casaos", RepoURL: upstream.URL + "/slow.tgz"},
		{ID: "official", Enabled: true, Adapter: "native", RepoURL: upstream.URL + "/official.tgz"},
		{ID: "off", Enabled: false, Adapter: "native", RepoURL: upstream.URL + "/disabled.tgz"},
		{ID: "local", Enabled: true, Adapter: "local", LocalPath: filepath.Join(tmp, "local")},
	}
	raw, _ := json.Marshal(sources)
	if err := db.SetSetting(t.Context(), appStoreSourcesSettingKey, string(raw)); err != nil {
		t.Fatal(err)
	}

	call := func(route, body string, out any) {
		t.Helper()
		method := http.MethodGet
		if body != "" {
			method = http.MethodPost
		}
		req, err := http.NewRequest(method, server.URL+"/api/v1/appstore/"+route, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.AddCookie(session)
		req.Header.Set("Content-Type", "application/json")
		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("%s: HTTP %d", route, resp.StatusCode)
		}
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatal(err)
		}
	}
	list := func() ListAppStoreAppsOutput {
		var out ListAppStoreAppsOutput
		call("apps", "", &out.Body)
		return out
	}
	wait := func() ListAppStoreAppsOutput {
		t.Helper()
		deadline := time.Now().Add(4 * time.Second)
		for time.Now().Before(deadline) {
			out := list()
			if !out.Body.Sources[1].Syncing {
				return out
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("official catalog blocked by another source")
		return ListAppStoreAppsOutput{}
	}
	const auto = `{"only_if_stale":true}`
	const manual = `{"source_id":"official"}`
	if !list().Body.RefreshDue {
		t.Fatal("first visit should refresh")
	}
	var status AppStoreSourcesOutput
	call("sync", auto, &status.Body)
	first := wait().Body
	if !first.Syncing || first.RefreshDue || len(first.Items) != 1 || first.Items[0].Version != "1" || first.Sources[1].AppCount != 1 {
		t.Fatalf("expected official result during other download: %+v", first)
	}
	v := first.Sources[1].CatalogVersion
	if v == "" {
		t.Fatal("catalog has no version")
	}
	call("sync", auto, &status.Body)
	if !status.Body.Syncing || status.Body.Sources[1].Syncing || status.Body.Sources[3].LastError != "" {
		t.Fatal("duplicate automatic request must observe ongoing sync and skip fresh and local sources")
	}
	call("sync", manual, &status.Body)
	if wait().Body.Sources[1].CatalogVersion != v {
		t.Fatal("identical refresh changed version")
	}
	call("sync", manual, &status.Body)
	next := wait().Body
	if len(next.Items) != 1 || next.Items[0].Version != "2" || next.Sources[1].CatalogVersion == v {
		t.Fatal("same-size catalog update undetected")
	}
	call("sync", manual, &status.Body)
	failed := wait().Body
	if len(failed.Items) != 1 || failed.Items[0].Version != "2" || failed.Sources[1].LastError == "" || failed.Sources[1].CatalogVersion != next.Sources[1].CatalogVersion || failed.Sources[1].LastSyncedAt != next.Sources[1].LastSyncedAt {
		t.Fatal("failed sync replaced the last good catalog")
	}
	unblock()
	deadline := time.Now().Add(3 * time.Second)
	for list().Body.Syncing && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if out := list().Body; out.Syncing || len(out.Items) != 1 || out.Sources[0].LastError == "" || slowDownloads.Load() != 1 || downloads.Load() != 4 {
		t.Fatalf("unexpected final state: %+v", out)
	}
}

func TestAppStoreFreshnessSurvivesRestart(t *testing.T) {
	_, _, db, tmp := newMobileAuthTestServer(t)
	dir := filepath.Join(tmp, "appstore/cache/mingyue-official")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "catalog.json")
	if err := os.WriteFile(file, []byte(`[{"id":"mingyue-official:demo","title":"Demo"}]`), 0644); err != nil {
		t.Fatal(err)
	}
	for _, age := range []time.Duration{2 * time.Hour, 25 * time.Hour} {
		mod := time.Now().Add(-age)
		if err := os.Chtimes(file, mod, mod); err != nil {
			t.Fatal(err)
		}
		s := &Server{}
		s.deps.Paths.DBPath = filepath.Join(tmp, "mingyue.db")
		s.deps.Store = db
		sources := s.loadStoreSources(t.Context())
		if sources[0].AppCount != 1 || sources[0].CatalogVersion == "" || s.appStore.sources[sources[0].ID].refreshDue(time.Now()) != (age > 24*time.Hour) {
			t.Fatalf("cache age not respected: %v", age)
		}
	}
}
