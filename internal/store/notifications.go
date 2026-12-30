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

// Notification represents one persisted in-app alert or system event.
type Notification struct {
	ID        int64  `json:"id"`
	Level     string `json:"level"`    // info | success | warning | error
	Category  string `json:"category"` // system | cron | storage | docker | test
	Title     string `json:"title"`
	Message   string `json:"message"`
	Source    string `json:"source"`
	Link      string `json:"link,omitempty"`
	Read      bool   `json:"read"`
	CreatedAt string `json:"created_at"`
}

// AlertSettings controls resource threshold monitoring, cron failure alerts, and webhook forwarding.
type AlertSettings struct {
	Enabled           bool    `json:"enabled"`
	CPUThreshold      float64 `json:"cpu_threshold"`
	MemThreshold      float64 `json:"mem_threshold"`
	DiskThreshold     float64 `json:"disk_threshold"`
	NotifyCronFailure bool    `json:"notify_cron_failure"`
	WebhookURL        string  `json:"webhook_url"`
	WebhookType       string  `json:"webhook_type"` // generic | feishu | wecom | discord | gotify
	CooldownMin       int     `json:"cooldown_min"`
}

// CreateNotification inserts a notification and trims history to the latest 200 records.
func (s *Store) CreateNotification(ctx context.Context, n Notification) (*Notification, error) {
	rec, _, err := s.CreateNotificationOnce(ctx, n, "")
	return rec, err
}

// CreateNotificationOnce returns the original record for a repeated source/key
// while it is retained. The bool is true only for a newly committed record.
func (s *Store) CreateNotificationOnce(ctx context.Context, n Notification, key string) (*Notification, bool, error) {
	if n.Level == "" {
		n.Level = "info"
	}
	if n.Category == "" {
		n.Category = "system"
	}
	if n.CreatedAt == "" {
		n.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	n.Link = strings.TrimSpace(n.Link)
	n.Read = false
	key = strings.TrimSpace(key)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx,
		`INSERT INTO notifications (level, category, title, message, source, link, read, created_at, event_key)
		 VALUES (?, ?, ?, ?, ?, ?, 0, ?, NULLIF(?, ''))
		 ON CONFLICT(source, event_key) DO NOTHING RETURNING id`,
		n.Level, n.Category, n.Title, n.Message, n.Source, n.Link, n.CreatedAt, key,
	).Scan(&n.ID)
	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(ctx,
			`SELECT id, level, category, title, message, source, link, read, created_at
			 FROM notifications WHERE source = ? AND event_key = ?`, n.Source, key,
		).Scan(&n.ID, &n.Level, &n.Category, &n.Title, &n.Message, &n.Source, &n.Link, &n.Read, &n.CreatedAt)
		if err != nil {
			return nil, false, err
		}
		return &n, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM notifications WHERE id NOT IN (SELECT id FROM notifications ORDER BY id DESC LIMIT 200)`,
	); err != nil {
		return nil, false, err
	}
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}
	return &n, true, nil
}

// ListNotifications returns newest notifications first along with total unread count.
func (s *Store) ListNotifications(ctx context.Context, limit int) ([]Notification, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var unread int
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, level, category, title, message, source, link, read, created_at,
		        (SELECT COUNT(*) FROM notifications WHERE read = 0)
		 FROM notifications
		 ORDER BY id DESC
		 LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Notification, 0)
	for rows.Next() {
		var n Notification
		if err := rows.Scan(&n.ID, &n.Level, &n.Category, &n.Title, &n.Message, &n.Source, &n.Link, &n.Read, &n.CreatedAt, &unread); err != nil {
			return nil, 0, err
		}
		items = append(items, n)
	}
	return items, unread, rows.Err()
}

// MarkNotificationsRead marks specific IDs or all notifications as read.
func (s *Store) MarkNotificationsRead(ctx context.Context, ids []int64, all bool) error {
	if all {
		_, err := s.db.ExecContext(ctx, `UPDATE notifications SET read = 1 WHERE read = 0`)
		return err
	}
	if len(ids) == 0 {
		return errors.New("notification IDs required unless marking all read")
	}
	for _, id := range ids {
		if id <= 0 {
			return errors.New("notification IDs must be positive")
		}
	}
	data, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx,
		`UPDATE notifications SET read = 1 WHERE read = 0 AND id IN (SELECT value FROM json_each(?))`, string(data))
	return err
}

// ClearNotifications deletes read notifications (or all when readOnly is false).
func (s *Store) ClearNotifications(ctx context.Context, readOnly bool) error {
	if readOnly {
		_, err := s.db.ExecContext(ctx, `DELETE FROM notifications WHERE read = 1`)
		return err
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM notifications`)
	return err
}

// GetAlertSettings reads alert & webhook preferences from the settings table.
func (s *Store) GetAlertSettings(ctx context.Context) (AlertSettings, error) {
	cfg := AlertSettings{
		Enabled:           true,
		CPUThreshold:      90,
		MemThreshold:      90,
		DiskThreshold:     90,
		NotifyCronFailure: true,
		WebhookType:       "generic",
		CooldownMin:       15,
	}
	rows, err := s.db.QueryContext(ctx, `SELECT key, value FROM settings WHERE key LIKE 'alerts.%'`)
	if err != nil {
		return cfg, err
	}
	defer rows.Close()

	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return cfg, err
		}
		switch k {
		case "alerts.enabled":
			cfg.Enabled = v == "true"
		case "alerts.cpu_threshold":
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				cfg.CPUThreshold = f
			}
		case "alerts.mem_threshold":
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				cfg.MemThreshold = f
			}
		case "alerts.disk_threshold":
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				cfg.DiskThreshold = f
			}
		case "alerts.notify_cron_failure":
			cfg.NotifyCronFailure = v == "true"
		case "alerts.webhook_url":
			cfg.WebhookURL = strings.TrimSpace(v)
		case "alerts.webhook_type":
			if v != "" {
				cfg.WebhookType = v
			}
		case "alerts.cooldown_min":
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				cfg.CooldownMin = n
			}
		}
	}
	return cfg, rows.Err()
}

// SaveAlertSettings persists alert & webhook preferences.
func (s *Store) SaveAlertSettings(ctx context.Context, cfg AlertSettings) (AlertSettings, error) {
	if cfg.CPUThreshold < 0 || cfg.CPUThreshold > 100 {
		cfg.CPUThreshold = 90
	}
	if cfg.MemThreshold < 0 || cfg.MemThreshold > 100 {
		cfg.MemThreshold = 90
	}
	if cfg.DiskThreshold < 0 || cfg.DiskThreshold > 100 {
		cfg.DiskThreshold = 90
	}
	if cfg.CooldownMin < 1 {
		cfg.CooldownMin = 1
	}
	if cfg.CooldownMin > 1440 {
		cfg.CooldownMin = 1440
	}
	cfg.WebhookURL = strings.TrimSpace(cfg.WebhookURL)
	switch strings.ToLower(strings.TrimSpace(cfg.WebhookType)) {
	case "generic", "feishu", "wecom", "discord", "gotify":
		cfg.WebhookType = strings.ToLower(strings.TrimSpace(cfg.WebhookType))
	default:
		cfg.WebhookType = "generic"
	}

	now := time.Now().UTC().Format(time.RFC3339)
	pairs := map[string]string{
		"alerts.enabled":             strconv.FormatBool(cfg.Enabled),
		"alerts.cpu_threshold":       strconv.FormatFloat(cfg.CPUThreshold, 'f', 1, 64),
		"alerts.mem_threshold":       strconv.FormatFloat(cfg.MemThreshold, 'f', 1, 64),
		"alerts.disk_threshold":      strconv.FormatFloat(cfg.DiskThreshold, 'f', 1, 64),
		"alerts.notify_cron_failure": strconv.FormatBool(cfg.NotifyCronFailure),
		"alerts.webhook_url":         cfg.WebhookURL,
		"alerts.webhook_type":        cfg.WebhookType,
		"alerts.cooldown_min":        strconv.Itoa(cfg.CooldownMin),
	}
	for k, v := range pairs {
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
			 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			k, v, now,
		); err != nil {
			return cfg, err
		}
	}
	return cfg, nil
}
