package store

import (
	"context"
	"path/filepath"
	"strings"
	"time"
)

const DefaultAppsDataRoot = "/srv/mingyue/apps"

// AppSettings holds centralized configuration for core MingYue apps.
type AppSettings struct {
	FilesAllowSystemDirs  bool   `json:"files_allow_system_dirs"`
	AnydropStorageDir     string `json:"anydrop_storage_dir"`
	SharesIncludeExternal bool   `json:"shares_include_external"`
	SharesManageExternal  bool   `json:"shares_manage_external"`
	AppsDataRoot          string `json:"apps_data_root"`
}

// GetAppSettings returns persisted core app settings with safe defaults.
func (s *Store) GetAppSettings(ctx context.Context, defaultAnydropDir string) (AppSettings, error) {
	out := AppSettings{
		FilesAllowSystemDirs:  false,
		AnydropStorageDir:     defaultAnydropDir,
		SharesIncludeExternal: false,
		SharesManageExternal:  false,
		AppsDataRoot:          DefaultAppsDataRoot,
	}
	rows, err := s.db.QueryContext(ctx, `SELECT key, value FROM settings WHERE key LIKE 'app.%'`)
	if err != nil {
		return out, err
	}
	defer rows.Close()

	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return out, err
		}
		switch k {
		case "app.files.allow_system_dirs":
			out.FilesAllowSystemDirs = v == "true"
		case "app.anydrop.storage_dir":
			if trimmed := strings.TrimSpace(v); trimmed != "" {
				out.AnydropStorageDir = trimmed
			}
		case "app.shares.include_external":
			out.SharesIncludeExternal = v == "true"
		case "app.shares.manage_external":
			out.SharesManageExternal = v == "true"
		case "app.apps.data_root":
			if trimmed := strings.TrimSpace(v); trimmed != "" {
				out.AppsDataRoot = filepath.Clean(trimmed)
			}
		}
	}
	if !out.SharesIncludeExternal {
		out.SharesManageExternal = false
	}
	return out, rows.Err()
}

// UpdateAppSettings persists core app settings atomically.
func (s *Store) UpdateAppSettings(ctx context.Context, in AppSettings, defaultAnydropDir string) (AppSettings, error) {
	anydropDir := strings.TrimSpace(in.AnydropStorageDir)
	if anydropDir == "" {
		anydropDir = defaultAnydropDir
	} else {
		anydropDir = filepath.Clean(anydropDir)
	}
	appsRoot := strings.TrimSpace(in.AppsDataRoot)
	if appsRoot == "" {
		appsRoot = DefaultAppsDataRoot
	} else {
		appsRoot = filepath.Clean(appsRoot)
	}
	manageExt := in.SharesManageExternal
	if !in.SharesIncludeExternal {
		manageExt = false
	}

	now := time.Now().UTC().Format(time.RFC3339)
	pairs := map[string]string{
		"app.files.allow_system_dirs": boolToStr(in.FilesAllowSystemDirs),
		"app.anydrop.storage_dir":     anydropDir,
		"app.shares.include_external": boolToStr(in.SharesIncludeExternal),
		"app.shares.manage_external":  boolToStr(manageExt),
		"app.apps.data_root":          appsRoot,
	}
	for k, v := range pairs {
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
			 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			k, v, now,
		); err != nil {
			return AppSettings{}, err
		}
	}
	return s.GetAppSettings(ctx, defaultAnydropDir)
}

// MigrateAnydropFilePaths rewrites stored attachment paths in anydrop_messages
// after migrating Anydrop files from oldDir to newDir.
func (s *Store) MigrateAnydropFilePaths(ctx context.Context, oldDir, newDir string) (int64, error) {
	oldClean := filepath.Clean(oldDir)
	newClean := filepath.Clean(newDir)
	if oldClean == newClean {
		return 0, nil
	}

	rows, err := s.db.QueryContext(ctx, `SELECT id, file_path FROM anydrop_messages WHERE file_path != ''`)
	if err != nil {
		return 0, err
	}
	type item struct {
		id      int64
		newPath string
	}
	var updates []item
	oldPrefix := oldClean + string(filepath.Separator)

	for rows.Next() {
		var id int64
		var fp string
		if err := rows.Scan(&id, &fp); err != nil {
			_ = rows.Close()
			return 0, err
		}
		cleaned := filepath.Clean(fp)
		if strings.HasPrefix(cleaned, oldPrefix) {
			rel := strings.TrimPrefix(cleaned, oldPrefix)
			updates = append(updates, item{
				id:      id,
				newPath: filepath.Join(newClean, rel),
			})
		}
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(updates) == 0 {
		return 0, nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var count int64
	for _, u := range updates {
		res, err := tx.ExecContext(ctx, `UPDATE anydrop_messages SET file_path = ? WHERE id = ?`, u.newPath, u.id)
		if err != nil {
			return 0, err
		}
		n, _ := res.RowsAffected()
		count += n
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return count, nil
}

func boolToStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
