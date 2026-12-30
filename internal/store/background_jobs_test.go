package store

import (
	"encoding/json"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func newJobStore(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	_, err = s.db.ExecContext(t.Context(), `INSERT INTO users (id, username, display_name, password_hash, created_at, updated_at)
		VALUES (1, 'alice', 'Alice', '', '', ''), (2, 'bob', 'Bob', '', '', '')`)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func startSyncJob(t *testing.T, s *Store, owner int64) BackgroundJob {
	t.Helper()
	job, err := s.CreateBackgroundJob(t.Context(), owner, BackgroundJob{Kind: "store.sync", Stage: "syncing", Total: 4})
	if err != nil {
		t.Fatal(err)
	}
	return job
}

func TestBackgroundJobProgressAndOwnership(t *testing.T) {
	ctx := t.Context()
	s := newJobStore(t, ":memory:")
	job := startSyncJob(t, s, 1)
	if _, err := time.Parse(time.RFC3339Nano, job.CreatedAt); err != nil || job.CreatedAt != job.UpdatedAt || job.Status != "running" {
		t.Fatalf("unexpected job: %+v", job)
	}
	if jobs, err := s.ListBackgroundJobs(ctx, 2); err != nil || jobs == nil || len(jobs) != 0 {
		t.Fatalf("other account list: %+v, %v", jobs, err)
	}
	update := func(owner int64, completed, failed int, status string, want bool) {
		t.Helper()
		job.Completed, job.Failed, job.Status = completed, failed, status
		ok, err := s.UpdateBackgroundJob(ctx, owner, job)
		if err != nil || ok != want {
			t.Fatalf("update %+v as %d: got %t, %v, want %t", job, owner, ok, err, want)
		}
	}
	update(2, 4, 0, "success", false)
	update(1, 2, 1, "running", true)
	update(1, 2, 1, "running", false)
	update(1, 1, 1, "running", false)
	update(1, 3, 0, "running", false)
	job.Kind, job.Target, job.Total = "cli.install", "codex", 99
	update(1, 4, 1, "failed", true)
	update(1, 4, 1, "failed", false)
	update(1, 4, 1, "running", false)
	jobs, err := s.ListBackgroundJobs(ctx, 1)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("list: %+v, %v", jobs, err)
	}
	got := jobs[0]
	if got.Kind != "store.sync" || got.Target != "" || got.Status != "failed" || got.Total != 4 ||
		got.Completed != 4 || got.Failed != 1 || got.CreatedAt != job.CreatedAt {
		t.Fatalf("unexpected stored fields: %+v", got)
	}
	raw, err := json.Marshal(got)
	var fields map[string]any
	if err != nil || json.Unmarshal(raw, &fields) != nil || len(fields) != 10 ||
		fields["created_at"] != got.CreatedAt || fields["updated_at"] != got.UpdatedAt || fields["owner_id"] != nil {
		t.Fatalf("unexpected public payload: %s", raw)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM users WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if jobs, err := s.ListBackgroundJobs(ctx, 1); err != nil || len(jobs) != 0 {
		t.Fatalf("owner deletion: %+v, %v", jobs, err)
	}
}

func TestBackgroundJobOnlyOneTerminalClaim(t *testing.T) {
	ctx := t.Context()
	s := newJobStore(t, ":memory:")
	job, err := s.CreateBackgroundJob(ctx, 1, BackgroundJob{Kind: "cli.install", Target: "codex", Stage: "downloading", Total: 1})
	if err != nil {
		t.Fatal(err)
	}
	for _, stage := range []string{"installing", "verifying"} {
		job.Stage = stage
		if ok, err := s.UpdateBackgroundJob(ctx, 1, job); !ok || err != nil {
			t.Fatalf("advance to %s: %t, %v", stage, ok, err)
		}
	}
	var wg sync.WaitGroup
	var claimed [8]bool
	for i := range claimed {
		wg.Go(func() {
			final := job
			final.Completed, final.Status = 1, "success"
			if i%2 == 0 {
				final.Failed, final.Status = 1, "failed"
			}
			ok, err := s.UpdateBackgroundJob(ctx, 1, final)
			if err != nil {
				t.Errorf("finish %d: %v", i, err)
			}
			claimed[i] = ok
		})
	}
	wg.Wait()
	winners := 0
	for _, ok := range claimed {
		if ok {
			winners++
		}
	}
	if winners != 1 {
		t.Fatalf("expected a single terminal claim, got %d", winners)
	}
}

func TestBackgroundJobRecoveryAndBoundedHistory(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "jobs.db")
	s := newJobStore(t, path)
	active := startSyncJob(t, s, 1)
	var latest BackgroundJob
	for range 33 {
		latest = startSyncJob(t, s, 1)
		latest.Completed, latest.Status = 4, "success"
		if ok, err := s.UpdateBackgroundJob(ctx, 1, latest); !ok || err != nil {
			t.Fatalf("finish: %t, %v", ok, err)
		}
		startSyncJob(t, s, 2)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	jobs, err := reopened.ListBackgroundJobs(ctx, 1)
	if err != nil || len(jobs) != 31 || jobs[0] != active || jobs[1].ID != latest.ID {
		t.Fatalf("expected active and 30 most recent terminal jobs after reopening, got %d, err=%v", len(jobs), err)
	}
	if other, err := reopened.ListBackgroundJobs(ctx, 2); err != nil || len(other) != 33 {
		t.Fatalf("other account must retain all active jobs: %d, %v", len(other), err)
	}
	// A failure to prune must not persist a completion or report any recovery
	// claim. Both transitions can safely be retried afterwards.
	if _, err := reopened.db.ExecContext(ctx, `CREATE TEMP TRIGGER reject_prune BEFORE DELETE ON background_jobs
		BEGIN SELECT RAISE(ABORT, 'prune failed'); END`); err != nil {
		t.Fatal(err)
	}
	active.Status, active.Completed = "success", active.Total
	if ok, err := reopened.UpdateBackgroundJob(ctx, 1, active); ok || err == nil {
		t.Fatalf("committed despite prune failure: %t, %v", ok, err)
	}
	if claims, err := reopened.InterruptBackgroundJobs(ctx); len(claims) != 0 || err == nil {
		t.Fatalf("claimed despite prune failure: %d, %v", len(claims), err)
	}
	if _, err := reopened.db.ExecContext(ctx, `DROP TRIGGER reject_prune`); err != nil {
		t.Fatal(err)
	}
	recovered, err := reopened.InterruptBackgroundJobs(ctx)
	if err != nil || len(recovered) != 34 {
		t.Fatalf("expected 34 interrupted jobs, got %d, %v", len(recovered), err)
	}
	for _, j := range recovered {
		if j.Status != "interrupted" || j.Stage != "syncing" {
			t.Fatalf("unexpected recovery: %+v", j)
		}
	}
	for _, owner := range []int64{1, 2} {
		jobs, err = reopened.ListBackgroundJobs(ctx, owner)
		if err != nil || len(jobs) != 30 || jobs[0].Status != "interrupted" {
			t.Fatalf("history for owner %d: %d jobs, %v", owner, len(jobs), err)
		}
	}
	if jobs, err := reopened.InterruptBackgroundJobs(ctx); err != nil || len(jobs) != 0 {
		t.Fatalf("duplicate recovery: %+v, %v", jobs, err)
	}
}

func TestBackgroundJobRejectsFreeTextAndInvalidCounters(t *testing.T) {
	ctx := t.Context()
	s := newJobStore(t, ":memory:")
	for _, job := range []BackgroundJob{
		{Kind: "store.sync", Stage: "syncing", Total: 0},
		{Kind: "store.sync", Stage: "syncing", Total: 4, Completed: 5},
		{Kind: "store.sync", Stage: "syncing", Total: 4, Failed: 1},
		{Kind: "store.sync", Stage: "syncing", Total: 4, Completed: -1},
		{Kind: "cli.install", Target: "/tmp/script", Stage: "installing", Total: 1},
		{Kind: "sh run.sh", Stage: "syncing", Total: 1},
	} {
		if _, err := s.CreateBackgroundJob(ctx, 1, job); err == nil {
			t.Errorf("accepted invalid job: %+v", job)
		}
	}
	job := startSyncJob(t, s, 1)
	job.Stage = "sensitive output"
	if ok, err := s.UpdateBackgroundJob(ctx, 1, job); err == nil || ok {
		t.Errorf("accepted invalid stage")
	}
}
