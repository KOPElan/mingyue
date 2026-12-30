package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/service/agents"
	"github.com/KOPElan/mingyue/internal/service/files"
	"github.com/KOPElan/mingyue/internal/store"
)

type AgentsStatusOutput struct {
	Body struct {
		Enabled        bool                 `json:"enabled"`
		EnableCommand  string               `json:"enable_command"`
		DisableCommand string               `json:"disable_command"`
		Agents         []agents.AgentInfo   `json:"agents"`
		Profiles       []store.AgentProfile `json:"profiles"`
		Settings       store.AgentSettings  `json:"settings"`
		Summary        store.AgentSummary   `json:"summary"`
	}
}

type AgentProfilesOutput struct {
	Body struct {
		Profiles []store.AgentProfile `json:"profiles"`
	}
}

type AgentProfileCreateInput struct {
	Body store.AgentProfileInput
}

type AgentProfileUpdateInput struct {
	ID   int64 `path:"id"`
	Body store.AgentProfileInput
}

type AgentProfileOutput struct {
	Body store.AgentProfile
}

// Pointer fields distinguish older clients omitting a setting from an explicit reset.
type AgentSettingsUpdate struct {
	CodexBin            *string           `json:"codex_bin,omitempty"`
	AntigravityBin      *string           `json:"antigravity_bin,omitempty"`
	CopilotBin          *string           `json:"copilot_bin,omitempty"`
	ExtraPaths          []string          `json:"extra_paths,omitempty"`
	DefaultProjectsDir  *string           `json:"default_projects_dir,omitempty"`
	DefaultApprovalMode *string           `json:"default_approval_mode,omitempty"`
	CustomEnv           map[string]string `json:"custom_env,omitempty"`
}

type AgentSettingsInput struct {
	Body AgentSettingsUpdate
}

type AgentsSummaryInput struct {
	IncludeLatest bool `query:"include_latest" doc:"在 Agent Hub 启用时附上最近更新的待审批任务标题和定位信息"`
}

type AgentsSummaryOutput struct {
	Body struct {
		LatestWaiting *store.WaitingTask `json:"latest_waiting,omitempty"`
		Enabled       bool               `json:"enabled"`
		Summary       store.AgentSummary `json:"summary"`
	}
}

type AgentProjectsOutput struct {
	Body struct {
		Projects []store.AgentProject `json:"projects"`
	}
}

type AgentProjectCreateInput struct {
	Body store.AgentProjectInput
}

type AgentProjectUpdateInput struct {
	ID   int64 `path:"id"`
	Body store.AgentProjectInput
}

type AgentProjectArchiveInput struct {
	ID   int64 `path:"id"`
	Body struct {
		Archived bool `json:"archived"`
	}
}

type AgentProjectOutput struct {
	Body store.AgentProject
}

type AgentIDPathInput struct {
	ID int64 `path:"id"`
}

type AgentTasksListInput struct {
	ProjectID int64  `query:"project_id"`
	Status    string `query:"status"`
	Inbox     bool   `query:"inbox"`
}

type AgentTasksListOutput struct {
	Body struct {
		Tasks   []store.AgentTask  `json:"tasks"`
		Summary store.AgentSummary `json:"summary"`
	}
}

// A selection is only metadata. Always re-open the file under the current
// file manager policy and derive the name and media type on the server.
type AgentFileImportInput struct {
	Body struct {
		Path    string    `json:"path" minLength:"1" maxLength:"4096"`
		Size    int64     `json:"size" minimum:"1" maximum:"26214400"`
		ModTime time.Time `json:"mod_time"`
		Version string    `json:"version" minLength:"1" maxLength:"128"`
	}
}

type AgentFileImportOutput struct {
	Body struct {
		Attachment store.AgentAttachment `json:"attachment"`
	}
}

type AgentReferenceDeleteInput struct {
	ID           int64 `path:"id" minimum:"1"`
	AttachmentID int64 `path:"attachment_id" minimum:"1"`
}

type AgentTaskCreateInput struct {
	Body struct {
		ProjectID      int64                 `json:"project_id"`
		Title          string                `json:"title"`
		Body           string                `json:"body"`
		ApprovalMode   string                `json:"approval_mode,omitempty"`
		DispatchAgent  string                `json:"dispatch_agent,omitempty"`
		AttachmentIDs  []int64               `json:"attachment_ids,omitempty"`
		ServerPaths    []string              `json:"server_paths,omitempty" maxItems:"64"`
		AttachmentRefs []store.AttachmentRef `json:"attachment_refs,omitempty" maxItems:"64"`
	}
}

type AgentTaskUpdateInput struct {
	ID   int64 `path:"id"`
	Body struct {
		Title         string   `json:"title"`
		Body          string   `json:"body"`
		ApprovalMode  string   `json:"approval_mode,omitempty"`
		AttachmentIDs []int64  `json:"attachment_ids,omitempty"`
		ServerPaths   []string `json:"server_paths,omitempty" maxItems:"64"`
	}
}

type AgentTaskCreateOutput struct {
	Body struct {
		Task          store.AgentTask       `json:"task"`
		Entry         *store.AgentTaskEntry `json:"entry,omitempty"`
		DispatchError string                `json:"dispatch_error,omitempty"`
	}
}

type AgentTaskDetailOutput struct {
	Body struct {
		Task             store.AgentTask          `json:"task"`
		Entries          []store.AgentTaskEntry   `json:"entries"`
		Attachments      []store.AgentAttachment  `json:"attachments"`
		Sessions         []store.AgentTaskSession `json:"sessions"`
		PendingApprovals []agents.ApprovalRequest `json:"pending_approvals"`
	}
}

type AgentTaskStatusUpdateInput struct {
	ID   int64 `path:"id"`
	Body struct {
		Status string `json:"status"`
	}
}

type AgentTaskOutput struct {
	Body store.AgentTask
}

type AgentTaskCommentInput struct {
	ID   int64 `path:"id"`
	Body struct {
		Content        string   `json:"content"`
		MentionedAgent string   `json:"mentioned_agent,omitempty"`
		ApprovalMode   string   `json:"approval_mode,omitempty"`
		AttachmentIDs  []int64  `json:"attachment_ids,omitempty"`
		ServerPaths    []string `json:"server_paths,omitempty" maxItems:"64"`
	}
}

type AgentTaskCommentOutput struct {
	Body struct {
		UserEntry     store.AgentTaskEntry  `json:"user_entry"`
		AgentEntry    *store.AgentTaskEntry `json:"agent_entry,omitempty"`
		DispatchError string                `json:"dispatch_error,omitempty"`
	}
}

type AgentTaskDispatchInput struct {
	ID   int64 `path:"id"`
	Body struct {
		AgentID      string `json:"agent_id"`
		ApprovalMode string `json:"approval_mode,omitempty"`
	}
}

type AgentTaskDispatchOutput struct {
	Body struct {
		AgentEntry store.AgentTaskEntry `json:"agent_entry"`
	}
}

type AgentQueueInput struct {
	ID   int64 `path:"id"`
	Body struct {
		EntryID int64  `json:"entry_id" minimum:"1"`
		Action  string `json:"action" enum:"cancel,resume"`
	}
}

type AgentApprovalSubmitInput struct {
	ID         int64  `path:"id"`
	ApprovalID string `path:"approvalId"`
	Body       struct {
		Decision string `json:"decision"`
	}
}

type AgentOKOutput struct {
	Body struct {
		OK bool `json:"ok"`
	}
}

type AgentTaskDiffOutput struct {
	Body agents.TaskDiffResult
}

type AgentEntryEventsInput struct {
	EntryID int64 `path:"entryId"`
	Limit   int   `query:"limit" default:"500" minimum:"1" maximum:"5000"`
}

type AgentEntryEventsOutput struct {
	Body struct {
		Events []agents.Event `json:"events"`
	}
}

func ensureProjectWorkDir(raw string) (string, error) {
	dir := strings.TrimSpace(raw)
	if dir == "" {
		return "", errors.New("项目工作目录不能为空")
	}
	if dir == "~" || strings.HasPrefix(dir, "~/") || strings.HasPrefix(dir, `~\`) {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			if dir == "~" {
				dir = home
			} else {
				dir = filepath.Join(home, dir[2:])
			}
		}
	}
	dir = filepath.Clean(dir)
	info, err := os.Stat(dir)
	if err == nil {
		if !info.IsDir() {
			return "", fmt.Errorf("目标路径已存在但不是目录: %s", dir)
		}
		return dir, nil
	}
	if !os.IsNotExist(err) {
		return "", fmt.Errorf("无法访问工作目录 (%s): %w", dir, err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("自动创建项目目录失败 (%s): %w", dir, err)
	}
	return dir, nil
}

func (s *Server) requireAgentsFeature() error {
	if !bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "agents") {
		return huma.Error403Forbidden("AI Agents 模块默认锁定，请先在服务器终端执行: sudo mingyue feature enable agents")
	}
	return nil
}

func (s *Server) agentFiles(ctx context.Context, owner int64, uploads []int64, refs []store.AttachmentRef, paths []string) (*store.AttachmentSelection, error) {
	if err := s.requireAgentsFeature(); err != nil {
		return nil, err
	}
	serverFiles, err := s.deps.AgentManager.ResolveServerFiles(ctx, paths)
	if err != nil {
		return nil, huma.Error400BadRequest("服务器文件不可访问，或大小不在 1 字节至 25 MiB 范围内，请重新选择")
	}
	if len(serverFiles) > 0 {
		if err = s.requireAgentsFeature(); err != nil {
			return nil, err
		}
	}
	return &store.AttachmentSelection{OwnerID: owner, Uploads: uploads, Refs: refs, ServerFiles: serverFiles}, nil
}

func (s *Server) publishAgentTaskDeletion(ctx context.Context, target map[string]int64) {
	if s.deps.EventHub == nil {
		return
	}
	if sum, err := s.deps.Store.GetAgentSummary(ctx); err == nil {
		s.deps.EventHub.Publish("agent.summary.updated", sum)
	}
	s.deps.EventHub.Publish("agent.task.deleted", target)
}

func (s *Server) registerAgentRoutes() {
	s.deps.AgentManager.SetReferenceOpener(s.deps.FileManager)
	s.registerAgentCLIRoutes()
	s.deps.AgentManager.SetDispatchGuard(func() bool {
		return bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "agents")
	})
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getAgentsStatus",
		Method:      http.MethodGet,
		Path:        "/api/v1/agents/status",
		Summary:     "获取 AI Agents 启用状态、宿主机 CLI 探测结果与任务汇总",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, _ *struct{}) (*AgentsStatusOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		out := &AgentsStatusOutput{}
		out.Body.Enabled = bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "agents")
		out.Body.EnableCommand = "sudo mingyue feature enable agents"
		out.Body.DisableCommand = "sudo mingyue feature disable agents"
		out.Body.Agents = s.deps.AgentManager.DetectAgents(ctx)
		if profs, err := s.deps.Store.ListAgentProfiles(ctx); err == nil {
			out.Body.Profiles = profs
		}
		if cfg, err := s.deps.Store.GetAgentSettings(ctx); err == nil {
			out.Body.Settings = cfg
		}
		if sum, err := s.deps.Store.GetAgentSummary(ctx); err == nil {
			out.Body.Summary = sum
		}
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listAgentProfiles",
		Method:      http.MethodGet,
		Path:        "/api/v1/agents/profiles",
		Summary:     "获取所有已配置的自定义与内置 AI Agent 实例列表",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, _ *struct{}) (*AgentProfilesOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		profs, err := s.deps.Store.ListAgentProfiles(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取 Agent 列表失败")
		}
		out := &AgentProfilesOutput{}
		out.Body.Profiles = profs
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "createAgentProfile",
		Method:      http.MethodPost,
		Path:        "/api/v1/agents/profiles",
		Summary:     "新建自定义 AI Agent 实例（指定昵称、@标识、CLI、模型与思考强度）",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentProfileCreateInput) (*AgentProfileOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		prof, err := s.deps.Store.CreateAgentProfile(ctx, in.Body)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &AgentProfileOutput{Body: *prof}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "updateAgentProfile",
		Method:      http.MethodPut,
		Path:        "/api/v1/agents/profiles/{id}",
		Summary:     "编辑 AI Agent 实例配置",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentProfileUpdateInput) (*AgentProfileOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		prof, err := s.deps.Store.UpdateAgentProfile(ctx, in.ID, in.Body)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("Agent 不存在")
			}
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &AgentProfileOutput{Body: *prof}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteAgentProfile",
		Method:      http.MethodDelete,
		Path:        "/api/v1/agents/profiles/{id}",
		Summary:     "删除自定义 AI Agent 实例",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentIDPathInput) (*AgentOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.deps.Store.DeleteAgentProfile(ctx, in.ID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("Agent 不存在")
			}
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &AgentOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "saveAgentSettings",
		Method:      http.MethodPut,
		Path:        "/api/v1/agents/settings",
		Summary:     "保存 AI Agents CLI 路径覆盖、额外 PATH 与默认审批模式",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentSettingsInput) (*AgentsStatusOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		cfg, err := s.deps.Store.GetAgentSettings(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}
		patch := in.Body
		if patch.CodexBin != nil {
			cfg.CodexBin = *patch.CodexBin
		}
		if patch.AntigravityBin != nil {
			cfg.AntigravityBin = *patch.AntigravityBin
		}
		if patch.CopilotBin != nil {
			cfg.CopilotBin = *patch.CopilotBin
		}
		if patch.DefaultProjectsDir != nil {
			cfg.DefaultProjectsDir = *patch.DefaultProjectsDir
		}
		if patch.DefaultApprovalMode != nil {
			cfg.DefaultApprovalMode = *patch.DefaultApprovalMode
		}
		if patch.ExtraPaths != nil {
			cfg.ExtraPaths = patch.ExtraPaths
		}
		if patch.CustomEnv != nil {
			cfg.CustomEnv = patch.CustomEnv
		}
		saved, err := s.deps.Store.SaveAgentSettings(ctx, cfg)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &AgentsStatusOutput{}
		out.Body.Enabled = bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "agents")
		out.Body.EnableCommand = "sudo mingyue feature enable agents"
		out.Body.DisableCommand = "sudo mingyue feature disable agents"
		out.Body.Settings = saved
		out.Body.Agents = s.deps.AgentManager.DetectAgents(ctx)
		if profs, err := s.deps.Store.ListAgentProfiles(ctx); err == nil {
			out.Body.Profiles = profs
		}
		if sum, err := s.deps.Store.GetAgentSummary(ctx); err == nil {
			out.Body.Summary = sum
		}
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getAgentsSummary",
		Method:      http.MethodGet,
		Path:        "/api/v1/agents/summary",
		Summary:     "获取 AI Agents 轻量级任务状态统计（用于门户首页卡片）",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentsSummaryInput) (*AgentsSummaryOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		out := &AgentsSummaryOutput{}
		out.Body.Enabled = bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "agents")
		var err error
		if in.IncludeLatest && out.Body.Enabled {
			out.Body.Summary, out.Body.LatestWaiting, err = s.deps.Store.GetAgentInboxSummary(ctx)
		} else {
			out.Body.Summary, err = s.deps.Store.GetAgentSummary(ctx)
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("读取任务统计失败")
		}
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listAgentProjects",
		Method:      http.MethodGet,
		Path:        "/api/v1/agents/projects",
		Summary:     "获取已绑定的 AI Agents 项目工作区列表",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, _ *struct{}) (*AgentProjectsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		projects, err := s.deps.Store.ListAgentProjects(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取项目列表失败")
		}
		out := &AgentProjectsOutput{}
		out.Body.Projects = projects
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "createAgentProject",
		Method:      http.MethodPost,
		Path:        "/api/v1/agents/projects",
		Summary:     "新建 AI Agents 项目工作区并绑定宿主机目录",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentProjectCreateInput) (*AgentProjectOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		dir, err := ensureProjectWorkDir(in.Body.WorkDir)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		in.Body.WorkDir = dir
		proj, err := s.deps.Store.CreateAgentProject(ctx, in.Body)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &AgentProjectOutput{Body: *proj}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "updateAgentProject",
		Method:      http.MethodPut,
		Path:        "/api/v1/agents/projects/{id}",
		Summary:     "更新 AI Agents 项目工作区配置",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentProjectUpdateInput) (*AgentProjectOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		dir, err := ensureProjectWorkDir(in.Body.WorkDir)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		in.Body.WorkDir = dir
		proj, err := s.deps.Store.UpdateAgentProject(ctx, in.ID, in.Body)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("项目不存在")
			}
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &AgentProjectOutput{Body: *proj}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "setAgentProjectArchived",
		Method:      http.MethodPost,
		Path:        "/api/v1/agents/projects/{id}/archive",
		Summary:     "归档或取消归档 AI Agents 项目",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentProjectArchiveInput) (*AgentProjectOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		proj, err := s.deps.Store.SetAgentProjectArchived(ctx, in.ID, in.Body.Archived)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("项目不存在")
			}
			return nil, huma.Error500InternalServerError(err.Error())
		}
		return &AgentProjectOutput{Body: *proj}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteAgentProject",
		Method:      http.MethodDelete,
		Path:        "/api/v1/agents/projects/{id}",
		Summary:     "删除 AI Agents 项目及其任务记录（不会删除宿主机目录文件）",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentIDPathInput) (*AgentOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		if err := s.deps.AgentManager.DeleteProject(ctx, in.ID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("项目不存在")
			}
			return nil, huma.Error500InternalServerError(err.Error())
		}
		// Project deletion cascades to both active and closed tasks.
		s.publishAgentTaskDeletion(ctx, map[string]int64{"project_id": in.ID})
		out := &AgentOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listAgentTasks",
		Method:      http.MethodGet,
		Path:        "/api/v1/agents/tasks",
		Summary:     "按项目、状态或全局收件箱筛选任务列表",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentTasksListInput) (*AgentTasksListOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		tasks, err := s.deps.Store.ListAgentTasks(ctx, store.AgentTaskFilter{
			ProjectID: in.ProjectID,
			Status:    in.Status,
			InboxOnly: in.Inbox,
		})
		if err != nil {
			return nil, huma.Error500InternalServerError("读取任务列表失败")
		}
		sum, _ := s.deps.Store.GetAgentSummary(ctx)
		out := &AgentTasksListOutput{}
		out.Body.Tasks = tasks
		out.Body.Summary = sum
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "importAgentFile",
		Method:      http.MethodPost,
		Path:        "/api/v1/agents/attachments/import",
		Summary:     "从文件管理器导入普通文件快照，暂存为当前用户的任务附件",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentFileImportInput) (*AgentFileImportOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		file := in.Body
		data, err := s.deps.FileManager.ReadSnapshot(ctx, file.Path, file.Size, file.ModTime, file.Version, store.MaxAgentFileBytes)
		if errors.Is(err, files.ErrSnapshotChanged) {
			return nil, huma.Error409Conflict("文件已变动，请重新选择")
		}
		if err != nil {
			return nil, huma.Error400BadRequest("无法导入此文件，请检查文件类型和读取权限")
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		att, err := s.deps.Store.StageAgentFile(ctx, u.ID, filepath.Base(file.Path), http.DetectContentType(data), data)
		if err != nil {
			return nil, huma.Error500InternalServerError("暂存附件失败")
		}
		out := &AgentFileImportOutput{}
		out.Body.Attachment = *att
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "createAgentTask",
		Method:      http.MethodPost,
		Path:        "/api/v1/agents/tasks",
		Summary:     "创建任务，可选择 Agent 按工作目录排队执行",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentTaskCreateInput) (*AgentTaskCreateOutput, error) {
		u, authErr := requireAuth(ctx)
		if authErr != nil {
			return nil, authErr
		}
		selection, err := s.agentFiles(ctx, u.ID, in.Body.AttachmentIDs, in.Body.AttachmentRefs, in.Body.ServerPaths)
		if err != nil {
			return nil, err
		}
		task, entry, derr := s.deps.AgentManager.CreateTask(ctx, store.AgentTaskInput{
			ProjectID:    in.Body.ProjectID,
			Title:        in.Body.Title,
			Body:         in.Body.Body,
			ApprovalMode: in.Body.ApprovalMode,
		}, in.Body.DispatchAgent, selection)
		if task == nil && derr != nil {
			return nil, huma.Error400BadRequest(derr.Error())
		}
		out := &AgentTaskCreateOutput{}
		out.Body.Task = *task
		out.Body.Entry = entry
		if derr != nil {
			out.Body.DispatchError = derr.Error()
		}
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "updateAgentTask",
		Method:      http.MethodPut,
		Path:        "/api/v1/agents/tasks/{id}",
		Summary:     "编辑任务 1 楼标题、需求正文与审批策略",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentTaskUpdateInput) (*AgentTaskOutput, error) {
		u, authErr := requireAuth(ctx)
		if authErr != nil {
			return nil, authErr
		}
		selection, err := s.agentFiles(ctx, u.ID, in.Body.AttachmentIDs, nil, in.Body.ServerPaths)
		if err != nil {
			return nil, err
		}
		task, err := s.deps.Store.UpdateAgentTaskWithFiles(ctx, in.ID, in.Body.Title, in.Body.Body, in.Body.ApprovalMode, selection)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("任务不存在")
			}
			return nil, huma.Error400BadRequest(err.Error())
		}

		if s.deps.EventHub != nil {
			s.deps.EventHub.Publish("agent.task.updated", task)
		}
		return &AgentTaskOutput{Body: *task}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getAgentTaskDetail",
		Method:      http.MethodGet,
		Path:        "/api/v1/agents/tasks/{id}",
		Summary:     "获取任务详情、楼层时间线、关联会话及挂起中的审批卡片",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentIDPathInput) (*AgentTaskDetailOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		task, err := s.deps.Store.GetAgentTask(ctx, in.ID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("任务不存在")
			}
			return nil, huma.Error500InternalServerError(err.Error())
		}
		entries, err := s.deps.Store.ListAgentTaskEntries(ctx, in.ID)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}
		sessions, _ := s.deps.Store.ListAgentTaskSessions(ctx, in.ID)
		atts, _ := s.deps.Store.ListAgentAttachmentsByTask(ctx, in.ID)
		out := &AgentTaskDetailOutput{}
		out.Body.Task = *task
		out.Body.Entries = entries
		out.Body.Attachments = atts
		out.Body.Sessions = sessions
		out.Body.PendingApprovals = s.deps.AgentManager.PendingApprovals(in.ID)
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "setAgentTaskStatus",
		Method:      http.MethodPost,
		Path:        "/api/v1/agents/tasks/{id}/status",
		Summary:     "关闭或重新打开任务",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentTaskStatusUpdateInput) (*AgentTaskOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		st := strings.ToLower(strings.TrimSpace(in.Body.Status))
		task, err := s.deps.AgentManager.SetTaskStatus(ctx, in.ID, st)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("任务不存在")
			}
			return nil, huma.Error400BadRequest(err.Error())
		}
		if s.deps.EventHub != nil {
			if sum, err := s.deps.Store.GetAgentSummary(ctx); err == nil {
				s.deps.EventHub.Publish("agent.summary.updated", sum)
			}
			s.deps.EventHub.Publish("agent.task.updated", task)
		}
		return &AgentTaskOutput{Body: *task}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteAgentTask",
		Method:      http.MethodDelete,
		Path:        "/api/v1/agents/tasks/{id}",
		Summary:     "删除任务及其楼层记录",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentIDPathInput) (*AgentOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		if err := s.deps.AgentManager.DeleteTaskWithCleanup(ctx, in.ID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("任务不存在")
			}
			return nil, huma.Error500InternalServerError(err.Error())
		}
		s.publishAgentTaskDeletion(ctx, map[string]int64{"id": in.ID})
		out := &AgentOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "removeAgentReference",
		Method:      http.MethodDelete,
		Path:        "/api/v1/agents/tasks/{id}/references/{attachment_id}",
		Summary:     "解除任务或评论的服务器文件引用，保留原文件",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentReferenceDeleteInput) (*AgentOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		if err := s.deps.Store.RemoveAgentReference(ctx, in.ID, in.AttachmentID); err != nil {
			switch {
			case errors.Is(err, store.ErrNotFound):
				return nil, huma.Error404NotFound("任务或文件引用不存在")
			case errors.Is(err, store.ErrAgentReferenceBusy):
				return nil, huma.Error409Conflict(err.Error())
			default:
				return nil, huma.Error500InternalServerError("移除文件引用失败")
			}
		}
		if s.deps.EventHub != nil {
			if task, err := s.deps.Store.GetAgentTask(ctx, in.ID); err == nil {
				s.deps.EventHub.Publish("agent.task.updated", task)
			}
		}
		out := &AgentOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "createAgentTaskComment",
		Method:      http.MethodPost,
		Path:        "/api/v1/agents/tasks/{id}/comments",
		Summary:     "发表验收意见或评论，若包含 @agent 或显式指定 Agent 则触发异步续跑",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentTaskCommentInput) (*AgentTaskCommentOutput, error) {
		u, authErr := requireAuth(ctx)
		if authErr != nil {
			return nil, authErr
		}
		selection, err := s.agentFiles(ctx, u.ID, in.Body.AttachmentIDs, nil, in.Body.ServerPaths)
		if err != nil {
			return nil, err
		}
		userEntry, agentEntry, derr := s.deps.AgentManager.AddComment(
			ctx, in.ID, in.Body.Content, in.Body.MentionedAgent, in.Body.ApprovalMode, selection,
		)
		if userEntry == nil && derr != nil {
			if errors.Is(derr, store.ErrNotFound) {
				return nil, huma.Error404NotFound("任务不存在")
			}
			return nil, huma.Error400BadRequest(derr.Error())
		}
		out := &AgentTaskCommentOutput{}
		out.Body.UserEntry = *userEntry
		out.Body.AgentEntry = agentEntry
		if derr != nil {
			out.Body.DispatchError = derr.Error()
		}
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "dispatchAgentTask",
		Method:      http.MethodPost,
		Path:        "/api/v1/agents/tasks/{id}/dispatch",
		Summary:     "将最新一条未指派 Agent 的回复（或草稿首楼）指派给指定 Agent 执行",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentTaskDispatchInput) (*AgentTaskDispatchOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		agentEntry, err := s.deps.AgentManager.DispatchTask(ctx, in.ID, in.Body.AgentID, in.Body.ApprovalMode)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("任务不存在")
			}
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &AgentTaskDispatchOutput{}
		out.Body.AgentEntry = *agentEntry
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "submitAgentApproval",
		Method:      http.MethodPost,
		Path:        "/api/v1/agents/tasks/{id}/approvals/{approvalId}",
		Summary:     "响应 Agent 发出的权限审批请求（允许 / 本会话允许 / 拒绝）",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentApprovalSubmitInput) (*AgentOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		if err := s.deps.AgentManager.SubmitApproval(ctx, in.ID, in.ApprovalID, in.Body.Decision); err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &AgentOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "changeAgentQueue",
		Method:      http.MethodPost,
		Path:        "/api/v1/agents/tasks/{id}/queue",
		Summary:     "取消指定排队请求，或确认继续暂停的队首任务",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentQueueInput) (*AgentOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		if err := s.deps.AgentManager.ChangeQueue(ctx, in.ID, in.Body.EntryID, in.Body.Action); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("任务不存在")
			}
			return nil, huma.Error409Conflict(err.Error())
		}
		out := &AgentOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "cancelAgentTaskRun",
		Method:      http.MethodPost,
		Path:        "/api/v1/agents/tasks/{id}/cancel",
		Summary:     "中止当前任务正在运行的 Agent 执行",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentIDPathInput) (*AgentOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		if err := s.deps.AgentManager.CancelRun(in.ID); err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &AgentOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getAgentTaskDiff",
		Method:      http.MethodGet,
		Path:        "/api/v1/agents/tasks/{id}/diff",
		Summary:     "只读查看任务工作目录的 Git 状态与改动 Diff（用于验收审阅）",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentIDPathInput) (*AgentTaskDiffOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		diff, err := s.deps.AgentManager.GetTaskDiff(ctx, in.ID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("任务不存在")
			}
			return nil, huma.Error500InternalServerError(err.Error())
		}
		return &AgentTaskDiffOutput{Body: *diff}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getAgentEntryEvents",
		Method:      http.MethodGet,
		Path:        "/api/v1/agents/entries/{entryId}/events",
		Summary:     "读取指定执行楼层落盘的结构化事件日志",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentEntryEventsInput) (*AgentEntryEventsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		evts, err := s.deps.AgentManager.ReadEntryEvents(ctx, in.EntryID, in.Limit)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("记录不存在")
			}
			return nil, huma.Error500InternalServerError(err.Error())
		}
		out := &AgentEntryEventsOutput{}
		out.Body.Events = evts
		return out, nil
	})
}

// handleAgentTaskStream streams live events for a single task via SSE (with reconnect replay of the latest running entry).
func (s *Server) handleAgentTaskStream(w http.ResponseWriter, r *http.Request) {
	if userFromContext(r.Context()) == nil {
		http.Error(w, `{"title":"Unauthorized","status":401,"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || taskID <= 0 {
		http.Error(w, `{"title":"Bad Request","status":400,"detail":"无效的任务 ID"}`, http.StatusBadRequest)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	// Subscribe BEFORE replaying so no live event is dropped in the gap.
	liveCh, unsub := s.deps.AgentManager.SubscribeTask(taskID)
	defer unsub()

	_, _ = w.Write([]byte(": connected\n\n"))
	flusher.Flush()

	var lastReplaySeq int64
	var replayEntryID int64
	if entries, err := s.deps.Store.ListAgentTaskEntries(r.Context(), taskID); err == nil {
		for i := len(entries) - 1; i >= 0; i-- {
			if entries[i].Kind == store.AgentEntryKindAgentReply &&
				(entries[i].RunStatus == store.AgentRunStatusRunning || entries[i].RunStatus == store.AgentRunStatusWaitingApproval) {
				replayEntryID = entries[i].ID
				if hist, herr := s.deps.AgentManager.ReadEntryEvents(r.Context(), entries[i].ID, 2000); herr == nil {
					for _, ev := range hist {
						raw, _ := json.Marshal(ev)
						_, _ = fmt.Fprintf(w, "event: agent.event\ndata: %s\n\n", raw)
						if ev.Seq > lastReplaySeq {
							lastReplaySeq = ev.Seq
						}
					}
					flusher.Flush()
				}
				break
			}
		}
	}

	keepAlive := time.NewTicker(20 * time.Second)
	defer keepAlive.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case ev := <-liveCh:
			if ev.EntryID == replayEntryID && ev.Seq <= lastReplaySeq {
				continue
			}
			raw, err := json.Marshal(ev)
			if err != nil {
				continue
			}
			if _, err := fmt.Fprintf(w, "event: agent.event\ndata: %s\n\n", raw); err != nil {
				return
			}
			flusher.Flush()
		case <-keepAlive.C:
			if _, err := w.Write([]byte(": ping\n\n")); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

// handleAgentAttachmentUpload handles multipart image/file upload for tasks and comments.
func (s *Server) handleAgentAttachmentUpload(w http.ResponseWriter, r *http.Request) {
	user := userFromContext(r.Context())
	if user == nil {
		http.Error(w, `{"title":"Unauthorized","status":401,"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}
	if !bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "agents") {
		http.Error(w, `{"title":"Forbidden","status":403,"detail":"AI Agents 模块尚未启用"}`, http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, store.MaxAgentFileBytes+(64<<10))
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		http.Error(w, `{"title":"Bad Request","status":400,"detail":"无法解析上传文件"}`, http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"title":"Bad Request","status":400,"detail":"缺少 file 字段"}`, http.StatusBadRequest)
		return
	}
	defer file.Close()

	att, err := s.deps.AgentManager.SaveAttachment(r.Context(), user.ID, header.Filename, file)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{"detail": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(att)
}

// handleAgentAttachmentRaw serves an uploaded agent attachment image or file.
func (s *Server) handleAgentAttachmentRaw(w http.ResponseWriter, r *http.Request) {
	user := userFromContext(r.Context())
	if user == nil {
		http.Error(w, `{"title":"Unauthorized","status":401,"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, `{"title":"Bad Request","status":400,"detail":"无效的附件 ID"}`, http.StatusBadRequest)
		return
	}
	if !bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "agents") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	att, file, err := s.deps.Store.OpenAgentDownloadWithReferences(r.Context(), id, user.ID, s.deps.AgentManager.OpenAgentReference)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	disposition, media := "attachment", "application/octet-stream"
	if att.IsImage && store.IsPreviewImage(att.MimeType) {
		disposition, media = "inline", att.MimeType
	}
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", media)
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": att.Filename}))
	var content io.ReadSeeker = file
	if att.IsReference {
		// A live file may grow while it is served. Bound it to the authorized extent.
		content = io.NewSectionReader(file, 0, att.SizeBytes)
	}
	http.ServeContent(w, r, att.Filename, time.Time{}, content)
}
