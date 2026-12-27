package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestPortalWidgetsAndBatchApps(t *testing.T) {
	ctx := context.Background()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatalf("open in-memory store: %v", err)
	}
	defer s.Close()

	// 1. Default widgets should be 3 two-column cards.
	settings, err := s.GetPortalSettings(ctx)
	if err != nil {
		t.Fatalf("GetPortalSettings default: %v", err)
	}
	if len(settings.Widgets) != 3 {
		t.Fatalf("expected 3 default widgets, got %d", len(settings.Widgets))
	}

	// 2. Updating widgets with mixed 1-col and 2-col cards (including chart & docker widgets) persists order & spans.
	customWidgets := []PortalWidget{
		{ID: "w-cpu", Type: "cpu_mini", Span: 1},
		{ID: "w-docker", Type: "docker_mini", Span: 1},
		{ID: "w-net-chart", Type: "net_chart", Span: 2},
		{ID: "w-cpu-chart-m", Type: "cpu_chart_mini", Span: 1},
		{ID: "w-mem-chart-m", Type: "mem_chart_mini", Span: 1},
		{ID: "w-net-chart-m", Type: "net_chart_mini", Span: 1},
		{ID: "w-bad", Type: "unknown_type", Span: 1},
	}
	saved, err := s.UpdatePortalWidgets(ctx, customWidgets)
	if err != nil {
		t.Fatalf("UpdatePortalWidgets custom: %v", err)
	}
	if len(saved) != 6 || saved[0].Type != "cpu_mini" || saved[1].Type != "docker_mini" || saved[3].Type != "cpu_chart_mini" || saved[3].Span != 1 || saved[2].Span != 2 {
		t.Fatalf("unexpected saved widgets: %+v", saved)
	}

	// 3. Updating widgets to empty slice must persist empty (NOT revert to defaults).
	emptySaved, err := s.UpdatePortalWidgets(ctx, []PortalWidget{})
	if err != nil {
		t.Fatalf("UpdatePortalWidgets empty: %v", err)
	}
	if len(emptySaved) != 0 {
		t.Fatalf("expected 0 widgets after clearing, got %d", len(emptySaved))
	}
	reloaded, err := s.GetPortalSettings(ctx)
	if err != nil {
		t.Fatalf("GetPortalSettings after clear: %v", err)
	}
	if len(reloaded.Widgets) != 0 {
		t.Fatalf("expected 0 persisted widgets after clear, got %d", len(reloaded.Widgets))
	}

	// 4. System core apps are protected from DeleteApp and batch delete.
	sysApp, err := s.CreateApp(ctx, PortalAppInput{
		Title:    "文件管理器",
		Subtitle: "Files",
		URL:      "/apps/files",
		Icon:     "folder",
		Accent:   "amber",
		Category: "系统核心",
		OpenMode: "workspace",
		IsDock:   true,
	})
	if err != nil {
		t.Fatalf("CreateApp system: %v", err)
	}
	if !sysApp.IsSystem {
		t.Fatalf("expected /apps/files to be marked is_system=true")
	}
	if err := s.DeleteApp(ctx, sysApp.ID); !errors.Is(err, ErrSystemAppProtected) {
		t.Fatalf("expected ErrSystemAppProtected when deleting system app, got %v", err)
	}

	// 5. Create custom app and test batch actions (home, dock, delete).
	isHome := true
	customApp, err := s.CreateApp(ctx, PortalAppInput{
		Title:    "My Jellyfin",
		Subtitle: "Media",
		URL:      "http://192.168.100.200:8096",
		Icon:     "tv",
		Accent:   "violet",
		Category: "媒体服务",
		OpenMode: "new_tab",
		IsHome:   &isHome,
		IsDock:   false,
	})
	if err != nil {
		t.Fatalf("CreateApp custom: %v", err)
	}
	if customApp.IsSystem || !customApp.IsHome {
		t.Fatalf("unexpected customApp flags: is_system=%v is_home=%v", customApp.IsSystem, customApp.IsHome)
	}

	// Batch remove_home + add_dock on both system and custom app.
	if _, affected, err := s.BatchAppsAction(ctx, "remove_home", []int64{sysApp.ID, customApp.ID}); err != nil || affected != 2 {
		t.Fatalf("batch remove_home failed: affected=%d err=%v", affected, err)
	}
	if _, affected, err := s.BatchAppsAction(ctx, "add_dock", []int64{customApp.ID}); err != nil || affected != 1 {
		t.Fatalf("batch add_dock failed: affected=%d err=%v", affected, err)
	}
	gotCustom, err := s.GetApp(ctx, customApp.ID)
	if err != nil {
		t.Fatalf("GetApp custom: %v", err)
	}
	if gotCustom.IsHome || !gotCustom.IsDock {
		t.Fatalf("expected customApp is_home=false is_dock=true, got is_home=%v is_dock=%v", gotCustom.IsHome, gotCustom.IsDock)
	}

	// Batch delete on [sysApp, customApp] should only delete customApp (affected == 1).
	if _, affected, err := s.BatchAppsAction(ctx, "delete", []int64{sysApp.ID, customApp.ID}); err != nil || affected != 1 {
		t.Fatalf("batch delete expected affected=1, got affected=%d err=%v", affected, err)
	}
	if _, err := s.GetApp(ctx, sysApp.ID); err != nil {
		t.Fatalf("system app should still exist after batch delete: %v", err)
	}
	if _, err := s.GetApp(ctx, customApp.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("custom app should be deleted, got err=%v", err)
	}
}

func TestUpsertAppByComposeStack(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()
	ctx := context.Background()

	isHome := true
	first, err := s.UpsertAppByComposeStack(ctx, PortalAppInput{
		Title:        "Nginx Proxy Manager",
		Subtitle:     "Reverse Proxy",
		URL:          "http://192.168.100.200:81",
		Icon:         "di:nginx-proxy-manager",
		Accent:       "white",
		Category:     "Network",
		OpenMode:     "new_tab",
		IsHome:       &isHome,
		IsDock:       false,
		ComposeStack: "nginx-proxy-manager",
		StoreAppID:   "casaos-community:nginx-proxy-manager",
	})
	if err != nil {
		t.Fatalf("first upsert: %v", err)
	}

	noHome := false
	second, err := s.UpsertAppByComposeStack(ctx, PortalAppInput{
		Title:        "Nginx Proxy Manager",
		Subtitle:     "Updated",
		URL:          "http://192.168.100.200:8181",
		Icon:         "/api/v1/appstore/assets/casaos-community/nginx-proxy-manager/icon.png",
		Accent:       "white",
		Category:     "Network",
		OpenMode:     "new_tab",
		IsHome:       &noHome,
		IsDock:       true,
		ComposeStack: "Nginx-Proxy-Manager",
		StoreAppID:   "",
	})
	if err != nil {
		t.Fatalf("second upsert: %v", err)
	}
	if second.ID != first.ID {
		t.Fatalf("expected upsert to update existing id=%d, got id=%d", first.ID, second.ID)
	}
	if !second.IsHome || !second.IsDock {
		t.Fatalf("expected merged visibility is_home=true is_dock=true, got is_home=%v is_dock=%v", second.IsHome, second.IsDock)
	}
	if second.URL != "http://192.168.100.200:8181" {
		t.Fatalf("unexpected updated URL: %s", second.URL)
	}
	if second.Icon != "/api/v1/appstore/assets/casaos-community/nginx-proxy-manager/icon.png" {
		t.Fatalf("unexpected updated icon: %s", second.Icon)
	}
	if second.StoreAppID != "casaos-community:nginx-proxy-manager" {
		t.Fatalf("expected existing store_app_id to be preserved, got %q", second.StoreAppID)
	}

	apps, err := s.ListApps(ctx)
	if err != nil {
		t.Fatalf("ListApps: %v", err)
	}
	count := 0
	for _, a := range apps {
		if a.ComposeStack == "nginx-proxy-manager" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected exactly 1 shortcut for stack, got %d", count)
	}
}
