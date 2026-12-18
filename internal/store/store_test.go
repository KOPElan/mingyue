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
