package store

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSearchRecordsRankingAndLimits(t *testing.T) {
	st, owner := attachmentFixture(t)
	ctx := t.Context()
	const term = "搜索A"
	for i := 1; i <= 7; i++ {
		title := fmt.Sprintf("Item %d", i)
		if i == 1 || i == 3 {
			title += term
		}
		if _, err := st.SaveNote(ctx, owner, strconv.Itoa(i), NoteInput{
			Title: title, Blocks: []NoteBlock{{Kind: "text", Text: term}},
		}); err != nil {
			t.Fatal(err)
		}
		project, err := st.CreateAgentProject(ctx, AgentProjectInput{
			Name: title, WorkDir: fmt.Sprintf("/test/project-%d", i), Description: term,
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := st.CreateAgentTask(ctx, AgentTaskInput{ProjectID: project.ID, Title: title, Body: term}); err != nil {
			t.Fatal(err)
		}
	}
	// Invert ID order to verify ranking does not rely on creation time or ID.
	for _, table := range []string{"notes", "agent_projects", "agent_tasks"} {
		if _, err := st.db.ExecContext(ctx, "UPDATE "+table+" SET updated_at=10-id"); err != nil {
			t.Fatal(err)
		}
	}
	items, err := st.SearchRecords(ctx, owner, " 搜索a ", true)
	if err != nil || len(items) != 15 {
		t.Fatalf("expected five results per source, got %d: %v", len(items), err)
	}
	for i, kind := range []SearchKind{SearchNote, SearchAgentProject, SearchAgentTask} {
		for j, id := range []string{"1", "3", "2", "4", "5"} {
			if got := items[5*i+j]; got.Kind != kind || got.ID != id {
				t.Errorf("%s item %d: got %+v, want ID %s", kind, j, got, id)
			}
		}
	}
}

func TestSearchRecordsPrivateNotesAndLiteralSnippets(t *testing.T) {
	st, owner := attachmentFixture(t)
	ctx := t.Context()
	file, err := st.StageNoteFile(ctx, owner, "PRIVATE.pdf", "application/pdf", []byte("binary"))
	if err != nil {
		t.Fatal(err)
	}
	const term = "100%_月'亮"
	if _, err := st.SaveNote(ctx, owner, "archived", NoteInput{
		Archived: true,
		Blocks: []NoteBlock{
			{Kind: "text", Text: strings.Repeat("🌙", 256)},
			{Kind: "file", FileID: file.ID},
			{Kind: "check", Text: term + "\n\t" + strings.Repeat("完成", 120)},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SaveNote(ctx, owner, "wildcard", NoteInput{
		Title: "100x月'亮", Blocks: []NoteBlock{{Kind: "text"}},
	}); err != nil {
		t.Fatal(err)
	}
	items, err := st.SearchRecords(ctx, owner, term, false)
	if err != nil || len(items) != 1 || items[0].ID != "archived" || !items[0].Archived {
		t.Fatalf("expected one archived checklist match: %+v, %v", items, err)
	}
	snippet := items[0].Snippet
	if !strings.Contains(snippet, term+" 完成") || strings.Contains(snippet, "PRIVATE") ||
		!utf8.ValidString(snippet) || utf8.RuneCountInString(snippet) > 112 {
		t.Fatalf("unexpected snippet: %q", snippet)
	}
	for _, q := range []string{"PRIVATE.pdf", "binary", "' OR 1=1 --"} {
		if got, err := st.SearchRecords(ctx, owner, q, true); err != nil || len(got) != 0 {
			t.Fatalf("unexpected matches for %q: %+v, %v", q, got, err)
		}
	}
	if got, err := st.SearchRecords(ctx, owner+1, term, true); err != nil || len(got) != 0 {
		t.Fatalf("other account could discover private note: %+v, %v", got, err)
	}
}

func TestSearchRecordsOmitsServerReferences(t *testing.T) {
	st, owner := attachmentFixture(t)
	_, err := st.SaveNote(t.Context(), owner, "note", NoteInput{
		Title: "Release",
		Blocks: []NoteBlock{
			{Kind: "reference", Reference: &FileReference{Path: "/private/plan.txt", Name: "plan.txt"}},
			{Kind: "check", Text: "Review changes"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"release", "changes"} {
		found, err := st.SearchRecords(t.Context(), owner, q, false)
		if err != nil || len(found) != 1 || found[0].Snippet != "Review changes" {
			t.Fatalf("expected only checklist text in snippet for %q: %+v, %v", q, found, err)
		}
	}
	for _, q := range []string{"plan.txt", "private"} {
		found, err := st.SearchRecords(t.Context(), owner, q, false)
		if err != nil || len(found) != 0 {
			t.Fatalf("found file metadata for %q: %+v, %v", q, found, err)
		}
	}
}

func TestSearchRecordsCancellationAndErrors(t *testing.T) {
	st, owner := attachmentFixture(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if items, err := st.SearchRecords(ctx, owner, "query", true); !errors.Is(err, context.Canceled) || items != nil {
		t.Fatalf("search ignored cancellation: %+v, %v", items, err)
	}
	// A disabled module must not run its queries, and a failed source must
	// never return partial results as if the search had succeeded.
	if _, err := st.db.ExecContext(t.Context(), "DROP TABLE agent_tasks"); err != nil {
		t.Fatal(err)
	}
	if items, err := st.SearchRecords(t.Context(), owner, "query", false); err != nil || items == nil {
		t.Fatalf("disabled module was queried: %+v, %v", items, err)
	}
	if items, err := st.SearchRecords(t.Context(), owner, "query", true); err == nil || items != nil {
		t.Fatalf("search failure not propagated: %+v, %v", items, err)
	}
}
