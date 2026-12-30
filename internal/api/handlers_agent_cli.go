package api

import (
	"context"
	"net/http"

	"github.com/KOPElan/mingyue/internal/service/agents"
	"github.com/danielgtaylor/huma/v2"
)

type CLIInstallInput struct {
	Body struct {
		CLIType string `json:"cli_type" enum:"codex,copilot,antigravity"`
		Confirm bool   `json:"confirm"`
	}
}
type CLIInstallOutput struct{ Body agents.CLIInstallStatus }

type AgentModelsInput struct {
	CLIType string `query:"cli_type" required:"true" enum:"codex,copilot,antigravity"`
	Refresh bool   `query:"refresh"`
}
type AgentModelsOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         agents.ModelCatalog
}

func (s *Server) registerAgentCLIRoutes() {
	manager := s.deps.AgentManager
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listAgentModels", Method: http.MethodGet, Path: "/api/v1/agents/models", Summary: "查询指定 CLI 的模型与思考强度", Tags: []string{"Agents"},
	}, func(ctx context.Context, in *AgentModelsInput) (*AgentModelsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		result, err := manager.ModelCatalog(ctx, in.CLIType, in.Refresh)
		if err != nil {
			return nil, huma.Error500InternalServerError("无法获取模型列表")
		}
		return &AgentModelsOutput{CacheControl: "no-store", Body: result}, nil
	})
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "installAgentCLI", Method: http.MethodPost, Path: "/api/v1/agents/install", Summary: "确认在 Web 服务账号下安装指定官方 CLI", Tags: []string{"Agents"},
	}, func(ctx context.Context, in *CLIInstallInput) (*CLIInstallOutput, error) {
		user, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if err := s.requireAgentsFeature(); err != nil {
			return nil, err
		}
		if !in.Body.Confirm {
			return nil, huma.Error400BadRequest("请确认安装")
		}
		status, err := manager.StartCLIInstallWithProgress(ctx, in.Body.CLIType, s.jobs.CLIProgress(user.ID, in.Body.CLIType))
		if err != nil {
			return nil, huma.Error409Conflict("目前无法开始安装，请刷新安装状态")
		}
		return &CLIInstallOutput{Body: status}, nil
	})
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "agentCLIInstallStatus", Method: http.MethodGet, Path: "/api/v1/agents/install", Summary: "查询官方 CLI 安装进度", Tags: []string{"Agents"},
	}, func(ctx context.Context, _ *struct{}) (*CLIInstallOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		return &CLIInstallOutput{Body: manager.InstallStatus()}, nil
	})
}
