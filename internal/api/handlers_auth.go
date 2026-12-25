package api

import (
	"context"
	"errors"
	"net/http"
	"runtime"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/KOPElan/mingyue/internal/audit"
	"github.com/KOPElan/mingyue/internal/config"
	"github.com/KOPElan/mingyue/internal/store"
)

type HealthOutput struct {
	Body struct {
		Status      string `json:"status"`
		Version     string `json:"version"`
		OS          string `json:"os"`
		Arch        string `json:"arch"`
		ServerID    string `json:"server_id,omitempty"`
		PortalTitle string `json:"portal_title,omitempty"`
	}
}

func (s *Server) registerHealthRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getHealth",
		Method:      http.MethodGet,
		Path:        "/api/v1/health",
		Summary:     "服务健康与版本检查",
		Tags:        []string{"System"},
	}, func(ctx context.Context, _ *struct{}) (*HealthOutput, error) {
		out := &HealthOutput{}
		out.Body.Status = "ok"
		out.Body.Version = config.Version
		out.Body.OS = runtime.GOOS
		out.Body.Arch = runtime.GOARCH
		serverID, portalTitle := s.serverIdentity(ctx)
		out.Body.ServerID = serverID
		out.Body.PortalTitle = portalTitle
		return out, nil
	})
}

type AuthStatusOutput struct {
	Body struct {
		Initialized   bool        `json:"initialized"`
		Authenticated bool        `json:"authenticated"`
		User          *store.User `json:"user,omitempty"`
	}
}

type SetupInput struct {
	Body struct {
		Username    string `json:"username" minLength:"2" maxLength:"32" doc:"管理员登录用户名"`
		DisplayName string `json:"display_name,omitempty" maxLength:"48" doc:"显示昵称"`
		Password    string `json:"password" minLength:"8" maxLength:"128" doc:"登录密码（至少 8 位）"`
		PortalTitle string `json:"portal_title,omitempty" maxLength:"64" doc:"个人门户标题"`
	}
}

type AuthSessionOutput struct {
	SetCookie string `header:"Set-Cookie"`
	Body      struct {
		User *store.User `json:"user"`
	}
}

type LoginInput struct {
	UserAgent     string `header:"User-Agent"`
	XForwardedFor string `header:"X-Forwarded-For"`
	Body          struct {
		Username string `json:"username" minLength:"1"`
		Password string `json:"password" minLength:"1"`
	}
}

type LogoutInput struct {
	Cookie string `cookie:"mingyue_session"`
}

type LogoutOutput struct {
	SetCookie string `header:"Set-Cookie"`
	Body      struct {
		OK bool `json:"ok"`
	}
}

type ChangePasswordInput struct {
	Body struct {
		CurrentPassword string `json:"current_password" minLength:"1"`
		NewPassword     string `json:"new_password" minLength:"8" maxLength:"128"`
	}
}

type SimpleOKOutput struct {
	Body struct {
		OK bool `json:"ok"`
	}
}

func (s *Server) registerAuthRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getAuthStatus",
		Method:      http.MethodGet,
		Path:        "/api/v1/auth/status",
		Summary:     "查询系统是否已完成首次初始化与当前会话登录态",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, _ *struct{}) (*AuthStatusOutput, error) {
		initOK, err := s.deps.Store.IsInitialized(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("查询初始化状态失败")
		}
		u := userFromContext(ctx)
		out := &AuthStatusOutput{}
		out.Body.Initialized = initOK
		out.Body.Authenticated = u != nil
		out.Body.User = u
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "initializeSetup",
		Method:      http.MethodPost,
		Path:        "/api/v1/auth/setup",
		Summary:     "首次启动 30 秒初始化向导：创建管理员并自动登录",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, in *SetupInput) (*AuthSessionOutput, error) {
		user, err := s.deps.Store.InitializeSetup(ctx, store.SetupParams{
			Username:    in.Body.Username,
			DisplayName: in.Body.DisplayName,
			Password:    in.Body.Password,
			PortalTitle: in.Body.PortalTitle,
		})
		if errors.Is(err, store.ErrAlreadyInitialized) {
			return nil, huma.Error409Conflict("系统已完成初始化，请直接登录")
		}
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}

		token, expiresAt, err := s.deps.Store.CreateSession(ctx, user.ID, "setup-wizard", "local", 14*24*time.Hour)
		if err != nil {
			return nil, huma.Error500InternalServerError("创建会话失败")
		}
		if s.deps.AuditLogger != nil {
			_ = s.deps.AuditLogger.Record(audit.Entry{
				Actor:  user.Username,
				Source: "web",
				Action: "auth.setup",
				Status: "success",
			})
		}

		out := &AuthSessionOutput{
			SetCookie: buildSessionCookie(token, expiresAt),
		}
		out.Body.User = user
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "login",
		Method:      http.MethodPost,
		Path:        "/api/v1/auth/login",
		Summary:     "管理员账号密码登录",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, in *LoginInput) (*AuthSessionOutput, error) {
		user, err := s.deps.Store.Authenticate(ctx, in.Body.Username, in.Body.Password)
		if errors.Is(err, store.ErrNotInitialized) {
			return nil, huma.Error412PreconditionFailed("系统尚未初始化，请先完成设置向导")
		}
		if errors.Is(err, store.ErrInvalidCredentials) {
			if s.deps.AuditLogger != nil {
				_ = s.deps.AuditLogger.Record(audit.Entry{
					Actor:  in.Body.Username,
					Source: "web",
					Action: "auth.login",
					Status: "denied",
					Detail: "invalid credentials",
				})
			}
			return nil, huma.Error401Unauthorized("用户名或密码错误")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("登录验证失败")
		}

		token, expiresAt, err := s.deps.Store.CreateSession(ctx, user.ID, in.UserAgent, in.XForwardedFor, 14*24*time.Hour)
		if err != nil {
			return nil, huma.Error500InternalServerError("创建登录会话失败")
		}
		if s.deps.AuditLogger != nil {
			_ = s.deps.AuditLogger.Record(audit.Entry{
				Actor:  user.Username,
				Source: "web",
				Action: "auth.login",
				Status: "success",
			})
		}

		out := &AuthSessionOutput{
			SetCookie: buildSessionCookie(token, expiresAt),
		}
		out.Body.User = user
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "logout",
		Method:      http.MethodPost,
		Path:        "/api/v1/auth/logout",
		Summary:     "退出登录并销毁服务端会话",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, in *LogoutInput) (*LogoutOutput, error) {
		if in.Cookie != "" {
			_ = s.deps.Store.DeleteSession(ctx, in.Cookie)
		}
		clearCookie := (&http.Cookie{
			Name:     sessionCookieName,
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   -1,
		}).String()
		out := &LogoutOutput{SetCookie: clearCookie}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "changePassword",
		Method:      http.MethodPost,
		Path:        "/api/v1/auth/password",
		Summary:     "修改当前登录管理员密码",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, in *ChangePasswordInput) (*SimpleOKOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if err := s.deps.Store.ChangePassword(ctx, u.ID, in.Body.CurrentPassword, in.Body.NewPassword); err != nil {
			if errors.Is(err, store.ErrInvalidCredentials) {
				return nil, huma.Error400BadRequest("当前密码输入不正确")
			}
			return nil, huma.Error400BadRequest(err.Error())
		}
		if s.deps.AuditLogger != nil {
			_ = s.deps.AuditLogger.Record(audit.Entry{
				Actor:  u.Username,
				Source: "web",
				Action: "auth.password_change",
				Status: "success",
			})
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})
}

func buildSessionCookie(token string, expiresAt time.Time) string {
	c := &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	return c.String()
}
