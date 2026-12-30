package store

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
)

type SearchKind string

const (
	SearchNote         SearchKind = "note"
	SearchAgentProject SearchKind = "agent_project"
	SearchAgentTask    SearchKind = "agent_task"
	searchPerKind                 = 5
)

var ErrInvalidSearchQuery = errors.New("invalid search query")

// SearchItem is a navigation target, never a serialized application record.
type SearchItem struct {
	Kind     SearchKind `json:"kind" enum:"note,agent_project,agent_task"`
	ID       string     `json:"id"`
	Title    string     `json:"title"`
	Snippet  string     `json:"snippet"`
	Archived bool       `json:"archived"`
	Project  string     `json:"project"`
}

// Each source projects only its searchable fields and navigation metadata.
// Agent Hub projects are shared across the instance, unlike owner-scoped notes.
type searchSource struct {
	kind           SearchKind
	requiresAgents bool
	records        string
}

var searchSources = [...]searchSource{
	{
		kind: SearchNote,
		// search_text includes uploaded filenames. Use it only as a prefilter
		// for notes with files, then match the visible text/checklist blocks.
		records: `SELECT id, title,
			CASE WHEN files=0 THEN search_text ELSE COALESCE((
				SELECT group_concat(json_extract(value,'$.text'), char(10))
				FROM json_each(blocks) WHERE json_extract(value,'$.kind') IN ('text','check')
			), '') END, archived, '', updated_at
			FROM notes WHERE user_id=(SELECT owner FROM input)
			AND (files=0 OR instr(lower(title), (SELECT term FROM input))>0
				OR instr(lower(search_text), (SELECT term FROM input))>0)`,
	},
	{
		kind: SearchAgentProject, requiresAgents: true,
		records: `SELECT id, name, description, archived, '', updated_at FROM agent_projects`,
	},
	{
		kind: SearchAgentTask, requiresAgents: true,
		records: `SELECT t.id, t.title, t.body, p.archived, p.name, t.updated_at
			FROM agent_tasks t JOIN agent_projects p ON p.id=t.project_id`,
	},
}

// SearchRecords applies the same literal matching, bounded snippets and ranking
// to every registered source. Only trusted SQL fragments are interpolated.
func (s *Store) SearchRecords(ctx context.Context, owner int64, query string, agentsEnabled bool) ([]SearchItem, error) {
	query = strings.TrimSpace(query)
	if query == "" || utf8.RuneCountInString(query) > 64 || strings.ContainsRune(query, 0) {
		return nil, ErrInvalidSearchQuery
	}
	items := make([]SearchItem, 0, len(searchSources)*searchPerKind)
	for _, source := range searchSources {
		if source.requiresAgents && !agentsEnabled {
			continue
		}
		rows, err := s.db.QueryContext(ctx, `WITH input(owner,term) AS (VALUES (?, lower(?))),
			records(id,title,body,archived,project,updated_at) AS (`+source.records+`)
			SELECT id, title, substr(body, max(1, instr(lower(body), term)-24), 112), archived, project
			FROM records CROSS JOIN input
			WHERE instr(lower(title), term)>0 OR instr(lower(body), term)>0
			ORDER BY (instr(lower(title), term)>0) DESC, updated_at DESC, id DESC LIMIT ?`,
			owner, query, searchPerKind)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			item := SearchItem{Kind: source.kind}
			if err := rows.Scan(&item.ID, &item.Title, &item.Snippet, &item.Archived, &item.Project); err != nil {
				rows.Close()
				return nil, err
			}
			item.Snippet = strings.Join(strings.Fields(item.Snippet), " ")
			items = append(items, item)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return items, nil
}
