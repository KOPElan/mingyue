package main

import (
	"errors"
	"net"
	"syscall"
	"testing"

	"github.com/KOPElan/mingyue/internal/store"
)

func TestBackgroundJobsSurvivePortConflict(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	gf := globalFlags{dataDir: t.TempDir()}
	db, err := store.Open(gf.resolvePaths().DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	user, err := db.InitializeSetup(t.Context(), store.SetupParams{Username: "tester", DisplayName: "Tester", Password: "long-unit-test-pass", PortalTitle: "Test"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.CreateBackgroundJob(t.Context(), user.ID, store.BackgroundJob{Kind: "store.sync", Stage: "syncing", Total: 1}); err != nil {
		t.Fatal(err)
	}
	cmd := newServerCmd(&gf)
	cmd.SetArgs([]string{"--listen", listener.Addr().String()})
	cmd.SilenceErrors, cmd.SilenceUsage = true, true
	if err := cmd.ExecuteContext(t.Context()); !errors.Is(err, syscall.EADDRINUSE) {
		t.Fatalf("expected port conflict, got %v", err)
	}
	if jobs, err := db.ListBackgroundJobs(t.Context(), user.ID); err != nil || len(jobs) != 1 || jobs[0].Status != "running" {
		t.Fatalf("jobs after duplicate server start: %+v %v", jobs, err)
	}
}
