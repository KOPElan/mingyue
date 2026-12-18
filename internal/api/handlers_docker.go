package api

import (
	"context"
	"errors"
	"net/http"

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

		var summary helper.DockerSummary
		if err := s.deps.HelperClient.Call(ctx, u.Username, "docker.summary", nil, &summary); err != nil {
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
		var res map[string]any
		err = s.deps.HelperClient.Call(ctx, u.Username, "docker.container.action", helper.DockerActionParams{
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
		var res helper.DockerLogsResult
		err = s.deps.HelperClient.Call(ctx, u.Username, "docker.container.logs", helper.DockerLogsParams{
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
		var res map[string]any
		err = s.deps.HelperClient.Call(ctx, u.Username, "docker.image.remove", helper.DockerImageRemoveParams{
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
