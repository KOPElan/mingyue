package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestAgentQueuePersistenceAndRecovery(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "store.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	profile, err := s.GetAgentProfileBySlug(ctx, "codex")
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.CreateAgentProject(ctx, AgentProjectInput{Name: "A", WorkDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	enqueue := func(title string) (*AgentTask, *AgentTaskEntry) {
		t.Helper()
		task, err := s.CreateAgentTask(ctx, AgentTaskInput{ProjectID: p.ID, Title: title})
		if err != nil {
			t.Fatal(err)
		}
		entry, err := s.EnqueueAgentRun(ctx, task, profile, dir, AgentApprovalModeUnattended, 0)
		if err != nil {
			t.Fatal(err)
		}
		return task, entry
	}
	a, first := enqueue("A")
	b, second := enqueue("B")
	c, third := enqueue("C")
	head, err := s.FirstAgentDispatch(ctx, dir)
	if err != nil || head.EntryID != first.ID {
		t.Fatalf("bad head %+v %v", head, err)
	}
	other := AgentDispatch{EntryID: second.ID, TaskID: b.ID, WorkDir: dir}
	if err := s.StartQueuedAgentRun(ctx, &other, "log"); err == nil {
		t.Fatal("jumped the queue")
	}
	if err := s.StartQueuedAgentRun(ctx, head, "log"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CancelQueuedAgentRun(ctx, a.ID, first.ID); err == nil {
		t.Fatal("cancelled an active run")
	}
	if _, err := s.UpdateAgentTask(ctx, b.ID, "changed", "ignored", ""); err == nil {
		t.Fatal("edited queued requirement")
	}
	if _, err := s.EnqueueAgentRun(ctx, b, profile, dir, "", 0); err == nil {
		t.Fatal("duplicate accepted")
	}
	if err := s.TransitionAgentRun(ctx, a.ID, first.ID, AgentRunStatusWaitingApproval, "", ""); err != nil {
		t.Fatal(err)
	}
	tasks, err := s.ListAgentTasks(ctx, AgentTaskFilter{Status: AgentTaskStatusQueued})
	if err != nil || len(tasks) != 2 || tasks[0].ID != b.ID || tasks[0].Queue.PreviousTaskID != a.ID || tasks[0].Queue.PreviousProject != "A" || tasks[1].Queue.Position != 2 {
		t.Fatalf("queue %+v %v", tasks, err)
	}
	sum, err := s.GetAgentSummary(ctx)
	if err != nil || sum.QueuedCount != 2 || sum.RunningCount != 0 || sum.WaitingApprovalCount != 1 {
		t.Fatalf("counts %+v %v", sum, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := s.RecoverInterruptedAgentRuns(ctx); err != nil || n != 1 {
		t.Fatalf("recovered %d: %v", n, err)
	}
	got, err := s.GetAgentTaskEntry(ctx, first.ID)
	if err != nil || got.RunStatus != AgentRunStatusInterrupted {
		t.Fatalf("running reply %+v %v", got, err)
	}
	head, err = s.FirstAgentDispatch(ctx, dir)
	if err != nil || head.TaskID != b.ID || head.PauseReason != "restart" {
		t.Fatalf("restart head %+v %v", head, err)
	}
	if _, err := s.CancelQueuedAgentRun(ctx, b.ID, third.ID); err == nil {
		t.Fatal("stale cancellation accepted")
	}
	if _, err := s.CancelQueuedAgentRun(ctx, b.ID, second.ID); err != nil {
		t.Fatal(err)
	}
	reset, err := s.GetAgentTask(ctx, b.ID)
	if err != nil || reset.Status != AgentTaskStatusOpen || reset.EntryCount != 0 || reset.ActiveAgent != "" || reset.ApprovalMode != AgentApprovalModeApproval {
		t.Fatalf("draft %+v %v", reset, err)
	}
	remaining, err := s.GetAgentTask(ctx, c.ID)
	if err != nil || remaining.Queue.Position != 1 || remaining.Queue.PreviousTaskID != 0 || remaining.Queue.PauseReason != "restart" {
		t.Fatalf("remaining %+v %v", remaining, err)
	}
	if err := s.DeleteAgentProject(ctx, c.ProjectID); err != nil {
		t.Fatal(err)
	}
	if next, err := s.FirstAgentDispatch(ctx, dir); err != nil || next != nil {
		t.Fatalf("orphaned dispatch %+v %v", next, err)
	}
}
