package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// BackupSnapshot stores portable preferences and shortcuts, not application data.
// URLs, locations and file paths can still be private.
type BackupSnapshot struct {
	FormatVersion int               `json:"format_version"`
	ExportedAt    string            `json:"exported_at"`
	Settings      map[string]string `json:"settings"`
	PortalApps    []PortalApp       `json:"portal_apps"`
	FileBookmarks []FileBookmark    `json:"file_bookmarks"`
}

// Keep export and restore symmetric, including when importing an older v1
// snapshot that contains server identity, webhook credentials or agent env.
// New settings are local until explicitly reviewed for portability.
func portableSetting(key string) bool {
	switch key {
	case "portal.title", "portal.logo_icon", "portal.greeting", "portal.clock24h",
		"portal.app_launch_mode", "portal.dock_auto_hide", "portal.theme_mode",
		"portal.accent_color", "portal.locale", "portal.widgets",
		"portal.wallpaper_url", "portal.wallpaper_blur", "portal.wallpaper_dim",
		"portal.glass_blur", "portal.glass_opacity", "portal.glass_refraction", "portal.glass_chroma",
		"portal.weather_enabled", "portal.weather_city", "portal.weather_lat", "portal.weather_lon",
		"alerts.cpu_threshold", "alerts.mem_threshold", "alerts.disk_threshold", "alerts.cooldown_min":
		return true
	default:
		return false
	}
}

// PortableSettingCount excludes local settings ignored during a v1 restore.
func (snap *BackupSnapshot) PortableSettingCount() int {
	n := 0
	for key := range snap.Settings {
		if portableSetting(key) {
			n++
		}
	}
	return n
}

// ExportBackup reads settings, portal apps, and file bookmarks into a portable snapshot.
func (s *Store) ExportBackup(ctx context.Context) (*BackupSnapshot, error) {
	snap := &BackupSnapshot{
		FormatVersion: 1,
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		Settings:      make(map[string]string),
		PortalApps:    make([]PortalApp, 0),
		FileBookmarks: make([]FileBookmark, 0),
	}

	rows, err := s.db.QueryContext(ctx, `SELECT key, value FROM settings ORDER BY key ASC`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			rows.Close()
			return nil, err
		}
		if portableSetting(k) {
			snap.Settings[k] = v
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	apps, err := s.ListApps(ctx)
	if err != nil {
		return nil, err
	}
	snap.PortalApps = apps

	bookmarks, err := s.ListBookmarks(ctx)
	if err != nil {
		return nil, fmt.Errorf("读取文件收藏夹失败: %w", err)
	}
	snap.FileBookmarks = bookmarks
	return snap, nil
}

// RestoreBackup atomically restores settings, portal apps, and file bookmarks from a snapshot.
// Existing user accounts and active login sessions are preserved.
func (s *Store) RestoreBackup(ctx context.Context, snap *BackupSnapshot) error {
	if snap == nil || snap.FormatVersion != 1 {
		return errors.New("不支持的备份文件格式或版本")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC().Format(time.RFC3339)

	// 1. Restore only portable settings, leaving absent keys intact.
	for k, v := range snap.Settings {
		if !portableSetting(k) {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
			 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			k, v, now,
		); err != nil {
			return err
		}
	}

	// 2. Restore portal apps if present in snapshot
	if len(snap.PortalApps) > 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM portal_apps`); err != nil {
			return err
		}
		for _, a := range snap.PortalApps {
			isHome := 0
			if a.IsHome {
				isHome = 1
			}
			isDock := 0
			if a.IsDock {
				isDock = 1
			}
			createdAt := now
			if !a.CreatedAt.IsZero() {
				createdAt = a.CreatedAt.UTC().Format(time.RFC3339)
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO portal_apps (title, subtitle, url, icon, accent, category, open_mode, is_home, is_dock, sort_order, dock_order, compose_stack, store_app_id, created_at, updated_at)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				a.Title, a.Subtitle, a.URL, a.Icon, a.Accent, a.Category, a.OpenMode,
				isHome, isDock, a.SortOrder, a.DockOrder, a.ComposeStack, a.StoreAppID, createdAt, now,
			); err != nil {
				return err
			}
		}
	}

	if _, err := tx.ExecContext(ctx, ensureNotesShortcut); err != nil {
		return err
	}

	// 3. Restore file bookmarks
	if len(snap.FileBookmarks) > 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM file_bookmarks`); err != nil {
			return err
		}
		for _, b := range snap.FileBookmarks {
			if strings.TrimSpace(b.Path) == "" {
				return errors.New("备份中的收藏夹路径不能为空")
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO file_bookmarks (name, path, created_at) VALUES (?, ?, ?)`,
				b.Name, b.Path, now,
			); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}
