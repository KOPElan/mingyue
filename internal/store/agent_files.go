package store

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"
)

// AttachmentRef is scoped to the source application. Raw IDs from different
// applications may collide. The client never supplies a user, path or object key.
type AttachmentRef struct {
	Source string `json:"source" enum:"note"`
	ID     int64  `json:"id" minimum:"1"`
}

// AgentFileReference describes a live server path at the time it was selected.
// The current file and media type are checked again for downloads and CLI runs.
type AgentFileReference struct {
	FileReference
	MimeType string
}

type AttachmentSelection struct {
	OwnerID     int64
	Uploads     []int64
	Refs        []AttachmentRef
	ServerFiles []AgentFileReference
}

func (w *attachmentWrites) bind(ctx context.Context, tx *sql.Tx, files *AttachmentSelection, taskID, entryID int64) error {
	if files == nil || (len(files.Uploads) == 0 && len(files.Refs) == 0 && len(files.ServerFiles) == 0) {
		return nil
	}
	if files.OwnerID <= 0 || len(files.Refs) > 64 || len(files.ServerFiles) > 64 {
		return ErrAttachmentUnavailable
	}
	seen := make(map[AttachmentRef]bool)
	for _, ref := range files.Refs {
		if seen[ref] || ref.Source != "note" || ref.ID <= 0 {
			return ErrAttachmentUnavailable
		}
		seen[ref] = true
		if err := w.bindNote(ctx, tx, files.OwnerID, ref.ID, taskID, entryID); err != nil {
			return err
		}
	}
	for _, id := range files.Uploads {
		ref := AttachmentRef{"upload", id}
		if id <= 0 || seen[ref] {
			return ErrAttachmentUnavailable
		}
		seen[ref] = true
		var key string
		var size int64
		err := tx.QueryRowContext(ctx, `SELECT o.key,o.size FROM agent_attachments r
          JOIN attachments a ON r.attachment_id=a.id JOIN attachment_objects o ON a.object_key=o.key
          WHERE r.id=? AND o.owner_id=? AND
          ((r.task_id=0 AND r.expires_at>?) OR (r.task_id=? AND r.entry_id=?))`, id, files.OwnerID, time.Now().Unix(), taskID, entryID).Scan(&key, &size)
		if err != nil {
			return ErrAttachmentUnavailable
		}
		f, err := w.store.openObject(key, size)
		if err != nil {
			return ErrAttachmentUnavailable
		}
		f.Close()
		if _, err = tx.ExecContext(ctx, `UPDATE agent_attachments SET task_id=?,entry_id=?,expires_at=NULL WHERE id=?`, taskID, entryID, id); err != nil {
			return err
		}
	}
	// Server references never own a file, legacy storage path, or managed object.
	// Reattaching a reference on the same floor is idempotent.
	for _, f := range files.ServerFiles {
		if !filepath.IsAbs(f.Path) || filepath.Clean(f.Path) != f.Path || f.Name != filepath.Base(f.Path) || f.Size < 1 || f.Size > MaxAgentFileBytes {
			return ErrAttachmentUnavailable
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO agent_attachments
			(task_id, entry_id, filename, mime_type, size_bytes, storage_path, is_image, created_at, reference_path)
			SELECT ?,?,?,?,?,'',?,?,? WHERE NOT EXISTS
			(SELECT 1 FROM agent_attachments WHERE task_id=? AND entry_id=? AND reference_path=?)`,
			taskID, entryID, f.Name, f.MimeType, f.Size, IsPreviewImage(f.MimeType), time.Now().UTC().Format(time.RFC3339), f.Path,
			taskID, entryID, f.Path)
		if err != nil {
			return err
		}
	}
	return nil
}

func (w *attachmentWrites) bindNote(ctx context.Context, tx *sql.Tx, owner, ref, task, entry int64) error {
	var name, media string
	var id int64
	err := tx.QueryRowContext(ctx, `SELECT name,media_type,coalesce(attachment_id,0) FROM note_files
        WHERE id=? AND user_id=? AND (expires_at IS NULL OR (note_id IS NULL AND expires_at>?))`, ref, owner, time.Now().Unix()).Scan(&name, &media, &id)
	if err != nil {
		return ErrAttachmentUnavailable
	}
	// Promote a pre-v1.3 SQLite BLOB only on explicit handoff. Keep the
	// original BLOB in place until bulk migration and restore are verified.
	if id == 0 {
		var b []byte
		if err = tx.QueryRowContext(ctx, `SELECT data FROM note_files WHERE id=? AND user_id=?`, ref, owner).Scan(&b); err != nil {
			return err
		}
		if id, err = w.put(ctx, tx, owner, name, media, b); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE note_files SET attachment_id=? WHERE id=? AND user_id=?`, id, ref, owner); err != nil {
			return err
		}
	}
	var key string
	var size int64
	err = tx.QueryRowContext(ctx, `SELECT o.key,o.size FROM attachments a JOIN attachment_objects o ON a.object_key=o.key WHERE a.id=? AND o.owner_id=?`, id, owner).Scan(&key, &size)
	if err != nil {
		return ErrAttachmentUnavailable
	}
	f, err := w.store.openObject(key, size)
	if err != nil {
		return ErrAttachmentUnavailable
	}
	f.Close()
	_, err = tx.ExecContext(ctx, `INSERT INTO agent_attachments(task_id,entry_id,filename,mime_type,size_bytes,storage_path,is_image,created_at,attachment_id)
        VALUES(?,?,?,?,?,'',?,?,?)`, task, entry, name, media, size, IsPreviewImage(media), time.Now().UTC().Format(time.RFC3339), id)
	return err
}

const agentAttachmentQuery = `SELECT r.id,r.task_id,r.entry_id,r.filename,r.mime_type,r.size_bytes,r.storage_path,r.is_image,r.created_at,
    COALESCE(o.key,''),r.reference_path
    FROM agent_attachments r LEFT JOIN attachments a ON a.id=r.attachment_id LEFT JOIN attachment_objects o ON o.key=a.object_key`

func scanAttachment(row interface{ Scan(...any) error }) (*AgentAttachment, error) {
	var a AgentAttachment
	err := row.Scan(&a.ID, &a.TaskID, &a.EntryID, &a.Filename, &a.MimeType, &a.SizeBytes, &a.StoragePath, &a.IsImage, &a.CreatedAt, &a.objectKey, &a.ReferencePath)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	a.IsReference = a.ReferencePath != ""
	a.URL = "/api/v1/agents/attachments/" + formatInt64(a.ID) + "/raw"
	return &a, nil
}

func (s *Store) GetAgentAttachment(ctx context.Context, id int64) (*AgentAttachment, error) {
	return scanAttachment(s.db.QueryRowContext(ctx, agentAttachmentQuery+` WHERE r.id=?`, id))
}

func (s *Store) ListAgentAttachmentsByTask(ctx context.Context, taskID int64) ([]AgentAttachment, error) {
	rows, err := s.db.QueryContext(ctx, agentAttachmentQuery+` WHERE r.task_id=? ORDER BY r.id`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AgentAttachment, 0)
	for rows.Next() {
		a, err := scanAttachment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

func (s *Store) openAgentFile(a AgentAttachment) (*os.File, error) {
	if a.IsReference {
		return nil, ErrNotFound
	}
	if a.objectKey != "" {
		return s.openObject(a.objectKey, a.SizeBytes)
	}
	// Existing v1.2 tasks still refer to their server-generated filesystem path.
	if a.StoragePath == "" || a.TaskID == 0 {
		return nil, ErrNotFound
	}
	return os.Open(a.StoragePath)
}

// Staged files are private. Bound attachments follow the existing shared
// Agent Hub task visibility, and require the linked task to still exist.
func (s *Store) OpenAgentDownload(ctx context.Context, id, owner int64) (*AgentAttachment, *os.File, error) {
	return s.OpenAgentDownloadWithReferences(ctx, id, owner, nil)
}

func (s *Store) OpenAgentDownloadWithReferences(ctx context.Context, id, owner int64, openRef func(context.Context, *AgentAttachment) (*os.File, error)) (*AgentAttachment, *os.File, error) {
	a, err := scanAttachment(s.db.QueryRowContext(ctx, agentAttachmentQuery+` WHERE r.id=? AND
        ((r.task_id=0 AND o.owner_id=? AND r.expires_at>?) OR EXISTS(SELECT 1 FROM agent_tasks WHERE id=r.task_id))`, id, owner, time.Now().Unix()))
	if err != nil || owner <= 0 {
		return nil, nil, ErrNotFound
	}
	var f *os.File
	if a.IsReference {
		if openRef == nil || a.TaskID <= 0 {
			return nil, nil, ErrNotFound
		}
		f, err = openRef(ctx, a)
	} else {
		f, err = s.openAgentFile(*a)
	}
	if err != nil {
		return nil, nil, ErrNotFound
	}
	return a, f, nil
}

// Copy only the authorized inputs of a run. A CLI running under the Web OS
// account could chmod even a 0400 file, so never pass it a shared original.
func (s *Store) CopyAgentInput(a AgentAttachment, dst io.Writer) error {
	f, err := s.openAgentFile(a)
	if err != nil {
		return err
	}
	defer f.Close()
	n, err := io.Copy(dst, io.LimitReader(f, MaxAgentFileBytes+1))
	if err != nil {
		return err
	}
	if n != a.SizeBytes || n > MaxAgentFileBytes {
		return ErrAttachmentUnavailable
	}
	return nil
}

var ErrAgentReferenceBusy = errors.New("请先取消排队或等待任务执行结束再移除引用")

// RemoveAgentReference releases only a live reference on the specified task.
// Serialize this with enqueue/start so a queued turn cannot lose its inputs.
func (s *Store) RemoveAgentReference(ctx context.Context, taskID, attachmentID int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	const match = `task_id=? AND id=? AND reference_path<>'' AND storage_path='' AND attachment_id IS NULL`
	res, err := tx.ExecContext(ctx, `DELETE FROM agent_attachments WHERE `+match+`
		AND EXISTS(SELECT 1 FROM agent_tasks WHERE id=? AND status NOT IN ('queued','running','waiting_approval'))
		AND NOT EXISTS(SELECT 1 FROM agent_dispatches WHERE task_id=?)`, taskID, attachmentID, taskID, taskID)
	if err != nil {
		return err
	}
	if count, err := res.RowsAffected(); err != nil {
		return err
	} else if count == 0 {
		var found bool
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM agent_attachments WHERE `+match+`)`, taskID, attachmentID).Scan(&found); err != nil {
			return err
		}
		if found {
			return ErrAgentReferenceBusy
		}
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `UPDATE agent_tasks SET updated_at=? WHERE id=?`, time.Now().UTC().Format(time.RFC3339), taskID); err != nil {
		return err
	}
	return tx.Commit()
}
