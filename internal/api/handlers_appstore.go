package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/KOPElan/mingyue/internal/appstore"
	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/helper"
	"github.com/KOPElan/mingyue/internal/store"
)

const appStoreSourcesSettingKey = "appstore.sources"

type appStoreRuntime struct {
	mu      sync.RWMutex
	baseDir string
	sources map[string]sourceStatus
	catalog map[string][]appstore.AppSummary
	loaded  bool
}

type sourceStatus struct {
	appCount     int
	lastSyncedAt string
	syncing      bool
	lastError    string
}

func (s *Server) ensureAppStore() *appStoreRuntime {
	if s.appStore != nil {
		return s.appStore
	}
	baseDir := ""
	if s.deps.Paths.DBPath != "" && s.deps.Paths.DBPath != ":memory:" {
		baseDir = filepath.Dir(s.deps.Paths.DBPath)
	} else {
		baseDir = filepath.Join(".", "data")
	}
	rt := &appStoreRuntime{
		baseDir: filepath.Join(baseDir, "appstore", "cache"),
		sources: make(map[string]sourceStatus),
		catalog: make(map[string][]appstore.AppSummary),
	}
	s.appStore = rt
	return rt
}

func (s *Server) loadStoreSources(ctx context.Context) []appstore.Source {
	sources := appstore.DefaultSources()
	if s.deps.Store != nil {
		if raw, ok, err := s.deps.Store.GetSetting(ctx, appStoreSourcesSettingKey); err == nil && ok && strings.TrimSpace(raw) != "" {
			var saved []appstore.Source
			if err := json.Unmarshal([]byte(raw), &saved); err == nil && len(saved) > 0 {
				sources = saved
			}
		}
	}

	rt := s.ensureAppStore()
	rt.mu.RLock()
	loaded := rt.loaded
	rt.mu.RUnlock()
	if !loaded {
		rt.mu.Lock()
		for _, src := range sources {
			if items, err := appstore.LoadCachedCatalog(filepath.Join(rt.baseDir, src.ID)); err == nil {
				rt.catalog[src.ID] = items
				st := rt.sources[src.ID]
				st.appCount = len(items)
				if info, statErr := os.Stat(filepath.Join(rt.baseDir, src.ID, "catalog.json")); statErr == nil {
					st.lastSyncedAt = info.ModTime().UTC().Format(time.RFC3339)
				}
				rt.sources[src.ID] = st
			}
		}
		rt.loaded = true
		rt.mu.Unlock()
	}

	rt.mu.RLock()
	for i := range sources {
		if st, ok := rt.sources[sources[i].ID]; ok {
			sources[i].AppCount = st.appCount
			sources[i].LastSyncedAt = st.lastSyncedAt
			sources[i].Syncing = st.syncing
			sources[i].LastError = st.lastError
		}
	}
	rt.mu.RUnlock()
	return sources
}

func (s *Server) saveStoreSources(ctx context.Context, sources []appstore.Source) error {
	clean := make([]appstore.Source, 0, len(sources))
	for _, src := range sources {
		clean = append(clean, appstore.Source{
			ID:      src.ID,
			Name:    src.Name,
			RepoURL: src.RepoURL,
			Branch:  src.Branch,
			Enabled: src.Enabled,
			BuiltIn: src.BuiltIn,
		})
	}
	raw, err := json.Marshal(clean)
	if err != nil {
		return err
	}
	return s.deps.Store.SetSetting(ctx, appStoreSourcesSettingKey, string(raw))
}

type AppStoreSourcesOutput struct {
	Body struct {
		Sources []appstore.Source `json:"sources"`
		Syncing bool              `json:"syncing"`
	}
}

type AddAppStoreSourceInput struct {
	Body struct {
		Name    string `json:"name" minLength:"1"`
		RepoURL string `json:"repo_url" minLength:"1"`
		Branch  string `json:"branch" default:"main"`
	}
}

type DeleteAppStoreSourceInput struct {
	ID string `path:"id"`
}

type SyncAppStoreInput struct {
	Body struct {
		SourceID string `json:"source_id,omitempty"`
	}
}

type ListAppStoreAppsInput struct {
	Query    string `query:"q"`
	Category string `query:"category"`
	SourceID string `query:"source_id"`
	Limit    int    `query:"limit" default:"120" minimum:"1" maximum:"500"`
}

type ListAppStoreAppsOutput struct {
	Body struct {
		Items      []appstore.AppSummary `json:"items"`
		Categories []string              `json:"categories"`
		Total      int                   `json:"total"`
		Syncing    bool                  `json:"syncing"`
	}
}

type GetAppStoreDetailInput struct {
	ID string `path:"id"`
}

type AppStoreDetailOutput struct {
	Body appstore.AppDetail
}

type InstallAppStoreInput struct {
	Body struct {
		ID         string `json:"id" minLength:"1"`
		AppID      string `json:"app_id" minLength:"1"`
		HostPort   string `json:"host_port,omitempty"`
		DataRoot   string `json:"data_root,omitempty"`
		ComposeYAML string `json:"compose_yaml,omitempty"`
		AddToHome  bool   `json:"add_to_home"`
		AddToDock  bool   `json:"add_to_dock"`
		PortalHost string `json:"portal_host,omitempty"`
	}
}

type InstallAppStoreOutput struct {
	Body struct {
		StackName string `json:"stack_name"`
		Output    string `json:"output"`
		PortalURL string `json:"portal_url,omitempty"`
	}
}

func (s *Server) registerAppStoreRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listAppStoreSources",
		Method:      http.MethodGet,
		Path:        "/api/v1/appstore/sources",
		Summary:     "获取应用商店源列表及同步状态",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, _ *struct{}) (*AppStoreSourcesOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		sources := s.loadStoreSources(ctx)
		anySyncing := false
		for _, src := range sources {
			if src.Syncing {
				anySyncing = true
			}
		}
		out := &AppStoreSourcesOutput{}
		out.Body.Sources = sources
		out.Body.Syncing = anySyncing
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "addAppStoreSource",
		Method:      http.MethodPost,
		Path:        "/api/v1/appstore/sources",
		Summary:     "添加自定义 GitHub 应用商店源（兼容 CasaOS AppStore 格式）",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *AddAppStoreSourceInput) (*AppStoreSourcesOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		repoURL := strings.TrimSpace(input.Body.RepoURL)
		branch := strings.TrimSpace(input.Body.Branch)
		if branch == "" {
			branch = "main"
		}
		if _, err := appstore.BuildTarballURL(repoURL, branch); err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		sources := s.loadStoreSources(ctx)
		id := fmt.Sprintf("custom-%d", time.Now().Unix())
		sources = append(sources, appstore.Source{
			ID:      id,
			Name:    strings.TrimSpace(input.Body.Name),
			RepoURL: repoURL,
			Branch:  branch,
			Enabled: true,
			BuiltIn: false,
		})
		if err := s.saveStoreSources(ctx, sources); err != nil {
			return nil, huma.Error500InternalServerError("保存商店源失败")
		}
		out := &AppStoreSourcesOutput{}
		out.Body.Sources = s.loadStoreSources(ctx)
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteAppStoreSource",
		Method:      http.MethodDelete,
		Path:        "/api/v1/appstore/sources/{id}",
		Summary:     "移除自定义应用商店源",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *DeleteAppStoreSourceInput) (*AppStoreSourcesOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		sources := s.loadStoreSources(ctx)
		next := make([]appstore.Source, 0, len(sources))
		for _, src := range sources {
			if src.ID == input.ID {
				if src.BuiltIn {
					return nil, huma.Error400BadRequest("内置商店源不可删除")
				}
				continue
			}
			next = append(next, src)
		}
		if err := s.saveStoreSources(ctx, next); err != nil {
			return nil, huma.Error500InternalServerError("保存商店源失败")
		}
		rt := s.ensureAppStore()
		rt.mu.Lock()
		delete(rt.catalog, input.ID)
		delete(rt.sources, input.ID)
		rt.mu.Unlock()
		_ = os.RemoveAll(filepath.Join(rt.baseDir, input.ID))

		out := &AppStoreSourcesOutput{}
		out.Body.Sources = s.loadStoreSources(ctx)
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "syncAppStore",
		Method:      http.MethodPost,
		Path:        "/api/v1/appstore/sync",
		Summary:     "异步拉取/更新应用商店仓库（支持单个或全部）",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *SyncAppStoreInput) (*AppStoreSourcesOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		sources := s.loadStoreSources(ctx)
		rt := s.ensureAppStore()
		targets := make([]appstore.Source, 0)
		for _, src := range sources {
			if input.Body.SourceID != "" && src.ID != input.Body.SourceID {
				continue
			}
			if !src.Enabled {
				continue
			}
			rt.mu.Lock()
			st := rt.sources[src.ID]
			if !st.syncing {
				st.syncing = true
				st.lastError = ""
				rt.sources[src.ID] = st
				targets = append(targets, src)
			}
			rt.mu.Unlock()
		}
		if len(targets) > 0 {
			go s.runAppStoreSync(targets)
		}
		out := &AppStoreSourcesOutput{}
		out.Body.Sources = s.loadStoreSources(ctx)
		out.Body.Syncing = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listAppStoreApps",
		Method:      http.MethodGet,
		Path:        "/api/v1/appstore/apps",
		Summary:     "检索已缓存的应用商店应用目录",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *ListAppStoreAppsInput) (*ListAppStoreAppsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		sources := s.loadStoreSources(ctx)
		rt := s.ensureAppStore()
		anySyncing := false
		for _, src := range sources {
			if src.Syncing {
				anySyncing = true
			}
		}

		q := strings.ToLower(strings.TrimSpace(input.Query))
		cat := strings.TrimSpace(input.Category)
		srcFilter := strings.TrimSpace(input.SourceID)
		limit := input.Limit
		if limit <= 0 || limit > 500 {
			limit = 120
		}

		catSet := make(map[string]struct{})
		matched := make([]appstore.AppSummary, 0)

		rt.mu.RLock()
		for _, src := range sources {
			if srcFilter != "" && src.ID != srcFilter {
				continue
			}
			for _, item := range rt.catalog[src.ID] {
				if item.Category != "" {
					catSet[item.Category] = struct{}{}
				}
				if cat != "" && cat != "ALL" && item.Category != cat {
					continue
				}
				if q != "" {
					hay := strings.ToLower(item.Title + " " + item.TitleZH + " " + item.Tagline + " " + item.TaglineZH + " " + item.Category + " " + item.Slug)
					if !strings.Contains(hay, q) {
						continue
					}
				}
				matched = append(matched, item)
			}
		}
		rt.mu.RUnlock()

		cats := make([]string, 0, len(catSet))
		for c := range catSet {
			cats = append(cats, c)
		}
		sort.Strings(cats)

		total := len(matched)
		if len(matched) > limit {
			matched = matched[:limit]
		}
		out := &ListAppStoreAppsOutput{}
		out.Body.Items = matched
		out.Body.Categories = cats
		out.Body.Total = total
		out.Body.Syncing = anySyncing
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getAppStoreAppDetail",
		Method:      http.MethodGet,
		Path:        "/api/v1/appstore/apps/{id}",
		Summary:     "获取单个应用商店应用详情与原始 docker-compose.yml",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *GetAppStoreDetailInput) (*AppStoreDetailOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		parts := strings.SplitN(input.ID, ":", 2)
		if len(parts) != 2 {
			return nil, huma.Error400BadRequest("无效的应用 ID")
		}
		sourceID, slug := parts[0], parts[1]
		if !appstore.IsValidSlug(sourceID) || !appstore.IsValidSlug(slug) {
			return nil, huma.Error400BadRequest("无效的应用标识")
		}

		_ = s.loadStoreSources(ctx)
		rt := s.ensureAppStore()
		rt.mu.RLock()
		var found *appstore.AppSummary
		for _, item := range rt.catalog[sourceID] {
			if item.Slug == slug {
				cp := item
				found = &cp
				break
			}
		}
		rt.mu.RUnlock()
		if found == nil {
			return nil, huma.Error404NotFound("未找到该应用")
		}
		rawCompose, err := os.ReadFile(filepath.Join(rt.baseDir, sourceID, slug, "docker-compose.yml"))
		if err != nil {
			return nil, huma.Error404NotFound("未找到该应用的 Compose 模板")
		}
		return &AppStoreDetailOutput{Body: appstore.AppDetail{
			AppSummary:  *found,
			ComposeYAML: string(rawCompose),
		}}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "installAppStoreApp",
		Method:      http.MethodPost,
		Path:        "/api/v1/appstore/install",
		Summary:     "一键部署应用商店 Compose 应用（可选同步发布到门户桌面/Dock）",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *InstallAppStoreInput) (*InstallAppStoreOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if !bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "docker") {
			return nil, huma.Error403Forbidden("请先在终端启用 Docker 特权模块：sudo mingyue feature enable docker")
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 客户端未配置")
		}

		parts := strings.SplitN(input.Body.ID, ":", 2)
		if len(parts) != 2 {
			return nil, huma.Error400BadRequest("无效的应用 ID")
		}
		sourceID, slug := parts[0], parts[1]
		if !appstore.IsValidSlug(sourceID) || !appstore.IsValidSlug(slug) {
			return nil, huma.Error400BadRequest("无效的应用标识")
		}

		_ = s.loadStoreSources(ctx)
		rt := s.ensureAppStore()
		rt.mu.RLock()
		var meta *appstore.AppSummary
		for _, item := range rt.catalog[sourceID] {
			if item.Slug == slug {
				cp := item
				meta = &cp
				break
			}
		}
		rt.mu.RUnlock()
		if meta == nil {
			return nil, huma.Error404NotFound("未找到该应用")
		}

		rawYAML := strings.TrimSpace(input.Body.ComposeYAML)
		if rawYAML == "" {
			b, err := os.ReadFile(filepath.Join(rt.baseDir, sourceID, slug, "docker-compose.yml"))
			if err != nil {
				return nil, huma.Error404NotFound("读取 Compose 模板失败")
			}
			rawYAML = string(b)
		}

		rendered := appstore.RenderCompose(rawYAML, input.Body.AppID, meta.PortMap, strings.TrimSpace(input.Body.HostPort), input.Body.DataRoot)

		var cmdResp helper.DockerCommandOutput
		params := map[string]any{
			"name":    strings.TrimSpace(input.Body.AppID),
			"content": rendered,
			"deploy":  true,
		}
		if err := s.deps.HelperClient.Call(ctx, u.Username, "docker.compose.save", params, &cmdResp); err != nil {
			return nil, huma.Error500InternalServerError("部署 Compose 失败: " + err.Error())
		}

		out := &InstallAppStoreOutput{}
		out.Body.StackName = strings.TrimSpace(input.Body.AppID)
		out.Body.Output = cmdResp.Output

		port := strings.TrimSpace(input.Body.HostPort)
		if port == "" {
			port = meta.PortMap
		}
		host := strings.TrimSpace(input.Body.PortalHost)
		if host == "" {
			host = "127.0.0.1"
		}
		if port != "" {
			out.Body.PortalURL = fmt.Sprintf("%s://%s:%s%s", meta.Scheme, host, port, meta.IndexPath)
		}

		if (input.Body.AddToHome || input.Body.AddToDock) && out.Body.PortalURL != "" {
			title := meta.TitleZH
			if title == "" {
				title = meta.Title
			}
			sub := meta.TaglineZH
			if sub == "" {
				sub = meta.Tagline
			}
			icon := "di:" + strings.ToLower(slug)
			isHome := input.Body.AddToHome
			_, _ = s.deps.Store.CreateApp(ctx, store.PortalAppInput{
				Title:     title,
				Subtitle:  sub,
				URL:       out.Body.PortalURL,
				Icon:      icon,
				Accent:    "white",
				Category:  meta.Category,
				OpenMode:  "new_tab",
				IsHome:    &isHome,
				IsDock:    input.Body.AddToDock,
				SortOrder: 80,
			})
		}

		return out, nil
	})
}

func (s *Server) runAppStoreSync(targets []appstore.Source) {
	rt := s.ensureAppStore()
	for _, src := range targets {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		items, err := appstore.SyncSource(ctx, src, filepath.Join(rt.baseDir, src.ID))
		cancel()

		rt.mu.Lock()
		st := rt.sources[src.ID]
		st.syncing = false
		if err != nil {
			st.lastError = err.Error()
		} else {
			rt.catalog[src.ID] = items
			st.appCount = len(items)
			st.lastSyncedAt = time.Now().UTC().Format(time.RFC3339)
			st.lastError = ""
		}
		rt.sources[src.ID] = st
		rt.mu.Unlock()
	}
}

func (s *Server) handleAppStoreAsset(w http.ResponseWriter, r *http.Request) {
	sourceID := chi.URLParam(r, "sourceId")
	slug := chi.URLParam(r, "slug")
	filename := strings.ToLower(chi.URLParam(r, "filename"))
	if !appstore.IsValidSlug(sourceID) || !appstore.IsValidSlug(slug) || strings.Contains(filename, "..") || strings.Contains(filename, "/") {
		http.NotFound(w, r)
		return
	}
	rt := s.ensureAppStore()
	fullPath := filepath.Join(rt.baseDir, sourceID, slug, filename)
	f, err := os.Open(fullPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()

	switch filepath.Ext(filename) {
	case ".svg":
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	case ".png":
		w.Header().Set("Content-Type", "image/png")
	case ".webp":
		w.Header().Set("Content-Type", "image/webp")
	case ".jpg", ".jpeg":
		w.Header().Set("Content-Type", "image/jpeg")
	default:
		http.NotFound(w, r)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = io.Copy(w, f)
}
