package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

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
	db *sql.DB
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

	s := &Store{db: db}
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
	is_dock     INTEGER NOT NULL DEFAULT 0,
	sort_order  INTEGER NOT NULL DEFAULT 0,
	created_at  TEXT NOT NULL,
	updated_at  TEXT NOT NULL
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
`
	if _, err := s.db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}

	// Ensure topic_id column exists on pre-existing databases created before Anydrop Topics.
	if err := s.ensureColumn(ctx, "anydrop_messages", "topic_id", "INTEGER NOT NULL DEFAULT 1"); err != nil {
		return fmt.Errorf("migrate anydrop_messages.topic_id: %w", err)
	}
	_, _ = s.db.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS idx_anydrop_topic_id ON anydrop_messages(topic_id, id DESC)`)

	// Ensure default Anydrop topic exists.
	if err := s.ensureDefaultAnydropTopic(ctx); err != nil {
		return fmt.Errorf("ensure default anydrop topic: %w", err)
	}

	// Idempotent data migration for built-in shortcuts created before the /apps vs /system split.
	builtInRouteMigrations := []string{
		`UPDATE portal_apps SET url = '/apps/files', category = '核心应用', subtitle = '流式大文件传输 · 预览 · 内置 WebDAV' WHERE url = '/workspace/files'`,
		`UPDATE portal_apps SET url = '/apps/anydrop', category = '核心应用', subtitle = '跨设备文字 · 链接卡片 · 媒体实时流转' WHERE url = '/workspace/anydrop'`,
		`UPDATE portal_apps SET url = '/apps/docker', category = '核心应用', subtitle = '容器生命周期 · 日志 · 一键上墙到门户' WHERE url = '/workspace/docker'`,
		`UPDATE portal_apps SET url = '/apps/storage', category = '核心应用', subtitle = '磁盘挂载 · SMART · Samba / NFS 共享' WHERE url IN ('/workspace/storage', '/apps/storage') AND subtitle LIKE '%(M3)%'`,
		`UPDATE portal_apps SET url = '/system/features', category = '系统管理' WHERE url = '/workspace/features'`,
		`UPDATE portal_apps SET url = '/system/settings', category = '系统管理' WHERE url = '/workspace/settings'`,
	}
	for _, stmt := range builtInRouteMigrations {
		_, _ = s.db.ExecContext(ctx, stmt)
	}
	return nil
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
