package agents

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/KOPElan/mingyue/internal/store"
)

type heldTurn struct {
	TurnRequest
	finish chan error
}

type serialAdapter struct {
	*CodexAdapter
	started chan heldTurn
}

func (a *serialAdapter) RunTurn(ctx context.Context, req TurnRequest, emit func(Event)) (*TurnResult, error) {
	turn := heldTurn{req, make(chan error, 1)}
	a.started <- turn
	if strings.Contains(req.Prompt, "need approval") {
		if _, err := req.WaitApproval(ctx, ApprovalRequest{ApprovalID: "once", Kind: "command", Title: "test"}); err != nil {
			return nil, err
		}
	}
	select {
	case err := <-turn.finish:
		return &TurnResult{FinalText: "done"}, err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (a *serialAdapter) next(t *testing.T, taskID int64) heldTurn {
	t.Helper()
	select {
	case got := <-a.started:
		if got.TaskID != taskID {
			t.Fatalf("unexpected handoff to task %d, want %d", got.TaskID, taskID)
		}
		return got
	case <-time.After(3 * time.Second):
		t.Fatalf("task %d did not start", taskID)
		return heldTurn{}
	}
}

func waitAgentTask(t *testing.T, s *store.Store, id int64, status, reason string) *store.AgentTask {
	t.Helper()
	var got *store.AgentTask
	for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		var err error
		got, err = s.GetAgentTask(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status == status && (reason == "" || got.Queue != nil && got.Queue.PauseReason == reason) {
			return got
		}
	}
	t.Fatalf("want %s/%s, got %+v", status, reason, got)
	return nil
}

func serialManager(t *testing.T, st *store.Store, root string) (*Manager, *serialAdapter) {
	t.Helper()
	mgr := NewManager(st, nil, nil, root)
	a := &serialAdapter{NewCodexAdapter(), make(chan heldTurn, 16)}
	mgr.RegisterAdapter(a)
	t.Cleanup(mgr.Shutdown)
	return mgr, a
}

func serialSetup(t *testing.T) (*Manager, *serialAdapter, *store.AgentProject) {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	m, a := serialManager(t, st, dir)
	p, err := st.CreateAgentProject(context.Background(), store.AgentProjectInput{Name: "Demo", WorkDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	return m, a, p
}

func serialTask(t *testing.T, m *Manager, project int64, title string) *store.AgentTask {
	t.Helper()
	tk, e, err := m.CreateTask(context.Background(), store.AgentTaskInput{ProjectID: project, Title: title}, "codex", nil)
	if err != nil || e == nil {
		t.Fatalf("submit %s: %v (%+v)", title, err, tk)
	}
	return tk
}

func TestAgentSerialDispatchHandoff(t *testing.T) {
	ctx := context.Background()
	m, a, p := serialSetup(t)
	first := serialTask(t, m, p.ID, "need approval")
	turn := a.next(t, first.ID)
	waitAgentTask(t, m.store, first.ID, "waiting_approval", "")
	draft, _, err := m.CreateTask(ctx, store.AgentTaskInput{ProjectID: p.ID, Title: "draft"}, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	manual, err := m.DispatchTask(ctx, draft.ID, "codex", "approval")
	if err != nil || manual.RunStatus != "queued" {
		t.Fatalf("manual dispatch %+v %v", manual, err)
	}
	third, _, err := m.CreateTask(ctx, store.AgentTaskInput{ProjectID: p.ID, Title: "comment"}, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, comment, err := m.AddComment(ctx, third.ID, "@{agent:codex} check files", "", "unattended", nil)
	if err != nil || comment.RunStatus != "queued" {
		t.Fatalf("comment %+v %v", comment, err)
	}
	if _, _, err := m.AddComment(ctx, third.ID, "later note", "", "", nil); err != nil {
		t.Fatal(err)
	}
	fourth := serialTask(t, m, p.ID, "fourth")
	if fourth.Queue == nil || fourth.Queue.Position != 3 || fourth.Queue.PreviousTaskID != third.ID {
		t.Fatalf("bad queue %+v", fourth.Queue)
	}
	if _, err := m.DispatchTask(ctx, draft.ID, "codex", ""); err == nil {
		t.Fatal("duplicate dispatch")
	}
	other, err := m.store.CreateAgentProject(ctx, store.AgentProjectInput{Name: "Other", WorkDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	independent := serialTask(t, m, other.ID, "independent")
	a.next(t, independent.ID).finish <- nil
	waitAgentTask(t, m.store, independent.ID, "in_review", "")
	if err := m.SubmitApproval(ctx, first.ID, "once", "accept"); err != nil {
		t.Fatal(err)
	}
	turn.finish <- nil
	two := a.next(t, draft.ID)
	if two.EntryID != manual.ID {
		t.Fatal("new entry created on handoff")
	}
	if err := m.ChangeQueue(ctx, draft.ID, manual.ID, "cancel"); err == nil {
		t.Fatal("stale click stopped running task")
	}
	two.finish <- errors.New("test failure")
	three := a.next(t, third.ID)
	if !strings.Contains(three.Prompt, "check files") || strings.Contains(three.Prompt, "later note") || three.ApprovalMode != "unattended" {
		t.Fatalf("wrong queued prompt %+v", three)
	}
	if err := m.CancelRun(third.ID); err != nil {
		t.Fatal(err)
	}
	a.next(t, fourth.ID).finish <- nil
	waitAgentTask(t, m.store, fourth.ID, "in_review", "")
	waitAgentTask(t, m.store, draft.ID, "open", "")
	waitAgentTask(t, m.store, third.ID, "open", "")
}

func TestAgentSerialCancelCloseAndDelete(t *testing.T) {
	ctx := context.Background()
	m, a, p := serialSetup(t)
	first := serialTask(t, m, p.ID, "first")
	turn := a.next(t, first.ID)
	cancel := serialTask(t, m, p.ID, "cancel")
	closeTask := serialTask(t, m, p.ID, "close")
	removed := serialTask(t, m, p.ID, "delete")
	last := serialTask(t, m, p.ID, "last")
	if err := m.ChangeQueue(ctx, cancel.ID, cancel.Queue.EntryID, "cancel"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.SetTaskStatus(ctx, closeTask.ID, "closed"); err != nil {
		t.Fatal(err)
	}
	if err := m.DeleteTaskWithCleanup(ctx, removed.ID); err != nil {
		t.Fatal(err)
	}
	got := waitAgentTask(t, m.store, last.ID, "queued", "")
	if got.Queue.Position != 1 || got.Queue.PreviousTaskID != first.ID {
		t.Fatalf("previous=%+v", got.Queue)
	}
	requeued, err := m.DispatchTask(ctx, cancel.ID, "codex", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.ChangeQueue(ctx, cancel.ID, cancel.Queue.EntryID, "cancel"); err == nil {
		t.Fatal("stale cancel accepted")
	}
	turn.finish <- nil
	a.next(t, last.ID).finish <- nil
	retry := a.next(t, cancel.ID)
	if retry.EntryID != requeued.ID {
		t.Fatal("wrong turn")
	}
	retry.finish <- nil
	waitAgentTask(t, m.store, cancel.ID, "in_review", "")
}

func TestAgentSerialRestartAndPreflight(t *testing.T) {
	ctx := context.Background()
	m, a, p := serialSetup(t)
	first := serialTask(t, m, p.ID, "need approval")
	a.next(t, first.ID)
	waitAgentTask(t, m.store, first.ID, "waiting_approval", "")
	second := serialTask(t, m, p.ID, "second")
	third := serialTask(t, m, p.ID, "third")
	m.Shutdown()
	waitAgentTask(t, m.store, first.ID, "open", "")
	fresh, b := serialManager(t, m.store, t.TempDir())
	if _, err := fresh.RecoverInterrupted(ctx); err != nil {
		t.Fatal(err)
	}
	if err := fresh.SubmitApproval(ctx, first.ID, "once", "accept"); err == nil {
		t.Fatal("approval survived restart")
	}
	waitAgentTask(t, m.store, second.ID, "queued", "restart")
	if err := fresh.ChangeQueue(ctx, third.ID, third.Queue.EntryID, "resume"); err == nil {
		t.Fatal("jumped paused head")
	}
	if err := fresh.ChangeQueue(ctx, second.ID, second.Queue.EntryID, "resume"); err != nil {
		t.Fatal(err)
	}
	b.next(t, second.ID).finish <- nil
	waitAgentTask(t, m.store, second.ID, "in_review", "")
	waitAgentTask(t, m.store, third.ID, "queued", "restart")
	fresh.SetDispatchGuard(func() bool { return false })
	if err := fresh.ChangeQueue(ctx, third.ID, third.Queue.EntryID, "resume"); err == nil {
		t.Fatal("started while disabled")
	}
	waitAgentTask(t, m.store, third.ID, "queued", "feature")
	fresh.SetDispatchGuard(func() bool { return true })
	if _, err := m.store.UpdateAgentProject(ctx, p.ID, store.AgentProjectInput{Name: "changed", WorkDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	if err := fresh.ChangeQueue(ctx, third.ID, third.Queue.EntryID, "resume"); err == nil {
		t.Fatal("started in changed directory")
	}
	waitAgentTask(t, m.store, third.ID, "queued", "directory")
	if len(b.started) != 0 || len(a.started) != 0 {
		t.Fatal("unexpected restart")
	}
}

func TestAgentSerialAliasAndDisabledProfile(t *testing.T) {
	ctx := context.Background()
	m, a, p := serialSetup(t)
	link := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(p.WorkDir, link); err != nil {
		t.Skip(err)
	}
	alias, err := m.store.CreateAgentProject(ctx, store.AgentProjectInput{Name: "Alias", WorkDir: link})
	if err != nil {
		t.Fatal(err)
	}
	first := serialTask(t, m, p.ID, "first")
	turn := a.next(t, first.ID)
	queued := serialTask(t, m, alias.ID, "queued")
	if queued.Queue == nil || queued.Queue.PreviousTaskID != first.ID {
		t.Fatal("path alias bypassed queue")
	}
	profile, err := m.store.GetAgentProfileBySlug(ctx, "codex")
	if err != nil {
		t.Fatal(err)
	}
	_, err = m.store.UpdateAgentProfile(ctx, profile.ID, store.AgentProfileInput{Slug: "codex", Name: "Disabled", CLIType: "codex", Enabled: new(bool)})
	if err != nil {
		t.Fatal(err)
	}
	turn.finish <- nil
	waitAgentTask(t, m.store, queued.ID, "queued", "profile")
	if err := m.ChangeQueue(ctx, queued.ID, queued.Queue.EntryID, "cancel"); err != nil {
		t.Fatal(err)
	}
	if len(a.started) != 0 {
		t.Fatal("disabled profile started")
	}
}

func TestAgentSerialSimultaneousDispatch(t *testing.T) {
	ctx := context.Background()
	m, a, p := serialSetup(t)
	const count = 8
	start := make(chan struct{})
	results := make(chan error, count)
	for range count {
		go func() {
			<-start
			_, _, err := m.CreateTask(ctx, store.AgentTaskInput{ProjectID: p.ID, Title: "same directory"}, "codex", nil)
			results <- err
		}()
	}
	close(start)
	for range count {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	tasks, err := m.store.ListAgentTasks(ctx, store.AgentTaskFilter{ProjectID: p.ID})
	if err != nil || len(tasks) != count || tasks[0].Status != store.AgentTaskStatusRunning {
		t.Fatalf("unexpected first task or task count: %+v, %v", tasks, err)
	}
	for i := 1; i < len(tasks); i++ {
		q := tasks[i].Queue
		if q == nil || q.Position != i || q.PreviousTaskID != tasks[i-1].ID {
			t.Fatalf("queue %d: %+v", i, q)
		}
	}
	for _, task := range tasks {
		turn := a.next(t, task.ID)
		if len(a.started) != 0 {
			t.Fatal("overlapping runs")
		}
		turn.finish <- nil
	}
	waitAgentTask(t, m.store, tasks[count-1].ID, "in_review", "")
}
