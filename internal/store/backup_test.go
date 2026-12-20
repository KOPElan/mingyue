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
	if snap.FormatVersion != 1 || snap.Settings["portal.title"] != "My Cloud" {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}
	foundJellyfin := false
	for _, a := range snap.PortalApps {
		if a.Title == "Jellyfin" && a.Icon == "di:jellyfin" {
			foundJellyfin = true
			break
		}
	}
	if !foundJellyfin {
		t.Fatalf("expected Jellyfin in exported snapshot: %+v", snap.PortalApps)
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
	if err != nil {
		t.Fatalf("ListApps after restore: %v", err)
	}
	restoredJellyfin := false
	for _, a := range apps {
		if a.Title == "Jellyfin" && a.Icon == "di:jellyfin" && a.IsDock {
			restoredJellyfin = true
			break
		}
	}
	if !restoredJellyfin {
		t.Fatalf("expected restored Jellyfin app with di:jellyfin & is_dock=true, got: %+v", apps)
	}
}
