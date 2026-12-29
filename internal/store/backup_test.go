package store

import (
	"context"
	"encoding/json"
	"strings"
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

func TestBackupPortableSettingsAndLegacyRestore(t *testing.T) {
	ctx := context.Background()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	local := map[string]string{
		"alerts.webhook_url":          "https://example.invalid/hook?auth=test-secret",
		"alerts.webhook_type":         "gotify",
		"agents.config":               `{"custom_env":{"EXAMPLE_TOKEN":"test-secret"}}`,
		"server.id":                   "private-machine-id",
		"app.apps.data_root":          "/srv/apps",
		"app.files.allow_system_dirs": "true",
		"webdav.enabled":              "true",
		"migration.add_agents_app":    "1",
		"portal.future_secret":        "test-secret",
	}
	for k, v := range local {
		if err := s.SetSetting(ctx, k, v); err != nil {
			t.Fatal(err)
		}
	}
	for k, v := range map[string]string{"portal.title": "My Cloud", "portal.widgets": "[]", "alerts.cpu_threshold": "88"} {
		if err := s.SetSetting(ctx, k, v); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.AddBookmark(ctx, "Photos", "/srv/photos"); err != nil {
		t.Fatal(err)
	}
	snap, err := s.ExportBackup(ctx)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(snap)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Settings) != 3 || len(snap.FileBookmarks) != 1 || strings.Contains(string(raw), "test-secret") {
		t.Fatalf("expected portable configuration, got %s", raw)
	}
	for k := range local {
		if _, ok := snap.Settings[k]; ok {
			t.Fatalf("%s was exported", k)
		}
	}
	for _, legacy := range []bool{false, true} {
		if legacy {
			for k, v := range local {
				snap.Settings[k] = v
			}
		}
		if snap.PortableSettingCount() != 3 {
			t.Fatal("wrong setting count")
		}
		for k := range local {
			if err := s.SetSetting(ctx, k, "destination"); err != nil {
				t.Fatal(err)
			}
		}
		if err := s.SetSetting(ctx, "portal.title", "replacement"); err != nil {
			t.Fatal(err)
		}
		if err := s.RestoreBackup(ctx, snap); err != nil {
			t.Fatal(err)
		}
		for k := range local {
			if v, _, err := s.GetSetting(ctx, k); err != nil || v != "destination" {
				t.Fatalf("local setting %s overwritten: %v", k, err)
			}
		}
		if v, _, err := s.GetSetting(ctx, "portal.title"); err != nil || v != "My Cloud" {
			t.Fatalf("title not restored: %v", err)
		}
	}
}

func TestBackupBookmarkErrors(t *testing.T) {
	ctx := context.Background()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.AddBookmark(ctx, "Pictures", "/data/pictures"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetSetting(ctx, "portal.title", "Original"); err != nil {
		t.Fatal(err)
	}
	bad := &BackupSnapshot{FormatVersion: 1, Settings: map[string]string{"portal.title": "Bad"}, FileBookmarks: []FileBookmark{{Name: "missing path"}}}
	if err := s.RestoreBackup(ctx, bad); err == nil {
		t.Fatal("expected invalid bookmark to fail restore")
	}
	if v, _, err := s.GetSetting(ctx, "portal.title"); err != nil || v != "Original" {
		t.Fatalf("settings not rolled back: %v", err)
	}
	if bookmarks, err := s.ListBookmarks(ctx); err != nil || len(bookmarks) != 1 || bookmarks[0].Name != "Pictures" {
		t.Fatal("bookmarks not rolled back")
	}
	if _, err := s.db.ExecContext(ctx, "DROP TABLE file_bookmarks"); err != nil {
		t.Fatal(err)
	}
	if snap, err := s.ExportBackup(ctx); err == nil || snap != nil {
		t.Fatal("failed bookmark query produced a partial export")
	}
}
