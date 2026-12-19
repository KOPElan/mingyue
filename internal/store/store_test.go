package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestStoreSetupAuthAndPortalLifecycle(t *testing.T) {
	ctx := context.Background()
	st, err := Open(filepath.Join(t.TempDir(), "mingyue.db"))
	if err != nil {
		t.Fatalf("Open store: %v", err)
	}
	defer st.Close()

	initBefore, err := st.IsInitialized(ctx)
	if err != nil || initBefore {
		t.Fatalf("expected uninitialized store, got init=%v err=%v", initBefore, err)
	}

	user, err := st.InitializeSetup(ctx, SetupParams{
		Username:    "elan",
		DisplayName: "Elan",
		Password:    "StrongPass123!",
		PortalTitle: "明月家庭云",
	})
	if err != nil {
		t.Fatalf("InitializeSetup failed: %v", err)
	}
	if user.Username != "elan" {
		t.Fatalf("unexpected username: %s", user.Username)
	}

	// Second setup attempt must fail with ErrAlreadyInitialized.
	if _, err := st.InitializeSetup(ctx, SetupParams{
		Username: "hacker",
		Password: "StrongPass123!",
	}); !errors.Is(err, ErrAlreadyInitialized) {
		t.Fatalf("expected ErrAlreadyInitialized, got %v", err)
	}

	// Authenticate valid & invalid credentials.
	if _, err := st.Authenticate(ctx, "elan", "wrong"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
	authed, err := st.Authenticate(ctx, "elan", "StrongPass123!")
	if err != nil || authed.ID != user.ID {
		t.Fatalf("Authenticate failed: %v", err)
	}

	// Session creation & validation.
	token, _, err := st.CreateSession(ctx, user.ID, "GoTest", "127.0.0.1", time.Hour)
	if err != nil || token == "" {
		t.Fatalf("CreateSession failed: %v", err)
	}
	sessUser, err := st.ValidateSession(ctx, token)
	if err != nil || sessUser.Username != "elan" {
		t.Fatalf("ValidateSession failed: %v", err)
	}

	// Starter portal apps seeded during setup.
	apps, err := st.ListApps(ctx)
	if err != nil || len(apps) == 0 {
		t.Fatalf("expected seeded starter apps, got len=%d err=%v", len(apps), err)
	}

	// XSS URL rejection.
	if _, err := st.CreateApp(ctx, PortalAppInput{
		Title: "Bad",
		URL:   "javascript:alert(1)",
	}); err == nil {
		t.Fatalf("expected javascript: URL to be rejected")
	}

	// Create, update, delete custom shortcut.
	created, err := st.CreateApp(ctx, PortalAppInput{
		Title:     "Jellyfin",
		Subtitle:  "影音中心",
		URL:       "http://192.168.100.200:8096",
		Icon:      "tv",
		Accent:    "violet",
		Category:  "影音娱乐",
		OpenMode:  "new_tab",
		IsDock:    true,
		SortOrder: 1,
	})
	if err != nil {
		t.Fatalf("CreateApp failed: %v", err)
	}
	updated, err := st.UpdateApp(ctx, created.ID, PortalAppInput{
		Title:     "Jellyfin Media",
		Subtitle:  "4K 家庭影院",
		URL:       "http://192.168.100.200:8096",
		Icon:      "tv",
		Accent:    "rose",
		Category:  "影音娱乐",
		OpenMode:  "new_tab",
		IsDock:    false,
		SortOrder: 2,
	})
	if err != nil || updated.Title != "Jellyfin Media" || updated.IsDock {
		t.Fatalf("UpdateApp failed: %+v err=%v", updated, err)
	}
	if err := st.DeleteApp(ctx, created.ID); err != nil {
		t.Fatalf("DeleteApp failed: %v", err)
	}

	// CLI password reset revokes active sessions.
	if err := st.ResetPasswordByUsername(ctx, "elan", "NewResetPass456!"); err != nil {
		t.Fatalf("ResetPasswordByUsername failed: %v", err)
	}
	if _, err := st.ValidateSession(ctx, token); !errors.Is(err, ErrSessionExpired) {
		t.Fatalf("expected session invalidated after password reset, got %v", err)
	}
}

func TestMigrateStorageSplitToDisksAndShares(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "legacy.db")

	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open store: %v", err)
	}
	if _, err := st.InitializeSetup(ctx, SetupParams{
		Username: "elan",
		Password: "StrongPass123!",
	}); err != nil {
		t.Fatalf("InitializeSetup: %v", err)
	}
	// Simulate pre-split DB state: replace /apps/disks and remove /apps/shares + migration marker.
	_, _ = st.db.ExecContext(ctx, `DELETE FROM portal_apps WHERE url IN ('/apps/disks', '/apps/shares')`)
	_, _ = st.db.ExecContext(ctx, `DELETE FROM settings WHERE key = 'migration.split_storage_shares'`)
	_, err = st.db.ExecContext(ctx,
		`INSERT INTO portal_apps (title, subtitle, url, icon, accent, category, open_mode, is_dock, sort_order, created_at, updated_at)
		 VALUES ('存储与共享', '磁盘挂载 · SMART · Samba / NFS 共享', '/apps/storage', 'hard-drive', 'emerald', '核心应用', 'workspace', 1, 40, datetime('now'), datetime('now'))`,
	)
	if err != nil {
		t.Fatalf("seed legacy storage app: %v", err)
	}
	_ = st.Close()

	// Re-open to trigger migration.
	st2, err := Open(dbPath)
	if err != nil {
		t.Fatalf("re-open store: %v", err)
	}
	apps, err := st2.ListApps(ctx)
	if err != nil {
		t.Fatalf("ListApps: %v", err)
	}
	var hasDisks, hasShares bool
	var sharesID int64
	for _, a := range apps {
		if a.URL == "/apps/storage" {
			t.Fatalf("legacy /apps/storage should have been migrated")
		}
		if a.URL == "/apps/disks" && a.Title == "磁盘管理" {
			hasDisks = true
		}
		if a.URL == "/apps/shares" && a.Title == "共享管理" {
			hasShares = true
			sharesID = a.ID
		}
	}
	if !hasDisks || !hasShares {
		t.Fatalf("expected both /apps/disks and /apps/shares after migration, got disks=%v shares=%v", hasDisks, hasShares)
	}

	// Simulate removing /apps/shares directly (system core apps are now protected in DeleteApp);
	// re-opening must NOT re-insert it.
	if _, err := st2.db.ExecContext(ctx, `DELETE FROM portal_apps WHERE id = ?`, sharesID); err != nil {
		t.Fatalf("delete shares row: %v", err)
	}
	_ = st2.Close()

	st3, err := Open(dbPath)
	if err != nil {
		t.Fatalf("re-open store 3: %v", err)
	}
	defer st3.Close()
	apps3, err := st3.ListApps(ctx)
	if err != nil {
		t.Fatalf("ListApps 3: %v", err)
	}
	for _, a := range apps3 {
		if a.URL == "/apps/shares" {
			t.Fatalf("user-deleted /apps/shares should not be re-inserted on restart")
		}
	}
}

func TestReorderAppsDesktopAndDockIndependent(t *testing.T) {
	ctx := context.Background()
	st, err := Open(filepath.Join(t.TempDir(), "reorder.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	if _, err := st.InitializeSetup(ctx, SetupParams{
		Username: "elan",
		Password: "StrongPass123!",
	}); err != nil {
		t.Fatalf("InitializeSetup: %v", err)
	}
	apps, err := st.ListApps(ctx)
	if err != nil || len(apps) < 3 {
		t.Fatalf("expected seeded apps, got %d err=%v", len(apps), err)
	}

	// Reverse first 3 apps for desktop only.
	desktopIDs := []int64{apps[2].ID, apps[0].ID, apps[1].ID}
	reordered, err := st.ReorderApps(ctx, "desktop", desktopIDs)
	if err != nil {
		t.Fatalf("ReorderApps desktop: %v", err)
	}
	if reordered[0].ID != desktopIDs[0] || reordered[1].ID != desktopIDs[1] || reordered[2].ID != desktopIDs[2] {
		t.Fatalf("desktop order mismatch: got [%d,%d,%d], want %v", reordered[0].ID, reordered[1].ID, reordered[2].ID, desktopIDs)
	}
	// Dock order must remain untouched (original sort_order values 10, 20, 30).
	byID := map[int64]PortalApp{}
	for _, a := range reordered {
		byID[a.ID] = a
	}
	if !(byID[apps[0].ID].DockOrder < byID[apps[1].ID].DockOrder && byID[apps[1].ID].DockOrder < byID[apps[2].ID].DockOrder) {
		t.Fatalf("dock order should remain unchanged after desktop reorder")
	}

	// Now reorder dock independently.
	dockIDs := []int64{apps[1].ID, apps[2].ID, apps[0].ID}
	reordered2, err := st.ReorderApps(ctx, "dock", dockIDs)
	if err != nil {
		t.Fatalf("ReorderApps dock: %v", err)
	}
	byID2 := map[int64]PortalApp{}
	for _, a := range reordered2 {
		byID2[a.ID] = a
	}
	if !(byID2[dockIDs[0]].DockOrder < byID2[dockIDs[1]].DockOrder && byID2[dockIDs[1]].DockOrder < byID2[dockIDs[2]].DockOrder) {
		t.Fatalf("dock order mismatch after dock reorder")
	}
	// Desktop order should still be desktopIDs.
	if reordered2[0].ID != desktopIDs[0] || reordered2[1].ID != desktopIDs[1] || reordered2[2].ID != desktopIDs[2] {
		t.Fatalf("desktop order should remain unchanged after dock reorder")
	}
}

func TestPortalAccentColorAndDockAutoHide(t *testing.T) {
	ctx := context.Background()
	st, err := Open(filepath.Join(t.TempDir(), "portal_accent.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	def, err := st.GetPortalSettings(ctx)
	if err != nil {
		t.Fatalf("GetPortalSettings default: %v", err)
	}
	if def.AccentColor != "blue" || def.DockAutoHide || def.Locale != "zh-CN" {
		t.Fatalf("unexpected defaults: accent=%q dock_auto_hide=%v locale=%q", def.AccentColor, def.DockAutoHide, def.Locale)
	}

	def.AccentColor = "emerald"
	def.DockAutoHide = true
	def.Locale = "zh-TW"
	updated, err := st.UpdatePortalSettings(ctx, def)
	if err != nil {
		t.Fatalf("UpdatePortalSettings: %v", err)
	}
	if updated.AccentColor != "emerald" || !updated.DockAutoHide || updated.Locale != "zh-TW" {
		t.Fatalf("expected persisted emerald + dock_auto_hide=true + zh-TW, got %+v", updated)
	}

	// Invalid accent and locale fall back cleanly.
	updated.AccentColor = "neon-invalid"
	updated.DockAutoHide = false
	updated.Locale = "fr-FR"
	fallback, err := st.UpdatePortalSettings(ctx, updated)
	if err != nil {
		t.Fatalf("UpdatePortalSettings fallback: %v", err)
	}
	if fallback.AccentColor != "blue" || fallback.DockAutoHide || fallback.Locale != "zh-CN" {
		t.Fatalf("expected fallback accent=blue + dock_auto_hide=false + locale=zh-CN, got %+v", fallback)
	}
}
