package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// PortalApp represents a shortcut card on the Portal desktop and/or item in the bottom Dock.
type PortalApp struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Subtitle  string    `json:"subtitle"`
	URL       string    `json:"url"`
	Icon      string    `json:"icon"`
	Accent    string    `json:"accent"`
	Category  string    `json:"category"`
	OpenMode  string    `json:"open_mode"` // "new_tab" | "same_tab" | "workspace"
	IsDock    bool      `json:"is_dock"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PortalAppInput holds user-editable fields for creating or updating a portal shortcut.
type PortalAppInput struct {
	Title     string `json:"title"`
	Subtitle  string `json:"subtitle"`
	URL       string `json:"url"`
	Icon      string `json:"icon"`
	Accent    string `json:"accent"`
	Category  string `json:"category"`
	OpenMode  string `json:"open_mode"`
	IsDock    bool   `json:"is_dock"`
	SortOrder int    `json:"sort_order"`
}

// PortalSettings holds customizable visual & greeting settings for the home portal.
type PortalSettings struct {
	Title    string `json:"title"`
	Greeting string `json:"greeting"`
	Clock24h bool   `json:"clock_24h"`
}

// ListApps returns all portal shortcut cards ordered by sort_order, then id.
func (s *Store) ListApps(ctx context.Context) ([]PortalApp, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, title, subtitle, url, icon, accent, category, open_mode, is_dock, sort_order, created_at, updated_at
		 FROM portal_apps
		 ORDER BY sort_order ASC, id ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	apps := make([]PortalApp, 0)
	for rows.Next() {
		var a PortalApp
		var isDockInt int
		var createdStr, updatedStr string
		if err := rows.Scan(
			&a.ID, &a.Title, &a.Subtitle, &a.URL, &a.Icon, &a.Accent,
			&a.Category, &a.OpenMode, &isDockInt, &a.SortOrder, &createdStr, &updatedStr,
		); err != nil {
			return nil, err
		}
		a.IsDock = isDockInt != 0
		a.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
		a.UpdatedAt, _ = time.Parse(time.RFC3339, updatedStr)
		apps = append(apps, a)
	}
	return apps, rows.Err()
}

// CreateApp validates and inserts a new portal shortcut card.
func (s *Store) CreateApp(ctx context.Context, in PortalAppInput) (*PortalApp, error) {
	normalized, err := normalizeAppInput(in)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	isDock := 0
	if normalized.IsDock {
		isDock = 1
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO portal_apps (title, subtitle, url, icon, accent, category, open_mode, is_dock, sort_order, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		normalized.Title, normalized.Subtitle, normalized.URL, normalized.Icon, normalized.Accent,
		normalized.Category, normalized.OpenMode, isDock, normalized.SortOrder, now, now,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return s.GetApp(ctx, id)
}

// GetApp returns a single portal app by ID.
func (s *Store) GetApp(ctx context.Context, id int64) (*PortalApp, error) {
	var a PortalApp
	var isDockInt int
	var createdStr, updatedStr string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, title, subtitle, url, icon, accent, category, open_mode, is_dock, sort_order, created_at, updated_at
		 FROM portal_apps WHERE id = ?`,
		id,
	).Scan(
		&a.ID, &a.Title, &a.Subtitle, &a.URL, &a.Icon, &a.Accent,
		&a.Category, &a.OpenMode, &isDockInt, &a.SortOrder, &createdStr, &updatedStr,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	a.IsDock = isDockInt != 0
	a.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
	a.UpdatedAt, _ = time.Parse(time.RFC3339, updatedStr)
	return &a, nil
}

// UpdateApp modifies an existing portal shortcut card.
func (s *Store) UpdateApp(ctx context.Context, id int64, in PortalAppInput) (*PortalApp, error) {
	normalized, err := normalizeAppInput(in)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	isDock := 0
	if normalized.IsDock {
		isDock = 1
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE portal_apps
		 SET title = ?, subtitle = ?, url = ?, icon = ?, accent = ?, category = ?, open_mode = ?, is_dock = ?, sort_order = ?, updated_at = ?
		 WHERE id = ?`,
		normalized.Title, normalized.Subtitle, normalized.URL, normalized.Icon, normalized.Accent,
		normalized.Category, normalized.OpenMode, isDock, normalized.SortOrder, now, id,
	)
	if err != nil {
		return nil, err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return nil, ErrNotFound
	}
	return s.GetApp(ctx, id)
}

// DeleteApp removes a portal shortcut card by ID.
func (s *Store) DeleteApp(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM portal_apps WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// GetPortalSettings fetches current portal customization settings with defaults.
func (s *Store) GetPortalSettings(ctx context.Context) (PortalSettings, error) {
	out := PortalSettings{
		Title:    "明月私人云门户",
		Greeting: "欢迎回来",
		Clock24h: true,
	}
	rows, err := s.db.QueryContext(ctx, `SELECT key, value FROM settings WHERE key LIKE 'portal.%'`)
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
		case "portal.title":
			out.Title = v
		case "portal.greeting":
			out.Greeting = v
		case "portal.clock24h":
			out.Clock24h = v != "false"
		}
	}
	return out, rows.Err()
}

// UpdatePortalSettings persists portal customization settings.
func (s *Store) UpdatePortalSettings(ctx context.Context, in PortalSettings) (PortalSettings, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = "明月私人云门户"
	}
	greeting := strings.TrimSpace(in.Greeting)
	clockVal := "false"
	if in.Clock24h {
		clockVal = "true"
	}

	now := time.Now().UTC().Format(time.RFC3339)
	pairs := map[string]string{
		"portal.title":    title,
		"portal.greeting": greeting,
		"portal.clock24h": clockVal,
	}
	for k, v := range pairs {
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
			 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			k, v, now,
		); err != nil {
			return PortalSettings{}, err
		}
	}
	return s.GetPortalSettings(ctx)
}

func normalizeAppInput(in PortalAppInput) (PortalAppInput, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Subtitle = strings.TrimSpace(in.Subtitle)
	in.URL = strings.TrimSpace(in.URL)
	in.Icon = strings.TrimSpace(in.Icon)
	in.Accent = strings.TrimSpace(in.Accent)
	in.Category = strings.TrimSpace(in.Category)
	in.OpenMode = strings.TrimSpace(in.OpenMode)

	if in.Title == "" {
		return in, errors.New("应用名称不能为空")
	}
	if in.URL == "" {
		return in, errors.New("应用链接不能为空")
	}
	// Block javascript:/data: XSS vectors in shortcut URLs.
	lowerURL := strings.ToLower(in.URL)
	if !strings.HasPrefix(lowerURL, "http://") &&
		!strings.HasPrefix(lowerURL, "https://") &&
		!strings.HasPrefix(lowerURL, "/") {
		return in, errors.New("应用链接必须以 http://、https:// 或 / 开头")
	}
	if in.Icon == "" {
		in.Icon = "globe"
	}
	if in.Accent == "" {
		in.Accent = "sky"
	}
	if in.Category == "" {
		in.Category = "常用服务"
	}
	switch in.OpenMode {
	case "new_tab", "same_tab", "workspace":
	default:
		in.OpenMode = "new_tab"
	}
	return in, nil
}
