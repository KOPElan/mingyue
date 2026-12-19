package api

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/KOPElan/mingyue/internal/store"
)

type APITokensListOutput struct {
	Body struct {
		Tokens []store.APIToken `json:"tokens"`
	}
}

type APITokenCreateInput struct {
	Body struct {
		Name       string `json:"name" minLength:"1" maxLength:"64"`
		Scope      string `json:"scope" default:"anydrop" enum:"anydrop,readonly,full"`
		ExpireDays int    `json:"expire_days" default:"0" minimum:"0" maximum:"3650"`
	}
}

type APITokenCreateOutput struct {
	Body store.CreateAPITokenResult
}

type APITokenIDInput struct {
	ID int64 `path:"id"`
}

type AnydropConnectInfoOutput struct {
	Body struct {
		LANIPs []string `json:"lan_ips"`
	}
}

func (s *Server) registerTokenRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listAPITokens",
		Method:      http.MethodGet,
		Path:        "/api/v1/auth/tokens",
		Summary:     "列出当前用户的个人访问令牌 (PAT)",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, _ *struct{}) (*APITokensListOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if tokenScopeFromContext(ctx) != "" {
			return nil, huma.Error403Forbidden("请使用浏览器会话管理访问令牌")
		}
		tokens, err := s.deps.Store.ListAPITokens(ctx, u.ID)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取访问令牌失败")
		}
		out := &APITokensListOutput{}
		out.Body.Tokens = tokens
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "createAPIToken",
		Method:      http.MethodPost,
		Path:        "/api/v1/auth/tokens",
		Summary:     "签发新的个人访问令牌 (明文仅展示一次，适用于手机快捷指令与脚本)",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, in *APITokenCreateInput) (*APITokenCreateOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if tokenScopeFromContext(ctx) != "" {
			return nil, huma.Error403Forbidden("请使用浏览器会话签发访问令牌")
		}
		start := time.Now()
		res, err := s.deps.Store.CreateAPIToken(ctx, u.ID, in.Body.Name, in.Body.Scope, in.Body.ExpireDays)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		s.recordWebAudit(u.Username, "auth", "token.create", "success", "name="+in.Body.Name+" scope="+in.Body.Scope, start)
		return &APITokenCreateOutput{Body: *res}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteAPIToken",
		Method:      http.MethodDelete,
		Path:        "/api/v1/auth/tokens/{id}",
		Summary:     "立即吊销指定个人访问令牌",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, in *APITokenIDInput) (*SimpleOKOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if tokenScopeFromContext(ctx) != "" {
			return nil, huma.Error403Forbidden("请使用浏览器会话吊销访问令牌")
		}
		start := time.Now()
		if err := s.deps.Store.DeleteAPIToken(ctx, u.ID, in.ID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("访问令牌不存在")
			}
			return nil, huma.Error500InternalServerError(err.Error())
		}
		s.recordWebAudit(u.Username, "auth", "token.revoke", "success", "id="+in.IDString(), start)
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getAnydropConnectInfo",
		Method:      http.MethodGet,
		Path:        "/api/v1/anydrop/connect-info",
		Summary:     "获取宿主机局域网 IPv4 地址列表（供手机扫码直连 Anydrop）",
		Tags:        []string{"Anydrop"},
	}, func(ctx context.Context, _ *struct{}) (*AnydropConnectInfoOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		out := &AnydropConnectInfoOutput{}
		out.Body.LANIPs = detectLANIPv4s()
		return out, nil
	})
}

func (in APITokenIDInput) IDString() string {
	return strconv.FormatInt(in.ID, 10)
}

func detectLANIPv4s() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return []string{}
	}
	ips := make([]string, 0, 4)
	seen := make(map[string]bool)
	for _, ifa := range ifaces {
		if ifa.Flags&net.FlagUp == 0 || ifa.Flags&net.FlagLoopback != 0 {
			continue
		}
		lower := strings.ToLower(ifa.Name)
		if strings.HasPrefix(lower, "docker") || strings.HasPrefix(lower, "br-") || strings.HasPrefix(lower, "veth") || strings.HasPrefix(lower, "virbr") {
			continue
		}
		addrs, err := ifa.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil {
				continue
			}
			ip4 := ip.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			s := ip4.String()
			if !seen[s] {
				seen[s] = true
				ips = append(ips, s)
			}
		}
	}
	return ips
}
