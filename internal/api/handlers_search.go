package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/KOPElan/mingyue/internal/store"
	"github.com/danielgtaylor/huma/v2"
)

type SearchRecordsInput struct {
	Body struct {
		Query string `json:"query" minLength:"1" maxLength:"64"`
	}
}

type SearchRecordsOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         struct {
		AgentsEnabled bool               `json:"agents_enabled"`
		Items         []store.SearchItem `json:"items" nullable:"false"`
	}
}

func (s *Server) registerSearchRoutes() {
	// POST keeps private search terms out of URLs and access logs.
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "searchRecords", Method: http.MethodPost, Path: "/api/v1/search",
		Summary: "搜索当前账号的备忘录和已启用的 Agent Hub 项目及任务", Tags: []string{"Search"}, MaxBodyBytes: 2048,
	}, func(ctx context.Context, in *SearchRecordsInput) (*SearchRecordsOutput, error) {
		user, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		out := &SearchRecordsOutput{CacheControl: "private, no-store"}
		out.Body.AgentsEnabled = s.requireAgentsFeature() == nil
		out.Body.Items, err = s.deps.Store.SearchRecords(ctx, user.ID, in.Body.Query, out.Body.AgentsEnabled)
		// A feature may be locked while SQLite is waiting for a connection.
		if err == nil && out.Body.AgentsEnabled && s.requireAgentsFeature() != nil {
			out.Body.AgentsEnabled = false
			out.Body.Items, err = s.deps.Store.SearchRecords(ctx, user.ID, in.Body.Query, false)
		}
		switch {
		case errors.Is(err, store.ErrInvalidSearchQuery):
			return nil, huma.Error422UnprocessableEntity("请输入 1 到 64 个字符的搜索词")
		case ctx.Err() != nil:
			return nil, huma.Error408RequestTimeout("搜索已取消或超时")
		case err != nil:
			return nil, huma.Error500InternalServerError("搜索失败")
		}
		return out, nil
	})
}
