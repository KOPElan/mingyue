package main

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/KOPElan/mingyue/internal/store"
)

func TestBackgroundJobsSurviveSecondServerOnAnotherPort(t *testing.T) {
	dir := t.TempDir()
	owner, err := lockServerDataDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	gf := globalFlags{dataDir: dir}
	// A separate connection for a CLI/backup must remain possible.
	db, err := store.Open(gf.resolvePaths().DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	user, err := db.InitializeSetup(t.Context(), store.SetupParams{Username: "tester", Password: "long-unit-test-pass", PortalTitle: "Test"})
	if err != nil {
		t.Fatal(err)
	}
	job, err := db.CreateBackgroundJob(t.Context(), user.ID, store.BackgroundJob{Kind: "store.sync", Stage: "syncing", Total: 2})
	if err != nil {
		t.Fatal(err)
	}
	job.Completed = 1
	if ok, err := db.UpdateBackgroundJob(t.Context(), user.ID, job); err != nil || !ok {
		t.Fatalf("first step: %v %v", ok, err)
	}
	if alias := filepath.Join(t.TempDir(), "alias"); os.Symlink(dir, alias) == nil {
		gf.dataDir = alias
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	cmd := newServerCmd(&gf)
	cmd.SetArgs([]string{"--listen", "127.0.0.1:0"})
	cmd.SilenceErrors, cmd.SilenceUsage = true, true
	if err := cmd.ExecuteContext(ctx); !errors.Is(err, errDataDirInUse) {
		t.Fatalf("expected data directory conflict, got %v", err)
	}
	job.Completed, job.Status = 2, "success"
	if ok, err := db.UpdateBackgroundJob(t.Context(), user.ID, job); err != nil || !ok {
		t.Fatalf("original owner could not complete step 2: %v %v", ok, err)
	}
	owner.Close()
	next, err := lockServerDataDir(dir)
	if err != nil {
		t.Fatalf("lock not released: %v", err)
	}
	next.Close()
}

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
