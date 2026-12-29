package agents

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/KOPElan/mingyue/internal/store"
)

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
		closeInputs, err := m.prepareInputs(t.Context(), inputs)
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
