package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func attachmentFixture(t *testing.T) (*Store, int64) {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "mingyue.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	u, err := s.InitializeSetup(context.Background(), SetupParams{Username: "tester", Password: "SafeExample321!"})
	if err != nil {
		t.Fatal(err)
	}
	return s, u.ID
}

func countRows(t *testing.T, s *Store, table string) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAttachmentReuseAndExpiry(t *testing.T) {
	s, u := attachmentFixture(t)
	ctx := context.Background()
	start := time.Now()
	data := []byte("one original")
	nf, err := s.StageNoteFile(ctx, u, "one.txt", "text/plain", data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.SaveNote(ctx, u, "primary", NoteInput{Blocks: []NoteBlock{{Kind: "file", FileID: nf.ID}}}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.StageAgentFile(ctx, u, "two.txt", "text/plain", data); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if countRows(t, s, "attachment_objects") != 1 || countRows(t, s, "attachment_refs") != 6 {
		t.Fatal("duplicate physical storage or missing references")
	}
	if _, err = s.StageAgentFile(ctx, u+1, "two.txt", "text/plain", data); err != nil {
		t.Fatal(err)
	}
	if countRows(t, s, "attachment_objects") != 2 {
		t.Fatal("unexpected cross-account dedup")
	}
	if r, err := s.CleanAttachments(ctx, start.Add(23*time.Hour)); err != nil || r.Expired != 0 {
		t.Fatal(r, err)
	}
	if r, err := s.CleanAttachments(ctx, start.Add(25*time.Hour)); err != nil || r.Expired != 6 || r.Removed != 1 {
		t.Fatal(r, err)
	}
	if _, b, err := s.ReadNoteFile(ctx, u, nf.ID); err != nil || string(b) != string(data) {
		t.Fatal(string(b), err)
	}
	if err = s.DeleteNote(ctx, u, "primary", 1); err != nil {
		t.Fatal(err)
	}
	if r, err := s.CleanAttachments(ctx, start.Add(23*time.Hour)); err != nil || r.Removed != 0 {
		t.Fatal(r, err)
	}
	// Reusing the object before its deadline protects the new reference.
	second, err := s.StageNoteFile(ctx, u, "three.txt", "text/plain", data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.SaveNote(ctx, u, "next", NoteInput{Blocks: []NoteBlock{{Kind: "file", FileID: second.ID}}}); err != nil {
		t.Fatal(err)
	}
	if r, err := s.CleanAttachments(ctx, start.Add(25*time.Hour)); err != nil || r.Removed != 0 {
		t.Fatal(r, err)
	}
	if err = s.DeleteNote(ctx, u, "next", 1); err != nil {
		t.Fatal(err)
	}
	if r, err := s.CleanAttachments(ctx, start.Add(25*time.Hour)); err != nil || r.Removed != 1 || r.Bytes != int64(len(data)) {
		t.Fatal(r, err)
	}
	if r, err := s.CleanAttachments(ctx, start.Add(25*time.Hour)); err != nil || r.Removed != 0 {
		t.Fatal(r, err)
	}
}

func TestAttachmentCleanupRetry(t *testing.T) {
	s, u := attachmentFixture(t)
	ctx := context.Background()
	if _, err := s.StageNoteFile(ctx, u, "image", "text/plain", []byte("img")); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(s.objectDir, "*", "*"))
	if err != nil || len(files) != 1 {
		t.Fatal(err, files)
	}
	if _, err = objectPath("../outside"); !errors.Is(err, ErrAttachmentUnavailable) {
		t.Fatal(err)
	}
	if err = os.Rename(files[0], files[0]+".original"); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(files[0], 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(files[0], "keep"), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	at := time.Now().Add(25 * time.Hour)
	if r, err := s.CleanAttachments(ctx, at); err == nil || r.Removed != 0 || countRows(t, s, "attachment_objects") != 1 {
		t.Fatal(r, err)
	}
	if err = os.Rename(files[0], files[0]+".untouched"); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(files[0]+".original", files[0]); err != nil {
		t.Fatal(err)
	}
	if r, err := s.CleanAttachments(ctx, at); err != nil || r.Removed != 1 || countRows(t, s, "attachment_objects") != 0 {
		t.Fatal(r, err)
	}
}

func TestAttachmentNoteHandoff(t *testing.T) {
	s, u := attachmentFixture(t)
	ctx := context.Background()
	nf, err := s.StageNoteFile(ctx, u, "plan.md", "text/plain", []byte("abc"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.SaveNote(ctx, u, "n", NoteInput{Blocks: []NoteBlock{{Kind: "file", FileID: nf.ID}}}); err != nil {
		t.Fatal(err)
	}
	p, err := s.CreateAgentProject(ctx, AgentProjectInput{Name: "notes", WorkDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	makeTask := func(user int64, id int64) (*AgentTask, error) {
		return s.CreateAgentTask(ctx, AgentTaskInput{ProjectID: p.ID, Title: "task", Files: &AttachmentSelection{OwnerID: user, Refs: []AttachmentRef{{"note", id}}}})
	}
	if _, err = makeTask(u+1, nf.ID); err == nil || countRows(t, s, "agent_tasks") != 0 {
		t.Fatal("unowned note attached")
	}
	a, err := makeTask(u, nf.ID)
	if err != nil {
		t.Fatal(err)
	}
	b, err := makeTask(u, nf.ID)
	if err != nil {
		t.Fatal(err)
	}
	if countRows(t, s, "attachment_objects") != 1 || countRows(t, s, "attachment_refs") != 3 {
		t.Fatal("expected 1 object with 3 references")
	}
	if err = s.DeleteNote(ctx, u, "n", 1); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteAgentTask(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CleanAttachments(ctx, time.Now().Add(48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	files, err := s.ListAgentAttachmentsByTask(ctx, a.ID)
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
	_, f, err := s.OpenAgentDownload(ctx, files[0].ID, u)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	if countRows(t, s, "attachment_refs") != 1 {
		t.Fatal("wrong reference count after deletion")
	}
	uploaded, err := s.StageAgentFile(ctx, u, "other.txt", "text/plain", []byte("abc"))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.OpenAgentDownload(ctx, uploaded.ID, u+1); err == nil {
		t.Fatal("private staged upload accessible to another user")
	}
	comment := AgentTaskEntryInput{TaskID: a.ID, Kind: AgentEntryKindUserComment, Author: "user", Files: &AttachmentSelection{OwnerID: u + 1, Uploads: []int64{uploaded.ID}}}
	if _, err = s.CreateAgentTaskEntry(ctx, comment); err == nil || countRows(t, s, "agent_task_entries") != 0 {
		t.Fatal("unowned upload bound or partial comment created")
	}
	comment.Files.OwnerID = u
	if _, err = s.CreateAgentTaskEntry(ctx, comment); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteAgentProject(ctx, p.ID); err != nil {
		t.Fatal(err)
	}
	if countRows(t, s, "attachment_refs") != 0 {
		t.Fatal("project deletion left dangling refs")
	}
	if r, err := s.CleanAttachments(ctx, time.Now().Add(25*time.Hour)); err != nil || r.Removed != 1 {
		t.Fatal(r, err)
	}
}

func TestAttachmentLegacyRollback(t *testing.T) {
	s, u := attachmentFixture(t)
	ctx := context.Background()
	result, err := s.db.Exec(`INSERT INTO note_files(user_id,name,media_type,data,expires_at) VALUES(?,'prior.txt','text/plain',?,?)`, u, []byte("old data"), time.Now().Add(time.Hour).Unix())
	if err != nil {
		t.Fatal(err)
	}
	id, _ := result.LastInsertId()
	p, err := s.CreateAgentProject(ctx, AgentProjectInput{Name: "legacy", WorkDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	input := AgentTaskInput{ProjectID: p.ID, Title: "prior", Files: &AttachmentSelection{OwnerID: u, Refs: []AttachmentRef{{"note", id}, {"note", 99999}}}}
	if _, err = s.CreateAgentTask(ctx, input); err == nil {
		t.Fatal("expected rejection")
	}
	if countRows(t, s, "attachment_objects") != 0 || countRows(t, s, "agent_tasks") != 0 {
		t.Fatal("partial commit")
	}
	if files, _ := filepath.Glob(filepath.Join(s.objectDir, "*", "*")); len(files) != 0 {
		t.Fatal(files)
	}
	input.Files.Refs = input.Files.Refs[:1]
	if _, err = s.CreateAgentTask(ctx, input); err != nil {
		t.Fatal(err)
	}
	if _, b, err := s.ReadNoteFile(ctx, u, id); err != nil || string(b) != "old data" {
		t.Fatal(err, string(b))
	}
	var old string
	if err = s.db.QueryRow("SELECT data FROM note_files WHERE id=?", id).Scan(&old); err != nil || old != "old data" {
		t.Fatal(err, old)
	}
}

func TestAttachmentCleanupBoundedBacklog(t *testing.T) {
	s, owner := attachmentFixture(t)
	ctx := t.Context()
	seed, err := s.StageAgentFile(ctx, owner, "same.txt", "text/plain", []byte("shared"))
	if err != nil {
		t.Fatal(err)
	}
	// One more than the old hourly limit over a full day. The last reference
	// must protect the shared bytes until a later invocation claims it.
	const capacity = 24 * 128
	if _, err = s.db.ExecContext(ctx, `WITH RECURSIVE copies(n) AS (
			VALUES(1) UNION ALL SELECT n+1 FROM copies WHERE n<?
		) INSERT INTO agent_attachments(filename,storage_path,created_at,attachment_id,expires_at)
		SELECT filename,storage_path,created_at,attachment_id,expires_at
		FROM copies CROSS JOIN agent_attachments WHERE id=?`, capacity, seed.ID); err != nil {
		t.Fatal(err)
	}
	at := time.Now().Add(25 * time.Hour)
	if result, err := s.CleanAttachments(ctx, at); err != nil || result.Expired != capacity || result.Removed != 0 ||
		countRows(t, s, "agent_attachments") != 1 || countRows(t, s, "attachment_objects") != 1 {
		t.Fatalf("daily cleanup budget: %+v, %v", result, err)
	}
	if result, err := s.CleanAttachments(ctx, at); err != nil || result.Expired != 1 || result.Removed != 1 || result.Bytes != 6 {
		t.Fatalf("remaining references: %+v, %v", result, err)
	}
}
