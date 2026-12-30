package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	_ "modernc.org/sqlite"
)

var (
	ErrAlreadyInitialized = errors.New("system is already initialized")
	ErrNotInitialized     = errors.New("system is not initialized yet")
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrSessionExpired     = errors.New("session expired or invalid")
	ErrNotFound           = errors.New("record not found")
)

// Store wraps the pure-Go SQLite database connection pool.
type Store struct {
	db         *sql.DB
	attachMu   sync.Mutex
	objectDir  string
	tmpObjects bool
}

// Open opens (or creates) the SQLite database at dbPath and applies schema migrations.
func Open(dbPath string) (*Store, error) {
	if dbPath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o750); err != nil {
			return nil, fmt.Errorf("create db directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// SQLite handles concurrent reads well in WAL mode; keep single writer safety via busy_timeout.
	db.SetMaxOpenConns(1)

	s := &Store{db: db, tmpObjects: dbPath == ":memory:"}
	if !s.tmpObjects {
		s.objectDir = filepath.Join(filepath.Dir(dbPath), "attachments", "objects")
	}
	if err := s.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	if s.tmpObjects && s.objectDir != "" {
		defer os.RemoveAll(s.objectDir)
	}
	return s.db.Close()
}

func (s *Store) migrate(ctx context.Context) error {
	pragmas := []string{
		`PRAGMA journal_mode = WAL;`,
		`PRAGMA synchronous = NORMAL;`,
		`PRAGMA foreign_keys = ON;`,
		`PRAGMA busy_timeout = 5000;`,
	}
	for _, p := range pragmas {
		if _, err := s.db.ExecContext(ctx, p); err != nil {
			return fmt.Errorf("apply pragma %q: %w", p, err)
		}
	}

	schema := `
CREATE TABLE IF NOT EXISTS users (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	username      TEXT NOT NULL UNIQUE,
	display_name  TEXT NOT NULL,
	password_hash TEXT NOT NULL,
	created_at    TEXT NOT NULL,
	updated_at    TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
	token_hash TEXT PRIMARY KEY,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	user_agent TEXT NOT NULL DEFAULT '',
	ip_addr    TEXT NOT NULL DEFAULT '',
	expires_at TEXT NOT NULL,
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);

CREATE TABLE IF NOT EXISTS portal_apps (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	title       TEXT NOT NULL,
	subtitle    TEXT NOT NULL DEFAULT '',
	url         TEXT NOT NULL,
	icon        TEXT NOT NULL DEFAULT 'globe',
	accent      TEXT NOT NULL DEFAULT 'sky',
	category    TEXT NOT NULL DEFAULT '常用服务',
	open_mode   TEXT NOT NULL DEFAULT 'new_tab',
	is_home     INTEGER NOT NULL DEFAULT 1,
	is_dock       INTEGER NOT NULL DEFAULT 0,
	sort_order    INTEGER NOT NULL DEFAULT 0,
	dock_order    INTEGER NOT NULL DEFAULT 0,
	compose_stack TEXT NOT NULL DEFAULT '',
	store_app_id  TEXT NOT NULL DEFAULT '',
	created_at    TEXT NOT NULL,
	updated_at    TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS settings (
	key        TEXT PRIMARY KEY,
	value      TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS file_bookmarks (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	name       TEXT NOT NULL,
	path       TEXT NOT NULL UNIQUE,
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS anydrop_topics (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	name        TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	icon        TEXT NOT NULL DEFAULT 'message-square',
	accent      TEXT NOT NULL DEFAULT 'sky',
	is_default  INTEGER NOT NULL DEFAULT 0,
	archived    INTEGER NOT NULL DEFAULT 0,
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS anydrop_messages (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	topic_id     INTEGER NOT NULL DEFAULT 1,
	kind         TEXT NOT NULL,
	content      TEXT NOT NULL DEFAULT '',
	link_title   TEXT NOT NULL DEFAULT '',
	link_desc    TEXT NOT NULL DEFAULT '',
	file_name    TEXT NOT NULL DEFAULT '',
	file_path    TEXT NOT NULL DEFAULT '',
	file_size    INTEGER NOT NULL DEFAULT 0,
	mime_type    TEXT NOT NULL DEFAULT '',
	device_label TEXT NOT NULL DEFAULT '',
	pinned       INTEGER NOT NULL DEFAULT 0,
	created_at   TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_anydrop_created_at ON anydrop_messages(created_at DESC);

CREATE TABLE IF NOT EXISTS cron_tasks (
	id               INTEGER PRIMARY KEY AUTOINCREMENT,
	name             TEXT NOT NULL,
	schedule         TEXT NOT NULL,
	kind             TEXT NOT NULL DEFAULT 'shell',
	command          TEXT NOT NULL DEFAULT '',
	work_dir         TEXT NOT NULL DEFAULT '',
	webhook_url      TEXT NOT NULL DEFAULT '',
	webhook_method   TEXT NOT NULL DEFAULT 'POST',
	timeout_sec      INTEGER NOT NULL DEFAULT 300,
	enabled          INTEGER NOT NULL DEFAULT 1,
	last_status      TEXT NOT NULL DEFAULT '',
	last_run_at      TEXT NOT NULL DEFAULT '',
	last_duration_ms INTEGER NOT NULL DEFAULT 0,
	created_at       TEXT NOT NULL,
	updated_at       TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS cron_runs (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	task_id     INTEGER NOT NULL REFERENCES cron_tasks(id) ON DELETE CASCADE,
	status      TEXT NOT NULL,
	exit_code   INTEGER NOT NULL DEFAULT 0,
	output      TEXT NOT NULL DEFAULT '',
	duration_ms INTEGER NOT NULL DEFAULT 0,
	started_at  TEXT NOT NULL,
	finished_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_cron_runs_task_id ON cron_runs(task_id, id DESC);

CREATE TABLE IF NOT EXISTS background_jobs (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	owner_id   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	kind       TEXT NOT NULL,
	target     TEXT NOT NULL DEFAULT '',
	status     TEXT NOT NULL CHECK(status IN ('running', 'success', 'failed', 'interrupted')),
	stage      TEXT NOT NULL,
	total      INTEGER NOT NULL CHECK(total > 0),
	completed  INTEGER NOT NULL CHECK(completed BETWEEN 0 AND total),
	failed     INTEGER NOT NULL CHECK(failed BETWEEN 0 AND completed),
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_background_jobs_owner ON background_jobs(owner_id, updated_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS api_tokens (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	name         TEXT NOT NULL,
	token_prefix TEXT NOT NULL,
	token_hash   TEXT NOT NULL UNIQUE,
	scope        TEXT NOT NULL DEFAULT 'anydrop',
	last_used_at TEXT NOT NULL DEFAULT '',
	expires_at   TEXT NOT NULL DEFAULT '',
	created_at   TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_api_tokens_user_id ON api_tokens(user_id);

CREATE TABLE IF NOT EXISTS notifications (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	level      TEXT NOT NULL DEFAULT 'info',
	category   TEXT NOT NULL DEFAULT 'system',
	title      TEXT NOT NULL,
	message    TEXT NOT NULL DEFAULT '',
	source     TEXT NOT NULL DEFAULT '',
	link       TEXT NOT NULL DEFAULT '',
	event_key  TEXT,
	read       INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_notifications_created_at ON notifications(id DESC);

CREATE TABLE IF NOT EXISTS agent_projects (
	id                    INTEGER PRIMARY KEY AUTOINCREMENT,
	name                  TEXT NOT NULL,
	description           TEXT NOT NULL DEFAULT '',
	work_dir              TEXT NOT NULL UNIQUE,
	default_agent         TEXT NOT NULL DEFAULT 'codex',
	default_approval_mode TEXT NOT NULL DEFAULT 'approval',
	archived              INTEGER NOT NULL DEFAULT 0,
	created_at            TEXT NOT NULL,
	updated_at            TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS agent_tasks (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	project_id    INTEGER NOT NULL REFERENCES agent_projects(id) ON DELETE CASCADE,
	seq_no        INTEGER NOT NULL,
	title         TEXT NOT NULL,
	body          TEXT NOT NULL DEFAULT '',
	status        TEXT NOT NULL DEFAULT 'open',
	approval_mode TEXT NOT NULL DEFAULT '',
	active_agent  TEXT NOT NULL DEFAULT '',
	created_at    TEXT NOT NULL,
	updated_at    TEXT NOT NULL,
	closed_at     TEXT NOT NULL DEFAULT '',
	UNIQUE(project_id, seq_no)
);
CREATE INDEX IF NOT EXISTS idx_agent_tasks_project_status ON agent_tasks(project_id, status, updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_agent_tasks_status_updated ON agent_tasks(status, updated_at DESC);

CREATE TABLE IF NOT EXISTS agent_task_entries (
	id              INTEGER PRIMARY KEY AUTOINCREMENT,
	task_id         INTEGER NOT NULL REFERENCES agent_tasks(id) ON DELETE CASCADE,
	kind            TEXT NOT NULL,
	author          TEXT NOT NULL,
	mentioned_agent TEXT NOT NULL DEFAULT '',
	content         TEXT NOT NULL DEFAULT '',
	run_status      TEXT NOT NULL DEFAULT '',
	summary_json    TEXT NOT NULL DEFAULT '{}',
	log_path        TEXT NOT NULL DEFAULT '',
	created_at      TEXT NOT NULL,
	updated_at      TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_agent_task_entries_task_id ON agent_task_entries(task_id, id ASC);

CREATE TABLE IF NOT EXISTS agent_dispatches (
	entry_id          INTEGER PRIMARY KEY REFERENCES agent_task_entries(id) ON DELETE CASCADE,
	task_id           INTEGER NOT NULL UNIQUE REFERENCES agent_tasks(id) ON DELETE CASCADE,
	work_dir          TEXT NOT NULL,
	profile_id        INTEGER NOT NULL,
	cli_type          TEXT NOT NULL,
	trigger_entry_id  INTEGER NOT NULL,
	previous_status   TEXT NOT NULL,
	previous_agent    TEXT NOT NULL,
	previous_mode     TEXT NOT NULL,
	pause_reason      TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_agent_dispatches_dir ON agent_dispatches(work_dir, entry_id);

CREATE TABLE IF NOT EXISTS agent_task_sessions (
	id                   INTEGER PRIMARY KEY AUTOINCREMENT,
	task_id              INTEGER NOT NULL REFERENCES agent_tasks(id) ON DELETE CASCADE,
	agent_id             TEXT NOT NULL,
	external_session_id  TEXT NOT NULL,
	last_synced_entry_id INTEGER NOT NULL DEFAULT 0,
	created_at           TEXT NOT NULL,
	updated_at           TEXT NOT NULL,
	UNIQUE(task_id, agent_id)
);

CREATE TABLE IF NOT EXISTS agent_profiles (
	id               INTEGER PRIMARY KEY AUTOINCREMENT,
	slug             TEXT NOT NULL UNIQUE,
	name             TEXT NOT NULL,
	cli_type         TEXT NOT NULL DEFAULT 'codex',
	model            TEXT NOT NULL DEFAULT '',
	reasoning_effort TEXT NOT NULL DEFAULT '',
	system_prompt    TEXT NOT NULL DEFAULT '',
	is_default       INTEGER NOT NULL DEFAULT 0,
	enabled          INTEGER NOT NULL DEFAULT 1,
	created_at       TEXT NOT NULL,
	updated_at       TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS agent_attachments (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	task_id      INTEGER NOT NULL DEFAULT 0,
	entry_id     INTEGER NOT NULL DEFAULT 0,
	filename     TEXT NOT NULL,
	mime_type    TEXT NOT NULL DEFAULT 'application/octet-stream',
	size_bytes   INTEGER NOT NULL DEFAULT 0,
	storage_path TEXT NOT NULL,
	is_image     INTEGER NOT NULL DEFAULT 0,
	created_at   TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_agent_attachments_task ON agent_attachments(task_id, entry_id, id ASC);
`
	if _, err := s.db.ExecContext(ctx, schema+notesSchema); err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}

	// Reference paths are never passed to the uploaded-file cleanup code.
	for _, table := range []string{"agent_attachments", "anydrop_messages"} {
		if err := s.ensureColumn(ctx, table, "reference_path", "TEXT NOT NULL DEFAULT ''"); err != nil {
			return fmt.Errorf("migrate %s.reference_path: %w", table, err)
		}
	}
	if err := s.migrateAttachments(ctx); err != nil {
		return fmt.Errorf("migrate attachments: %w", err)
	}
	if err := s.registerSystemTasks(ctx); err != nil {
		return fmt.Errorf("register system tasks: %w", err)
	}
	if err := s.CleanNoteFiles(ctx); err != nil {
		return fmt.Errorf("clean pending note files: %w", err)
	}

	// Ensure topic_id column exists on pre-existing databases created before Anydrop Topics.
	if err := s.ensureColumn(ctx, "anydrop_messages", "topic_id", "INTEGER NOT NULL DEFAULT 1"); err != nil {
		return fmt.Errorf("migrate anydrop_messages.topic_id: %w", err)
	}
	_, _ = s.db.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS idx_anydrop_topic_id ON anydrop_messages(topic_id, id DESC)`)

	// Ensure is_home and dock_order columns exist on pre-existing databases.
	if err := s.ensureColumn(ctx, "portal_apps", "is_home", "INTEGER NOT NULL DEFAULT 1"); err != nil {
		return fmt.Errorf("migrate portal_apps.is_home: %w", err)
	}
	if err := s.ensureColumn(ctx, "portal_apps", "dock_order", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return fmt.Errorf("migrate portal_apps.dock_order: %w", err)
	}
	if err := s.ensureColumn(ctx, "portal_apps", "compose_stack", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("migrate portal_apps.compose_stack: %w", err)
	}
	if err := s.ensureColumn(ctx, "portal_apps", "store_app_id", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("migrate portal_apps.store_app_id: %w", err)
	}
	if err := s.ensureColumn(ctx, "agent_projects", "archived", "INTEGER NOT NULL DEFAULT 0"); err != nil {
		return fmt.Errorf("migrate agent_projects.archived: %w", err)
	}
	if err := s.ensureColumn(ctx, "notifications", "link", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("migrate notifications.link: %w", err)
	}
	if err := s.ensureColumn(ctx, "notifications", "event_key", "TEXT"); err != nil {
		return fmt.Errorf("migrate notifications.event_key: %w", err)
	}
	// NULL keys keep historical and unkeyed notifications independent.
	if _, err := s.db.ExecContext(ctx, `CREATE UNIQUE INDEX IF NOT EXISTS idx_notifications_event ON notifications(source, event_key)`); err != nil {
		return fmt.Errorf("index notifications.event_key: %w", err)
	}
	if err := s.ensureDockOrderBackfilled(ctx); err != nil {
		return fmt.Errorf("backfill portal_apps.dock_order: %w", err)
	}

	// Ensure default Anydrop topic exists.
	if err := s.ensureDefaultAnydropTopic(ctx); err != nil {
		return fmt.Errorf("ensure default anydrop topic: %w", err)
	}
	if err := s.ensureDefaultAgentProfiles(ctx); err != nil {
		return fmt.Errorf("ensure default agent profiles: %w", err)
	}
	if err := s.ensureAppStoreApp(ctx); err != nil {
		return fmt.Errorf("ensure app store core app: %w", err)
	}

	// Idempotent data migration for built-in shortcuts created before the /apps vs /system split
	// and before splitting /apps/storage into /apps/disks + /apps/shares.
	builtInRouteMigrations := []string{
		`UPDATE portal_apps SET url = '/apps/files', category = '核心应用', subtitle = '流式大文件传输 · 预览 · 内置 WebDAV' WHERE url = '/workspace/files'`,
		`UPDATE portal_apps SET url = '/apps/anydrop', category = '核心应用', subtitle = '跨设备文字 · 链接卡片 · 媒体实时流转' WHERE url = '/workspace/anydrop'`,
		`UPDATE portal_apps SET url = '/apps/docker', category = '核心应用', subtitle = '容器生命周期 · 日志 · 一键上墙到门户' WHERE url = '/workspace/docker'`,
		`UPDATE portal_apps SET title = '磁盘管理', url = '/apps/disks', icon = 'hard-drive', accent = 'emerald', category = '核心应用', subtitle = '物理磁盘拓扑 · 分区挂载 · SMART · 休眠' WHERE url IN ('/workspace/storage', '/apps/storage')`,
		`UPDATE portal_apps SET url = '/system/features', category = '系统管理' WHERE url = '/workspace/features'`,
		`UPDATE portal_apps SET url = '/system/settings', category = '系统管理' WHERE url = '/workspace/settings'`,
	}
	for _, stmt := range builtInRouteMigrations {
		_, _ = s.db.ExecContext(ctx, stmt)
	}

	// Ensure existing installations that migrated /apps/storage -> /apps/disks also receive the new /apps/shares app.
	if err := s.ensureSharesPortalApp(ctx); err != nil {
		return fmt.Errorf("ensure shares portal app: %w", err)
	}
	if err := s.ensureTerminalPortalApp(ctx); err != nil {
		return fmt.Errorf("ensure terminal portal app: %w", err)
	}
	if err := s.ensureOpsPortalApp(ctx); err != nil {
		return fmt.Errorf("ensure ops portal app: %w", err)
	}
	if err := s.ensureCronPortalApp(ctx); err != nil {
		return fmt.Errorf("ensure cron portal app: %w", err)
	}
	if err := s.ensureAgentsPortalApp(ctx); err != nil {
		return fmt.Errorf("ensure agents portal app: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, ensureNotesShortcut); err != nil {
		return fmt.Errorf("ensure notes portal app: %w", err)
	}
	if err := s.ensureMergedSystemSettingsApp(ctx); err != nil {
		return fmt.Errorf("ensure merged system settings app: %w", err)
	}
	return nil
}

func (s *Store) ensureSharesPortalApp(ctx context.Context) error {
	var hasUsers int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM users`).Scan(&hasUsers); err != nil || hasUsers == 0 {
		return err
	}
	var migrated int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM settings WHERE key = 'migration.split_storage_shares'`).Scan(&migrated); err != nil || migrated > 0 {
		return err
	}
	var hasShares int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM portal_apps WHERE url = '/apps/shares'`).Scan(&hasShares); err != nil {
		return err
	}
	if hasShares == 0 {
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO portal_apps (title, subtitle, url, icon, accent, category, open_mode, is_dock, sort_order, dock_order, created_at, updated_at)
			 VALUES ('共享管理', 'Samba 共享 · 访问账号 · NFS 网络导出', '/apps/shares', 'share-2', 'indigo', '核心应用', 'workspace', 1, 45, 45, datetime('now'), datetime('now'))`,
		); err != nil {
			return err
		}
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES ('migration.split_storage_shares', '1', datetime('now'))`,
	)
	return err
}

func (s *Store) ensureTerminalPortalApp(ctx context.Context) error {
	var hasUsers int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM users`).Scan(&hasUsers); err != nil || hasUsers == 0 {
		return err
	}
	var migrated int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM settings WHERE key = 'migration.add_terminal_app'`).Scan(&migrated); err != nil || migrated > 0 {
		return err
	}
	var hasTerminal int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM portal_apps WHERE url = '/apps/terminal'`).Scan(&hasTerminal); err != nil {
		return err
	}
	if hasTerminal == 0 {
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO portal_apps (title, subtitle, url, icon, accent, category, open_mode, is_dock, sort_order, dock_order, created_at, updated_at)
			 VALUES ('终端', '本机仿真终端 · 多标签会话 · 应急排障', '/apps/terminal', 'terminal', 'obsidian', '核心应用', 'workspace', 1, 48, 48, datetime('now'), datetime('now'))`,
		); err != nil {
			return err
		}
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES ('migration.add_terminal_app', '1', datetime('now'))`,
	)
	return err
}

func (s *Store) ensureOpsPortalApp(ctx context.Context) error {
	var hasUsers int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM users`).Scan(&hasUsers); err != nil || hasUsers == 0 {
		return err
	}
	var migrated int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM settings WHERE key = 'migration.add_ops_app'`).Scan(&migrated); err != nil || migrated > 0 {
		return err
	}
	var hasOps int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM portal_apps WHERE url = '/apps/ops'`).Scan(&hasOps); err != nil {
		return err
	}
	if hasOps == 0 {
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO portal_apps (title, subtitle, url, icon, accent, category, open_mode, is_dock, sort_order, dock_order, created_at, updated_at)
			 VALUES ('运维中心', '进程 · Systemd 服务 · 网络端口', '/apps/ops', 'activity', 'rose', '核心应用', 'workspace', 1, 49, 49, datetime('now'), datetime('now'))`,
		); err != nil {
			return err
		}
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES ('migration.add_ops_app', '1', datetime('now'))`,
	)
	return err
}

func (s *Store) ensureCronPortalApp(ctx context.Context) error {
	var hasUsers int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM users`).Scan(&hasUsers); err != nil || hasUsers == 0 {
		return err
	}
	var migrated int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM settings WHERE key = 'migration.add_cron_app'`).Scan(&migrated); err != nil || migrated > 0 {
		return err
	}
	// Trim Cron from existing Ops Center subtitle if it still has the old default copy.
	_, _ = s.db.ExecContext(ctx,
		`UPDATE portal_apps
		 SET subtitle = '进程 · Systemd 服务 · 网络端口', updated_at = datetime('now')
		 WHERE url = '/apps/ops' AND subtitle = '进程 · Systemd 服务 · 网络端口 · 计划任务'`,
	)
	var hasCron int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM portal_apps WHERE url = '/apps/cron'`).Scan(&hasCron); err != nil {
		return err
	}
	if hasCron == 0 {
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO portal_apps (title, subtitle, url, icon, accent, category, open_mode, is_dock, sort_order, dock_order, created_at, updated_at)
			 VALUES ('计划任务', '定时 Shell 脚本 · HTTP Webhook · 执行历史', '/apps/cron', 'clock', 'teal', '核心应用', 'workspace', 1, 50, 50, datetime('now'), datetime('now'))`,
		); err != nil {
			return err
		}
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES ('migration.add_cron_app', '1', datetime('now'))`,
	)
	return err
}

func (s *Store) ensureAgentsPortalApp(ctx context.Context) error {
	var hasUsers int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM users`).Scan(&hasUsers); err != nil || hasUsers == 0 {
		return err
	}
	var migrated int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM settings WHERE key = 'migration.add_agents_app'`).Scan(&migrated); err != nil || migrated > 0 {
		return err
	}
	var hasAgents int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM portal_apps WHERE url = '/apps/agents'`).Scan(&hasAgents); err != nil {
		return err
	}
	if hasAgents == 0 {
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO portal_apps (title, subtitle, url, icon, accent, category, open_mode, is_home, is_dock, sort_order, dock_order, created_at, updated_at)
			 VALUES ('Agent Hub', '任务派发 · 无人值守 · Codex / Copilot / Antigravity', '/apps/agents', 'bot', 'violet', '核心应用', 'workspace', 1, 1, 52, 52, datetime('now'), datetime('now'))`,
		); err != nil {
			return err
		}
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES ('migration.add_agents_app', '1', datetime('now'))`,
	)
	return err
}

func (s *Store) ensureDefaultAgentProfiles(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO agent_profiles
		 (slug, name, cli_type, model, reasoning_effort, system_prompt, is_default, enabled, created_at, updated_at)
		 VALUES
		   ('codex', 'Codex (默认)', 'codex', '', '', '', 1, 1, datetime('now'), datetime('now')),
		   ('antigravity', 'Antigravity (默认)', 'antigravity', '', '', '', 1, 1, datetime('now'), datetime('now')),
		   ('copilot', 'Copilot (默认)', 'copilot', '', '', '', 1, 1, datetime('now'), datetime('now'))`,
	)
	return err
}

func (s *Store) ensureMergedSystemSettingsApp(ctx context.Context) error {
	var hasUsers int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM users`).Scan(&hasUsers); err != nil || hasUsers == 0 {
		return err
	}
	var migrated int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM settings WHERE key = 'migration.merge_system_settings_app'`).Scan(&migrated); err != nil || migrated > 0 {
		return err
	}
	// Remove separate legacy settings shortcut and consolidate /system/features into unified "设置".
	_, _ = s.db.ExecContext(ctx, `DELETE FROM portal_apps WHERE url IN ('/system/settings', '/system/portal', '/workspace/settings')`)
	res, err := s.db.ExecContext(ctx,
		`UPDATE portal_apps
		 SET title = '设置', subtitle = '特权中心 · 门户 · 账户 · 应用设置', icon = 'settings', accent = 'sky', category = '系统管理', updated_at = datetime('now')
		 WHERE url = '/system/features'`,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO portal_apps (title, subtitle, url, icon, accent, category, open_mode, is_dock, sort_order, dock_order, created_at, updated_at)
			 VALUES ('设置', '特权中心 · 门户 · 账户 · 应用设置', '/system/features', 'settings', 'sky', '系统管理', 'workspace', 1, 50, 50, datetime('now'), datetime('now'))`,
		); err != nil {
			return err
		}
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES ('migration.merge_system_settings_app', '1', datetime('now'))`,
	)
	return err
}

func (s *Store) ensureDockOrderBackfilled(ctx context.Context) error {
	var migrated int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM settings WHERE key = 'migration.portal_dock_order'`).Scan(&migrated); err != nil || migrated > 0 {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE portal_apps SET dock_order = sort_order WHERE dock_order = 0`); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES ('migration.portal_dock_order', '1', datetime('now'))`,
	)
	return err
}

func (s *Store) ensureColumn(ctx context.Context, table, column, colDef string) error {
	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`PRAGMA table_info(%s)`, table))
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, fmt.Sprintf(`ALTER TABLE %s ADD COLUMN %s %s`, table, column, colDef))
	return err
}

func (s *Store) ensureDefaultAnydropTopic(ctx context.Context) error {
	var cnt int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM anydrop_topics`).Scan(&cnt); err != nil {
		return err
	}
	if cnt > 0 {
		return nil
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO anydrop_topics (id, name, description, icon, accent, is_default, archived, created_at, updated_at)
		 VALUES (1, '默认空间', '跨设备快传默认主题', 'home', 'sky', 1, 0, datetime('now'), datetime('now'))`,
	)
	return err
}

func (s *Store) ensureAppStoreApp(ctx context.Context) error {
	var migrated int
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM settings WHERE key = 'migration.portal_app_store'`).Scan(&migrated)
	if migrated > 0 {
		return nil
	}
	var cnt int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM portal_apps WHERE url = '/apps/store'`).Scan(&cnt); err != nil {
		return err
	}
	if cnt == 0 {
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO portal_apps (title, subtitle, url, icon, accent, category, open_mode, is_home, is_dock, sort_order, dock_order, created_at, updated_at)
			 VALUES ('应用商店', '一键部署 Docker Compose 应用（兼容 CasaOS 源）', '/apps/store', 'shopping-bag', 'sky', '核心应用', 'workspace', 1, 1, 35, 35, datetime('now'), datetime('now'))`,
		); err != nil {
			return err
		}
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES ('migration.portal_app_store', '1', datetime('now'))`,
	)
	return err
}
