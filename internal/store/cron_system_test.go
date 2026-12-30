package store

import "testing"

func TestCronSystemRegistrationReconcilesByKey(t *testing.T) {
	ctx := t.Context()
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	tasks, err := st.ListCronTasks(ctx)
	if err != nil || len(tasks) != 1 {
		t.Fatalf("system jobs: %+v, %v", tasks, err)
	}
	want := tasks[0]
	if want.SystemKey != AttachmentCleanupKey || want.Name != "附件清理" || want.Schedule != "17 3 * * *" ||
		want.Kind != "internal" || !want.Enabled || want.TimeoutSec != 120 {
		t.Fatalf("cleanup definition changed: %+v", want)
	}
	user, err := st.CreateCronTask(ctx, CronTaskInput{
		Name: want.Name, Schedule: "@daily", Kind: "shell", Command: "echo user", Enabled: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Simulate an older definition with a recorded run and stale command fields.
	run, err := st.RecordCronRun(ctx, CronRun{
		TaskID: want.ID, Status: "success", Output: "prior result", DurationMs: 17,
		StartedAt: "2026-01-02T07:17:00Z", FinishedAt: "2026-01-02T07:17:01Z",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.db.ExecContext(ctx, `UPDATE cron_tasks SET name='old', schedule='17 * * * *', timeout_sec=5,
		enabled=0, kind='shell', command='echo old', work_dir='/tmp', webhook_url='old', webhook_method='GET'
		WHERE id=?`, want.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.registerSystemTasks(ctx); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetCronTask(ctx, want.ID)
	if err != nil {
		t.Fatal(err)
	}
	want.LastStatus, want.LastRunAt, want.LastDurationMs = run.Status, run.FinishedAt, run.DurationMs
	want.UpdatedAt = got.UpdatedAt
	if *got != want {
		t.Fatalf("reconciled task: %+v, want %+v", *got, want)
	}
	history, err := st.ListCronRuns(ctx, want.ID, 30)
	if err != nil || len(history) != 1 || history[0] != *run {
		t.Fatalf("lost run: %+v, %v", history, err)
	}

	// An unchanged definition must not rewrite the row on subsequent starts.
	want.UpdatedAt = "2026-01-02T07:17:01Z"
	if _, err := st.db.ExecContext(ctx, `UPDATE cron_tasks SET updated_at=? WHERE id=?`, want.UpdatedAt, want.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.registerSystemTasks(ctx); err != nil {
		t.Fatal(err)
	}
	tasks, err = st.ListCronTasks(ctx)
	if err != nil || len(tasks) != 2 || tasks[0] != want || tasks[1] != *user {
		t.Fatalf("registration rewrote tasks: %+v, %v", tasks, err)
	}
}
