package api

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/KOPElan/mingyue/internal/store"
)

func TestBackgroundJobsAccessProgressAndRecovery(t *testing.T) {
	app, server, db, _ := newMobileAuthTestServer(t)
	cookie := setupAdminCookie(t, server.URL)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	user, err := db.ValidateSession(ctx, cookie.Value)
	if err != nil {
		t.Fatal(err)
	}
	request := func(path string, auth bool) *http.Response {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, "GET", server.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if auth {
			req.AddCookie(cookie)
		}
		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	anon := request("/api/v1/jobs", false)
	anon.Body.Close()
	if anon.StatusCode != 401 {
		t.Fatalf("unauthenticated GET returned %d", anon.StatusCode)
	}
	list := func() []store.BackgroundJob {
		t.Helper()
		resp := request("/api/v1/jobs", true)
		defer resp.Body.Close()
		if resp.StatusCode != 200 || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatalf("list status=%d headers=%v", resp.StatusCode, resp.Header)
		}
		var out BackgroundJobsOutput
		if err := json.NewDecoder(resp.Body).Decode(&out.Body); err != nil {
			t.Fatal(err)
		}
		return out.Body.Items
	}
	sse := request("/api/v1/events", true)
	defer sse.Body.Close()
	stream := bufio.NewScanner(sse.Body)
	changed := func() {
		t.Helper()
		if data := nextSyncEvent(t, stream, "jobs.changed"); data != "{}" {
			t.Fatalf("job metadata on shared SSE stream: %s", data)
		}
	}
	// A rejected/duplicate request never starts a job. Unexpected input cannot
	// turn paths, scripts or command output into job metadata.
	app.jobs.CLIProgress(user.ID, "/private/cli")("downloading")
	progress := app.jobs.CLIProgress(user.ID, "codex")
	progress("installing")
	if len(list()) != 0 {
		t.Fatal("recorded an unaccepted job")
	}
	progress("downloading")
	changed()
	progress("verifying")
	progress("installing")
	changed()
	progress("downloading")
	if rows := list(); len(rows) != 1 || rows[0].Stage != "installing" || rows[0].Target != "codex" || rows[0].Status != "running" {
		t.Fatalf("wrong stage: %+v", rows)
	}
	progress("verifying")
	changed()
	progress("success")
	changed()
	progress("failed")
	batch := app.jobs.StartStoreSync(user.ID, 2)
	changed()
	batch.SourceDone(true)
	changed()
	if rows := list(); len(rows) != 2 || rows[0].Completed != 1 || rows[0].Status != "running" || rows[1].Status != "success" {
		t.Fatalf("bad ordering: %+v", rows)
	}
	batch.SourceDone(false)
	changed()
	if data := nextSyncEvent(t, stream, "notification.created"); !strings.Contains(data, "/apps/store") {
		t.Fatalf("missing return link %s", data)
	}
	batch.SourceDone(false)
	failed := app.jobs.CLIProgress(user.ID, "copilot")
	failed("downloading")
	failed("failed")
	failed("failed")
	crashed := app.jobs.CLIProgress(user.ID, "antigravity")
	crashed("downloading")
	app.jobs.Recover(ctx)
	app.jobs.Recover(ctx)
	crashed("success")
	rows := list()
	if len(rows) != 4 || rows[0].Status != "interrupted" || rows[1].Failed != 1 || rows[2].Failed != 1 || rows[2].Completed != 2 {
		t.Fatalf("wrong final state: %+v", rows)
	}
	alerts, unread, err := db.ListNotifications(ctx, 10)
	if err != nil || unread != 3 || len(alerts) != 3 {
		t.Fatalf("expected 3 alerts: %+v %v", alerts, err)
	}
	for _, alert := range alerts {
		if (alert.Level == "warning") != strings.Contains(alert.Title, "中断") || (alert.Level != "error" && alert.Level != "warning") {
			t.Fatalf("unexpected alert level: %+v", alert)
		}
		if alert.Category != "jobs" || (alert.Source == "cli.install" && alert.Link != "/system/agents") || strings.Contains(alert.Message, "codex") {
			t.Fatalf("unexpected job metadata: %+v", alert)
		}
	}
}

func TestBackgroundJobParallelSources(t *testing.T) {
	app, server, db, _ := newMobileAuthTestServer(t)
	session := setupAdminCookie(t, server.URL)
	user, err := db.ValidateSession(t.Context(), session.Value)
	if err != nil {
		t.Fatal(err)
	}
	group := app.jobs.StartStoreSync(user.ID, 20)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() { group.SourceDone(i%2 == 0) })
	}
	wg.Wait()
	jobs, err := db.ListBackgroundJobs(t.Context(), user.ID)
	if err != nil || len(jobs) != 1 || jobs[0].Completed != 20 || jobs[0].Failed != 10 || jobs[0].Status != "failed" {
		t.Fatalf("lost progress: %+v %v", jobs, err)
	}
}
