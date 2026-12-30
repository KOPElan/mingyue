package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/KOPElan/mingyue/internal/store"
)

func TestRecoverInterruptedInputs(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	user, err := st.InitializeSetup(ctx, store.SetupParams{Username: "admin", Password: "password123", PortalTitle: "Test"})
	if err != nil {
		t.Fatal(err)
	}
	upload, err := st.StageAgentFile(ctx, user.ID, "plan.txt", "text/plain", []byte("original"))
	if err != nil {
		t.Fatal(err)
	}
	project, err := st.CreateAgentProject(ctx, store.AgentProjectInput{Name: "Demo", WorkDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	task, err := st.CreateAgentTask(ctx, store.AgentTaskInput{ProjectID: project.ID, Title: "Recovery"})
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(st, nil, nil, dir)
	if err := os.MkdirAll(m.runsDir, 0o750); err != nil {
		t.Fatal(err)
	}
	prepare := func(status string) (int64, string) {
		t.Helper()
		entry, err := st.CreateAgentTaskEntry(ctx, store.AgentTaskEntryInput{
			TaskID: task.ID, Kind: store.AgentEntryKindAgentReply, Author: "codex", RunStatus: status,
		})
		if err != nil {
			t.Fatal(err)
		}
		inputs := []store.AgentAttachment{*upload}
		// Simulate a crash between copying inputs and returning from the CLI.
		if _, err = m.prepareInputs(ctx, entry.ID, inputs); err != nil {
			t.Fatal(err)
		}
		return entry.ID, inputs[0].StoragePath
	}
	id, running := prepare(store.AgentRunStatusRunning)
	_, waiting := prepare(store.AgentRunStatusWaitingApproval)
	_, other := prepare(store.AgentRunStatusCompleted)
	legacy := filepath.Join(m.runsDir, ".inputs-2345")
	if err := os.Mkdir(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(m.runsDir, fmt.Sprintf(".inputs-%d-9999999999", id))
	linked := os.Symlink(filepath.Dir(other), link) == nil
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	next := NewManager(reopened, nil, nil, dir)
	for _, count := range []int64{2, 0} {
		if n, err := next.RecoverInterrupted(ctx); err != nil || n != count {
			t.Fatalf("recovered %d entries, want %d: %v", n, count, err)
		}
	}
	for _, copied := range []string{running, waiting} {
		if _, err := os.Stat(filepath.Dir(copied)); !os.IsNotExist(err) {
			t.Fatalf("private copy remains: %s: %v", copied, err)
		}
	}
	if b, err := os.ReadFile(other); err != nil || string(b) != "original" {
		t.Fatalf("unrelated input was modified: %v", err)
	}
	if _, err := os.Lstat(legacy); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(link); linked && err != nil {
		t.Fatal(err)
	}
}

func TestShutdownWaitsForAgentInputCleanup(t *testing.T) {
	m, adapter, project := serialSetup(t)
	ctx := t.Context()
	u, err := m.store.InitializeSetup(ctx, store.SetupParams{Username: "admin", Password: "password123", PortalTitle: "Test"})
	if err != nil {
		t.Fatal(err)
	}
	upload, err := m.store.StageAgentFile(ctx, u.ID, "plan.txt", "text/plain", []byte("original"))
	if err != nil {
		t.Fatal(err)
	}
	task, entry, err := m.CreateTask(ctx, store.AgentTaskInput{ProjectID: project.ID, Title: "Stop"}, "codex",
		&store.AttachmentSelection{OwnerID: u.ID, Uploads: []int64{upload.ID}})
	if err != nil {
		t.Fatal(err)
	}
	turn := adapter.next(t, task.ID)
	if len(turn.Attachments) != 1 {
		t.Fatalf("missing input: %+v", turn.Attachments)
	}
	input := turn.Attachments[0].StoragePath
	if _, err := m.RecoverInterrupted(ctx); err == nil {
		t.Fatal("recovery allowed during an active turn")
	}
	if _, err := os.Stat(input); err != nil {
		t.Fatal(err)
	}
	m.Shutdown()
	if _, err := os.Stat(filepath.Dir(input)); !os.IsNotExist(err) {
		t.Fatalf("active input remained after shutdown: %v", err)
	}
	got, err := m.store.GetAgentTaskEntry(ctx, entry.ID)
	if err != nil || got.RunStatus != store.AgentRunStatusInterrupted {
		t.Fatalf("shutdown returned before final write: %+v %v", got, err)
	}
}

func TestAgentInputIsolation(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	u, err := st.InitializeSetup(t.Context(), store.SetupParams{Username: "admin", Password: "password123", PortalTitle: "Test"})
	if err != nil {
		t.Fatal(err)
	}
	file, err := st.StageAgentFile(t.Context(), u.ID, "plan.txt", "text/plain", []byte("original"))
	if err != nil {
		t.Fatal(err)
	}
	m := &Manager{store: st, runsDir: dir}
	var prev string
	for range 2 {
		inputs := []store.AgentAttachment{*file}
		closeInputs, err := m.prepareInputs(t.Context(), 42, inputs)
		if err != nil {
			t.Fatal(err)
		}
		path := inputs[0].StoragePath
		b, err := os.ReadFile(path)
		if err != nil || string(b) != "original" || path == prev || filepath.Ext(path) != ".txt" {
			t.Fatalf("bad input: %s %v", path, err)
		}
		if err := os.Chmod(path, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("changed"), 0600); err != nil {
			t.Fatal(err)
		}
		closeInputs()
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("run file survived cleanup")
		}
		prev = path
	}
}
