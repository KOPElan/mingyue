package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAgentReferenceLifecycle(t *testing.T) {
	s, owner := attachmentFixture(t)
	ctx := t.Context()
	dir := t.TempDir()
	path := filepath.Join(dir, "live.txt")
	if err := os.WriteFile(path, []byte("body"), 0600); err != nil {
		t.Fatal(err)
	}
	project, err := s.CreateAgentProject(ctx, AgentProjectInput{Name: "agent", WorkDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	files := &AttachmentSelection{OwnerID: owner, ServerFiles: []AgentFileReference{{
		FileReference: FileReference{Path: path, Name: "live.txt", Size: 4}, MimeType: "text/plain",
	}}}
	task, err := s.CreateAgentTask(ctx, AgentTaskInput{ProjectID: project.ID, Title: "draft", Files: files})
	if err != nil {
		t.Fatal(err)
	}
	entry, err := s.CreateAgentTaskEntry(ctx, AgentTaskEntryInput{
		TaskID: task.ID, Author: "user", Kind: AgentEntryKindUserComment, Files: files,
	})
	if err != nil {
		t.Fatal(err)
	}
	if countRows(t, s, "attachment_objects") != 0 || countRows(t, s, "attachments") != 0 || countRows(t, s, "agent_attachments") != 2 {
		t.Fatal("references should not create snapshots or collapse distinct timeline floors")
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM agent_task_entries WHERE id=?`, entry.ID); err != nil {
		t.Fatal(err)
	}
	atts, err := s.ListAgentAttachmentsByTask(ctx, task.ID)
	if err != nil || len(atts) != 1 || atts[0].EntryID != 0 {
		t.Fatal("removing one floor must only release its own reference", err)
	}
	for _, status := range []string{AgentTaskStatusQueued, AgentTaskStatusRunning, AgentTaskStatusWaitingApproval} {
		if _, err := s.db.ExecContext(ctx, `UPDATE agent_tasks SET status=? WHERE id=?`, status, task.ID); err != nil {
			t.Fatal(err)
		}
		if err := s.RemoveAgentReference(ctx, task.ID, atts[0].ID); !errors.Is(err, ErrAgentReferenceBusy) {
			t.Fatalf("task %s must hold its reference: %v", status, err)
		}
	}
	if err := s.DeleteAgentProject(ctx, project.ID); err != nil || countRows(t, s, "agent_attachments") != 0 {
		t.Fatal("project deletion left dangling references", err)
	}
	if out, err := s.CleanAttachments(ctx, time.Now().Add(2*AttachmentGrace)); err != nil || out != (CleanupResult{}) {
		t.Fatal("cleanup claimed a referenced file", err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "body" {
		t.Fatal("original changed", err)
	}
}
