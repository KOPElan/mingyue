package cron

import (
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/KOPElan/mingyue/internal/store"
)

func TestCronCleanupAndHistory(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	list, err := st.ListCronTasks(ctx)
	if err != nil || len(list) != 1 {
		t.Fatal("cleanup task", err)
	}
	task := list[0]
	s := NewScheduler(st, nil)
	sched, err := ParseSchedule(task.Schedule)
	if err != nil || !sched.Matches(time.Date(2026, 10, 1, 7, 17, 0, 0, time.UTC)) {
		t.Fatal("cleanup schedule", err)
	}
	if _, err := s.RunNow(ctx, task.ID); !errors.Is(err, store.ErrSystemTask) {
		t.Fatal("allowed manual run", err)
	}
	if _, err := st.StageAgentFile(ctx, 1, "private.txt", "text/plain", []byte("xyz")); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("UPDATE agent_attachments SET expires_at=1"); err != nil {
		t.Fatal(err)
	}
	rec, err := s.ExecuteTask(ctx, task)
	if err != nil || rec.Status != "success" || rec.Output != "expired_refs=1 removed_objects=1 freed_bytes=3" {
		t.Fatalf("cleanup: %+v %v", rec, err)
	}
	// A malformed system job must never fall through to the user shell handler.
	task.Kind = "shell"
	task.Command = "echo SHOULD_NOT_RUN"
	rec, err = s.ExecuteTask(ctx, task)
	if err != nil || rec.Status != "failed" || strings.Contains(rec.Output, "SHOULD_NOT_RUN") {
		t.Fatal("unexpected fallback", rec, err)
	}
	other, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	list, err = other.ListCronTasks(ctx)
	if err != nil || len(list) != 1 || list[0].ID != task.ID {
		t.Fatal("non-idempotent registration", list, err)
	}
	history, err := other.ListCronRuns(ctx, task.ID, 30)
	if err != nil || len(history) != 2 || history[1].Status != "success" {
		t.Fatal("missing history", history, err)
	}
}

func TestCronSystemTaskRejectsInvalidBindings(t *testing.T) {
	ctx := t.Context()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	tasks, err := st.ListCronTasks(ctx)
	if err != nil || len(tasks) == 0 {
		t.Fatal("missing system tasks", err)
	}
	s := NewScheduler(st, nil)
	for _, task := range tasks {
		if _, err := ParseSchedule(task.Schedule); err != nil {
			t.Fatalf("invalid built-in schedule for %s: %v", task.SystemKey, err)
		}
	}
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("invalid system task reached webhook")
	}))
	defer hook.Close()
	for name, task := range map[string]store.CronTask{
		"unknown":         {SystemKey: "unknown", Kind: "internal"},
		"missing":         {Kind: "internal"},
		"command":         {SystemKey: store.AttachmentCleanupKey, Kind: "internal", Command: "echo unexpected"},
		"webhook":         {SystemKey: store.AttachmentCleanupKey, Kind: "webhook", WebhookURL: hook.URL, WebhookMethod: "POST"},
		"unknown webhook": {SystemKey: "unknown", Kind: "webhook", WebhookURL: hook.URL, WebhookMethod: "POST"},
	} {
		t.Run(name, func(t *testing.T) {
			task.ID = tasks[0].ID
			run, err := s.ExecuteTask(ctx, task)
			if err != nil || run.Status != "failed" || run.ExitCode != 1 {
				t.Fatalf("invalid system job did not fail safely: %+v, %v", run, err)
			}
		})
	}
}
