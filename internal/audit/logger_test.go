package audit

import (
	"path/filepath"
	"testing"
)

func TestFileLoggerRecordAndRecent(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "audit", "privileged-audit.log")
	logger := NewFileLogger(logPath)

	entries := []Entry{
		{Actor: "uid=0", Source: "cli", Feature: "docker", Action: "feature.enable", Status: "success"},
		{Actor: "admin", Source: "web", Feature: "samba", Action: "share.create", Target: "movies", Status: "denied", Detail: "feature disabled"},
		{Actor: "admin", Source: "helper", Feature: "docker", Action: "docker.info", Status: "success", DurationMs: 12},
	}

	for _, e := range entries {
		if err := logger.Record(e); err != nil {
			t.Fatalf("Record failed: %v", err)
		}
	}

	got, err := logger.Recent(2)
	if err != nil {
		t.Fatalf("Recent failed: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(got))
	}
	if got[0].Action != "docker.info" || got[1].Action != "share.create" {
		t.Fatalf("unexpected order: %+v", got)
	}
}
