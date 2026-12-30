package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// AnydropTopic represents a chat room / thematic channel in Anydrop (e.g. 日常, 工作, 默认空间).
type AnydropTopic struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Icon          string `json:"icon"`
	Accent        string `json:"accent"`
	IsDefault     bool   `json:"is_default"`
	Archived      bool   `json:"archived"`
	MessageCount  int    `json:"message_count"`
	LastPreview   string `json:"last_preview"`
	LastMessageAt string `json:"last_message_at,omitempty"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// AnydropTopicInput holds fields for creating or editing a topic.
type AnydropTopicInput struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Icon        string `json:"icon,omitempty"`
	Accent      string `json:"accent,omitempty"`
	Archived    *bool  `json:"archived,omitempty"`
}

// AnydropMessage represents one chat/transfer bubble inside a topic.
type AnydropMessage struct {
	ID            int64     `json:"id"`
	TopicID       int64     `json:"topic_id"`
	Kind          string    `json:"kind"` // "text" | "link" | "image" | "video" | "file"
	Content       string    `json:"content"`
	LinkTitle     string    `json:"link_title"`
	LinkDesc      string    `json:"link_desc"`
	FileName      string    `json:"file_name"`
	FilePath      string    `json:"file_path"`
	IsReference   bool      `json:"is_reference,omitempty"`
	ReferencePath string    `json:"-"` // Live source, never a managed upload or part of the API response.
	FileSize      int64     `json:"file_size"`
	MimeType      string    `json:"mime_type"`
	DeviceLabel   string    `json:"device_label"`
	Pinned        bool      `json:"pinned"`
	CreatedAt     time.Time `json:"created_at"`
}

// CreateAnydropInput holds fields for storing a new Anydrop message or uploaded file record.
type CreateAnydropInput struct {
	TopicID     int64
	Kind        string
	Content     string
	LinkTitle   string
	LinkDesc    string
	FileName    string
	FilePath    string
	FileSize    int64
	MimeType    string
	DeviceLabel string
}

// ListAnydropTopics returns all topics with message count and latest message summary preview.
func (s *Store) ListAnydropTopics(ctx context.Context) ([]AnydropTopic, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT
			t.id, t.name, t.description, t.icon, t.accent, t.is_default, t.archived, t.created_at, t.updated_at,
			(SELECT COUNT(1) FROM anydrop_messages m WHERE m.topic_id = t.id) AS msg_count,
			COALESCE((
				SELECT CASE
					WHEN m.file_name != '' THEN m.file_name
					WHEN m.link_title != '' THEN m.link_title
					ELSE m.content
				END
				FROM anydrop_messages m WHERE m.topic_id = t.id ORDER BY m.id DESC LIMIT 1
			), '') AS last_preview,
			COALESCE((
				SELECT m.created_at FROM anydrop_messages m WHERE m.topic_id = t.id ORDER BY m.id DESC LIMIT 1
			), '') AS last_msg_at
		FROM anydrop_topics t
		ORDER BY t.archived ASC, t.is_default DESC, last_msg_at DESC, t.id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]AnydropTopic, 0)
	for rows.Next() {
		var tp AnydropTopic
		var isDefInt, archInt int
		if err := rows.Scan(
			&tp.ID, &tp.Name, &tp.Description, &tp.Icon, &tp.Accent,
			&isDefInt, &archInt, &tp.CreatedAt, &tp.UpdatedAt,
			&tp.MessageCount, &tp.LastPreview, &tp.LastMessageAt,
		); err != nil {
			return nil, err
		}
		tp.IsDefault = isDefInt != 0
		tp.Archived = archInt != 0
		out = append(out, tp)
	}
	return out, rows.Err()
}

// GetAnydropTopic returns a single topic by ID.
func (s *Store) GetAnydropTopic(ctx context.Context, id int64) (*AnydropTopic, error) {
	var tp AnydropTopic
	var isDefInt, archInt int
	err := s.db.QueryRowContext(ctx,
		`SELECT id, name, description, icon, accent, is_default, archived, created_at, updated_at
		 FROM anydrop_topics WHERE id = ?`, id,
	).Scan(&tp.ID, &tp.Name, &tp.Description, &tp.Icon, &tp.Accent, &isDefInt, &archInt, &tp.CreatedAt, &tp.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	tp.IsDefault = isDefInt != 0
	tp.Archived = archInt != 0
	return &tp, nil
}

// CreateAnydropTopic creates a new thematic chat topic.
func (s *Store) CreateAnydropTopic(ctx context.Context, in AnydropTopicInput) (*AnydropTopic, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, errors.New("主题名称不能为空")
	}
	desc := strings.TrimSpace(in.Description)
	if desc == "" {
		desc = "自由发送文字、图片、视频与文件"
	}
	icon := strings.TrimSpace(in.Icon)
	if icon == "" {
		icon = "message-square"
	}
	accent := strings.TrimSpace(in.Accent)
	if accent == "" {
		accent = "sky"
	}

	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO anydrop_topics (name, description, icon, accent, is_default, archived, created_at, updated_at)
		 VALUES (?, ?, ?, ?, 0, 0, ?, ?)`,
		name, desc, icon, accent, now, now,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return s.GetAnydropTopic(ctx, id)
}

// UpdateAnydropTopic updates a topic's name, metadata, or archived state.
func (s *Store) UpdateAnydropTopic(ctx context.Context, id int64, in AnydropTopicInput) (*AnydropTopic, error) {
	existing, err := s.GetAnydropTopic(ctx, id)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = existing.Name
	}
	desc := existing.Description
	if in.Description != "" {
		desc = strings.TrimSpace(in.Description)
	}
	icon := existing.Icon
	if strings.TrimSpace(in.Icon) != "" {
		icon = strings.TrimSpace(in.Icon)
	}
	accent := existing.Accent
	if strings.TrimSpace(in.Accent) != "" {
		accent = strings.TrimSpace(in.Accent)
	}
	archived := existing.Archived
	if in.Archived != nil {
		if existing.IsDefault && *in.Archived {
			return nil, errors.New("默认空间主题不支持归档")
		}
		archived = *in.Archived
	}

	archInt := 0
	if archived {
		archInt = 1
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = s.db.ExecContext(ctx,
		`UPDATE anydrop_topics SET name = ?, description = ?, icon = ?, accent = ?, archived = ?, updated_at = ? WHERE id = ?`,
		name, desc, icon, accent, archInt, now, id,
	)
	if err != nil {
		return nil, err
	}
	return s.GetAnydropTopic(ctx, id)
}

// AnydropQueryOptions encapsulates optional filters for querying Anydrop messages.
type AnydropQueryOptions struct {
	ThroughID  int64
	TopicID    int64
	Kind       string
	Query      string
	PinnedOnly bool
	DateFrom   string // RFC3339 UTC lower bound (inclusive)
	DateTo     string // RFC3339 UTC upper bound (inclusive)
	Limit      int
}

// DeleteAnydropTopic deletes a non-default topic, all of its messages, and returns all backing file paths.
func (s *Store) DeleteAnydropTopic(ctx context.Context, id int64) ([]AnydropMessage, error) {
	tp, err := s.GetAnydropTopic(ctx, id)
	if err != nil {
		return nil, err
	}
	if tp.IsDefault {
		return nil, errors.New("默认空间主题不可删除")
	}

	paths, err := s.listAllTopicFilePaths(ctx, id)
	if err != nil {
		return nil, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM anydrop_messages WHERE topic_id = ?`, id); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM anydrop_topics WHERE id = ?`, id); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	out := make([]AnydropMessage, 0, len(paths))
	for _, fp := range paths {
		out = append(out, AnydropMessage{TopicID: id, FilePath: fp})
	}
	return out, nil
}

// ClearAnydropTopicMessages removes every message in topicID while keeping the topic itself.
func (s *Store) ClearAnydropTopicMessages(ctx context.Context, topicID int64) ([]string, int64, error) {
	if _, err := s.GetAnydropTopic(ctx, topicID); err != nil {
		return nil, 0, err
	}
	paths, err := s.listAllTopicFilePaths(ctx, topicID)
	if err != nil {
		return nil, 0, err
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM anydrop_messages WHERE topic_id = ?`, topicID)
	if err != nil {
		return nil, 0, err
	}
	deleted, _ := res.RowsAffected()
	return paths, deleted, nil
}

func (s *Store) listAllTopicFilePaths(ctx context.Context, topicID int64) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT file_path FROM anydrop_messages WHERE topic_id = ? AND file_path != '' AND reference_path = ''`, topicID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var paths []string
	for rows.Next() {
		var fp string
		if err := rows.Scan(&fp); err != nil {
			return nil, err
		}
		paths = append(paths, fp)
	}
	return paths, rows.Err()
}

// ListAnydropMessages queries Anydrop history inside a topic (or all topics if topicID <= 0).
func (s *Store) ListAnydropMessages(ctx context.Context, topicID int64, kind, query string, pinnedOnly bool, limit int) ([]AnydropMessage, error) {
	return s.ListAnydropMessagesFiltered(ctx, AnydropQueryOptions{
		TopicID:    topicID,
		Kind:       kind,
		Query:      query,
		PinnedOnly: pinnedOnly,
		Limit:      limit,
	})
}

// ListAnydropMessagesFiltered queries Anydrop history with full category, keyword, pinned, and date range filtering.
func (s *Store) ListAnydropMessagesFiltered(ctx context.Context, opts AnydropQueryOptions) ([]AnydropMessage, error) {
	limit := opts.Limit
	if limit <= 0 || limit > 500 {
		limit = 200
	}

	var where []string
	var args []any

	if opts.ThroughID > 0 {
		where = append(where, "id <= ?")
		args = append(args, opts.ThroughID)
	}
	if opts.TopicID > 0 {
		where = append(where, "topic_id = ?")
		args = append(args, opts.TopicID)
	}
	kind := strings.TrimSpace(strings.ToLower(opts.Kind))
	if kind != "" && kind != "all" {
		where = append(where, "kind = ?")
		args = append(args, kind)
	}
	if opts.PinnedOnly {
		where = append(where, "pinned = 1")
	}
	if df := strings.TrimSpace(opts.DateFrom); df != "" {
		if t, err := time.Parse(time.RFC3339, df); err == nil {
			where = append(where, "created_at >= ?")
			args = append(args, t.UTC().Format(time.RFC3339))
		}
	}
	if dt := strings.TrimSpace(opts.DateTo); dt != "" {
		if t, err := time.Parse(time.RFC3339, dt); err == nil {
			where = append(where, "created_at <= ?")
			args = append(args, t.UTC().Format(time.RFC3339))
		}
	}
	q := strings.TrimSpace(opts.Query)
	if q != "" {
		like := "%" + q + "%"
		where = append(where, "(content LIKE ? OR file_name LIKE ? OR link_title LIKE ? OR link_desc LIKE ?)")
		args = append(args, like, like, like, like)
	}

	sqlStr := `SELECT ` + anydropMessageColumns + ` FROM anydrop_messages`
	if len(where) > 0 {
		sqlStr += " WHERE " + strings.Join(where, " AND ")
	}
	// Take the latest `limit` messages, then reverse in memory for natural chronological chat timeline.
	sqlStr += " ORDER BY id DESC LIMIT ?"
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]AnydropMessage, 0)
	for rows.Next() {
		m, err := scanAnydropRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Reverse to chronological ascending order (oldest at top, newest at bottom like a chat room).
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

// CreateAnydropMessage persists a new Anydrop message inside topic_id and touches topic.updated_at.
func (s *Store) CreateAnydropMessage(ctx context.Context, in CreateAnydropInput) (*AnydropMessage, error) {
	if in.TopicID <= 0 {
		in.TopicID = 1
	}
	if _, err := s.GetAnydropTopic(ctx, in.TopicID); err != nil {
		return nil, errors.New("目标主题不存在")
	}
	now := time.Now().UTC()
	nowStr := now.Format(time.RFC3339)

	res, err := s.db.ExecContext(ctx,
		`INSERT INTO anydrop_messages
		 (topic_id, kind, content, link_title, link_desc, file_name, file_path, file_size, mime_type, device_label, pinned, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?)`,
		in.TopicID, in.Kind, in.Content, in.LinkTitle, in.LinkDesc, in.FileName, in.FilePath,
		in.FileSize, in.MimeType, in.DeviceLabel, nowStr,
	)
	if err != nil {
		return nil, err
	}
	_, _ = s.db.ExecContext(ctx, `UPDATE anydrop_topics SET updated_at = ? WHERE id = ?`, nowStr, in.TopicID)

	id, _ := res.LastInsertId()
	return s.GetAnydropMessage(ctx, id)
}

const anydropMessageColumns = `id, topic_id, kind, content, link_title, link_desc, file_name,
	file_path, reference_path, file_size, mime_type, device_label, pinned, created_at`

// CreateAnydropReferences commits the entire selection or none of it. Only
// uploaded files have a file_path managed by cleanup and directory migration.
func (s *Store) CreateAnydropReferences(ctx context.Context, topicID int64, refs []FileReference, device string) ([]AnydropMessage, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.ExecContext(ctx, `UPDATE anydrop_topics SET updated_at = ? WHERE id = ?`, now, topicID)
	if err != nil {
		return nil, err
	}
	if n, err := res.RowsAffected(); err != nil {
		return nil, err
	} else if n == 0 {
		return nil, ErrNotFound
	}
	out := make([]AnydropMessage, 0, len(refs))
	for _, ref := range refs {
		msg, err := scanAnydropRow(tx.QueryRowContext(ctx, `INSERT INTO anydrop_messages
			(topic_id, kind, file_name, reference_path, file_size, device_label, created_at)
			VALUES (?, 'file', ?, ?, ?, ?, ?) RETURNING `+anydropMessageColumns,
			topicID, ref.Name, ref.Path, ref.Size, device, now))
		if err != nil {
			return nil, err
		}
		out = append(out, msg)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

// GetAnydropMessage retrieves a single Anydrop message by ID.
func (s *Store) GetAnydropMessage(ctx context.Context, id int64) (*AnydropMessage, error) {
	m, err := scanAnydropRow(s.db.QueryRowContext(ctx,
		`SELECT `+anydropMessageColumns+` FROM anydrop_messages WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// SetAnydropPinned toggles the pinned state of a message.
func (s *Store) SetAnydropPinned(ctx context.Context, id int64, pinned bool) (*AnydropMessage, error) {
	val := 0
	if pinned {
		val = 1
	}
	res, err := s.db.ExecContext(ctx, `UPDATE anydrop_messages SET pinned = ? WHERE id = ?`, val, id)
	if err != nil {
		return nil, err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return nil, ErrNotFound
	}
	return s.GetAnydropMessage(ctx, id)
}

// DeleteAnydropMessage removes a message record and returns the removed record (for optional file cleanup).
func (s *Store) DeleteAnydropMessage(ctx context.Context, id int64) (*AnydropMessage, error) {
	msg, err := s.GetAnydropMessage(ctx, id)
	if err != nil {
		return nil, err
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM anydrop_messages WHERE id = ?`, id); err != nil {
		return nil, err
	}
	return msg, nil
}

func scanAnydropRow(rows interface{ Scan(...any) error }) (AnydropMessage, error) {
	var m AnydropMessage
	var pinnedInt int
	var createdStr string
	err := rows.Scan(
		&m.ID, &m.TopicID, &m.Kind, &m.Content, &m.LinkTitle, &m.LinkDesc, &m.FileName,
		&m.FilePath, &m.ReferencePath, &m.FileSize, &m.MimeType, &m.DeviceLabel, &pinnedInt, &createdStr,
	)
	if err != nil {
		return m, err
	}
	m.Pinned = pinnedInt != 0
	m.IsReference = m.ReferencePath != ""
	m.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
	return m, nil
}
