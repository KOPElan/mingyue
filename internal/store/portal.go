package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
)

// ErrSystemAppProtected is returned when attempting to delete a built-in system core app.
var ErrSystemAppProtected = errors.New("系统核心应用受保护，无法删除")

// IsSystemAppURL reports whether a portal app URL points to a built-in MingYue core/system app.
func IsSystemAppURL(rawURL string) bool {
	u := strings.TrimSpace(rawURL)
	switch u {
	case "/apps/files", "/apps/anydrop", "/apps/notes", "/apps/docker", "/apps/disks",
		"/apps/shares", "/apps/terminal", "/apps/ops", "/apps/cron", "/apps/agents", "/apps/store",
		"/system/features", "/system/settings", "/system/portal":
		return true
	}
	return false
}

// Called on setup, upgrade and restore of an older settings snapshot.
// Do not replace an existing shortcut or reset custom desktop/Dock visibility.
const ensureNotesShortcut = `INSERT INTO portal_apps
	(title,subtitle,url,icon,accent,category,open_mode,is_home,is_dock,sort_order,dock_order,created_at,updated_at)
	SELECT '备忘录','随手记录 · 勾选清单 · 附件','/apps/notes','notebook-pen','amber','核心应用','workspace',1,1,25,25,datetime('now'),datetime('now')
	WHERE EXISTS(SELECT 1 FROM users) AND NOT EXISTS(SELECT 1 FROM portal_apps WHERE url='/apps/notes')`

// PortalWidget defines one info card on the 6-column portal dashboard grid.
type PortalWidget struct {
	ID   string `json:"id"`
	Type string `json:"type"` // cpu_load | mem_storage | network_io | cpu_mini | mem_mini | disk_mini | net_mini | uptime_mini | load_mini
	Span int    `json:"span"` // 1 | 2
}

// DefaultPortalWidgets returns the initial 3x2-col (6-col) telemetry widget layout.
func DefaultPortalWidgets() []PortalWidget {
	return []PortalWidget{
		{ID: "w-cpu-load", Type: "cpu_load", Span: 2},
		{ID: "w-mem-storage", Type: "mem_storage", Span: 2},
		{ID: "w-network-io", Type: "network_io", Span: 2},
	}
}

func normalizePortalWidgets(in []PortalWidget) []PortalWidget {
	allowedSpan := map[string]int{
		"cpu_load":       2,
		"mem_storage":    2,
		"network_io":     2,
		"cpu_chart":      2,
		"mem_chart":      2,
		"net_chart":      2,
		"top_procs":      2,
		"weather_card":   2,
		"cpu_mini":       1,
		"mem_mini":       1,
		"disk_mini":      1,
		"net_mini":       1,
		"uptime_mini":    1,
		"load_mini":      1,
		"docker_mini":    1,
		"agents_mini":    1,
		"temp_mini":      1,
		"disk_io_mini":   1,
		"services_mini":  1,
		"weather_mini":   1,
		"cpu_chart_mini": 1,
		"mem_chart_mini": 1,
		"net_chart_mini": 1,
	}
	out := make([]PortalWidget, 0, len(in))
	seen := make(map[string]bool)
	for i, w := range in {
		wt := strings.TrimSpace(w.Type)
		defSpan, ok := allowedSpan[wt]
		if !ok {
			continue
		}
		id := strings.TrimSpace(w.ID)
		if id == "" || seen[id] {
			id = "w-" + wt + "-" + strconv.Itoa(i+1)
		}
		seen[id] = true
		out = append(out, PortalWidget{
			ID:   id,
			Type: wt,
			Span: defSpan,
		})
	}
	return out
}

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
	IsHome    bool      `json:"is_home"`
	IsDock    bool      `json:"is_dock"`
	IsSystem  bool      `json:"is_system"`
	SortOrder    int       `json:"sort_order"`
	DockOrder    int       `json:"dock_order"`
	ComposeStack string    `json:"compose_stack,omitempty"`
	StoreAppID   string    `json:"store_app_id,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// PortalAppInput holds user-editable fields for creating or updating a portal shortcut.
type PortalAppInput struct {
	Title        string `json:"title"`
	Subtitle     string `json:"subtitle"`
	URL          string `json:"url"`
	Icon         string `json:"icon"`
	Accent       string `json:"accent"`
	Category     string `json:"category"`
	OpenMode     string `json:"open_mode"`
	IsHome       *bool  `json:"is_home,omitempty"`
	IsDock       bool   `json:"is_dock"`
	SortOrder    int    `json:"sort_order"`
	ComposeStack string `json:"compose_stack,omitempty"`
	StoreAppID   string `json:"store_app_id,omitempty"`
}

// PortalSettings holds customizable visual, theme, wallpaper & greeting settings for the home portal.
type PortalSettings struct {
	Title         string         `json:"title"`
	LogoIcon      string         `json:"logo_icon"`
	Greeting      string         `json:"greeting"`
	Clock24h      bool           `json:"clock_24h"`
	AppLaunchMode string         `json:"app_launch_mode"` // "modal" | "fullscreen"
	DockAutoHide  bool           `json:"dock_auto_hide"`  // desktop dock auto-hide (mobile always auto-hides)
	ThemeMode     string         `json:"theme_mode"`      // "dark" | "light" | "system"
	AccentColor   string         `json:"accent_color"`    // "blue" | "indigo" | "violet" | "emerald" | "teal" | "amber" | "rose" | "slate"
	Locale        string         `json:"locale"`          // "zh-CN" | "zh-TW" | "en-US"
	WallpaperURL  string         `json:"wallpaper_url"`   // "", "preset:*", "/api/v1/portal/wallpaper?v=...", or "https://..."
	WallpaperBlur int            `json:"wallpaper_blur"`  // 0..24 px
	WallpaperDim  int            `json:"wallpaper_dim"`   // 0..80 percent overlay veil
	GlassBlur       int            `json:"glass_blur"`       // 0..24 px liquid glass blur
	GlassOpacity    int            `json:"glass_opacity"`    // 0..60 percent liquid glass tint opacity
	GlassRefraction int            `json:"glass_refraction"` // 0..44 SVG optical edge refraction intensity
	GlassChroma     int            `json:"glass_chroma"`     // 0..100 percent edge RGB chromatic dispersion
	WeatherEnabled  bool           `json:"weather_enabled"`  // show inline weather after homepage date
	WeatherCity    string         `json:"weather_city"`    // display name for configured location
	WeatherLat     float64        `json:"weather_lat"`     // latitude
	WeatherLon     float64        `json:"weather_lon"`     // longitude
	Widgets        []PortalWidget `json:"widgets"`         // 6-column home dashboard info widgets
}

// ListApps returns all portal shortcut cards ordered by sort_order, then id.
func (s *Store) ListApps(ctx context.Context) ([]PortalApp, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, title, subtitle, url, icon, accent, category, open_mode, is_home, is_dock, sort_order, dock_order, compose_stack, store_app_id, created_at, updated_at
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
		var isHomeInt, isDockInt int
		var createdStr, updatedStr string
		if err := rows.Scan(
			&a.ID, &a.Title, &a.Subtitle, &a.URL, &a.Icon, &a.Accent,
			&a.Category, &a.OpenMode, &isHomeInt, &isDockInt, &a.SortOrder, &a.DockOrder, &a.ComposeStack, &a.StoreAppID, &createdStr, &updatedStr,
		); err != nil {
			return nil, err
		}
		a.IsHome = isHomeInt != 0
		a.IsDock = isDockInt != 0
		a.IsSystem = IsSystemAppURL(a.URL)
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
	isHome := 1
	if normalized.IsHome != nil && !*normalized.IsHome {
		isHome = 0
	}
	isDock := 0
	if normalized.IsDock {
		isDock = 1
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO portal_apps (title, subtitle, url, icon, accent, category, open_mode, is_home, is_dock, sort_order, dock_order, compose_stack, store_app_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		normalized.Title, normalized.Subtitle, normalized.URL, normalized.Icon, normalized.Accent,
		normalized.Category, normalized.OpenMode, isHome, isDock, normalized.SortOrder, normalized.SortOrder,
		strings.TrimSpace(in.ComposeStack), strings.TrimSpace(in.StoreAppID), now, now,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return s.GetApp(ctx, id)
}

// FindAppByComposeStack returns the earliest portal shortcut linked to composeStack (case-insensitive).
func (s *Store) FindAppByComposeStack(ctx context.Context, composeStack string) (*PortalApp, error) {
	stack := strings.TrimSpace(composeStack)
	if stack == "" {
		return nil, nil
	}
	var a PortalApp
	var isHomeInt, isDockInt int
	var createdStr, updatedStr string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, title, subtitle, url, icon, accent, category, open_mode, is_home, is_dock, sort_order, dock_order, compose_stack, store_app_id, created_at, updated_at
		 FROM portal_apps
		 WHERE LOWER(compose_stack) = LOWER(?) AND compose_stack != ''
		 ORDER BY id ASC
		 LIMIT 1`,
		stack,
	).Scan(
		&a.ID, &a.Title, &a.Subtitle, &a.URL, &a.Icon, &a.Accent,
		&a.Category, &a.OpenMode, &isHomeInt, &isDockInt, &a.SortOrder, &a.DockOrder, &a.ComposeStack, &a.StoreAppID, &createdStr, &updatedStr,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	a.IsHome = isHomeInt != 0
	a.IsDock = isDockInt != 0
	a.IsSystem = IsSystemAppURL(a.URL)
	a.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
	a.UpdatedAt, _ = time.Parse(time.RFC3339, updatedStr)
	return &a, nil
}

// UpsertAppByComposeStack creates a shortcut or updates the existing shortcut for the same Compose stack
// (merging home/dock visibility instead of creating duplicate entries on reinstall).
func (s *Store) UpsertAppByComposeStack(ctx context.Context, in PortalAppInput) (*PortalApp, error) {
	existing, err := s.FindAppByComposeStack(ctx, in.ComposeStack)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return s.CreateApp(ctx, in)
	}
	normalized, err := normalizeAppInput(in)
	if err != nil {
		return nil, err
	}
	wantHome := normalized.IsHome == nil || *normalized.IsHome
	isHome := 0
	if existing.IsHome || wantHome {
		isHome = 1
	}
	isDock := 0
	if existing.IsDock || normalized.IsDock {
		isDock = 1
	}
	storeAppID := strings.TrimSpace(in.StoreAppID)
	if storeAppID == "" {
		storeAppID = existing.StoreAppID
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := s.db.ExecContext(ctx,
		`UPDATE portal_apps
		 SET title = ?, subtitle = ?, url = ?, icon = ?, accent = ?, category = ?, open_mode = ?, is_home = ?, is_dock = ?, store_app_id = ?, updated_at = ?
		 WHERE id = ?`,
		normalized.Title, normalized.Subtitle, normalized.URL, normalized.Icon, normalized.Accent,
		normalized.Category, normalized.OpenMode, isHome, isDock, storeAppID, now, existing.ID,
	); err != nil {
		return nil, err
	}
	return s.GetApp(ctx, existing.ID)
}

// GetApp returns a single portal app by ID.
func (s *Store) GetApp(ctx context.Context, id int64) (*PortalApp, error) {
	var a PortalApp
	var isHomeInt, isDockInt int
	var createdStr, updatedStr string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, title, subtitle, url, icon, accent, category, open_mode, is_home, is_dock, sort_order, dock_order, compose_stack, store_app_id, created_at, updated_at
		 FROM portal_apps WHERE id = ?`,
		id,
	).Scan(
		&a.ID, &a.Title, &a.Subtitle, &a.URL, &a.Icon, &a.Accent,
		&a.Category, &a.OpenMode, &isHomeInt, &isDockInt, &a.SortOrder, &a.DockOrder, &a.ComposeStack, &a.StoreAppID, &createdStr, &updatedStr,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	a.IsHome = isHomeInt != 0
	a.IsDock = isDockInt != 0
	a.IsSystem = IsSystemAppURL(a.URL)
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
	existing, err := s.GetApp(ctx, id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	isHome := 0
	if normalized.IsHome != nil {
		if *normalized.IsHome {
			isHome = 1
		}
	} else if existing.IsHome {
		isHome = 1
	}
	isDock := 0
	if normalized.IsDock {
		isDock = 1
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE portal_apps
		 SET title = ?, subtitle = ?, url = ?, icon = ?, accent = ?, category = ?, open_mode = ?, is_home = ?, is_dock = ?, sort_order = ?, updated_at = ?
		 WHERE id = ?`,
		normalized.Title, normalized.Subtitle, normalized.URL, normalized.Icon, normalized.Accent,
		normalized.Category, normalized.OpenMode, isHome, isDock, normalized.SortOrder, now, id,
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

// DeleteApp removes a custom portal shortcut card by ID (system core apps are protected).
func (s *Store) DeleteApp(ctx context.Context, id int64) error {
	app, err := s.GetApp(ctx, id)
	if err != nil {
		return err
	}
	if app.IsSystem {
		return ErrSystemAppProtected
	}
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

// BatchAppsAction applies a batch operation (add_home | remove_home | add_dock | remove_dock | delete) to selected apps.
func (s *Store) BatchAppsAction(ctx context.Context, action string, ids []int64) ([]PortalApp, int, error) {
	if len(ids) == 0 {
		apps, err := s.ListApps(ctx)
		return apps, 0, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	affected := 0

	switch action {
	case "add_home":
		for _, id := range ids {
			if res, err := s.db.ExecContext(ctx, `UPDATE portal_apps SET is_home = 1, updated_at = ? WHERE id = ?`, now, id); err == nil {
				if n, _ := res.RowsAffected(); n > 0 {
					affected++
				}
			}
		}
	case "remove_home":
		for _, id := range ids {
			if res, err := s.db.ExecContext(ctx, `UPDATE portal_apps SET is_home = 0, updated_at = ? WHERE id = ?`, now, id); err == nil {
				if n, _ := res.RowsAffected(); n > 0 {
					affected++
				}
			}
		}
	case "add_dock":
		for _, id := range ids {
			if res, err := s.db.ExecContext(ctx, `UPDATE portal_apps SET is_dock = 1, updated_at = ? WHERE id = ?`, now, id); err == nil {
				if n, _ := res.RowsAffected(); n > 0 {
					affected++
				}
			}
		}
	case "remove_dock":
		for _, id := range ids {
			if res, err := s.db.ExecContext(ctx, `UPDATE portal_apps SET is_dock = 0, updated_at = ? WHERE id = ?`, now, id); err == nil {
				if n, _ := res.RowsAffected(); n > 0 {
					affected++
				}
			}
		}
	case "delete":
		for _, id := range ids {
			app, err := s.GetApp(ctx, id)
			if err != nil || app.IsSystem {
				continue
			}
			if res, err := s.db.ExecContext(ctx, `DELETE FROM portal_apps WHERE id = ?`, id); err == nil {
				if n, _ := res.RowsAffected(); n > 0 {
					affected++
				}
			}
		}
	default:
		return nil, 0, errors.New("不支持的批量操作类型")
	}

	apps, err := s.ListApps(ctx)
	return apps, affected, err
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
		GlassBlur:       4,
		GlassOpacity:    16,
		GlassRefraction: 22,
		GlassChroma:     30,
		Widgets:         DefaultPortalWidgets(),
	}
	rows, err := s.db.QueryContext(ctx, `SELECT key, value FROM settings WHERE key LIKE 'portal.%'`)
	if err != nil {
		return out, err
	}
	defer rows.Close()

	hasLiquidConfig := false
	hasSavedBlur := false
	savedBlur := 0
	hasSavedOpacity := false
	savedOpacity := 0

	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return out, err
		}
		switch k {
		case "portal.title":
			out.Title = v
		case "portal.logo_icon":
			out.LogoIcon = v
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
			if n, err := strconv.Atoi(v); err == nil && n >= 0 && n <= 24 {
				savedBlur = n
				hasSavedBlur = true
			}
		case "portal.glass_opacity":
			if n, err := strconv.Atoi(v); err == nil && n >= 0 && n <= 60 {
				savedOpacity = n
				hasSavedOpacity = true
			}
		case "portal.glass_refraction":
			if n, err := strconv.Atoi(v); err == nil && n >= 0 && n <= 44 {
				out.GlassRefraction = n
				hasLiquidConfig = true
			}
		case "portal.glass_chroma":
			if n, err := strconv.Atoi(v); err == nil && n >= 0 && n <= 100 {
				out.GlassChroma = n
			}
		case "portal.weather_enabled":
			out.WeatherEnabled = v == "true"
		case "portal.weather_city":
			out.WeatherCity = v
		case "portal.weather_lat":
			if f, err := strconv.ParseFloat(v, 64); err == nil && f >= -90 && f <= 90 {
				out.WeatherLat = f
			}
		case "portal.weather_lon":
			if f, err := strconv.ParseFloat(v, 64); err == nil && f >= -180 && f <= 180 {
				out.WeatherLon = f
			}
		case "portal.widgets":
			var parsed []PortalWidget
			if err := json.Unmarshal([]byte(v), &parsed); err == nil {
				out.Widgets = normalizePortalWidgets(parsed)
			}
		}
	}
	if hasLiquidConfig {
		if hasSavedBlur {
			out.GlassBlur = savedBlur
		}
		if hasSavedOpacity {
			out.GlassOpacity = savedOpacity
		}
	}
	return out, rows.Err()
}

// UpdatePortalWidgets persists the home dashboard info widget layout (supports empty slice).
func (s *Store) UpdatePortalWidgets(ctx context.Context, widgets []PortalWidget) ([]PortalWidget, error) {
	clean := normalizePortalWidgets(widgets)
	raw, err := json.Marshal(clean)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO settings (key, value, updated_at) VALUES ('portal.widgets', ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		string(raw), now,
	); err != nil {
		return nil, err
	}
	return clean, nil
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
	} else if glassBlur > 24 {
		glassBlur = 24
	}
	glassOpacity := in.GlassOpacity
	if glassOpacity < 0 {
		glassOpacity = 0
	} else if glassOpacity > 60 {
		glassOpacity = 60
	}
	glassRefraction := in.GlassRefraction
	if glassRefraction < 0 {
		glassRefraction = 0
	} else if glassRefraction > 44 {
		glassRefraction = 44
	}
	glassChroma := in.GlassChroma
	if glassChroma < 0 {
		glassChroma = 0
	} else if glassChroma > 100 {
		glassChroma = 100
	}

	weatherEnabledVal := "false"
	if in.WeatherEnabled {
		weatherEnabledVal = "true"
	}
	now := time.Now().UTC().Format(time.RFC3339)
	pairs := map[string]string{
		"portal.title":            title,
		"portal.logo_icon":        strings.TrimSpace(in.LogoIcon),
		"portal.greeting":         greeting,
		"portal.clock24h":         clockVal,
		"portal.app_launch_mode":  launchMode,
		"portal.dock_auto_hide":   dockAutoHideVal,
		"portal.theme_mode":       themeMode,
		"portal.accent_color":     accentColor,
		"portal.locale":           locale,
		"portal.wallpaper_url":    wpURL,
		"portal.wallpaper_blur":   strconv.Itoa(wpBlur),
		"portal.wallpaper_dim":    strconv.Itoa(wpDim),
		"portal.glass_blur":       strconv.Itoa(glassBlur),
		"portal.glass_opacity":    strconv.Itoa(glassOpacity),
		"portal.glass_refraction": strconv.Itoa(glassRefraction),
		"portal.glass_chroma":     strconv.Itoa(glassChroma),
		"portal.weather_enabled":  weatherEnabledVal,
		"portal.weather_city":     strings.TrimSpace(in.WeatherCity),
		"portal.weather_lat":      strconv.FormatFloat(in.WeatherLat, 'f', 4, 64),
		"portal.weather_lon":      strconv.FormatFloat(in.WeatherLon, 'f', 4, 64),
	}
	if in.Widgets != nil {
		if raw, err := json.Marshal(normalizePortalWidgets(in.Widgets)); err == nil {
			pairs["portal.widgets"] = string(raw)
		}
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

// GetSetting reads a single key-value entry from the settings table.
func (s *Store) GetSetting(ctx context.Context, key string) (string, bool, error) {
	var val string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&val)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}

// SetSetting upserts a single key-value entry in the settings table.
func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, now,
	)
	return err
}
