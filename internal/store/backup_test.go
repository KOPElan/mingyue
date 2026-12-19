package store

import (
	"context"
	"testing"
)

func TestBackupExportAndRestore(t *testing.T) {
	ctx := context.Background()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer s.Close()

	if err := s.SetSetting(ctx, "portal.title", "My Cloud"); err != nil {
		t.Fatalf("SetSetting: %v", err)
	}
	if _, err := s.CreateApp(ctx, PortalAppInput{
		Title:    "Jellyfin",
		URL:      "http://192.168.100.200:8096",
		Icon:     "di:jellyfin",
		Accent:   "white",
		Category: "媒体服务",
		OpenMode: "new_tab",
		IsDock:   true,
	}); err != nil {
		t.Fatalf("CreateApp: %v", err)
	}

	snap, err := s.ExportBackup(ctx)
	if err != nil {
		t.Fatalf("ExportBackup: %v", err)
	}
	if snap.FormatVersion != 1 || snap.Settings["portal.title"] != "My Cloud" || len(snap.PortalApps) != 1 {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}

	// Mutate into a fresh store and restore
	s2, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open s2: %v", err)
	}
	defer s2.Close()

	if err := s2.RestoreBackup(ctx, snap); err != nil {
		t.Fatalf("RestoreBackup: %v", err)
	}
	title, ok, err := s2.GetSetting(ctx, "portal.title")
	if err != nil || !ok || title != "My Cloud" {
		t.Fatalf("expected restored title 'My Cloud', got %q (ok=%v, err=%v)", title, ok, err)
	}
	apps, err := s2.ListApps(ctx)
	if err != nil || len(apps) != 1 || apps[0].Icon != "di:jellyfin" || !apps[0].IsDock {
		t.Fatalf("unexpected restored apps: %+v (err=%v)", apps, err)
	}
}
