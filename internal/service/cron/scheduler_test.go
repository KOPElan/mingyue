package cron

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/KOPElan/mingyue/internal/store"
)

func TestCronParseScheduleAndNextRun(t *testing.T) {
	base := time.Date(2026, 6, 15, 10, 2, 0, 0, time.UTC)

	cases := []struct {
		expr string
		want time.Time
	}{
		{"*/5 * * * *", time.Date(2026, 6, 15, 10, 5, 0, 0, time.UTC)},
		{"@hourly", time.Date(2026, 6, 15, 11, 0, 0, 0, time.UTC)},
		{"@daily", time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC)},
		{"30 14 15 * *", time.Date(2026, 6, 15, 14, 30, 0, 0, time.UTC)},
		{"@every 15m", time.Date(2026, 6, 15, 10, 15, 0, 0, time.UTC)},
	}

	for _, tc := range cases {
		s, err := ParseSchedule(tc.expr)
		if err != nil {
			t.Fatalf("ParseSchedule(%q) unexpected error: %v", tc.expr, err)
		}
		got := s.NextRun(base)
		if !got.Equal(tc.want) {
			t.Errorf("NextRun(%q) = %v, want %v", tc.expr, got, tc.want)
		}
		if !s.Matches(got) {
			t.Errorf("Matches(%q, %v) = false, want true", tc.expr, got)
		}
	}

	invalid := []string{"", "* * *", "60 * * * *", "* 25 * * *", "@every 10s", "abc * * * *"}
	for _, expr := range invalid {
		if _, err := ParseSchedule(expr); err == nil {
			t.Errorf("ParseSchedule(%q) expected error, got nil", expr)
		}
	}
}

func TestCronExecuteShellAndWebhook(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open memory store: %v", err)
	}
	defer st.Close()

	sched := NewScheduler(st, nil)
	ctx := context.Background()

	// 1. Shell task
	shellTask, err := st.CreateCronTask(ctx, store.CronTaskInput{
		Name:       "echo-test",
		Schedule:   "*/5 * * * *",
		Kind:       "shell",
		Command:    "echo mingyue-cron-ok",
		TimeoutSec: 30,
		Enabled:    true,
	})
	if err != nil {
		t.Fatalf("CreateCronTask shell: %v", err)
	}

	run, err := sched.RunNow(ctx, shellTask.ID)
	if err != nil {
		t.Fatalf("RunNow shell: %v", err)
	}
	if run.Status != "success" || run.ExitCode != 0 {
		t.Fatalf("unexpected shell run status=%s exit=%d output=%q", run.Status, run.ExitCode, run.Output)
	}
	if !strings.Contains(run.Output, "mingyue-cron-ok") {
		t.Errorf("shell output %q missing expected marker", run.Output)
	}

	// 2. Webhook task
	hit := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			hit = true
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("hook-ack"))
	}))
	defer srv.Close()

	hookTask, err := st.CreateCronTask(ctx, store.CronTaskInput{
		Name:          "webhook-test",
		Schedule:      "@hourly",
		Kind:          "webhook",
		WebhookURL:    srv.URL,
		WebhookMethod: "POST",
		TimeoutSec:    15,
		Enabled:       true,
	})
	if err != nil {
		t.Fatalf("CreateCronTask webhook: %v", err)
	}

	hookRun, err := sched.RunNow(ctx, hookTask.ID)
	if err != nil {
		t.Fatalf("RunNow webhook: %v", err)
	}
	if !hit || hookRun.Status != "success" || hookRun.ExitCode != 200 {
		t.Fatalf("unexpected webhook run hit=%v status=%s exit=%d output=%q", hit, hookRun.Status, hookRun.ExitCode, hookRun.Output)
	}
	if !strings.Contains(hookRun.Output, "hook-ack") {
		t.Errorf("webhook output %q missing hook-ack", hookRun.Output)
	}

	// Verify run history persistence.
	runs, err := st.ListCronRuns(ctx, shellTask.ID, 10)
	if err != nil || len(runs) != 1 {
		t.Fatalf("ListCronRuns len=%d err=%v", len(runs), err)
	}
}
