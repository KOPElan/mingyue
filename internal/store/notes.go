package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

const (
	MaxNoteFileBytes  = 20 << 20
	MaxNoteReferences = 64
	// Staged uploads and attachments removed by edits are kept briefly for
	// retries and undo. Deleting a note unlinks its references, not shared objects.
	noteFileGrace = AttachmentGrace
)

var (
	ErrInvalidNote  = errors.New("invalid note")
	ErrNoteConflict = errors.New("note changed since it was opened")
)

const notesSchema = `
CREATE TABLE IF NOT EXISTS notes (
	id TEXT PRIMARY KEY,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	revision INTEGER NOT NULL,
	title TEXT NOT NULL,
	blocks TEXT NOT NULL,
	search_text TEXT NOT NULL,
	pinned INTEGER NOT NULL,
	archived INTEGER NOT NULL,
	checks INTEGER NOT NULL,
	completed INTEGER NOT NULL,
	files INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS notes_by_user ON notes(user_id, archived, pinned DESC, updated_at DESC);
CREATE TABLE IF NOT EXISTS note_files (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	note_id TEXT REFERENCES notes(id) ON DELETE CASCADE,
	name TEXT NOT NULL,
	media_type TEXT NOT NULL,
	data BLOB NOT NULL,
	expires_at INTEGER
);
CREATE INDEX IF NOT EXISTS note_files_owner ON note_files(note_id,user_id);
CREATE INDEX IF NOT EXISTS note_files_expiry ON note_files(expires_at) WHERE expires_at IS NOT NULL;
`

// Uploaded files are owned by note_files. Live references are only metadata
// in the document and never participate in the attachment lifecycle.
type NoteBlock struct {
	Kind      string         `json:"kind" enum:"text,check,file,reference"`
	Text      string         `json:"text,omitempty"`
	Checked   bool           `json:"checked,omitempty"`
	FileID    int64          `json:"file_id,omitempty"`
	Reference *FileReference `json:"reference,omitempty"`
}

type NoteInput struct {
	Revision int64       `json:"revision" minimum:"0"`
	Title    string      `json:"title" maxLength:"256"`
	Blocks   []NoteBlock `json:"blocks" minItems:"1" maxItems:"5000"`
	Pinned   bool        `json:"pinned"`
	Archived bool        `json:"archived"`
}

type NoteFile struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	MediaType string `json:"media_type"`
	Size      int64  `json:"size"`
}

type Note struct {
	ID string `json:"id"`
	NoteInput
	Files     []NoteFile `json:"files"`
	UpdatedAt int64      `json:"updated_at"`
}

type NoteSummary struct {
	ID        string `json:"id"`
	Revision  int64  `json:"revision"`
	Title     string `json:"title"`
	Preview   string `json:"preview"`
	Pinned    bool   `json:"pinned"`
	Archived  bool   `json:"archived"`
	Checks    int    `json:"checks"`
	Completed int    `json:"completed"`
	Files     int    `json:"files"`
	UpdatedAt int64  `json:"updated_at"`
}

const noteSummaryColumns = `id,revision,title,substr(search_text,1,384),pinned,archived,checks,completed,files,updated_at`

func scanSummary(row interface{ Scan(...any) error }) (NoteSummary, error) {
	var n NoteSummary
	err := row.Scan(&n.ID, &n.Revision, &n.Title, &n.Preview, &n.Pinned, &n.Archived, &n.Checks, &n.Completed, &n.Files, &n.UpdatedAt)
	return n, err
}

func (s *Store) ListNotes(ctx context.Context, user int64, archived bool, query string) ([]NoteSummary, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+noteSummaryColumns+` FROM notes
	 WHERE user_id=? AND archived=? AND (?='' OR instr(lower(title||char(10)||search_text),lower(?))>0)
	 ORDER BY pinned DESC, updated_at DESC, id`, user, archived, query, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	notes := []NoteSummary{}
	for rows.Next() {
		n, err := scanSummary(rows)
		if err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	return notes, rows.Err()
}

func (s *Store) GetNote(ctx context.Context, user int64, id string) (*Note, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	n := &Note{ID: id, Files: []NoteFile{}}
	var blocks string
	err = tx.QueryRowContext(ctx, `SELECT revision,title,blocks,pinned,archived,updated_at FROM notes WHERE user_id=? AND id=?`, user, id).Scan(
		&n.Revision, &n.Title, &blocks, &n.Pinned, &n.Archived, &n.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal([]byte(blocks), &n.Blocks); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT f.id,f.name,f.media_type,COALESCE(o.size,length(f.data)) FROM note_files f
    LEFT JOIN attachments a ON a.id=f.attachment_id LEFT JOIN attachment_objects o ON o.key=a.object_key
    WHERE f.note_id=? AND f.user_id=? AND f.expires_at IS NULL`, id, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var f NoteFile
		if err = rows.Scan(&f.ID, &f.Name, &f.MediaType, &f.Size); err != nil {
			return nil, err
		}
		n.Files = append(n.Files, f)
	}
	return n, rows.Err()
}

// Store content and link uploads atomically. A stable client-generated ID and
// revision let a lost response be retried without creating a duplicate note.
func (s *Store) SaveNote(ctx context.Context, user int64, id string, in NoteInput) (NoteSummary, error) {
	var result NoteSummary
	if id == "" || len([]rune(in.Title)) > 256 || len(in.Blocks) < 1 || len(in.Blocks) > 5000 || in.Revision < 0 {
		return result, ErrInvalidNote
	}
	raw, err := json.Marshal(in.Blocks)
	if err != nil || len(raw) > 1<<20 {
		return result, ErrInvalidNote
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	now := time.Now().UTC()
	var previous int64
	var same bool
	err = tx.QueryRowContext(ctx, `SELECT revision, (title=? AND blocks=? AND pinned=? AND archived=?) FROM notes WHERE user_id=? AND id=?`,
		in.Title, string(raw), in.Pinned, in.Archived, user, id).Scan(&previous, &same)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}
	if same && (previous == in.Revision || previous == in.Revision+1) {
		return scanSummary(tx.QueryRowContext(ctx, `SELECT `+noteSummaryColumns+` FROM notes WHERE user_id=? AND id=?`, user, id))
	}
	if previous != in.Revision {
		return result, ErrNoteConflict
	}
	var text []string
	var checks, completed int
	ids := make(map[int64]bool)
	paths := make(map[string]bool)
	for _, b := range in.Blocks {
		if (b.Kind == "reference") != (b.Reference != nil) {
			return result, ErrInvalidNote
		}
		switch b.Kind {
		case "text", "check":
			if b.FileID != 0 || (b.Kind == "text" && b.Checked) {
				return result, ErrInvalidNote
			}
			if b.Kind == "check" {
				checks++
				if b.Checked {
					completed++
				}
			}
			if line := strings.TrimSpace(b.Text); line != "" {
				text = append(text, line)
			}
		case "file":
			if b.FileID <= 0 || ids[b.FileID] || b.Text != "" || b.Checked || len(ids) >= 64 {
				return result, ErrInvalidNote
			}
			var name string
			err = tx.QueryRowContext(ctx, `SELECT name FROM note_files WHERE id=? AND user_id=?
				AND (note_id IS NULL OR note_id=?) AND (expires_at IS NULL OR expires_at>?)`,
				b.FileID, user, id, now.Unix()).Scan(&name)
			if errors.Is(err, sql.ErrNoRows) {
				return result, ErrInvalidNote
			}
			if err != nil {
				return result, err
			}
			ids[b.FileID] = true
			text = append(text, name)
		case "reference":
			ref := b.Reference
			if b.Text != "" || b.Checked || b.FileID != 0 || len(paths) >= MaxNoteReferences || paths[ref.Path] ||
				!filepath.IsAbs(ref.Path) || filepath.Clean(ref.Path) != ref.Path || ref.Path == "/" ||
				ref.Name != filepath.Base(ref.Path) || ref.Size < 0 {
				return result, ErrInvalidNote
			}
			paths[ref.Path] = true
			text = append(text, ref.Name)
		default:
			return result, ErrInvalidNote
		}
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO notes
		(id,user_id,revision,title,blocks,search_text,pinned,archived,checks,completed,files,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET revision=excluded.revision,title=excluded.title,blocks=excluded.blocks,
		search_text=excluded.search_text,pinned=excluded.pinned,archived=excluded.archived,checks=excluded.checks,
		completed=excluded.completed,files=excluded.files,updated_at=excluded.updated_at
		WHERE notes.user_id=excluded.user_id AND notes.revision=?`,
		id, user, in.Revision+1, in.Title, string(raw), strings.Join(text, "\n"), in.Pinned, in.Archived, checks, completed, len(ids), now.UnixMilli(), in.Revision)
	if err != nil {
		return result, err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return result, ErrNoteConflict
	}
	// Only change file rows whose membership changed, not their blobs on each keystroke.
	if _, err := tx.ExecContext(ctx, `UPDATE note_files SET expires_at=? WHERE note_id=? AND user_id=? AND expires_at IS NULL
		AND id NOT IN (SELECT json_extract(value,'$.file_id') FROM json_each(?) WHERE json_extract(value,'$.kind')='file')`,
		now.Add(noteFileGrace).Unix(), id, user, string(raw)); err != nil {
		return result, err
	}
	for fileID := range ids {
		if _, err := tx.ExecContext(ctx, `UPDATE note_files SET note_id=?,expires_at=NULL WHERE id=? AND user_id=? AND expires_at IS NOT NULL`, id, fileID, user); err != nil {
			return result, err
		}
	}
	result, err = scanSummary(tx.QueryRowContext(ctx, `SELECT `+noteSummaryColumns+` FROM notes WHERE user_id=? AND id=?`, user, id))
	if err != nil {
		return result, err
	}
	return result, tx.Commit()
}

func (s *Store) DeleteNote(ctx context.Context, user int64, id string, revision int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM notes WHERE user_id=? AND id=? AND revision=?`, user, id, revision)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return ErrNoteConflict
	}
	return nil
}

func (s *Store) StageNoteFile(ctx context.Context, user int64, name, mediaType string, data []byte) (NoteFile, error) {
	var f NoteFile
	if len(data) == 0 || len(data) > MaxNoteFileBytes || name == "" || len(name) > 512 {
		return f, ErrInvalidNote
	}
	id, err := s.stageAttachment(ctx, user, name, mediaType, data, false)
	return NoteFile{ID: id, Name: name, MediaType: mediaType, Size: int64(len(data))}, err
}

func (s *Store) CleanNoteFiles(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM note_files WHERE attachment_id IS NULL AND expires_at<=?`, time.Now().Unix())
	return err
}

func (s *Store) ReadNoteFile(ctx context.Context, user, id int64) (NoteFile, []byte, error) {
	var f NoteFile
	var data []byte
	var key string
	err := s.db.QueryRowContext(ctx, `SELECT f.id,f.name,f.media_type,f.data,coalesce(o.key,''),coalesce(o.size,length(f.data))
        FROM note_files f LEFT JOIN attachments a ON a.id=f.attachment_id
        LEFT JOIN attachment_objects o ON o.key=a.object_key AND o.owner_id=f.user_id
        WHERE f.id=? AND f.user_id=? AND (f.expires_at IS NULL OR f.expires_at>?) AND (f.attachment_id IS NULL OR o.key IS NOT NULL)`,
		id, user, time.Now().Unix()).Scan(&f.ID, &f.Name, &f.MediaType, &data, &key, &f.Size)
	if errors.Is(err, sql.ErrNoRows) {
		return f, nil, ErrNotFound
	}
	if err != nil {
		return f, nil, fmt.Errorf("read note file: %w", err)
	}
	if key != "" {
		data, err = s.readObject(key, f.Size)
	}
	return f, data, err
}
