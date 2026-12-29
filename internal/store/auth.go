package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// User represents the single-host owner/administrator account.
type User struct {
	ID          int64     `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SetupParams holds initial system setup parameters from the first-run wizard.
type SetupParams struct {
	Username    string
	DisplayName string
	Password    string
	PortalTitle string
}

// IsInitialized returns true when at least one admin user exists.
func (s *Store) IsInitialized(ctx context.Context) (bool, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM users`).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

// InitializeSetup atomically creates the owner account, default portal settings,
// and starter portal/dock shortcuts. Returns ErrAlreadyInitialized if already set up.
func (s *Store) InitializeSetup(ctx context.Context, p SetupParams) (*User, error) {
	username := strings.TrimSpace(p.Username)
	if len(username) < 2 || len(username) > 32 {
		return nil, errors.New("用户名长度需在 2 到 32 个字符之间")
	}
	if len(p.Password) < 8 {
		return nil, errors.New("密码长度不能少于 8 位")
	}
	displayName := strings.TrimSpace(p.DisplayName)
	if displayName == "" {
		displayName = username
	}
	portalTitle := strings.TrimSpace(p.PortalTitle)
	if portalTitle == "" {
		portalTitle = "明月私人云门户"
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(p.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var existing int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(1) FROM users`).Scan(&existing); err != nil {
		return nil, err
	}
	if existing > 0 {
		return nil, ErrAlreadyInitialized
	}

	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.ExecContext(ctx,
		`INSERT INTO users (username, display_name, password_hash, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		username, displayName, string(hash), now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("insert user: %w", err)
	}
	userID, _ := res.LastInsertId()

	// Seed default settings.
	defaultSettings := map[string]string{
		"portal.title":           portalTitle,
		"portal.greeting":        "欢迎回来，" + displayName,
		"portal.clock24h":        "true",
		"portal.app_launch_mode": "modal",
	}
	for k, v := range defaultSettings {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)`,
			k, v, now,
		); err != nil {
			return nil, fmt.Errorf("seed setting %s: %w", k, err)
		}
	}

	// Seed default workspace shortcuts & Dock items so the portal desktop is immediately functional.
	starters := []PortalAppInput{
		{
			Title:     "文件管理器",
			Subtitle:  "流式大文件传输 · 预览 · 内置 WebDAV",
			URL:       "/apps/files",
			Icon:      "folder-open",
			Accent:    "amber",
			Category:  "核心应用",
			OpenMode:  "workspace",
			IsDock:    true,
			SortOrder: 10,
		},
		{
			Title:     "Anydrop 快传",
			Subtitle:  "跨设备文字 · 链接卡片 · 媒体实时流转",
			URL:       "/apps/anydrop",
			Icon:      "send",
			Accent:    "violet",
			Category:  "核心应用",
			OpenMode:  "workspace",
			IsDock:    true,
			SortOrder: 20,
		},
		{
			Title:     "Docker 容器",
			Subtitle:  "容器生命周期 · 日志 · 一键上墙到门户",
			URL:       "/apps/docker",
			Icon:      "box",
			Accent:    "cyan",
			Category:  "核心应用",
			OpenMode:  "workspace",
			IsDock:    true,
			SortOrder: 30,
		},
		{
			Title:     "磁盘管理",
			Subtitle:  "物理磁盘拓扑 · 分区挂载 · SMART · 休眠",
			URL:       "/apps/disks",
			Icon:      "hard-drive",
			Accent:    "emerald",
			Category:  "核心应用",
			OpenMode:  "workspace",
			IsDock:    true,
			SortOrder: 40,
		},
		{
			Title:     "共享管理",
			Subtitle:  "Samba 共享 · 访问账号 · NFS 网络导出",
			URL:       "/apps/shares",
			Icon:      "share-2",
			Accent:    "indigo",
			Category:  "核心应用",
			OpenMode:  "workspace",
			IsDock:    true,
			SortOrder: 45,
		},
		{
			Title:     "终端",
			Subtitle:  "本机仿真终端 · 多标签会话 · 应急排障",
			URL:       "/apps/terminal",
			Icon:      "terminal",
			Accent:    "obsidian",
			Category:  "核心应用",
			OpenMode:  "workspace",
			IsDock:    true,
			SortOrder: 48,
		},
		{
			Title:     "运维中心",
			Subtitle:  "进程 · Systemd 服务 · 网络端口",
			URL:       "/apps/ops",
			Icon:      "activity",
			Accent:    "rose",
			Category:  "核心应用",
			OpenMode:  "workspace",
			IsDock:    true,
			SortOrder: 49,
		},
		{
			Title:     "计划任务",
			Subtitle:  "定时 Shell 脚本 · HTTP Webhook · 执行历史",
			URL:       "/apps/cron",
			Icon:      "clock",
			Accent:    "teal",
			Category:  "核心应用",
			OpenMode:  "workspace",
			IsDock:    true,
			SortOrder: 50,
		},
		{
			Title:     "Agent Hub",
			Subtitle:  "任务派发 · 无人值守 · Codex / Copilot / Antigravity",
			URL:       "/apps/agents",
			Icon:      "bot",
			Accent:    "violet",
			Category:  "核心应用",
			OpenMode:  "workspace",
			IsDock:    true,
			SortOrder: 52,
		},
		{
			Title:     "设置",
			Subtitle:  "特权中心 · 门户 · 账户 · 应用设置",
			URL:       "/system/features",
			Icon:      "settings",
			Accent:    "sky",
			Category:  "系统管理",
			OpenMode:  "workspace",
			IsDock:    true,
			SortOrder: 55,
		},
	}

	for _, app := range starters {
		isDock := 0
		if app.IsDock {
			isDock = 1
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO portal_apps (title, subtitle, url, icon, accent, category, open_mode, is_dock, sort_order, dock_order, created_at, updated_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			app.Title, app.Subtitle, app.URL, app.Icon, app.Accent, app.Category, app.OpenMode, isDock, app.SortOrder, app.SortOrder, now, now,
		); err != nil {
			return nil, fmt.Errorf("seed starter app %s: %w", app.Title, err)
		}
	}

	if _, err := tx.ExecContext(ctx, ensureNotesShortcut); err != nil {
		return nil, fmt.Errorf("seed notes shortcut: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	t, _ := time.Parse(time.RFC3339, now)
	return &User{
		ID:          userID,
		Username:    username,
		DisplayName: displayName,
		CreatedAt:   t,
		UpdatedAt:   t,
	}, nil
}

// dummyHash is compared against when a username does not exist (timing equalisation).
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("mingyue-dummy-password"), bcrypt.DefaultCost)

// Authenticate verifies username and password and returns the matching User.
func (s *Store) Authenticate(ctx context.Context, username, password string) (*User, error) {
	initialized, err := s.IsInitialized(ctx)
	if err != nil {
		return nil, err
	}
	if !initialized {
		return nil, ErrNotInitialized
	}

	var u User
	var hash, createdStr, updatedStr string
	err = s.db.QueryRowContext(ctx,
		`SELECT id, username, display_name, password_hash, created_at, updated_at FROM users WHERE username = ?`,
		strings.TrimSpace(username),
	).Scan(&u.ID, &u.Username, &u.DisplayName, &hash, &createdStr, &updatedStr)
	if errors.Is(err, sql.ErrNoRows) {
		// Burn comparable CPU time so unknown usernames are not distinguishable by latency.
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	u.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
	u.UpdatedAt, _ = time.Parse(time.RFC3339, updatedStr)
	return &u, nil
}

// ChangePassword verifies currentPassword and updates the user's password hash.
func (s *Store) ChangePassword(ctx context.Context, userID int64, currentPassword, newPassword string) error {
	if len(newPassword) < 8 {
		return errors.New("新密码长度不能少于 8 位")
	}
	var hash string
	err := s.db.QueryRowContext(ctx, `SELECT password_hash FROM users WHERE id = ?`, userID).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(currentPassword)); err != nil {
		return ErrInvalidCredentials
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = s.db.ExecContext(ctx, `UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?`, string(newHash), now, userID)
	return err
}

// ResetPasswordByUsername resets a user's password from the privileged local CLI
// and invalidates all active sessions for that user.
func (s *Store) ResetPasswordByUsername(ctx context.Context, username, newPassword string) error {
	if len(newPassword) < 8 {
		return errors.New("新密码长度不能少于 8 位")
	}
	var userID int64
	err := s.db.QueryRowContext(ctx, `SELECT id FROM users WHERE username = ?`, strings.TrimSpace(username)).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := s.db.ExecContext(ctx, `UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?`, string(newHash), now, userID); err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

// CreateSession generates an opaque random token and stores only its SHA-256 hash.
func (s *Store) CreateSession(ctx context.Context, userID int64, userAgent, ipAddr string, ttl time.Duration) (string, time.Time, error) {
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, err
	}
	rawToken := hex.EncodeToString(raw)
	tokenHash := hashSessionToken(rawToken)

	now := time.Now().UTC()
	expiresAt := now.Add(ttl)

	_, _ = s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, now.Format(time.RFC3339))

	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions (token_hash, user_id, user_agent, ip_addr, expires_at, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		tokenHash, userID, userAgent, ipAddr, expiresAt.Format(time.RFC3339), now.Format(time.RFC3339),
	); err != nil {
		return "", time.Time{}, err
	}
	return rawToken, expiresAt, nil
}

// ValidateSession looks up a session by rawToken and ensures it has not expired.
func (s *Store) ValidateSession(ctx context.Context, rawToken string) (*User, error) {
	if rawToken == "" {
		return nil, ErrSessionExpired
	}
	tokenHash := hashSessionToken(rawToken)

	var u User
	var expiresStr, createdStr, updatedStr string
	err := s.db.QueryRowContext(ctx,
		`SELECT u.id, u.username, u.display_name, u.created_at, u.updated_at, s.expires_at
		 FROM sessions s
		 JOIN users u ON u.id = s.user_id
		 WHERE s.token_hash = ?`,
		tokenHash,
	).Scan(&u.ID, &u.Username, &u.DisplayName, &createdStr, &updatedStr, &expiresStr)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSessionExpired
	}
	if err != nil {
		return nil, err
	}

	expiresAt, err := time.Parse(time.RFC3339, expiresStr)
	if err != nil || time.Now().UTC().After(expiresAt) {
		_, _ = s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
		return nil, ErrSessionExpired
	}

	u.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
	u.UpdatedAt, _ = time.Parse(time.RFC3339, updatedStr)
	return &u, nil
}

// DeleteSession revokes a session token.
func (s *Store) DeleteSession(ctx context.Context, rawToken string) error {
	if rawToken == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, hashSessionToken(rawToken))
	return err
}

func hashSessionToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

// GetUserByID fetches a user record by primary key ID.
func (s *Store) GetUserByID(ctx context.Context, userID int64) (*User, error) {
	var u User
	var createdStr, updatedStr string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, username, display_name, created_at, updated_at FROM users WHERE id = ?`,
		userID,
	).Scan(&u.ID, &u.Username, &u.DisplayName, &createdStr, &updatedStr)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	u.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
	u.UpdatedAt, _ = time.Parse(time.RFC3339, updatedStr)
	return &u, nil
}

// EnsureServerID returns a persistent UUIDv4 server identifier stored in settings.
func (s *Store) EnsureServerID(ctx context.Context) (string, error) {
	id, ok, err := s.GetSetting(ctx, "server.id")
	if err != nil {
		return "", err
	}
	if ok && strings.TrimSpace(id) != "" {
		return strings.TrimSpace(id), nil
	}

	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate server id: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // RFC 4122 variant
	generated := fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])

	if err := s.SetSetting(ctx, "server.id", generated); err != nil {
		return "", err
	}
	return generated, nil
}
