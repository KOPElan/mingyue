package store

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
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
	DockOrder int       `json:"dock_order"`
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

// PortalSettings holds customizable visual, theme, wallpaper & greeting settings for the home portal.
type PortalSettings struct {
	Title         string `json:"title"`
	Greeting      string `json:"greeting"`
	Clock24h      bool   `json:"clock_24h"`
	AppLaunchMode string `json:"app_launch_mode"` // "modal" | "fullscreen"
	DockAutoHide  bool   `json:"dock_auto_hide"`  // desktop dock auto-hide (mobile always auto-hides)
	ThemeMode     string `json:"theme_mode"`      // "dark" | "light" | "system"
	AccentColor   string `json:"accent_color"`    // "blue" | "indigo" | "violet" | "emerald" | "teal" | "amber" | "rose" | "slate"
	Locale        string `json:"locale"`          // "zh-CN" | "zh-TW" | "en-US"
	WallpaperURL  string `json:"wallpaper_url"`   // "", "preset:*", "/api/v1/portal/wallpaper?v=...", or "https://..."
	WallpaperBlur int    `json:"wallpaper_blur"`  // 0..24 px
	WallpaperDim  int    `json:"wallpaper_dim"`   // 0..80 percent overlay veil
	GlassBlur     int    `json:"glass_blur"`      // 0..40 px frosted glass blur
	GlassOpacity  int    `json:"glass_opacity"`   // 10..95 percent frosted glass opacity
}

// ListApps returns all portal shortcut cards ordered by sort_order, then id.
func (s *Store) ListApps(ctx context.Context) ([]PortalApp, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, title, subtitle, url, icon, accent, category, open_mode, is_dock, sort_order, dock_order, created_at, updated_at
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
			&a.Category, &a.OpenMode, &isDockInt, &a.SortOrder, &a.DockOrder, &createdStr, &updatedStr,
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
		`INSERT INTO portal_apps (title, subtitle, url, icon, accent, category, open_mode, is_dock, sort_order, dock_order, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		normalized.Title, normalized.Subtitle, normalized.URL, normalized.Icon, normalized.Accent,
		normalized.Category, normalized.OpenMode, isDock, normalized.SortOrder, normalized.SortOrder, now, now,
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
		`SELECT id, title, subtitle, url, icon, accent, category, open_mode, is_dock, sort_order, dock_order, created_at, updated_at
		 FROM portal_apps WHERE id = ?`,
		id,
	).Scan(
		&a.ID, &a.Title, &a.Subtitle, &a.URL, &a.Icon, &a.Accent,
		&a.Category, &a.OpenMode, &isDockInt, &a.SortOrder, &a.DockOrder, &createdStr, &updatedStr,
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

// ReorderApps atomically updates either desktop card order ("desktop") or bottom Dock order ("dock").
func (s *Store) ReorderApps(ctx context.Context, target string, orderedIDs []int64) ([]PortalApp, error) {
	var col string
	switch target {
	case "desktop":
		col = "sort_order"
	case "dock":
		col = "dock_order"
	default:
		return nil, errors.New("不支持的排序目标，仅允许 desktop 或 dock")
	}
	if len(orderedIDs) == 0 {
		return s.ListApps(ctx)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC().Format(time.RFC3339)
	query := `UPDATE portal_apps SET ` + col + ` = ?, updated_at = ? WHERE id = ?`
	for i, id := range orderedIDs {
		if _, err := tx.ExecContext(ctx, query, (i+1)*10, now, id); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.ListApps(ctx)
}

// GetPortalSettings fetches current portal customization settings with defaults.
func (s *Store) GetPortalSettings(ctx context.Context) (PortalSettings, error) {
	out := PortalSettings{
		Title:         "明月私人云门户",
		Greeting:      "欢迎回来",
		Clock24h:      true,
		AppLaunchMode: "modal",
		DockAutoHide:  false,
		ThemeMode:     "dark",
		AccentColor:   "blue",
		Locale:        "zh-CN",
		WallpaperURL:  "",
		WallpaperBlur: 0,
		WallpaperDim:  35,
		GlassBlur:     24,
		GlassOpacity:  45,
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
		case "portal.app_launch_mode":
			if v == "fullscreen" || v == "modal" {
				out.AppLaunchMode = v
			}
		case "portal.dock_auto_hide":
			out.DockAutoHide = v == "true"
		case "portal.theme_mode":
			if v == "dark" || v == "light" || v == "system" {
				out.ThemeMode = v
			}
		case "portal.accent_color":
			if isValidAccentColor(v) {
				out.AccentColor = v
			}
		case "portal.locale":
			if isValidLocale(v) {
				out.Locale = v
			}
		case "portal.wallpaper_url":
			out.WallpaperURL = v
		case "portal.wallpaper_blur":
			if n, err := strconv.Atoi(v); err == nil && n >= 0 && n <= 24 {
				out.WallpaperBlur = n
			}
		case "portal.wallpaper_dim":
			if n, err := strconv.Atoi(v); err == nil && n >= 0 && n <= 80 {
				out.WallpaperDim = n
			}
		case "portal.glass_blur":
			if n, err := strconv.Atoi(v); err == nil && n >= 0 && n <= 40 {
				out.GlassBlur = n
			}
		case "portal.glass_opacity":
			if n, err := strconv.Atoi(v); err == nil && n >= 10 && n <= 95 {
				out.GlassOpacity = n
			}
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
	launchMode := strings.TrimSpace(in.AppLaunchMode)
	if launchMode != "fullscreen" && launchMode != "modal" {
		launchMode = "modal"
	}
	dockAutoHideVal := "false"
	if in.DockAutoHide {
		dockAutoHideVal = "true"
	}
	themeMode := strings.TrimSpace(in.ThemeMode)
	if themeMode != "dark" && themeMode != "light" && themeMode != "system" {
		themeMode = "dark"
	}
	accentColor := strings.TrimSpace(in.AccentColor)
	if !isValidAccentColor(accentColor) {
		accentColor = "blue"
	}
	locale := strings.TrimSpace(in.Locale)
	if !isValidLocale(locale) {
		locale = "zh-CN"
	}
	wpURL := strings.TrimSpace(in.WallpaperURL)
	if wpURL != "" {
		lower := strings.ToLower(wpURL)
		if !strings.HasPrefix(lower, "http://") &&
			!strings.HasPrefix(lower, "https://") &&
			!strings.HasPrefix(lower, "/") &&
			!strings.HasPrefix(lower, "preset:") {
			return PortalSettings{}, errors.New("背景图像地址仅支持 http(s)://、站内路径或内置预设")
		}
	}
	wpBlur := in.WallpaperBlur
	if wpBlur < 0 {
		wpBlur = 0
	} else if wpBlur > 24 {
		wpBlur = 24
	}
	wpDim := in.WallpaperDim
	if wpDim < 0 {
		wpDim = 0
	} else if wpDim > 80 {
		wpDim = 80
	}
	glassBlur := in.GlassBlur
	if glassBlur < 0 {
		glassBlur = 0
	} else if glassBlur > 40 {
		glassBlur = 40
	}
	glassOpacity := in.GlassOpacity
	if glassOpacity == 0 {
		glassOpacity = 45
	} else if glassOpacity < 10 {
		glassOpacity = 10
	} else if glassOpacity > 95 {
		glassOpacity = 95
	}

	now := time.Now().UTC().Format(time.RFC3339)
	pairs := map[string]string{
		"portal.title":           title,
		"portal.greeting":        greeting,
		"portal.clock24h":        clockVal,
		"portal.app_launch_mode": launchMode,
		"portal.dock_auto_hide":  dockAutoHideVal,
		"portal.theme_mode":      themeMode,
		"portal.accent_color":    accentColor,
		"portal.locale":          locale,
		"portal.wallpaper_url":   wpURL,
		"portal.wallpaper_blur":  strconv.Itoa(wpBlur),
		"portal.wallpaper_dim":   strconv.Itoa(wpDim),
		"portal.glass_blur":      strconv.Itoa(glassBlur),
		"portal.glass_opacity":   strconv.Itoa(glassOpacity),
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

func isValidAccentColor(v string) bool {
	switch v {
	case "blue", "indigo", "violet", "emerald", "teal", "amber", "rose", "slate":
		return true
	default:
		return false
	}
}

func isValidLocale(v string) bool {
	switch v {
	case "zh-CN", "zh-TW", "en-US":
		return true
	default:
		return false
	}
}
