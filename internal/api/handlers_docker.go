package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/helper"
)

type DockerSummaryOutput struct {
	Body struct {
		Enabled         bool                     `json:"enabled"`
		HelperReachable bool                     `json:"helper_reachable"`
		Installed       bool                     `json:"installed"`
		Running         bool                     `json:"running"`
		ServerVersion   string                   `json:"server_version,omitempty"`
		Containers      []helper.DockerContainer `json:"containers"`
		Images          []helper.DockerImage     `json:"images"`
		ErrorMessage    string                   `json:"error_message,omitempty"`
	}
}

type DockerContainerActionInput struct {
	ID     string `path:"id"`
	Action string `path:"action" enum:"start,stop,restart,remove"`
}

type DockerContainerLogsInput struct {
	ID   string `path:"id"`
	Tail int    `query:"tail" default:"150" minimum:"10" maximum:"1000"`
}

type DockerContainerLogsOutput struct {
	Body helper.DockerLogsResult
}

type DockerImageRemoveInput struct {
	ID    string `path:"id"`
	Force bool   `query:"force" default:"false"`
}

type DockerStatsOutput struct {
	Body struct {
		Stats []helper.DockerContainerStats `json:"stats"`
	}
}

type DockerImagePullInput struct {
	Body struct {
		Image string `json:"image" minLength:"1"`
	}
}

type DockerCommandResp struct {
	Body helper.DockerCommandOutput
}

type DockerComposeListOutput struct {
	Body struct {
		Stacks []helper.DockerComposeStack `json:"stacks"`
	}
}

type DockerComposeNameInput struct {
	Name string `path:"name"`
}

type DockerComposeStackOutput struct {
	Body helper.DockerComposeStack
}

type DockerComposeDeployInput struct {
	Body struct {
		Name    string `json:"name" minLength:"1"`
		Content string `json:"content" minLength:"1"`
		Deploy  bool   `json:"deploy"`
		Pull    bool   `json:"pull,omitempty"`
	}
}

type DockerComposeDeleteInput struct {
	Name        string `path:"name"`
	ExpectedDir string `query:"expected_dir" doc:"用户确认的托管目录，若已变化则取消删除"`
}

type DockerComposeActionInput struct {
	Name   string `path:"name"`
	Action string `path:"action" enum:"up,stop,down,restart,pull"`
}

func (s *Server) registerDockerRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getDockerSummary",
		Method:      http.MethodGet,
		Path:        "/api/v1/docker/summary",
		Summary:     "通过特权 Helper 获取宿主机 Docker 容器与镜像全量视图",
		Tags:        []string{"Docker"},
	}, func(ctx context.Context, _ *struct{}) (*DockerSummaryOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}

		out := &DockerSummaryOutput{}
		out.Body.Enabled = bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "docker")
		out.Body.Containers = []helper.DockerContainer{}
		out.Body.Images = []helper.DockerImage{}

		if !out.Body.Enabled {
			return out, nil
		}
		if s.deps.HelperClient == nil {
			out.Body.ErrorMessage = "特权 Helper 客户端未配置"
			return out, nil
		}

		cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		var summary helper.DockerSummary
		if err := s.deps.HelperClient.Call(cctx, u.Username, "docker.summary", nil, &summary); err != nil {
			var rpcErr *helper.RPCError
			if errors.As(err, &rpcErr) {
				out.Body.HelperReachable = true
				out.Body.ErrorMessage = rpcErr.Message
				return out, nil
			}
			out.Body.HelperReachable = false
			out.Body.ErrorMessage = "无法连接到特权 Helper UNIX Socket: " + err.Error()
			return out, nil
		}

		out.Body.HelperReachable = true
		out.Body.Installed = summary.Installed
		out.Body.Running = summary.Running
		out.Body.ServerVersion = summary.ServerVersion
		out.Body.Containers = summary.Containers
		out.Body.Images = summary.Images
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "controlDockerContainer",
		Method:      http.MethodPost,
		Path:        "/api/v1/docker/containers/{id}/{action}",
		Summary:     "受控执行容器启动、停止、重启或删除操作（走特权 Helper 审计通道）",
		Tags:        []string{"Docker"},
	}, func(ctx context.Context, in *DockerContainerActionInput) (*SimpleOKOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		cctx, cancel := context.WithTimeout(ctx, 45*time.Second)
		defer cancel()
		var res map[string]any
		err = s.deps.HelperClient.Call(cctx, u.Username, "docker.container.action", helper.DockerActionParams{
			ContainerID: in.ID,
			Action:      in.Action,
		}, &res)
		if err != nil {
			return nil, mapHelperErr(err)
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getDockerContainerLogs",
		Method:      http.MethodGet,
		Path:        "/api/v1/docker/containers/{id}/logs",
		Summary:     "获取指定 Docker 容器最近 N 行日志（含时间戳）",
		Tags:        []string{"Docker"},
	}, func(ctx context.Context, in *DockerContainerLogsInput) (*DockerContainerLogsOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		var res helper.DockerLogsResult
		err = s.deps.HelperClient.Call(cctx, u.Username, "docker.container.logs", helper.DockerLogsParams{
			ContainerID: in.ID,
			Tail:        in.Tail,
		}, &res)
		if err != nil {
			return nil, mapHelperErr(err)
		}
		return &DockerContainerLogsOutput{Body: res}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "removeDockerImage",
		Method:      http.MethodDelete,
		Path:        "/api/v1/docker/images/{id}",
		Summary:     "清理指定的本地 Docker 镜像",
		Tags:        []string{"Docker"},
	}, func(ctx context.Context, in *DockerImageRemoveInput) (*SimpleOKOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		var res map[string]any
		err = s.deps.HelperClient.Call(cctx, u.Username, "docker.image.remove", helper.DockerImageRemoveParams{
			ImageID: in.ID,
			Force:   in.Force,
		}, &res)
		if err != nil {
			return nil, mapHelperErr(err)
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getDockerStats",
		Method:      http.MethodGet,
		Path:        "/api/v1/docker/stats",
		Summary:     "获取所有运行中 Docker 容器的实时 CPU 与内存占用",
		Tags:        []string{"Docker"},
	}, func(ctx context.Context, _ *struct{}) (*DockerStatsOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		out := &DockerStatsOutput{}
		out.Body.Stats = []helper.DockerContainerStats{}
		if !bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "docker") || s.deps.HelperClient == nil {
			return out, nil
		}
		cctx, cancel := context.WithTimeout(ctx, 12*time.Second)
		defer cancel()
		var stats []helper.DockerContainerStats
		if err := s.deps.HelperClient.Call(cctx, u.Username, "docker.stats", nil, &stats); err != nil {
			return out, nil
		}
		if stats != nil {
			out.Body.Stats = stats
		}
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "pullDockerImage",
		Method:      http.MethodPost,
		Path:        "/api/v1/docker/images/pull",
		Summary:     "拉取指定 Docker 镜像（走特权 Helper 通道）",
		Tags:        []string{"Docker"},
	}, func(ctx context.Context, in *DockerImagePullInput) (*DockerCommandResp, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		cctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
		var res helper.DockerCommandOutput
		if err := s.deps.HelperClient.Call(cctx, u.Username, "docker.image.pull", helper.DockerImagePullParams{
			Image: in.Body.Image,
		}, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		return &DockerCommandResp{Body: res}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "pruneDockerImages",
		Method:      http.MethodPost,
		Path:        "/api/v1/docker/images/prune",
		Summary:     "一键清理未使用的悬空 Docker 镜像",
		Tags:        []string{"Docker"},
	}, func(ctx context.Context, _ *struct{}) (*DockerCommandResp, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		cctx, cancel := context.WithTimeout(ctx, 35*time.Second)
		defer cancel()
		var res helper.DockerCommandOutput
		if err := s.deps.HelperClient.Call(cctx, u.Username, "docker.image.prune", nil, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		return &DockerCommandResp{Body: res}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listDockerComposeStacks",
		Method:      http.MethodGet,
		Path:        "/api/v1/docker/compose",
		Summary:     "列出宿主机托管与运行中的 Docker Compose 栈",
		Tags:        []string{"Docker"},
	}, func(ctx context.Context, _ *struct{}) (*DockerComposeListOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		out := &DockerComposeListOutput{}
		out.Body.Stacks = []helper.DockerComposeStack{}
		if !bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "docker") || s.deps.HelperClient == nil {
			return out, nil
		}
		cctx, cancel := context.WithTimeout(ctx, 12*time.Second)
		defer cancel()
		var stacks []helper.DockerComposeStack
		if err := s.deps.HelperClient.Call(cctx, u.Username, "docker.compose.list", helper.DockerComposeListParams{
			ComposeRoot: s.appsDataRoot(ctx),
		}, &stacks); err != nil {
			return nil, mapHelperErr(err)
		}
		if stacks != nil {
			out.Body.Stacks = stacks
		}
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getDockerComposeStack",
		Method:      http.MethodGet,
		Path:        "/api/v1/docker/compose/{name}",
		Summary:     "读取指定托管 Compose 栈的 compose.yml 内容",
		Tags:        []string{"Docker"},
	}, func(ctx context.Context, in *DockerComposeNameInput) (*DockerComposeStackOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		var stack helper.DockerComposeStack
		if err := s.deps.HelperClient.Call(ctx, u.Username, "docker.compose.get", helper.DockerComposeGetParams{
			Name:        in.Name,
			ComposeRoot: s.appsDataRoot(ctx),
		}, &stack); err != nil {
			return nil, mapHelperErr(err)
		}
		return &DockerComposeStackOutput{Body: stack}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deployDockerComposeStack",
		Method:      http.MethodPost,
		Path:        "/api/v1/docker/compose",
		Summary:     "保存并可选立即部署 Docker Compose 栈 (up -d)",
		Tags:        []string{"Docker"},
	}, func(ctx context.Context, in *DockerComposeDeployInput) (*DockerCommandResp, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		cctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
		var res helper.DockerCommandOutput
		if err := s.deps.HelperClient.Call(cctx, u.Username, "docker.compose.deploy", helper.DockerComposeDeployParams{
			Name:        in.Body.Name,
			Content:     in.Body.Content,
			ComposeRoot: s.appsDataRoot(ctx),
			Deploy:      in.Body.Deploy,
			Pull:        in.Body.Pull,
		}, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		return &DockerCommandResp{Body: res}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "actionDockerComposeStack",
		Method:      http.MethodPost,
		Path:        "/api/v1/docker/compose/{name}/{action}",
		Summary:     "对指定 Compose 栈执行 up / stop / down / restart / pull",
		Tags:        []string{"Docker"},
	}, func(ctx context.Context, in *DockerComposeActionInput) (*DockerCommandResp, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		cctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
		var res helper.DockerCommandOutput
		if err := s.deps.HelperClient.Call(cctx, u.Username, "docker.compose.action", helper.DockerComposeActionParams{
			Name:        in.Name,
			Action:      in.Action,
			ComposeRoot: s.appsDataRoot(ctx),
		}, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		return &DockerCommandResp{Body: res}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteDockerComposeStack",
		Method:      http.MethodDelete,
		Path:        "/api/v1/docker/compose/{name}",
		Summary:     "停止并永久删除指定 Compose 栈的托管目录及其数据",
		Tags:        []string{"Docker"},
	}, func(ctx context.Context, in *DockerComposeDeleteInput) (*DockerCommandResp, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		cctx, cancel := context.WithTimeout(ctx, 50*time.Second)
		defer cancel()
		var res helper.DockerCommandOutput
		if err := s.deps.HelperClient.Call(cctx, u.Username, "docker.compose.delete", helper.DockerComposeDeleteParams{
			ExpectedDir: in.ExpectedDir,
			Name:        in.Name,
			ComposeRoot: s.appsDataRoot(ctx),
		}, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		return &DockerCommandResp{Body: res}, nil
	})
}

func mapHelperErr(err error) error {
	var rpcErr *helper.RPCError
	if errors.As(err, &rpcErr) {
		switch rpcErr.Code {
		case helper.ErrCodeFeatureLocked:
			return huma.Error403Forbidden(rpcErr.Message)
		case helper.ErrCodeInvalidParams:
			return huma.Error400BadRequest(rpcErr.Message)
		default:
			return huma.Error500InternalServerError(rpcErr.Message)
		}
	}
	return huma.Error503ServiceUnavailable("特权 Helper 连接失败: " + err.Error())
}
