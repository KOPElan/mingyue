package store

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
)

func TestNotesLifecycle(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "notes.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Close() }()
	user, err := s.InitializeSetup(ctx, SetupParams{Username: "tester", Password: "SafeExample321!"})
	if err != nil {
		t.Fatal(err)
	}
	uid := user.ID
	file, err := s.StageNoteFile(ctx, uid, "计划.pdf", "application/pdf", []byte("paper"))
	if err != nil {
		t.Fatal(err)
	}
	n := NoteInput{Blocks: []NoteBlock{{Kind: "text", Text: "MoonBean"}, {Kind: "check", Text: "发布前", Checked: true}, {Kind: "file", FileID: file.ID}, {Kind: "check", Text: "确认"}}}
	first, err := s.SaveNote(ctx, uid, "a", n)
	if err != nil || first.Checks != 2 || first.Completed != 1 || first.Files != 1 || first.Revision != 1 {
		t.Fatalf("save %+v %v", first, err)
	}
	if retry, err := s.SaveNote(ctx, uid, "a", n); err != nil || retry != first {
		t.Fatalf("lost response retry %+v %v", retry, err)
	}
	for _, q := range []string{"moonbean", "发布", "计划.pdf"} {
		found, err := s.ListNotes(ctx, uid, false, q)
		if err != nil || len(found) != 1 || found[0] != first {
			t.Fatalf("search %q %+v %v", q, found, err)
		}
	}
	if _, err := s.SaveNote(ctx, uid, "b", n); !errors.Is(err, ErrInvalidNote) {
		t.Fatalf("reused file: %v", err)
	}
	if _, err := s.GetNote(ctx, uid+1, "a"); !errors.Is(err, ErrNotFound) {
		t.Fatal("other account read note", err)
	}
	if _, _, err := s.ReadNoteFile(ctx, uid+1, file.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("other account read file", err)
	}
	n.Title = "新标题"
	if _, err := s.SaveNote(ctx, uid, "a", n); !errors.Is(err, ErrNoteConflict) {
		t.Fatal("overwrote newer revision", err)
	}
	n.Revision = 1
	n.Pinned = true
	if _, err := s.SaveNote(ctx, uid, "a", n); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveNote(ctx, uid, "b", NoteInput{Blocks: []NoteBlock{{Kind: "text", Text: "Another"}}}); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListNotes(ctx, uid, false, "")
	if err != nil || len(list) != 2 || list[0].ID != "a" {
		t.Fatalf("pin order %v %v", list, err)
	}
	n.Revision = 2
	n.Archived = true
	if _, err := s.SaveNote(ctx, uid, "a", n); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	list, err = s.ListNotes(ctx, uid, true, "")
	if err != nil || len(list) != 1 || list[0].Title != n.Title {
		t.Fatal(list, err)
	}
	got, err := s.GetNote(ctx, uid, "a")
	if err != nil || len(got.Files) != 1 || got.Files[0] != file || got.Blocks[2].FileID != file.ID {
		t.Fatalf("reload %+v %v", got, err)
	}
	restored := got.NoteInput
	restored.Archived = false
	restored.Blocks = restored.Blocks[:2]
	rev, err := s.SaveNote(ctx, uid, "a", restored)
	if err != nil || rev.Files != 0 {
		t.Fatal("detach", err)
	}
	n.Revision = rev.Revision
	n.Archived = false
	rev, err = s.SaveNote(ctx, uid, "a", n)
	if err != nil || rev.Files != 1 {
		t.Fatal("undo detach", err)
	}
	if err := s.DeleteNote(ctx, uid, "a", rev.Revision-1); !errors.Is(err, ErrNoteConflict) {
		t.Fatal("stale delete", err)
	}
	if err := s.DeleteNote(ctx, uid, "a", rev.Revision); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.ReadNoteFile(ctx, uid, file.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("orphan", err)
	}
	if _, err := s.SaveNote(ctx, uid, "a", restored); !errors.Is(err, ErrNoteConflict) {
		t.Fatal("resurrected", err)
	}
}

func TestNotesInvalidBlocksAndStagedFiles(t *testing.T) {
	ctx := context.Background()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	user, err := s.InitializeSetup(ctx, SetupParams{Username: "tester", Password: "SafeExample321!"})
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range []NoteBlock{{Kind: "html"}, {Kind: "text", Checked: true}, {Kind: "check", FileID: 1}, {Kind: "file", FileID: 999}} {
		if _, err := s.SaveNote(ctx, user.ID, "a", NoteInput{Blocks: []NoteBlock{b}}); !errors.Is(err, ErrInvalidNote) {
			t.Fatal(b, err)
		}
	}
	f, err := s.StageNoteFile(ctx, user.ID, "draft", "text/plain", []byte("test"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("UPDATE note_files SET expires_at=1"); err != nil {
		t.Fatal(err)
	}
	if err := s.CleanNoteFiles(ctx); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.ReadNoteFile(ctx, user.ID, f.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}

func TestNotesReferenceBlocks(t *testing.T) {
	s, owner := attachmentFixture(t)
	ref := &FileReference{Path: "/server/plan.txt", Name: "plan.txt", Size: 12}
	b := NoteBlock{Kind: "reference", Reference: ref}
	for _, blocks := range [][]NoteBlock{
		{{Kind: "reference"}}, {{Kind: "check", Reference: ref}},
		{{Kind: "reference", Reference: ref, Text: "fake"}},
		{{Kind: "reference", Reference: ref, Checked: true}},
		{{Kind: "reference", Reference: ref, FileID: 1}},
		{b, b},
	} {
		if _, err := s.SaveNote(t.Context(), owner, "a", NoteInput{Blocks: blocks}); !errors.Is(err, ErrInvalidNote) {
			t.Fatalf("accepted invalid blocks %+v: %v", blocks, err)
		}
	}
	blocks := []NoteBlock{b}
	for i := range MaxNoteReferences {
		name := fmt.Sprint(i)
		blocks = append(blocks, NoteBlock{Kind: "reference", Reference: &FileReference{Path: "/" + name, Name: name}})
	}
	if _, err := s.SaveNote(t.Context(), owner, "a", NoteInput{Blocks: blocks}); !errors.Is(err, ErrInvalidNote) {
		t.Fatalf("too many references: %v", err)
	}
	row, err := s.SaveNote(t.Context(), owner, "a", NoteInput{Blocks: blocks[:MaxNoteReferences]})
	if err != nil || row.Files != 0 || row.Checks != 0 {
		t.Fatal(row, err)
	}
	if _, err := s.GetNote(t.Context(), owner+1, "a"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other user accessed a reference: %v", err)
	}
	for _, q := range []string{"plan.txt", "/server/"} {
		found, err := s.ListNotes(t.Context(), owner, false, q)
		if err != nil || (len(found) == 1) != (q == "plan.txt") {
			t.Fatalf("expected only filename searchable: %q %v %v", q, found, err)
		}
	}
}

func TestNotesShortcutUpgradeAndRestore(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "upgrade.db")
	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close() }()
	if _, err = db.InitializeSetup(ctx, SetupParams{Username: "tester", Password: "SafeExample321!"}); err != nil {
		t.Fatal(err)
	}
	check := func(home, dock bool) {
		t.Helper()
		apps, err := db.ListApps(ctx)
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		for _, app := range apps {
			if app.URL != "/apps/notes" {
				continue
			}
			found++
			if app.IsHome != home || app.IsDock != dock || !IsSystemAppURL(app.URL) {
				t.Fatalf("%+v", app)
			}
		}
		if found != 1 {
			t.Fatalf("got %d shortcuts", found)
		}
	}
	check(true, true)
	if _, err := db.db.Exec("DELETE FROM portal_apps WHERE url='/apps/notes'"); err != nil {
		t.Fatal(err)
	}
	old, err := db.ExportBackup(ctx)
	if err != nil {
		t.Fatal(err)
	}
	reopen := func() {
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		db, err = Open(path)
		if err != nil {
			t.Fatal(err)
		}
	}
	reopen()
	check(true, true)
	if _, err := db.db.Exec("UPDATE portal_apps SET is_home=0,is_dock=0 WHERE url='/apps/notes'"); err != nil {
		t.Fatal(err)
	}
	reopen()
	check(false, false)
	if err := db.RestoreBackup(ctx, old); err != nil {
		t.Fatal(err)
	}
	check(true, true)
}
