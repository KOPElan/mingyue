package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/service/agents"
	"github.com/KOPElan/mingyue/internal/store"
)

type AgentsStatusOutput struct {
	Body struct {
		Enabled        bool                `json:"enabled"`
		EnableCommand  string              `json:"enable_command"`
		DisableCommand string              `json:"disable_command"`
		Agents         []agents.AgentInfo  `json:"agents"`
		Settings       store.AgentSettings `json:"settings"`
		Summary        store.AgentSummary  `json:"summary"`
	}
}

type AgentSettingsInput struct {
	Body store.AgentSettings
}

type AgentsSummaryOutput struct {
	Body struct {
		Enabled bool               `json:"enabled"`
		Summary store.AgentSummary `json:"summary"`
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

type AgentTaskCreateInput struct {
	Body struct {
		ProjectID     int64  `json:"project_id"`
		Title         string `json:"title"`
		Body          string `json:"body"`
		ApprovalMode  string `json:"approval_mode,omitempty"`
		DispatchAgent string `json:"dispatch_agent,omitempty"`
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
		Content        string `json:"content"`
		MentionedAgent string `json:"mentioned_agent,omitempty"`
		ApprovalMode   string `json:"approval_mode,omitempty"`
	}
}

type AgentTaskCommentOutput struct {
	Body struct {
		UserEntry     store.AgentTaskEntry  `json:"user_entry"`
		AgentEntry    *store.AgentTaskEntry `json:"agent_entry,omitempty"`
		DispatchError string                `json:"dispatch_error,omitempty"`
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

func (s *Server) requireAgentsFeature() error {
	if !bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "agents") {
		return huma.Error403Forbidden("AI Agents 模块默认锁定，请先在服务器终端执行: sudo mingyue feature enable agents")
	}
	return nil
}

func (s *Server) registerAgentRoutes() {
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
		if cfg, err := s.deps.Store.GetAgentSettings(ctx); err == nil {
			out.Body.Settings = cfg
		}
		if sum, err := s.deps.Store.GetAgentSummary(ctx); err == nil {
			out.Body.Summary = sum
		}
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
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		saved, err := s.deps.Store.SaveAgentSettings(ctx, in.Body)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &AgentsStatusOutput{}
		out.Body.Enabled = true
		out.Body.EnableCommand = "sudo mingyue feature enable agents"
		out.Body.DisableCommand = "sudo mingyue feature disable agents"
		out.Body.Settings = saved
		out.Body.Agents = s.deps.AgentManager.DetectAgents(ctx)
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
	}, func(ctx context.Context, _ *struct{}) (*AgentsSummaryOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		out := &AgentsSummaryOutput{}
		out.Body.Enabled = bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "agents")
		if sum, err := s.deps.Store.GetAgentSummary(ctx); err == nil {
			out.Body.Summary = sum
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
		dir := strings.TrimSpace(in.Body.WorkDir)
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			return nil, huma.Error400BadRequest("工作目录不存在或不是有效目录: " + dir)
		}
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
		dir := strings.TrimSpace(in.Body.WorkDir)
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			return nil, huma.Error400BadRequest("工作目录不存在或不是有效目录: " + dir)
		}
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
		if err := s.deps.Store.DeleteAgentProject(ctx, in.ID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("项目不存在")
			}
			return nil, huma.Error500InternalServerError(err.Error())
		}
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
		OperationID: "createAgentTask",
		Method:      http.MethodPost,
		Path:        "/api/v1/agents/tasks",
		Summary:     "新建异步任务并立即派发给指定 Agent（默认 Codex）",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentTaskCreateInput) (*AgentTaskCreateOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		task, entry, derr := s.deps.AgentManager.CreateTask(ctx, store.AgentTaskInput{
			ProjectID:    in.Body.ProjectID,
			Title:        in.Body.Title,
			Body:         in.Body.Body,
			ApprovalMode: in.Body.ApprovalMode,
			ActiveAgent:  in.Body.DispatchAgent,
		}, in.Body.DispatchAgent)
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
		out := &AgentTaskDetailOutput{}
		out.Body.Task = *task
		out.Body.Entries = entries
		out.Body.Sessions = sessions
		out.Body.PendingApprovals = s.deps.AgentManager.PendingApprovals(in.ID)
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "setAgentTaskStatus",
		Method:      http.MethodPost,
		Path:        "/api/v1/agents/tasks/{id}/status",
		Summary:     "关闭、重开或更新任务状态",
		Tags:        []string{"Agents"},
	}, func(ctx context.Context, in *AgentTaskStatusUpdateInput) (*AgentTaskOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		st := strings.ToLower(strings.TrimSpace(in.Body.Status))
		if st == store.AgentTaskStatusClosed {
			_ = s.deps.AgentManager.CancelRun(in.ID)
		}
		task, err := s.deps.Store.UpdateAgentTaskStatus(ctx, in.ID, st, "", "")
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
		_ = s.deps.AgentManager.CancelRun(in.ID)
		if err := s.deps.Store.DeleteAgentTask(ctx, in.ID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("任务不存在")
			}
			return nil, huma.Error500InternalServerError(err.Error())
		}
		if s.deps.EventHub != nil {
			if sum, err := s.deps.Store.GetAgentSummary(ctx); err == nil {
				s.deps.EventHub.Publish("agent.summary.updated", sum)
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
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		userEntry, agentEntry, derr := s.deps.AgentManager.AddComment(
			ctx, in.ID, in.Body.Content, in.Body.MentionedAgent, in.Body.ApprovalMode,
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
