package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// FileBookmark represents a user-pinned quick-access directory in File Manager.
type FileBookmark struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Path      string    `json:"path"`
	CreatedAt time.Time `json:"created_at"`
}

// WebDAVSettings configures the built-in zero-dependency Go WebDAV server mounted at /dav.
type WebDAVSettings struct {
	Enabled bool   `json:"enabled"`
	RootDir string `json:"root_dir"`
}

// ListBookmarks returns all bookmarked directories ordered by creation time.
func (s *Store) ListBookmarks(ctx context.Context) ([]FileBookmark, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, path, created_at FROM file_bookmarks ORDER BY id ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]FileBookmark, 0)
	for rows.Next() {
		var b FileBookmark
		var createdStr string
		if err := rows.Scan(&b.ID, &b.Name, &b.Path, &createdStr); err != nil {
			return nil, err
		}
		b.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
		out = append(out, b)
	}
	return out, rows.Err()
}

// AddBookmark saves a directory bookmark.
func (s *Store) AddBookmark(ctx context.Context, name, dirPath string) (*FileBookmark, error) {
	cleaned := filepath.Clean(strings.TrimSpace(dirPath))
	if cleaned == "" || cleaned == "." || strings.ContainsRune(cleaned, 0) {
		return nil, errors.New("收藏路径无效")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = filepath.Base(cleaned)
		if name == "" || name == string(filepath.Separator) {
			name = cleaned
		}
	}
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO file_bookmarks (name, path, created_at) VALUES (?, ?, ?)`,
		name, cleaned, now.Format(time.RFC3339),
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, errors.New("该目录已在收藏夹中")
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &FileBookmark{
		ID:        id,
		Name:      name,
		Path:      cleaned,
		CreatedAt: now,
	}, nil
}

// DeleteBookmark removes a bookmarked directory by ID.
func (s *Store) DeleteBookmark(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM file_bookmarks WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// GetWebDAVSettings reads the built-in WebDAV toggle and root directory.
func (s *Store) GetWebDAVSettings(ctx context.Context) (WebDAVSettings, error) {
	home, _ := os.UserHomeDir()
	if home == "" {
		home = "."
	}
	out := WebDAVSettings{
		Enabled: false,
		RootDir: home,
	}
	rows, err := s.db.QueryContext(ctx, `SELECT key, value FROM settings WHERE key LIKE 'webdav.%'`)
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
		case "webdav.enabled":
			out.Enabled = v == "true"
		case "webdav.root_dir":
			if strings.TrimSpace(v) != "" {
				out.RootDir = filepath.Clean(v)
			}
		}
	}
	return out, rows.Err()
}

// UpdateWebDAVSettings persists the WebDAV configuration.
func (s *Store) UpdateWebDAVSettings(ctx context.Context, in WebDAVSettings) (WebDAVSettings, error) {
	root := filepath.Clean(strings.TrimSpace(in.RootDir))
	if root == "" || strings.ContainsRune(root, 0) {
		return WebDAVSettings{}, errors.New("WebDAV 根目录无效")
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return WebDAVSettings{}, errors.New("WebDAV 根目录不存在或不是文件夹")
	}

	enabledVal := "false"
	if in.Enabled {
		enabledVal = "true"
	}
	now := time.Now().UTC().Format(time.RFC3339)
	pairs := map[string]string{
		"webdav.enabled":  enabledVal,
		"webdav.root_dir": root,
	}
	for k, v := range pairs {
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
			 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			k, v, now,
		); err != nil {
			return WebDAVSettings{}, err
		}
	}
	return s.GetWebDAVSettings(ctx)
}
