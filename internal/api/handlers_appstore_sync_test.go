package api

import (
	"archive/tar"
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/KOPElan/mingyue/internal/appstore"
	"github.com/KOPElan/mingyue/internal/store"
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
	if !(sourceStatus{}).refreshDue(now) || (sourceStatus{cancelSync: func() {}}).refreshDue(now) {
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

func appStoreCaller(t *testing.T, server *httptest.Server, session *http.Cookie) func(method, route, body string, out any) {
	t.Helper()
	return func(method, route, body string, out any) {
		t.Helper()
		req, err := http.NewRequest(method, server.URL+"/api/v1/"+route, strings.NewReader(body))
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
		case "/removed.tgz":
			select {
			case <-r.Context().Done():
			case <-slow: // Allow cleanup if cancellation regresses.
			}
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
		{ID: "removed", Enabled: true, Adapter: "native", RepoURL: upstream.URL + "/removed.tgz"},
	}
	raw, _ := json.Marshal(sources)
	if err := db.SetSetting(t.Context(), appStoreSourcesSettingKey, string(raw)); err != nil {
		t.Fatal(err)
	}

	call := appStoreCaller(t, server, session)
	type progress struct {
		status                   string
		total, completed, failed int
	}
	// The catalog becomes readable before the background job writes progress.
	waitJobs := func(want ...progress) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for {
			var out BackgroundJobsOutput
			call(http.MethodGet, "jobs", "", &out.Body)
			items := out.Body.Items
			slices.SortFunc(items, func(a, b store.BackgroundJob) int { return cmp.Compare(a.ID, b.ID) })
			var got []progress
			for _, job := range items {
				if job.Kind != "store.sync" || job.Target != "" {
					t.Fatalf("unexpected store job: %+v", job)
				}
				got = append(got, progress{job.Status, job.Total, job.Completed, job.Failed})
			}
			if slices.Equal(got, want) {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("got jobs %+v, want %+v", got, want)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	list := func() ListAppStoreAppsOutput {
		var out ListAppStoreAppsOutput
		call(http.MethodGet, "appstore/apps", "", &out.Body)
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
	refresh := func(body string) {
		call(http.MethodPost, "appstore/sync", body, &status.Body)
	}
	refresh(`{"source_id":"local"}`)
	refresh(`{"source_id":"off"}`)
	waitJobs()
	refresh(auto)
	first := wait().Body
	if !first.Syncing || first.RefreshDue || len(first.Items) != 1 || first.Items[0].Version != "1" || first.Sources[1].AppCount != 1 {
		t.Fatalf("expected official result during other download: %+v", first)
	}
	v := first.Sources[1].CatalogVersion
	if v == "" {
		t.Fatal("catalog has no version")
	}
	refresh(auto)
	if !status.Body.Syncing || status.Body.Sources[1].Syncing || status.Body.Sources[3].LastError != "" {
		t.Fatal("duplicate automatic request must observe ongoing sync and skip fresh and local sources")
	}
	refresh(`{"source_id":"slow"}`)
	waitJobs(progress{"running", 3, 1, 0})
	call(http.MethodDelete, "appstore/sources/removed", "", &status.Body)
	waitJobs(progress{"running", 3, 2, 1})
	refresh(manual)
	if wait().Body.Sources[1].CatalogVersion != v {
		t.Fatal("identical refresh changed version")
	}
	refresh(manual)
	next := wait().Body
	if len(next.Items) != 1 || next.Items[0].Version != "2" || next.Sources[1].CatalogVersion == v {
		t.Fatal("same-size catalog update undetected")
	}
	refresh(manual)
	failed := wait().Body
	if len(failed.Items) != 1 || failed.Items[0].Version != "2" || failed.Sources[1].LastError == "" || failed.Sources[1].CatalogVersion != next.Sources[1].CatalogVersion || failed.Sources[1].LastSyncedAt != next.Sources[1].LastSyncedAt {
		t.Fatal("failed sync replaced the last good catalog")
	}
	unblock()
	waitJobs(progress{"failed", 3, 3, 2}, progress{"success", 1, 1, 0},
		progress{"success", 1, 1, 0}, progress{"failed", 1, 1, 1})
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

func TestAppStoreRemovedSourceCannotReplaceReusedID(t *testing.T) {
	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	s := &Server{}
	rt := s.ensureAppStore()
	rt.baseDir = t.TempDir()
	src := appstore.Source{ID: "custom-1", Enabled: true, Adapter: "native", RepoURL: "https://store.test/old.tgz"}
	oldCtx, cancelOld := context.WithCancel(ctx)
	defer cancelOld()
	rt.sources[src.ID] = sourceStatus{cancelSync: cancelOld, syncDone: oldCtx.Done()}
	oldData, newData := bytes.NewReader(storeArchive(t, "old")), bytes.NewReader(storeArchive(t, "new"))
	started, resume := make(chan struct{}), make(chan struct{})
	previous := http.DefaultTransport
	defer func() { http.DefaultTransport = previous }()
	http.DefaultTransport = releaseTransport(func(req *http.Request) (*http.Response, error) {
		data := newData
		if req.URL.Path == "/old.tgz" {
			close(started)
			// Simulate a buffered download that can still be extracted after
			// cancellation. Do not let a blocked handler hang this test.
			select {
			case <-resume:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
			data = oldData
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(data)}, nil
	})
	done := make(chan bool, 1)
	go func(old appstore.Source) { done <- rt.syncSource(oldCtx, old) }(src)
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("old download never started")
	}

	// Replace the removed source while its old worker is still unwinding.
	newCtx, cancelNew := context.WithCancel(ctx)
	defer cancelNew()
	rt.mu.Lock()
	rt.sources[src.ID].cancelSync()
	rt.sources[src.ID] = sourceStatus{cancelSync: cancelNew, syncDone: newCtx.Done()}
	rt.mu.Unlock()
	src.RepoURL = "https://store.test/new.tgz"
	if !rt.syncSource(newCtx, src) {
		t.Fatal("replacement download failed")
	}
	close(resume)
	select {
	case ok := <-done:
		if ok {
			t.Fatal("removed worker reported success")
		}
	case <-ctx.Done():
		t.Fatal("removed worker did not terminate")
	}
	if oldData.Len() == int(oldData.Size()) {
		t.Fatal("old worker never exercised late extraction")
	}
	disk, err := appstore.LoadCachedCatalog(filepath.Join(rt.baseDir, src.ID))
	memory := rt.catalog[src.ID]
	if err != nil || len(disk) != 1 || disk[0].Version != "new" || len(memory) != 1 || memory[0].Version != "new" {
		t.Fatalf("stale worker replaced catalog: disk=%+v memory=%+v err=%v", disk, memory, err)
	}
	if files, err := os.ReadDir(rt.baseDir); err != nil || len(files) != 1 || files[0].Name() != src.ID {
		t.Fatalf("staging files left behind: %+v, %v", files, err)
	}
}

func TestAppStorePublishRestoresPreviousCacheOnError(t *testing.T) {
	base := t.TempDir()
	live := filepath.Join(base, "official")
	if err := os.Mkdir(live, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(live, "catalog.json"), []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := publishStoreCache(filepath.Join(base, "missing"), live, filepath.Join(base, "previous")); err == nil {
		t.Fatal("published a missing download")
	}
	if data, err := os.ReadFile(filepath.Join(live, "catalog.json")); err != nil || string(data) != "old" {
		t.Fatalf("lost previous catalog: %q, %v", data, err)
	}
}

func TestAppStoreReplaceRemoteDuringDownload(t *testing.T) {
	for _, tc := range []struct{ name, change, path, adapter string }{
		{"url", `{"repo_url":"https://store.test/new.tgz"}`, "/new.tgz", "native"},
		{"branch", `{"branch":"next"}`, "/test/store/tar.gz/refs/heads/next", "native"},
		{"adapter", `{"adapter":"casaos"}`, "/test/store/tar.gz/refs/heads/main", "casaos"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, server, db, tmp := newMobileAuthTestServer(t)
			call := appStoreCaller(t, server, setupAdminCookie(t, server.URL))
			src := appstore.Source{ID: "demo", Enabled: true, Name: "Original", Adapter: "native",
				RepoURL: "https://github.com/test/store", Branch: "main"}
			if err := srv.saveStoreSources(t.Context(), []appstore.Source{src}); err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(tmp, "appstore/cache/demo")
			adapter, _ := appstore.GetAdapter("native")
			if _, err := adapter.ExtractTarball(bytes.NewReader(storeArchive(t, "cached")), src, dir); err != nil {
				t.Fatal(err)
			}
			list := func() ListAppStoreAppsOutput {
				t.Helper()
				var result ListAppStoreAppsOutput
				call("GET", "appstore/apps", "", &result.Body)
				return result
			}
			initial := list().Body
			if initial.RefreshDue || len(initial.Items) != 1 || initial.Items[0].Version != "cached" {
				t.Fatalf("missing fresh initial cache: %+v", initial)
			}

			oldData, newData := bytes.NewReader(storeArchive(t, "obsolete")), storeArchive(t, "new")
			ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
			defer cancel()
			started := make(chan context.Context, 1)
			resume := make(chan struct{})
			var downloads atomic.Int32
			previous := http.DefaultTransport
			defer func() { http.DefaultTransport = previous }()
			http.DefaultTransport = releaseTransport(func(req *http.Request) (*http.Response, error) {
				var data io.Reader = bytes.NewReader(newData)
				if downloads.Add(1) == 1 {
					started <- req.Context()
					// A buffered response can finish extraction after cancellation.
					select {
					case <-resume:
					case <-ctx.Done():
						return nil, ctx.Err()
					}
					data = oldData
				} else if req.URL.Path != tc.path {
					t.Errorf("new download used stale URL: %s", req.URL)
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(data)}, nil
			})

			var status AppStoreSourcesOutput
			call("POST", "appstore/sync", `{}`, &status.Body)
			var old context.Context
			select {
			case old = <-started:
			case <-ctx.Done():
				t.Fatal("old download did not start")
			}
			call("PUT", "appstore/sources/demo", `{"name":"Renamed"}`, &status.Body)
			renamed := list().Body
			if !renamed.Syncing || old.Err() != nil || renamed.Sources[0].CatalogVersion != initial.Sources[0].CatalogVersion ||
				len(renamed.Items) != 1 || renamed.Items[0].SourceName != "Renamed" {
				t.Fatalf("rename disturbed cache or active download: %+v", renamed)
			}
			call("PUT", "appstore/sources/demo", tc.change, &status.Body)
			changed := list().Body
			current := changed.Sources[0]
			if old.Err() == nil || changed.Syncing || !changed.RefreshDue || len(changed.Items) != 0 ||
				current.LastSyncedAt != "" || current.CatalogVersion != "" || current.LastError != "" || current.AppCount != 0 {
				t.Fatalf("source change retained old state: %+v", changed)
			}
			if _, err := os.Stat(dir); !os.IsNotExist(err) {
				t.Fatalf("old assets or Compose files remain live: %v", err)
			}
			restarted := &Server{deps: Dependencies{Paths: srv.deps.Paths, Store: db}}
			if recovered := restarted.loadStoreSources(ctx)[0]; recovered.LastSyncedAt != "" || recovered.AppCount != 0 {
				t.Fatalf("restart restored unrelated cache: %+v", recovered)
			}

			call("POST", "appstore/sync", `{"only_if_stale":true}`, &status.Body)
			for list().Body.Syncing && ctx.Err() == nil {
				time.Sleep(5 * time.Millisecond)
			}
			if got := list().Body; got.RefreshDue || len(got.Items) != 1 || got.Items[0].SourceAdapter != tc.adapter || downloads.Load() != 2 {
				t.Fatalf("new automatic refresh did not finish independently: %+v", got)
			}
			close(resume)
			for {
				var jobs BackgroundJobsOutput
				call("GET", "jobs", "", &jobs.Body)
				slices.SortFunc(jobs.Body.Items, func(a, b store.BackgroundJob) int { return cmp.Compare(a.ID, b.ID) })
				if len(jobs.Body.Items) == 2 && jobs.Body.Items[0].Status == "failed" && jobs.Body.Items[1].Status == "success" {
					break
				}
				if ctx.Err() != nil {
					t.Fatalf("unexpected job results: %+v", jobs.Body.Items)
				}
				time.Sleep(5 * time.Millisecond)
			}
			disk, err := appstore.LoadCachedCatalog(dir)
			got := list().Body
			if err != nil || oldData.Len() == int(oldData.Size()) || len(disk) != 1 || len(got.Items) != 1 ||
				disk[0].Version == "obsolete" || disk[0].SourceAdapter != tc.adapter || got.Items[0].Version != disk[0].Version ||
				got.Sources[0].LastError != "" || got.Syncing || got.RefreshDue {
				t.Fatalf("stale download overwrote replacement: disk=%+v err=%v state=%+v", disk, err, got)
			}
		})
	}
}

func TestAppStoreReplaceRollback(t *testing.T) {
	srv, _, _, _ := newMobileAuthTestServer(t)
	rt := srv.ensureAppStore()
	src := appstore.DefaultSources()[0]
	dir := filepath.Join(rt.baseDir, src.ID)
	adapter, _ := appstore.GetAdapter("native")
	if _, err := adapter.ExtractTarball(bytes.NewReader(storeArchive(t, "cached")), src, dir); err != nil {
		t.Fatal(err)
	}
	before := srv.loadStoreSources(t.Context())[0]
	old, stop := context.WithCancel(t.Context())
	defer stop()
	st := rt.sources[src.ID]
	st.cancelSync, st.syncDone = stop, old.Done()
	rt.sources[src.ID] = st
	ctx, cancel := context.WithCancel(t.Context())
	cancel() // Fail the settings write after detaching the old directory.
	next := src
	next.Branch = "other"
	rt.sourceMu.Lock()
	err := srv.replaceRemoteStore(ctx, []appstore.Source{next}, src.ID)
	rt.sourceMu.Unlock()
	if err == nil || old.Err() != nil {
		t.Fatal("failed settings write should preserve the existing reservation")
	}
	after := srv.loadStoreSources(t.Context())[0]
	disk, err := appstore.LoadCachedCatalog(dir)
	if err != nil || len(disk) != 1 || disk[0].Version != "cached" || !after.Syncing || after.Branch != src.Branch ||
		after.LastSyncedAt != before.LastSyncedAt || after.CatalogVersion != before.CatalogVersion || after.AppCount != 1 {
		t.Fatalf("failed settings write lost old cache: %+v, disk=%+v, %v", after, disk, err)
	}
}

func TestAppStoreLocalWritePreservesConcurrentRemoteEdit(t *testing.T) {
	srv, server, _, tmp := newMobileAuthTestServer(t)
	call := appStoreCaller(t, server, setupAdminCookie(t, server.URL))
	local := appstore.Source{ID: "local", Adapter: "local", LocalPath: filepath.Join(tmp, "local"), Enabled: true}
	if err := srv.saveStoreSources(t.Context(), []appstore.Source{appstore.DefaultSources()[0], local}); err != nil {
		t.Fatal(err)
	}
	// Simulate a Git pull started before two edits and completed after them.
	snapshot := srv.loadStoreSources(t.Context())[1]
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		select {
		case <-t.Context().Done():
			return
		case <-release:
		}
		done <- srv.saveLocalStoreChange(t.Context(), snapshot, func(src *appstore.Source) {
			src.LastPulledAt = "2026-01-01T00:00:00Z"
		})
	}()
	var out AppStoreSourcesOutput
	call("PUT", "appstore/sources/mingyue-official", `{"branch":"next"}`, &out.Body)
	call("PUT", "appstore/sources/local", `{"name":"Renamed"}`, &out.Body)
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	got := srv.loadStoreSources(t.Context())
	if got[0].Branch != "next" || got[1].Name != "Renamed" || got[1].LastPulledAt == "" {
		t.Fatalf("local timestamp update replaced a newer edit: %+v", got)
	}
}
