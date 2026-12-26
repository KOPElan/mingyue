package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestAgentProjectsTasksEntriesSessions(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "agents.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	ctx := context.Background()

	// 1. Settings round-trip
	cfg, err := st.GetAgentSettings(ctx)
	if err != nil {
		t.Fatalf("get default settings: %v", err)
	}
	if cfg.DefaultApprovalMode != AgentApprovalModeApproval {
		t.Fatalf("unexpected default approval mode: %q", cfg.DefaultApprovalMode)
	}
	saved, err := st.SaveAgentSettings(ctx, AgentSettings{
		CodexBin:            "/usr/local/bin/codex",
		ExtraPaths:          []string{"/home/user/.nvm/versions/node/v22/bin", "/home/user/.nvm/versions/node/v22/bin"},
		DefaultApprovalMode: AgentApprovalModeUnattended,
	})
	if err != nil {
		t.Fatalf("save settings: %v", err)
	}
	if len(saved.ExtraPaths) != 1 || saved.CodexBin != "/usr/local/bin/codex" {
		t.Fatalf("unexpected saved settings: %+v", saved)
	}

	// 2. Project CRUD + duplicate work_dir rejection
	proj, err := st.CreateAgentProject(ctx, AgentProjectInput{
		Name:        "MingYue",
		Description: "Private Linux portal",
		WorkDir:     "/srv/projects/mingyue",
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	if proj.DefaultAgent != "codex" || proj.DefaultApprovalMode != AgentApprovalModeApproval {
		t.Fatalf("unexpected project defaults: %+v", proj)
	}
	if _, err := st.CreateAgentProject(ctx, AgentProjectInput{
		Name:    "Duplicate",
		WorkDir: "/srv/projects/mingyue",
	}); err == nil {
		t.Fatalf("expected error on duplicate work_dir")
	}

	// 3. Task creation with project-scoped seq_no
	t1, err := st.CreateAgentTask(ctx, AgentTaskInput{
		ProjectID: proj.ID,
		Title:     "Add Codex adapter",
		Body:      "Implement codex app-server JSON-RPC client",
	})
	if err != nil {
		t.Fatalf("create task 1: %v", err)
	}
	t2, err := st.CreateAgentTask(ctx, AgentTaskInput{
		ProjectID:    proj.ID,
		Title:        "Fix dark mode contrast",
		Body:         "Check diff viewer colors",
		ApprovalMode: AgentApprovalModeUnattended,
	})
	if err != nil {
		t.Fatalf("create task 2: %v", err)
	}
	if t1.SeqNo != 1 || t2.SeqNo != 2 {
		t.Fatalf("expected seq_no 1 and 2, got %d and %d", t1.SeqNo, t2.SeqNo)
	}
	if t2.ApprovalMode != AgentApprovalModeUnattended {
		t.Fatalf("expected unattended override, got %q", t2.ApprovalMode)
	}

	// 4. Entries & multi-agent sessions
	e1, err := st.CreateAgentTaskEntry(ctx, AgentTaskEntryInput{
		TaskID:         t1.ID,
		Kind:           AgentEntryKindAgentReply,
		Author:         "codex",
		MentionedAgent: "codex",
		RunStatus:      AgentRunStatusRunning,
		LogPath:        "/tmp/run1.jsonl",
	})
	if err != nil {
		t.Fatalf("create entry: %v", err)
	}
	if _, err := st.UpdateAgentTaskStatus(ctx, t1.ID, AgentTaskStatusRunning, "codex", ""); err != nil {
		t.Fatalf("update status running: %v", err)
	}

	sess, err := st.UpsertAgentTaskSession(ctx, t1.ID, "codex", "thread_123", e1.ID)
	if err != nil {
		t.Fatalf("upsert session: %v", err)
	}
	if sess.ExternalSessionID != "thread_123" || sess.LastSyncedEntryID != e1.ID {
		t.Fatalf("unexpected session: %+v", sess)
	}

	// Summary check before recovery
	sum, err := st.GetAgentSummary(ctx)
	if err != nil {
		t.Fatalf("get summary: %v", err)
	}
	if sum.ProjectCount != 1 || sum.RunningCount != 1 || sum.OpenCount != 1 {
		t.Fatalf("unexpected summary: %+v", sum)
	}

	// 5. Restart recovery reconciles orphaned running tasks/entries
	recovered, err := st.RecoverInterruptedAgentRuns(ctx)
	if err != nil {
		t.Fatalf("recover interrupted: %v", err)
	}
	if recovered != 1 {
		t.Fatalf("expected 1 recovered entry, got %d", recovered)
	}
	e1After, err := st.GetAgentTaskEntry(ctx, e1.ID)
	if err != nil {
		t.Fatalf("reload entry: %v", err)
	}
	if e1After.RunStatus != AgentRunStatusInterrupted {
		t.Fatalf("expected interrupted entry status, got %q", e1After.RunStatus)
	}
	t1After, err := st.GetAgentTask(ctx, t1.ID)
	if err != nil {
		t.Fatalf("reload task: %v", err)
	}
	if t1After.Status != AgentTaskStatusOpen {
		t.Fatalf("expected recovered task status open, got %q", t1After.Status)
	}

	// 6. Close & Reopen task
	closed, err := st.UpdateAgentTaskStatus(ctx, t1.ID, AgentTaskStatusClosed, "", "")
	if err != nil {
		t.Fatalf("close task: %v", err)
	}
	if closed.ClosedAt == "" || closed.Status != AgentTaskStatusClosed {
		t.Fatalf("expected closed_at set, got %+v", closed)
	}
	reopened, err := st.UpdateAgentTaskStatus(ctx, t1.ID, AgentTaskStatusOpen, "", "")
	if err != nil {
		t.Fatalf("reopen task: %v", err)
	}
	if reopened.ClosedAt != "" {
		t.Fatalf("expected closed_at cleared on reopen, got %q", reopened.ClosedAt)
	}

	// 7. Portal protection & widget normalization
	if !IsSystemAppURL("/apps/agents") {
		t.Fatalf("expected /apps/agents to be protected system app URL")
	}
	widgets := normalizePortalWidgets([]PortalWidget{{ID: "w-agents", Type: "agents_mini", Span: 1}})
	if len(widgets) != 1 || widgets[0].Type != "agents_mini" {
		t.Fatalf("expected agents_mini widget accepted, got %+v", widgets)
	}

	// 8. Draft task has empty ActiveAgent and can be edited
	if t1.ActiveAgent != "" {
		t.Fatalf("expected draft task active_agent empty, got %q", t1.ActiveAgent)
	}
	edited, err := st.UpdateAgentTask(ctx, t1.ID, "Updated Title", "Expanded requirements", AgentApprovalModeUnattended)
	if err != nil || edited.Title != "Updated Title" || edited.Body != "Expanded requirements" {
		t.Fatalf("update task failed: %+v err=%v", edited, err)
	}

	// 9. Default & custom Agent Profiles
	profiles, err := st.ListAgentProfiles(ctx)
	if err != nil || len(profiles) != 3 {
		t.Fatalf("expected 3 seeded default profiles, got %+v err=%v", profiles, err)
	}
	wantDefaults := map[string]bool{"codex": false, "antigravity": false, "copilot": false}
	for _, p := range profiles {
		if !p.IsDefault {
			t.Fatalf("expected seeded profile %q to be default", p.Slug)
		}
		if _, ok := wantDefaults[p.Slug]; ok {
			wantDefaults[p.Slug] = true
		}
	}
	for slug, seen := range wantDefaults {
		if !seen {
			t.Fatalf("missing seeded default profile %q in %+v", slug, profiles)
		}
	}
	if err := st.DeleteAgentProfile(ctx, profiles[0].ID); err == nil {
		t.Fatalf("expected error deleting default profile")
	}

	// Verify AntigravityBin and CopilotBin persistence in AgentSettings
	savedCfg, err := st.SaveAgentSettings(ctx, AgentSettings{
		CodexBin:            "  /usr/local/bin/codex  ",
		AntigravityBin:      "  /usr/local/bin/agy  ",
		CopilotBin:          "  /usr/local/bin/copilot  ",
		DefaultApprovalMode: AgentApprovalModeApproval,
	})
	if err != nil {
		t.Fatalf("save agent settings failed: %v", err)
	}
	if savedCfg.CodexBin != "/usr/local/bin/codex" || savedCfg.AntigravityBin != "/usr/local/bin/agy" || savedCfg.CopilotBin != "/usr/local/bin/copilot" {
		t.Fatalf("expected trimmed CLI bin paths, got %+v", savedCfg)
	}
	loadedCfg, err := st.GetAgentSettings(ctx)
	if err != nil || loadedCfg.AntigravityBin != "/usr/local/bin/agy" || loadedCfg.CopilotBin != "/usr/local/bin/copilot" {
		t.Fatalf("expected persisted CLI bin paths, got %+v err=%v", loadedCfg, err)
	}
	arch, err := st.CreateAgentProfile(ctx, AgentProfileInput{
		Slug:            "codex-arch",
		Name:            "架构评审",
		CLIType:         "codex",
		Model:           "gpt-5.4",
		ReasoningEffort: "high",
		SystemPrompt:    "Focus on architecture",
	})
	if err != nil || arch.Slug != "codex-arch" || arch.ReasoningEffort != "high" {
		t.Fatalf("create custom profile failed: %+v err=%v", arch, err)
	}

	// 10. Attachments creation and task binding
	att, err := st.CreateAgentAttachment(ctx, AgentAttachment{
		Filename:    "bug.png",
		MimeType:    "image/png",
		SizeBytes:   1234,
		StoragePath: "/tmp/bug.png",
		IsImage:     true,
	})
	if err != nil || att.ID == 0 || !att.IsImage {
		t.Fatalf("create attachment failed: %+v err=%v", att, err)
	}
	if err := st.BindAgentAttachments(ctx, []int64{att.ID}, t1.ID, 0); err != nil {
		t.Fatalf("bind attachment failed: %v", err)
	}
	list, err := st.ListAgentAttachmentsByTask(ctx, t1.ID)
	if err != nil || len(list) != 1 || list[0].Filename != "bug.png" {
		t.Fatalf("list task attachments failed: %+v err=%v", list, err)
	}

	// 11. Archive & unarchive project
	archivedProj, err := st.SetAgentProjectArchived(ctx, proj.ID, true)
	if err != nil || !archivedProj.Archived {
		t.Fatalf("archive project failed: %+v err=%v", archivedProj, err)
	}
	restoredProj, err := st.SetAgentProjectArchived(ctx, proj.ID, false)
	if err != nil || restoredProj.Archived {
		t.Fatalf("unarchive project failed: %+v err=%v", restoredProj, err)
	}
}

func TestAgentLateApprovalCannotReopenReply(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	project, err := st.CreateAgentProject(ctx, AgentProjectInput{Name: "approval", WorkDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	task, err := st.CreateAgentTask(ctx, AgentTaskInput{ProjectID: project.ID, Title: "test"})
	if err != nil {
		t.Fatal(err)
	}
	e, err := st.CreateAgentTaskEntry(ctx, AgentTaskEntryInput{TaskID: task.ID, Kind: AgentEntryKindAgentReply, Author: "copilot", RunStatus: AgentRunStatusRunning, Content: "partial"})
	if err != nil {
		t.Fatal(err)
	}
	change := func(status string) error { return st.TransitionAgentRun(ctx, task.ID, e.ID, status, "", "") }
	for _, state := range []string{AgentRunStatusWaitingApproval, AgentRunStatusRunning, AgentRunStatusWaitingApproval} {
		if err := change(state); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := st.GetAgentTaskEntry(ctx, e.ID); err != nil || got.Content != "partial" {
		t.Fatalf("partial reply lost: %+v %v", got, err)
	}
	finished := make(chan struct{})
	late := make(chan error, 1)
	go func() { <-finished; late <- change(AgentRunStatusRunning) }()
	err = st.TransitionAgentRun(ctx, task.ID, e.ID, AgentRunStatusCompleted, "answer", `{"ok":true}`)
	close(finished)
	if <-late == nil || err != nil {
		t.Fatalf("late transition accepted or finish failed: %v", err)
	}
	got, err := st.GetAgentTaskEntry(ctx, e.ID)
	if err != nil || got.Content != "answer" || got.RunStatus != AgentRunStatusCompleted || got.SummaryJSON != `{"ok":true}` {
		t.Fatalf("lost reply: %+v %v", got, err)
	}
	now, err := st.GetAgentTask(ctx, task.ID)
	if err != nil || now.Status != AgentTaskStatusInReview {
		t.Fatalf("incorrect task: %+v %v", now, err)
	}
}
