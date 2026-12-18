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
	ID          int64     `json:"id"`
	TopicID     int64     `json:"topic_id"`
	Kind        string    `json:"kind"` // "text" | "link" | "image" | "video" | "file"
	Content     string    `json:"content"`
	LinkTitle   string    `json:"link_title"`
	LinkDesc    string    `json:"link_desc"`
	FileName    string    `json:"file_name"`
	FilePath    string    `json:"file_path"`
	FileSize    int64     `json:"file_size"`
	MimeType    string    `json:"mime_type"`
	DeviceLabel string    `json:"device_label"`
	Pinned      bool      `json:"pinned"`
	CreatedAt   time.Time `json:"created_at"`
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

// DeleteAnydropTopic deletes a non-default topic and returns all its messages (for optional file cleanup).
func (s *Store) DeleteAnydropTopic(ctx context.Context, id int64) ([]AnydropMessage, error) {
	tp, err := s.GetAnydropTopic(ctx, id)
	if err != nil {
		return nil, err
	}
	if tp.IsDefault {
		return nil, errors.New("默认空间主题不可删除")
	}

	msgs, err := s.ListAnydropMessages(ctx, id, "all", "", false, 1000)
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
	return msgs, nil
}

// ListAnydropMessages queries Anydrop history inside a topic (or all topics if topicID <= 0).
// Returns newest-first when filtering/searching, or oldest-first chronological order for chat timeline.
func (s *Store) ListAnydropMessages(ctx context.Context, topicID int64, kind, query string, pinnedOnly bool, limit int) ([]AnydropMessage, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}

	var where []string
	var args []any

	if topicID > 0 {
		where = append(where, "topic_id = ?")
		args = append(args, topicID)
	}
	kind = strings.TrimSpace(strings.ToLower(kind))
	if kind != "" && kind != "all" {
		where = append(where, "kind = ?")
		args = append(args, kind)
	}
	if pinnedOnly {
		where = append(where, "pinned = 1")
	}
	q := strings.TrimSpace(query)
	if q != "" {
		like := "%" + q + "%"
		where = append(where, "(content LIKE ? OR file_name LIKE ? OR link_title LIKE ? OR link_desc LIKE ?)")
		args = append(args, like, like, like, like)
	}

	sqlStr := `SELECT id, topic_id, kind, content, link_title, link_desc, file_name, file_path, file_size, mime_type, device_label, pinned, created_at
		FROM anydrop_messages`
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

// GetAnydropMessage retrieves a single Anydrop message by ID.
func (s *Store) GetAnydropMessage(ctx context.Context, id int64) (*AnydropMessage, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, topic_id, kind, content, link_title, link_desc, file_name, file_path, file_size, mime_type, device_label, pinned, created_at
		 FROM anydrop_messages WHERE id = ?`, id,
	)
	var m AnydropMessage
	var pinnedInt int
	var createdStr string
	err := row.Scan(
		&m.ID, &m.TopicID, &m.Kind, &m.Content, &m.LinkTitle, &m.LinkDesc, &m.FileName,
		&m.FilePath, &m.FileSize, &m.MimeType, &m.DeviceLabel, &pinnedInt, &createdStr,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	m.Pinned = pinnedInt != 0
	m.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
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

func scanAnydropRow(rows *sql.Rows) (AnydropMessage, error) {
	var m AnydropMessage
	var pinnedInt int
	var createdStr string
	err := rows.Scan(
		&m.ID, &m.TopicID, &m.Kind, &m.Content, &m.LinkTitle, &m.LinkDesc, &m.FileName,
		&m.FilePath, &m.FileSize, &m.MimeType, &m.DeviceLabel, &pinnedInt, &createdStr,
	)
	if err != nil {
		return m, err
	}
	m.Pinned = pinnedInt != 0
	m.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
	return m, nil
}
