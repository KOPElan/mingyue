package agents

import (
	"context"

	"github.com/KOPElan/mingyue/internal/store"
)

const (
	EventTypeStatus           = "status"
	EventTypeTextDelta        = "text_delta"
	EventTypeReasoningDelta   = "reasoning_delta"
	EventTypeItemStarted      = "item_started"
	EventTypeItemDelta        = "item_delta"
	EventTypeItemCompleted    = "item_completed"
	EventTypeApprovalRequest  = "approval_request"
	EventTypeApprovalResolved = "approval_resolved"
	EventTypeLog              = "log"
	EventTypeSelection        = "selection"
	EventTypeError            = "error"
)

// ApprovalOption retains the scope and opaque identifier supplied by the ACP server.
type ApprovalOption struct {
	OptionID string `json:"optionId"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
}

// ApprovalRequest describes a pending permission check initiated by an agent CLI.
type ApprovalRequest struct {
	ApprovalID string           `json:"approval_id"`
	TaskID     int64            `json:"task_id,omitempty"`
	EntryID    int64            `json:"entry_id,omitempty"`
	Kind       string           `json:"kind"` // command | file_change | other
	Title      string           `json:"title"`
	Command    string           `json:"command,omitempty"`
	Cwd        string           `json:"cwd,omitempty"`
	Diff       string           `json:"diff,omitempty"`
	Decisions  []string         `json:"decisions"`
	Options    []ApprovalOption `json:"options,omitempty"`
}

// RunSelection distinguishes an acknowledged override from the model actually
// reported by a CLI. Some protocol versions only acknowledge the request.
type RunSelection struct {
	Requested      string `json:"requested,omitempty"`
	Reported       string `json:"reported,omitempty"`
	Status         string `json:"status,omitempty"` // confirmed, accepted, rejected
	Effort         string `json:"effort,omitempty"`
	EffortRejected bool   `json:"effort_rejected,omitempty"`
}

// Event is the unified NDJSON event model persisted per run and streamed to Web UI clients.
type Event struct {
	Selection *RunSelection    `json:"selection,omitempty"`
	Seq       int64            `json:"seq"`
	EntryID   int64            `json:"entry_id,omitempty"`
	TaskID    int64            `json:"task_id,omitempty"`
	Type      string           `json:"type"`
	Timestamp string           `json:"timestamp"`
	ItemID    string           `json:"item_id,omitempty"`
	ItemKind  string           `json:"item_kind,omitempty"`
	Title     string           `json:"title,omitempty"`
	Text      string           `json:"text,omitempty"`
	Command   string           `json:"command,omitempty"`
	Cwd       string           `json:"cwd,omitempty"`
	Status    string           `json:"status,omitempty"`
	Decision  string           `json:"decision,omitempty"`
	Approval  *ApprovalRequest `json:"approval,omitempty"`
}

// ToolStepSummary stores a compact completed step inside agent_task_entries.summary_json.
type ToolStepSummary struct {
	ItemID  string `json:"item_id"`
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Command string `json:"command,omitempty"`
	Status  string `json:"status,omitempty"`
}

// RunSummary is serialized into agent_task_entries.summary_json for quick rendering without reading raw logs.
type RunSummary struct {
	Selection       *RunSelection     `json:"selection,omitempty"`
	DurationMs      int64             `json:"duration_ms"`
	SessionID       string            `json:"session_id,omitempty"`
	ProfileName     string            `json:"profile_name,omitempty"`
	CLIType         string            `json:"cli_type,omitempty"`
	Model           string            `json:"model,omitempty"`
	ReasoningEffort string            `json:"reasoning_effort,omitempty"`
	Steps           []ToolStepSummary `json:"steps,omitempty"`
	Error           string            `json:"error,omitempty"`
}

// AgentInfo describes a supported or planned host CLI engine.
type AgentInfo struct {
	InstallCommand string `json:"install_command,omitempty"`
	InstallBlocked string `json:"install_blocked,omitempty"`
	ID             string `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	Supported      bool   `json:"supported"`
	Planned        bool   `json:"planned"`
	Installed      bool   `json:"installed"`
	BinaryPath     string `json:"binary_path,omitempty"`
	Version        string `json:"version,omitempty"`
	LoginCommand   string `json:"login_command,omitempty"`
	Error          string `json:"error,omitempty"`
}

// TurnRequest carries everything an Adapter needs to execute one asynchronous turn.
type TurnRequest struct {
	TaskID            int64
	EntryID           int64
	WorkDir           string
	Prompt            string
	ExternalSessionID string
	ApprovalMode      string
	Model             string
	ReasoningEffort   string
	Attachments       []store.AgentAttachment
	Settings          store.AgentSettings
	FreshContext      func() (string, []store.AgentAttachment)
	WaitApproval      func(ctx context.Context, req ApprovalRequest) (string, error)
}

// TurnResult returns the final state of a completed agent turn.
type TurnResult struct {
	ExternalSessionID string
	FinalText         string
	Status            string // completed | failed | cancelled
	ErrorMessage      string
}

// Adapter abstracts a host AI CLI engine (Codex, Antigravity, Copilot, etc.).
type Adapter interface {
	ID() string
	Info() AgentInfo
	Detect(ctx context.Context, cfg store.AgentSettings) AgentInfo
	RunTurn(ctx context.Context, req TurnRequest, emit func(Event)) (*TurnResult, error)
}

// GitDiffFile represents one changed path from a read-only `git status --porcelain` inspection.
type GitDiffFile struct {
	Status string `json:"status"`
	Path   string `json:"path"`
}

// TaskDiffResult holds read-only git working-tree inspection results for task review.
type TaskDiffResult struct {
	IsGitRepo bool          `json:"is_git_repo"`
	Branch    string        `json:"branch,omitempty"`
	Files     []GitDiffFile `json:"files"`
	Diff      string        `json:"diff"`
	Truncated bool          `json:"truncated"`
	Error     string        `json:"error,omitempty"`
}
