package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/KOPElan/mingyue/internal/store"
)

type PortalHomeOutput struct {
	Body struct {
		Settings store.PortalSettings `json:"settings"`
		Apps     []store.PortalApp    `json:"apps"`
	}
}

type UpdatePortalSettingsInput struct {
	Body store.PortalSettings
}

type PortalSettingsOutput struct {
	Body store.PortalSettings
}

type CreatePortalAppInput struct {
	Body store.PortalAppInput
}

type UpdatePortalAppInput struct {
	ID   int64 `path:"id"`
	Body store.PortalAppInput
}

type DeletePortalAppInput struct {
	ID int64 `path:"id"`
}

type SinglePortalAppOutput struct {
	Body store.PortalApp
}

func (s *Server) registerPortalRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getPortalHome",
		Method:      http.MethodGet,
		Path:        "/api/v1/portal/home",
		Summary:     "获取个人门户桌面配置、应用卡片与底部 Dock 列表",
		Tags:        []string{"Portal"},
	}, func(ctx context.Context, _ *struct{}) (*PortalHomeOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		settings, err := s.deps.Store.GetPortalSettings(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取门户配置失败")
		}
		apps, err := s.deps.Store.ListApps(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取门户快捷应用失败")
		}
		out := &PortalHomeOutput{}
		out.Body.Settings = settings
		out.Body.Apps = apps
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "updatePortalSettings",
		Method:      http.MethodPut,
		Path:        "/api/v1/portal/settings",
		Summary:     "更新个人门户标题、问候语与时钟样式",
		Tags:        []string{"Portal"},
	}, func(ctx context.Context, in *UpdatePortalSettingsInput) (*PortalSettingsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		updated, err := s.deps.Store.UpdatePortalSettings(ctx, in.Body)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &PortalSettingsOutput{Body: updated}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "createPortalApp",
		Method:      http.MethodPost,
		Path:        "/api/v1/portal/apps",
		Summary:     "新增门户桌面快捷方式或 Dock 图标",
		Tags:        []string{"Portal"},
	}, func(ctx context.Context, in *CreatePortalAppInput) (*SinglePortalAppOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		created, err := s.deps.Store.CreateApp(ctx, in.Body)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &SinglePortalAppOutput{Body: *created}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "updatePortalApp",
		Method:      http.MethodPut,
		Path:        "/api/v1/portal/apps/{id}",
		Summary:     "编辑门户桌面快捷方式或 Dock 固定状态",
		Tags:        []string{"Portal"},
	}, func(ctx context.Context, in *UpdatePortalAppInput) (*SinglePortalAppOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		updated, err := s.deps.Store.UpdateApp(ctx, in.ID, in.Body)
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("快捷应用不存在")
		}
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &SinglePortalAppOutput{Body: *updated}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deletePortalApp",
		Method:      http.MethodDelete,
		Path:        "/api/v1/portal/apps/{id}",
		Summary:     "删除门户桌面快捷方式",
		Tags:        []string{"Portal"},
	}, func(ctx context.Context, in *DeletePortalAppInput) (*SimpleOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		err := s.deps.Store.DeleteApp(ctx, in.ID)
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("快捷应用不存在")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("删除失败")
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})
}
