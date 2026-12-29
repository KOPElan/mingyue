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
