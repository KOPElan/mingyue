package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/KOPElan/mingyue/internal/platform"
	"github.com/KOPElan/mingyue/internal/store"
)

type MetricsHistoryOutput struct {
	Body struct {
		Points []platform.MetricPoint `json:"points"`
	}
}

type NotificationsListInput struct {
	Limit int `query:"limit" default:"50" minimum:"1" maximum:"200"`
}

type NotificationsListOutput struct {
	Body struct {
		UnreadCount int                  `json:"unread_count"`
		Items       []store.Notification `json:"items"`
	}
}

type NotificationsReadInput struct {
	Body struct {
		IDs []int64 `json:"ids,omitempty"`
		All bool    `json:"all,omitempty"`
	}
}

type NotificationsClearInput struct {
	ReadOnly bool `query:"read_only" default:"false"`
}

type AlertSettingsInput struct {
	Body store.AlertSettings
}

type AlertSettingsOutput struct {
	Body store.AlertSettings
}

type AlertTestOutput struct {
	Body struct {
		OK      bool   `json:"ok"`
		Message string `json:"message"`
	}
}

func (s *Server) registerNotificationRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getSystemMetricsHistory",
		Method:      http.MethodGet,
		Path:        "/api/v1/system/metrics/history",
		Summary:     "获取最近 60 个采样点的 CPU / 内存 / 磁盘 / 实时网速历史曲线",
		Tags:        []string{"System"},
	}, func(ctx context.Context, _ *struct{}) (*MetricsHistoryOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		pts := s.deps.Monitor.History()
		if len(pts) == 0 {
			_ = s.deps.Monitor.Collect(ctx)
			pts = s.deps.Monitor.History()
		}
		out := &MetricsHistoryOutput{}
		out.Body.Points = pts
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listNotifications",
		Method:      http.MethodGet,
		Path:        "/api/v1/notifications",
		Summary:     "获取站内通知列表与未读数量",
		Tags:        []string{"Notifications"},
	}, func(ctx context.Context, in *NotificationsListInput) (*NotificationsListOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		items, unread, err := s.deps.Store.ListNotifications(ctx, in.Limit)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取通知失败")
		}
		out := &NotificationsListOutput{}
		out.Body.UnreadCount = unread
		out.Body.Items = items
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "markNotificationsRead",
		Method:      http.MethodPost,
		Path:        "/api/v1/notifications/read",
		Summary:     "将指定或全部站内通知标记为已读",
		Tags:        []string{"Notifications"},
	}, func(ctx context.Context, in *NotificationsReadInput) (*SimpleOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if !in.Body.All {
			if len(in.Body.IDs) == 0 || len(in.Body.IDs) > 200 {
				return nil, huma.Error400BadRequest("请选择 1 到 200 条通知")
			}
			for _, id := range in.Body.IDs {
				if id <= 0 {
					return nil, huma.Error400BadRequest("无效的通知 ID")
				}
			}
		}
		if err := s.deps.Store.MarkNotificationsRead(ctx, in.Body.IDs, in.Body.All); err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}
		s.deps.EventHub.Publish("notification.changed", struct{}{})
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "clearNotifications",
		Method:      http.MethodDelete,
		Path:        "/api/v1/notifications",
		Summary:     "清空站内通知（支持仅清空已读）",
		Tags:        []string{"Notifications"},
	}, func(ctx context.Context, in *NotificationsClearInput) (*SimpleOKOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.deps.Store.ClearNotifications(ctx, in.ReadOnly); err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}
		s.deps.EventHub.Publish("notification.changed", struct{}{})
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getAlertSettings",
		Method:      http.MethodGet,
		Path:        "/api/v1/notifications/settings",
		Summary:     "获取资源告警阈值与外部 Webhook 转发配置",
		Tags:        []string{"Notifications"},
	}, func(ctx context.Context, _ *struct{}) (*AlertSettingsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		cfg, err := s.deps.Store.GetAlertSettings(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取告警配置失败")
		}
		return &AlertSettingsOutput{Body: cfg}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "updateAlertSettings",
		Method:      http.MethodPut,
		Path:        "/api/v1/notifications/settings",
		Summary:     "更新资源告警阈值与外部 Webhook 转发配置",
		Tags:        []string{"Notifications"},
	}, func(ctx context.Context, in *AlertSettingsInput) (*AlertSettingsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		saved, err := s.deps.Store.SaveAlertSettings(ctx, in.Body)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &AlertSettingsOutput{Body: saved}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "sendTestNotification",
		Method:      http.MethodPost,
		Path:        "/api/v1/notifications/test",
		Summary:     "发送一条测试站内通知并实测 Webhook 转发通道",
		Tags:        []string{"Notifications"},
	}, func(ctx context.Context, _ *struct{}) (*AlertTestOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		msg, err := s.deps.Notifier.SendTest(ctx)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &AlertTestOutput{}
		out.Body.OK = true
		out.Body.Message = msg
		return out, nil
	})
}
