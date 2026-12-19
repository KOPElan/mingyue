package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/KOPElan/mingyue/internal/audit"
	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/helper"
	"github.com/KOPElan/mingyue/internal/platform"
)

type SystemOverviewOutput struct {
	Body platform.SystemSnapshot
}

type SystemFeaturesOutput struct {
	Body struct {
		Distro          bootstrap.DistroInfo      `json:"distro"`
		FeaturesFile    string                    `json:"features_file"`
		HelperSocket    string                    `json:"helper_socket"`
		HelperReachable bool                      `json:"helper_reachable"`
		HelperEUID      int                       `json:"helper_euid"`
		Features        []bootstrap.FeatureStatus `json:"features"`
	}
}

type ProbeFeatureInput struct {
	ID string `path:"id" doc:"特权模块 ID (docker / disk / samba / nfs / network / ops / terminal)"`
}

type ProbeFeatureOutput struct {
	Body struct {
		FeatureID string         `json:"feature_id"`
		OK        bool           `json:"ok"`
		Message   string         `json:"message"`
		Details   map[string]any `json:"details,omitempty"`
	}
}

type AuditListInput struct {
	Limit int `query:"limit" default:"30" minimum:"1" maximum:"200"`
}

type AuditListOutput struct {
	Body struct {
		Entries []audit.Entry `json:"entries"`
	}
}

func (s *Server) registerSystemRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getSystemOverview",
		Method:      http.MethodGet,
		Path:        "/api/v1/system/overview",
		Summary:     "获取宿主机 CPU、内存、磁盘及实时上下行网速快照",
		Tags:        []string{"System"},
	}, func(ctx context.Context, _ *struct{}) (*SystemOverviewOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		snap := s.deps.Monitor.Collect(ctx)
		return &SystemOverviewOutput{Body: snap}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getSystemFeatures",
		Method:      http.MethodGet,
		Path:        "/api/v1/system/features",
		Summary:     "查询特权 Helper 连通性与 5 大特权模块的环境体检及启用状态",
		Tags:        []string{"System"},
	}, func(ctx context.Context, _ *struct{}) (*SystemFeaturesOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		features, distro, err := bootstrap.InspectAll(s.deps.Paths.FeaturesFile)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		out := &SystemFeaturesOutput{}
		out.Body.Distro = distro
		out.Body.FeaturesFile = s.deps.Paths.FeaturesFile
		out.Body.HelperSocket = s.deps.Paths.HelperSocket
		out.Body.HelperEUID = -1
		out.Body.Features = features

		if s.deps.HelperClient != nil {
			pingCtx, cancel := context.WithTimeout(ctx, 1200*time.Millisecond)
			defer cancel()
			if ping, err := s.deps.HelperClient.Ping(pingCtx); err == nil && ping != nil && ping.Alive {
				out.Body.HelperReachable = true
				out.Body.HelperEUID = ping.EUID
			}
		}
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "probePrivilegedFeature",
		Method:      http.MethodPost,
		Path:        "/api/v1/system/features/{id}/probe",
		Summary:     "通过 UNIX Socket 向特权 Helper 发起模块通道实测校验",
		Tags:        []string{"System"},
	}, func(ctx context.Context, in *ProbeFeatureInput) (*ProbeFeatureOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if _, ok := bootstrap.FindSpec(in.ID); !ok {
			return nil, huma.Error404NotFound("未知的特权模块: " + in.ID)
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 客户端未配置")
		}

		var details map[string]any
		callErr := s.deps.HelperClient.Call(ctx, u.Username, in.ID+".probe", nil, &details)
		out := &ProbeFeatureOutput{}
		out.Body.FeatureID = in.ID

		if callErr != nil {
			var rpcErr *helper.RPCError
			if errors.As(callErr, &rpcErr) && rpcErr.Code == helper.ErrCodeFeatureLocked {
				out.Body.OK = false
				out.Body.Message = rpcErr.Message
				return out, nil
			}
			out.Body.OK = false
			out.Body.Message = "特权 Helper 未运行或连接失败 (" + callErr.Error() + ")"
			return out, nil
		}

		out.Body.OK = true
		out.Body.Message = "特权 Helper UNIX Socket 通道验证通过！"
		out.Body.Details = details
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getPrivilegedAuditLogs",
		Method:      http.MethodGet,
		Path:        "/api/v1/system/audit",
		Summary:     "获取最近的安全认证与特权 Helper 审计日志",
		Tags:        []string{"System"},
	}, func(ctx context.Context, in *AuditListInput) (*AuditListOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		var entries []audit.Entry
		if s.deps.AuditLogger != nil {
			var err error
			entries, err = s.deps.AuditLogger.Recent(in.Limit)
			if err != nil {
				return nil, huma.Error500InternalServerError("读取审计日志失败")
			}
		}
		if entries == nil {
			entries = []audit.Entry{}
		}
		out := &AuditListOutput{}
		out.Body.Entries = entries
		return out, nil
	})
}
