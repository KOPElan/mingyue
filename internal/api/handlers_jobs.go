package api

import (
	"context"
	"net/http"

	"github.com/KOPElan/mingyue/internal/store"
	"github.com/danielgtaylor/huma/v2"
)

type BackgroundJobsOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         struct {
		Items []store.BackgroundJob `json:"items"`
	}
}

func (s *Server) registerJobRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listBackgroundJobs", Method: http.MethodGet, Path: "/api/v1/jobs",
		Summary: "查看当前账号的进行中作业和最近 30 条结果", Tags: []string{"Jobs"},
	}, func(ctx context.Context, _ *struct{}) (*BackgroundJobsOutput, error) {
		user, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		items, err := s.deps.Store.ListBackgroundJobs(ctx, user.ID)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取后台作业失败")
		}
		out := &BackgroundJobsOutput{CacheControl: "no-store"}
		out.Body.Items = items
		return out, nil
	})
}
