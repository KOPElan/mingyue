package api

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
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
	// Order remote source edits with refresh reservations, never with downloads.
	sourceMu      sync.Mutex
	mu            sync.RWMutex
	baseDir       string // <dataDir>/appstore/cache
	localDir      string // <dataDir>/appstore/local
	sources       map[string]sourceStatus
	catalog       map[string][]appstore.AppSummary
	loadOnce      sync.Once
	downloadSlots chan struct{}
}

type sourceStatus struct {
	catalogVersion string
	lastSyncedAt   time.Time
	cancelSync     context.CancelFunc
	syncDone       <-chan struct{} // Unique to each download reservation.
	lastError      string
}

func (s *Server) ensureAppStore() *appStoreRuntime {
	if s.appStore != nil {
		return s.appStore
	}
	dataDir := ""
	if s.deps.Paths.DBPath != "" && s.deps.Paths.DBPath != ":memory:" {
		dataDir = filepath.Dir(s.deps.Paths.DBPath)
	} else {
		dataDir = filepath.Join(".", "data")
	}
	rt := &appStoreRuntime{
		baseDir:       filepath.Join(dataDir, "appstore", "cache"),
		localDir:      filepath.Join(dataDir, "appstore", "local"),
		sources:       make(map[string]sourceStatus),
		catalog:       make(map[string][]appstore.AppSummary),
		downloadSlots: make(chan struct{}, 3),
	}
	s.appStore = rt
	return rt
}

func normalizeSourceAdapter(a string) string {
	key := strings.ToLower(strings.TrimSpace(a))
	if key == "" {
		return "native"
	}
	return key
}

func (s *Server) localStoreDir(src appstore.Source) string {
	if p := strings.TrimSpace(src.LocalPath); p != "" {
		return filepath.Clean(p)
	}
	rt := s.ensureAppStore()
	return filepath.Join(rt.localDir, src.ID)
}

func (s *Server) composeFilePath(src appstore.Source, slug string) string {
	rt := s.ensureAppStore()
	if normalizeSourceAdapter(src.Adapter) == "local" {
		return filepath.Join(s.localStoreDir(src), "apps", slug, "docker-compose.yml")
	}
	return filepath.Join(rt.baseDir, src.ID, slug, "docker-compose.yml")
}

func (s *Server) loadStoreConfig(ctx context.Context) []appstore.Source {
	sources := appstore.DefaultSources()
	if s.deps.Store != nil {
		if raw, ok, err := s.deps.Store.GetSetting(ctx, appStoreSourcesSettingKey); err == nil && ok && strings.TrimSpace(raw) != "" {
			var saved []appstore.Source
			if err := json.Unmarshal([]byte(raw), &saved); err == nil && len(saved) > 0 {
				sources = saved
			}
		}
	}
	for i := range sources {
		if sources[i].Adapter == "" {
			if sources[i].ID == "casaos-community" {
				sources[i].Adapter = "casaos"
			} else {
				sources[i].Adapter = "native"
			}
		}
	}

	rt := s.ensureAppStore()
	rt.loadOnce.Do(func() {
		for _, src := range sources {
			dir := filepath.Join(rt.baseDir, src.ID)
			index := "catalog.json"
			var items []appstore.AppSummary
			var err error
			if normalizeSourceAdapter(src.Adapter) == "local" {
				dir = s.localStoreDir(src)
				index = "index.json"
				items, err = appstore.LoadLocalApps(src, dir)
			} else {
				items, err = appstore.LoadCachedCatalog(dir)
			}
			if err != nil {
				continue
			}
			rt.catalog[src.ID] = items
			st := sourceStatus{catalogVersion: catalogVersion(items, dir)}
			if info, err := os.Stat(filepath.Join(dir, index)); err == nil {
				st.lastSyncedAt = info.ModTime()
			}
			rt.sources[src.ID] = st
		}
	})
	return sources
}

// An unchanged refresh advances the clock, not the catalog version.
func catalogVersion(items []appstore.AppSummary, dir string) string {
	h := sha256.New()
	enc := json.NewEncoder(h)
	_ = enc.Encode(items)
	_ = enc.Encode(appstore.LoadCategories(filepath.Join(dir, "categories.json")))
	return fmt.Sprintf("%x", h.Sum(nil))
}

func (st sourceStatus) refreshDue(now time.Time) bool {
	return st.cancelSync == nil && (st.lastSyncedAt.IsZero() || now.Sub(st.lastSyncedAt) > 24*time.Hour)
}

// Read the source counts and versions under the same lock as the app list.
func (rt *appStoreRuntime) fillStatusLocked(sources []appstore.Source) {
	for i := range sources {
		src := &sources[i]
		st := rt.sources[src.ID]
		src.AppCount = len(rt.catalog[src.ID])
		src.CatalogVersion = st.catalogVersion
		if !st.lastSyncedAt.IsZero() {
			src.LastSyncedAt = st.lastSyncedAt.UTC().Format(time.RFC3339)
		}
		src.Syncing = st.cancelSync != nil
		src.LastError = st.lastError
	}
}

func (s *Server) loadStoreSources(ctx context.Context) []appstore.Source {
	sources := s.loadStoreConfig(ctx)
	rt := s.ensureAppStore()
	rt.mu.RLock()
	rt.fillStatusLocked(sources)
	rt.mu.RUnlock()
	return sources
}

func (s *Server) saveStoreSources(ctx context.Context, sources []appstore.Source) error {
	clean := make([]appstore.Source, 0, len(sources))
	for _, src := range sources {
		clean = append(clean, appstore.Source{
			ID:              src.ID,
			Name:            src.Name,
			Adapter:         normalizeSourceAdapter(src.Adapter),
			RepoURL:         src.RepoURL,
			Branch:          src.Branch,
			LocalPath:       src.LocalPath,
			GitRemote:       src.GitRemote,
			GitBranch:       src.GitBranch,
			Enabled:         src.Enabled,
			BuiltIn:         src.BuiltIn,
			LastIndexedAt:   src.LastIndexedAt,
			LastPulledAt:    src.LastPulledAt,
			LastPushedAt:    src.LastPushedAt,
			LastPublishedAt: src.LastPublishedAt,
		})
	}
	raw, err := json.Marshal(clean)
	if err != nil {
		return err
	}
	return s.deps.Store.SetSetting(ctx, appStoreSourcesSettingKey, string(raw))
}

// Local Git and indexing operations can outlive a remote source edit. Apply
// just their fields to the latest config, without holding sourceMu during I/O.
// A nil update creates a new local store.
func (s *Server) saveLocalStoreChange(ctx context.Context, src appstore.Source, update func(*appstore.Source)) error {
	rt := s.ensureAppStore()
	rt.sourceMu.Lock()
	defer rt.sourceMu.Unlock()
	sources := s.loadStoreConfig(ctx)
	for i, current := range sources {
		if current.ID != src.ID {
			continue
		}
		if update == nil {
			return huma.Error409Conflict("商店标识已存在")
		}
		if normalizeSourceAdapter(current.Adapter) != "local" || current.LocalPath != src.LocalPath {
			return store.ErrNotFound
		}
		update(&sources[i])
		return s.saveStoreSources(ctx, sources)
	}
	if update != nil {
		return store.ErrNotFound
	}
	if err := s.saveStoreSources(ctx, append(sources, src)); err != nil {
		return huma.Error500InternalServerError("保存商店源失败")
	}
	return nil
}

// Caller holds rt.mu. Canceled workers cannot publish or clear a newer reservation.
func (rt *appStoreRuntime) forgetSourceLocked(id string) {
	if cancel := rt.sources[id].cancelSync; cancel != nil {
		cancel()
	}
	delete(rt.catalog, id)
	delete(rt.sources, id)
}

// The caller holds sourceMu. Serialize the config switch with publication, but
// never wait for network I/O. Detach the entire old cache before saving the new
// config so even a restart cannot mistake its catalog timestamp for a fresh one.
func (s *Server) replaceRemoteStore(ctx context.Context, sources []appstore.Source, id string) error {
	if !appstore.IsValidSlug(id) {
		return fmt.Errorf("无效的商店标识")
	}
	rt := s.ensureAppStore()
	live := filepath.Join(rt.baseDir, id)
	var retired string
	defer func() {
		if retired != "" {
			_ = os.RemoveAll(retired)
		}
	}()
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if _, err := os.Lstat(live); err == nil {
		retired, err = os.MkdirTemp(rt.baseDir, ".retired-")
		if err != nil {
			return err
		}
		if err := os.Rename(live, filepath.Join(retired, "cache")); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	if err := s.saveStoreSources(ctx, sources); err != nil {
		if retired != "" {
			if restoreErr := os.Rename(filepath.Join(retired, "cache"), live); restoreErr != nil {
				retired = "" // Preserve the detached cache for recovery.
				return fmt.Errorf("%w; 恢复原缓存失败: %v", err, restoreErr)
			}
		}
		return err
	}
	rt.forgetSourceLocked(id)
	return nil
}

func (s *Server) refreshLocalStoreCatalog(src appstore.Source) {
	rt := s.ensureAppStore()
	dir := s.localStoreDir(src)
	items, err := appstore.LoadLocalApps(src, dir)
	rt.mu.Lock()
	st := rt.sources[src.ID]
	if err != nil {
		st.lastError = err.Error()
	} else {
		rt.catalog[src.ID] = items
		st.catalogVersion = catalogVersion(items, dir)
		st.lastSyncedAt = time.Now()
		st.lastError = ""
	}
	rt.sources[src.ID] = st
	rt.mu.Unlock()
}

func findSourceByID(sources []appstore.Source, id string) (appstore.Source, bool) {
	for _, src := range sources {
		if src.ID == id {
			return src, true
		}
	}
	return appstore.Source{}, false
}

type AppStoreAdaptersOutput struct {
	Body struct {
		Adapters []appstore.AdapterInfo `json:"adapters"`
	}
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
		Adapter string `json:"adapter,omitempty"`
		RepoURL string `json:"repo_url" minLength:"1"`
		Branch  string `json:"branch" default:"main"`
	}
}

type UpdateAppStoreSourceInput struct {
	ID   string `path:"id"`
	Body struct {
		Name    *string `json:"name,omitempty"`
		Adapter *string `json:"adapter,omitempty"`
		RepoURL *string `json:"repo_url,omitempty"`
		Branch  *string `json:"branch,omitempty"`
		Enabled *bool   `json:"enabled,omitempty"`
	}
}

type DeleteAppStoreSourceInput struct {
	ID string `path:"id"`
}

type SyncAppStoreInput struct {
	Body struct {
		SourceID    string `json:"source_id,omitempty"`
		OnlyIfStale bool   `json:"only_if_stale,omitempty"`
	}
}

type ListAppStoreAppsInput struct {
	Query    string `query:"q"`
	Category string `query:"category"`
	SourceID string `query:"source_id"`
	Limit    int    `query:"limit" default:"24" minimum:"1" maximum:"500"`
	Offset   int    `query:"offset" default:"0" minimum:"0"`
}

type ListAppStoreAppsOutput struct {
	Body struct {
		Sources        []appstore.Source      `json:"sources"`
		RefreshDue     bool                   `json:"refresh_due"`
		Items          []appstore.AppSummary  `json:"items"`
		Categories     []string               `json:"categories"`
		CategoriesMeta []appstore.CategoryDef `json:"categories_meta"`
		CategoryCounts map[string]int         `json:"category_counts"`
		AllCount       int                    `json:"all_count"`
		Total          int                    `json:"total"`
		Syncing        bool                   `json:"syncing"`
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
		PreparationID     string            `json:"preparation_id,omitempty"`
		ID                string            `json:"id" minLength:"1"`
		AppID             string            `json:"app_id" minLength:"1"`
		HostPort          string            `json:"host_port,omitempty"`
		DataRoot          string            `json:"data_root,omitempty"`
		ComposeYAML       string            `json:"compose_yaml,omitempty"`
		AddToHome         bool              `json:"add_to_home"`
		AddToDock         bool              `json:"add_to_dock"`
		PortalHost        string            `json:"portal_host,omitempty"`
		Vars              map[string]string `json:"vars,omitempty"`
		RollbackOnFailure bool              `json:"rollback_on_failure,omitempty"`
		CreatedDirs       []string          `json:"created_dirs,omitempty"`
	}
}

type PreflightAppStoreInput struct {
	Body struct {
		ID          string            `json:"id" minLength:"1"`
		AppID       string            `json:"app_id" minLength:"1"`
		HostPort    string            `json:"host_port,omitempty"`
		DataRoot    string            `json:"data_root,omitempty"`
		ComposeYAML string            `json:"compose_yaml,omitempty"`
		Vars        map[string]string `json:"vars,omitempty"`
	}
}

type PreflightAppStoreOutput struct {
	Body struct {
		StackName       string   `json:"stack_name"`
		StackDirExists  bool     `json:"stack_dir_exists"`
		MissingBindDirs []string `json:"missing_bind_dirs"`
	}
}

type PrepareAppStoreDirsInput struct {
	Body struct {
		AppID    string   `json:"app_id" minLength:"1"`
		DataRoot string   `json:"data_root,omitempty"`
		Paths    []string `json:"paths"`
	}
}

type PrepareAppStoreDirsOutput struct {
	Body struct {
		PreparationID   string   `json:"preparation_id,omitempty"`
		CreatedDirs     []string `json:"created_dirs"`
		StackDirCreated bool     `json:"stack_dir_created"`
	}
}

type InstallAppStoreOutput struct {
	Body struct {
		StackName string `json:"stack_name"`
		Output    string `json:"output"`
		PortalURL string `json:"portal_url,omitempty"`
	}
}

type CreateLocalStoreInput struct {
	Body struct {
		ID        string `json:"id,omitempty"`
		Name      string `json:"name" minLength:"1"`
		LocalPath string `json:"local_path,omitempty"`
		GitRemote string `json:"git_remote,omitempty"`
		GitBranch string `json:"git_branch,omitempty"`
	}
}

type ImportLocalStoreInput struct {
	Body struct {
		Mode      string `json:"mode" minLength:"1"` // "dir" | "git"
		ID        string `json:"id,omitempty"`
		Name      string `json:"name,omitempty"`
		LocalPath string `json:"local_path" minLength:"1"`
		GitRemote string `json:"git_remote,omitempty"`
		GitBranch string `json:"git_branch,omitempty"`
	}
}

type LocalStoreInfoOutput struct {
	Body struct {
		Source    appstore.Source    `json:"source"`
		LocalPath string             `json:"local_path"`
		Git       appstore.GitStatus `json:"git"`
	}
}

type UpdateLocalStoreConfigInput struct {
	StoreID string `path:"storeId"`
	Body    struct {
		Name      *string `json:"name,omitempty"`
		GitRemote *string `json:"git_remote,omitempty"`
		GitBranch *string `json:"git_branch,omitempty"`
	}
}

type PublishLocalStoreInput struct {
	StoreID string `path:"storeId"`
	Body    struct {
		Message   string `json:"message,omitempty"`
		GitRemote string `json:"git_remote,omitempty"`
		GitBranch string `json:"git_branch,omitempty"`
	}
}

type LocalStoreGitOutput struct {
	Body struct {
		Output string             `json:"output"`
		Git    appstore.GitStatus `json:"git"`
	}
}

type LocalStoreAppsInput struct {
	StoreID string `path:"storeId"`
}

type LocalStoreAppsOutput struct {
	Body struct {
		StoreID   string               `json:"store_id"`
		StoreName string               `json:"store_name"`
		Items     []appstore.AppDetail `json:"items"`
	}
}

type SaveLocalStoreAppInput struct {
	StoreID string                 `path:"storeId"`
	Body    appstore.LocalAppInput `json:"body"`
}

type UpdateLocalStoreAppInput struct {
	StoreID string                 `path:"storeId"`
	Slug    string                 `path:"slug"`
	Body    appstore.LocalAppInput `json:"body"`
}

type DeleteLocalStoreAppInput struct {
	StoreID string `path:"storeId"`
	Slug    string `path:"slug"`
}

type LocalStoreAppOutput struct {
	Body struct {
		Slug  string               `json:"slug"`
		Items []appstore.AppDetail `json:"items"`
	}
}

func (s *Server) listLocalAppDetails(src appstore.Source) ([]appstore.AppDetail, error) {
	dir := s.localStoreDir(src)
	summaries, err := appstore.LoadLocalApps(src, dir)
	if err != nil {
		return nil, err
	}
	details := make([]appstore.AppDetail, 0, len(summaries))
	for _, item := range summaries {
		raw, _ := os.ReadFile(filepath.Join(dir, "apps", item.Slug, "docker-compose.yml"))
		details = append(details, appstore.AppDetail{
			AppSummary:  item,
			ComposeYAML: string(raw),
		})
	}
	return details, nil
}

func (s *Server) activeStoreCategories(sources []appstore.Source) []appstore.CategoryDef {
	rt := s.ensureAppStore()
	if cats := appstore.LoadCategories(filepath.Join(rt.baseDir, "mingyue-official", "categories.json")); len(cats) > 0 {
		return cats
	}
	for _, src := range sources {
		if normalizeSourceAdapter(src.Adapter) == "native" {
			if cats := appstore.LoadCategories(filepath.Join(rt.baseDir, src.ID, "categories.json")); len(cats) > 0 {
				return cats
			}
		}
	}
	return appstore.DefaultCategories()
}

type AppStoreCategoriesOutput struct {
	Body struct {
		Categories []appstore.CategoryDef `json:"categories"`
	}
}

func (s *Server) storeSourceStatus(ctx context.Context) *AppStoreSourcesOutput {
	out := &AppStoreSourcesOutput{}
	out.Body.Sources = s.loadStoreSources(ctx)
	for _, src := range out.Body.Sources {
		if src.Syncing {
			out.Body.Syncing = true
			break
		}
	}
	return out
}

func (s *Server) registerAppStoreRoutes() {
	// Initialize the shared runtime before the first concurrent requests.
	s.ensureAppStore()

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listAppStoreCategories",
		Method:      http.MethodGet,
		Path:        "/api/v1/appstore/categories",
		Summary:     "获取官方受控应用分类注册表",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, _ *struct{}) (*AppStoreCategoriesOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		sources := s.loadStoreSources(ctx)
		out := &AppStoreCategoriesOutput{}
		out.Body.Categories = s.activeStoreCategories(sources)
		return out, nil
	})
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listAppStoreAdapters",
		Method:      http.MethodGet,
		Path:        "/api/v1/appstore/adapters",
		Summary:     "获取已注册的应用商店格式适配器列表",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, _ *struct{}) (*AppStoreAdaptersOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		out := &AppStoreAdaptersOutput{}
		out.Body.Adapters = appstore.ListAdapters()
		return out, nil
	})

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
		return s.storeSourceStatus(ctx), nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "addAppStoreSource",
		Method:      http.MethodPost,
		Path:        "/api/v1/appstore/sources",
		Summary:     "添加自定义远程应用商店源（可指定适配器）",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *AddAppStoreSourceInput) (*AppStoreSourcesOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		adapterID := "native"
		repoURL := strings.TrimSpace(input.Body.RepoURL)
		branch := strings.TrimSpace(input.Body.Branch)
		if branch == "" {
			branch = "main"
		}
		if _, err := appstore.BuildTarballURL(repoURL, branch); err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		rt := s.ensureAppStore()
		rt.sourceMu.Lock()
		defer rt.sourceMu.Unlock()
		sources := s.loadStoreSources(ctx)
		id := fmt.Sprintf("custom-%d", time.Now().UnixNano())
		sources = append(sources, appstore.Source{
			ID:      id,
			Name:    strings.TrimSpace(input.Body.Name),
			Adapter: adapterID,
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
		OperationID: "updateAppStoreSource",
		Method:      http.MethodPut,
		Path:        "/api/v1/appstore/sources/{id}",
		Summary:     "更新应用商店源配置（启用/禁用、名称、适配器）",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *UpdateAppStoreSourceInput) (*AppStoreSourcesOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		rt := s.ensureAppStore()
		rt.sourceMu.Lock()
		defer rt.sourceMu.Unlock()
		sources := s.loadStoreSources(ctx)
		found, replace := false, false
		for i := range sources {
			if sources[i].ID != input.ID {
				continue
			}
			found = true
			previous := sources[i]
			if input.Body.Name != nil && strings.TrimSpace(*input.Body.Name) != "" {
				sources[i].Name = strings.TrimSpace(*input.Body.Name)
			}
			if input.Body.Enabled != nil {
				if sources[i].ID == "mingyue-official" && !*input.Body.Enabled {
					return nil, huma.Error400BadRequest("官方商店源不可停用")
				}
				sources[i].Enabled = *input.Body.Enabled
			}
			if normalizeSourceAdapter(sources[i].Adapter) != "local" {
				if input.Body.Adapter != nil {
					nextAdapter := normalizeSourceAdapter(*input.Body.Adapter)
					if nextAdapter == "local" {
						return nil, huma.Error400BadRequest("远程商店源不可切换为 local 适配器")
					}
					if _, ok := appstore.GetAdapter(nextAdapter); !ok {
						return nil, huma.Error400BadRequest("不支持的商店适配器: " + nextAdapter)
					}
					sources[i].Adapter = nextAdapter
				}
				if input.Body.RepoURL != nil && strings.TrimSpace(*input.Body.RepoURL) != "" {
					br := sources[i].Branch
					if input.Body.Branch != nil && strings.TrimSpace(*input.Body.Branch) != "" {
						br = strings.TrimSpace(*input.Body.Branch)
					}
					if _, err := appstore.BuildTarballURL(strings.TrimSpace(*input.Body.RepoURL), br); err != nil {
						return nil, huma.Error400BadRequest(err.Error())
					}
					sources[i].RepoURL = strings.TrimSpace(*input.Body.RepoURL)
					sources[i].Branch = br
				} else if input.Body.Branch != nil && strings.TrimSpace(*input.Body.Branch) != "" {
					sources[i].Branch = strings.TrimSpace(*input.Body.Branch)
				}
				replace = previous.RepoURL != sources[i].RepoURL || previous.Branch != sources[i].Branch ||
					normalizeSourceAdapter(previous.Adapter) != normalizeSourceAdapter(sources[i].Adapter)
			}
			break
		}
		if !found {
			return nil, huma.Error404NotFound("未找到指定商店源")
		}
		var err error
		if replace {
			err = s.replaceRemoteStore(ctx, sources, input.ID)
		} else {
			err = s.saveStoreSources(ctx, sources)
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("保存商店源失败")
		}
		return s.storeSourceStatus(ctx), nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteAppStoreSource",
		Method:      http.MethodDelete,
		Path:        "/api/v1/appstore/sources/{id}",
		Summary:     "移除自定义或本地私有应用商店源",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *DeleteAppStoreSourceInput) (*AppStoreSourcesOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		rt := s.ensureAppStore()
		rt.sourceMu.Lock()
		defer rt.sourceMu.Unlock()
		sources := s.loadStoreSources(ctx)
		var removed *appstore.Source
		next := make([]appstore.Source, 0, len(sources))
		for _, src := range sources {
			if src.ID == input.ID {
				if src.BuiltIn {
					return nil, huma.Error400BadRequest("内置商店源不可删除")
				}
				cp := src
				removed = &cp
				continue
			}
			next = append(next, src)
		}
		if removed == nil {
			return nil, huma.Error404NotFound("未找到指定商店源")
		}
		if err := s.saveStoreSources(ctx, next); err != nil {
			return nil, huma.Error500InternalServerError("保存商店源失败")
		}
		rt.mu.Lock()
		rt.forgetSourceLocked(input.ID)
		rt.mu.Unlock()
		if normalizeSourceAdapter(removed.Adapter) == "local" {
			// 仅清理默认托管目录下的商店；用户自定义外部目录仅解除挂载，不删除用户数据。
			dir := s.localStoreDir(*removed)
			if rel, err := filepath.Rel(rt.localDir, dir); err == nil && !strings.HasPrefix(rel, "..") && rel != "." {
				_ = os.RemoveAll(dir)
			}
		} else {
			_ = os.RemoveAll(filepath.Join(rt.baseDir, input.ID))
		}

		out := &AppStoreSourcesOutput{}
		out.Body.Sources = s.loadStoreSources(ctx)
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "syncAppStore",
		Method:      http.MethodPost,
		Path:        "/api/v1/appstore/sync",
		Summary:     "异步拉取/更新远程应用商店仓库（本地商店自动刷新索引）",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *SyncAppStoreInput) (*AppStoreSourcesOutput, error) {
		user, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		rt := s.ensureAppStore()
		rt.sourceMu.Lock()
		sources := s.loadStoreConfig(ctx)
		var local []appstore.Source
		var downloads []func() bool
		// Reserve the whole batch under one lock. Concurrent refresh requests
		// must not split one batch or create jobs for already active sources.
		rt.mu.Lock()
		now := time.Now()
		for _, src := range sources {
			if !src.Enabled || (input.Body.SourceID != "" && src.ID != input.Body.SourceID) {
				continue
			}
			if normalizeSourceAdapter(src.Adapter) == "local" {
				if !input.Body.OnlyIfStale {
					local = append(local, src)
				}
				continue
			}
			st := rt.sources[src.ID]
			if st.cancelSync != nil || (input.Body.OnlyIfStale && !st.refreshDue(now)) {
				continue
			}
			// A refresh survives closing the page, but not removing or replacing its source.
			downloadCtx, cancel := context.WithCancel(context.Background())
			st.cancelSync = cancel
			st.syncDone = downloadCtx.Done()
			st.lastError = ""
			rt.sources[src.ID] = st
			downloads = append(downloads, func() bool {
				defer cancel()
				return rt.syncSource(downloadCtx, src)
			})
		}
		rt.mu.Unlock()
		rt.sourceMu.Unlock()

		if len(downloads) > 0 {
			run := s.jobs.StartStoreSync(user.ID, len(downloads))
			for _, download := range downloads {
				go func() { run.SourceDone(download()) }()
			}
		}
		for _, src := range local {
			s.refreshLocalStoreCatalog(src)
		}
		return s.storeSourceStatus(ctx), nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "createLocalAppStore",
		Method:      http.MethodPost,
		Path:        "/api/v1/appstore/local/stores",
		Summary:     "创建本地私有应用商店（自动初始化原生 Spec v1 目录与 index.json）",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *CreateLocalStoreInput) (*AppStoreSourcesOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		name := strings.TrimSpace(input.Body.Name)
		if name == "" {
			return nil, huma.Error400BadRequest("商店名称不能为空")
		}
		slug := strings.TrimSpace(input.Body.ID)
		if slug == "" {
			slug = fmt.Sprintf("local-%d", time.Now().Unix())
		} else {
			slug = "local-" + appstore.SanitizeSlug(slug)
		}
		if !appstore.IsValidSlug(slug) {
			return nil, huma.Error400BadRequest("无效的商店标识")
		}
		sources := s.loadStoreSources(ctx)
		if _, exists := findSourceByID(sources, slug); exists {
			return nil, huma.Error409Conflict("商店标识已存在")
		}
		rt := s.ensureAppStore()
		dir := strings.TrimSpace(input.Body.LocalPath)
		if dir == "" {
			dir = filepath.Join(rt.localDir, slug)
		} else {
			dir = filepath.Clean(dir)
		}
		if err := appstore.InitLocalStore(dir, name); err != nil {
			return nil, huma.Error500InternalServerError("初始化本地商店失败: " + err.Error())
		}
		gitBranch := strings.TrimSpace(input.Body.GitBranch)
		if gitBranch == "" {
			gitBranch = "main"
		}
		newSrc := appstore.Source{
			ID:        slug,
			Name:      name,
			Adapter:   "local",
			LocalPath: dir,
			GitRemote: strings.TrimSpace(input.Body.GitRemote),
			GitBranch: gitBranch,
			Enabled:   true,
			BuiltIn:   false,
		}
		if err := s.saveLocalStoreChange(ctx, newSrc, nil); err != nil {
			return nil, err
		}
		s.refreshLocalStoreCatalog(newSrc)
		out := &AppStoreSourcesOutput{}
		out.Body.Sources = s.loadStoreSources(ctx)
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "importLocalAppStore",
		Method:      http.MethodPost,
		Path:        "/api/v1/appstore/local/import",
		Summary:     "导入已有本地目录或从 Git 仓库克隆 MingYue 私有商店",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *ImportLocalStoreInput) (*AppStoreSourcesOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		mode := strings.ToLower(strings.TrimSpace(input.Body.Mode))
		dir := filepath.Clean(strings.TrimSpace(input.Body.LocalPath))
		gitRemote := strings.TrimSpace(input.Body.GitRemote)
		gitBranch := strings.TrimSpace(input.Body.GitBranch)
		if gitBranch == "" {
			gitBranch = "main"
		}

		if mode == "git" {
			cloneCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
			err := appstore.GitCloneStore(cloneCtx, gitRemote, gitBranch, dir)
			cancel()
			if err != nil {
				return nil, huma.Error400BadRequest(err.Error())
			}
		} else if mode != "dir" {
			return nil, huma.Error400BadRequest("无效的导入模式，仅支持 dir 或 git")
		}

		idx, err := appstore.ValidateLocalStoreDir(dir)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}

		name := strings.TrimSpace(input.Body.Name)
		if name == "" {
			if idx != nil && strings.TrimSpace(idx.StoreName) != "" {
				name = strings.TrimSpace(idx.StoreName)
			} else {
				name = filepath.Base(dir)
			}
		}
		slug := strings.TrimSpace(input.Body.ID)
		if slug == "" {
			slug = fmt.Sprintf("local-%d", time.Now().Unix())
		} else {
			slug = "local-" + appstore.SanitizeSlug(slug)
		}
		if !appstore.IsValidSlug(slug) {
			return nil, huma.Error400BadRequest("无效的商店标识")
		}
		sources := s.loadStoreSources(ctx)
		if _, exists := findSourceByID(sources, slug); exists {
			return nil, huma.Error409Conflict("商店标识已存在")
		}

		gitSt := appstore.GetGitStatus(ctx, dir)
		if gitRemote == "" && gitSt.RemoteURL != "" {
			gitRemote = gitSt.RemoteURL
		}
		if gitSt.Branch != "" && strings.TrimSpace(input.Body.GitBranch) == "" {
			gitBranch = gitSt.Branch
		}

		newSrc := appstore.Source{
			ID:        slug,
			Name:      name,
			Adapter:   "local",
			LocalPath: dir,
			GitRemote: gitRemote,
			GitBranch: gitBranch,
			Enabled:   true,
			BuiltIn:   false,
		}
		if err := s.saveLocalStoreChange(ctx, newSrc, nil); err != nil {
			return nil, err
		}
		s.refreshLocalStoreCatalog(newSrc)
		out := &AppStoreSourcesOutput{}
		out.Body.Sources = s.loadStoreSources(ctx)
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getLocalStoreInfo",
		Method:      http.MethodGet,
		Path:        "/api/v1/appstore/local/{storeId}/info",
		Summary:     "获取本地私有商店信息与 Git 状态",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *LocalStoreAppsInput) (*LocalStoreInfoOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		sources := s.loadStoreSources(ctx)
		src, ok := findSourceByID(sources, input.StoreID)
		if !ok || normalizeSourceAdapter(src.Adapter) != "local" {
			return nil, huma.Error404NotFound("未找到该本地私有商店")
		}
		dir := s.localStoreDir(src)
		out := &LocalStoreInfoOutput{}
		out.Body.Source = src
		out.Body.LocalPath = dir
		out.Body.Git = appstore.GetGitStatus(ctx, dir)
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "updateLocalStoreConfig",
		Method:      http.MethodPut,
		Path:        "/api/v1/appstore/local/{storeId}/config",
		Summary:     "更新本地私有商店名称与 Git 仓库配置",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *UpdateLocalStoreConfigInput) (*LocalStoreInfoOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		src, ok := findSourceByID(s.loadStoreSources(ctx), input.StoreID)
		if !ok || normalizeSourceAdapter(src.Adapter) != "local" {
			return nil, huma.Error404NotFound("未找到该本地私有商店")
		}
		if err := s.saveLocalStoreChange(ctx, src, func(dst *appstore.Source) {
			if input.Body.Name != nil && strings.TrimSpace(*input.Body.Name) != "" {
				dst.Name = strings.TrimSpace(*input.Body.Name)
			}
			if input.Body.GitRemote != nil {
				dst.GitRemote = strings.TrimSpace(*input.Body.GitRemote)
			}
			if input.Body.GitBranch != nil && strings.TrimSpace(*input.Body.GitBranch) != "" {
				dst.GitBranch = strings.TrimSpace(*input.Body.GitBranch)
			}
			src.Name, src.GitRemote, src.GitBranch = dst.Name, dst.GitRemote, dst.GitBranch
		}); err != nil {
			return nil, huma.Error500InternalServerError("保存配置失败")
		}
		dir := s.localStoreDir(src)
		out := &LocalStoreInfoOutput{}
		out.Body.Source = src
		out.Body.LocalPath = dir
		out.Body.Git = appstore.GetGitStatus(ctx, dir)
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "reindexLocalStore",
		Method:      http.MethodPost,
		Path:        "/api/v1/appstore/local/{storeId}/reindex",
		Summary:     "重建本地私有商店 index.json 索引",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *LocalStoreAppsInput) (*LocalStoreAppsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		sources := s.loadStoreSources(ctx)
		src, ok := findSourceByID(sources, input.StoreID)
		if !ok || normalizeSourceAdapter(src.Adapter) != "local" {
			return nil, huma.Error404NotFound("未找到该本地私有商店")
		}
		if _, err := appstore.RebuildLocalIndex(s.localStoreDir(src), src.Name); err != nil {
			return nil, huma.Error500InternalServerError("重建索引失败: " + err.Error())
		}
		_ = s.saveLocalStoreChange(ctx, src, func(dst *appstore.Source) {
			dst.LastIndexedAt = time.Now().UTC().Format(time.RFC3339)
		})
		s.refreshLocalStoreCatalog(src)
		items, _ := s.listLocalAppDetails(src)
		out := &LocalStoreAppsOutput{}
		out.Body.StoreID = src.ID
		out.Body.StoreName = src.Name
		out.Body.Items = items
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "publishLocalStoreGit",
		Method:      http.MethodPost,
		Path:        "/api/v1/appstore/local/{storeId}/publish",
		Summary:     "提交并推送本地私有商店到 Git 远程仓库（复用宿主机 SSH/Git 凭据）",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *PublishLocalStoreInput) (*LocalStoreGitOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		src, ok := findSourceByID(s.loadStoreSources(ctx), input.StoreID)
		if !ok || normalizeSourceAdapter(src.Adapter) != "local" {
			return nil, huma.Error404NotFound("未找到该本地私有商店")
		}
		remote := strings.TrimSpace(input.Body.GitRemote)
		if remote == "" {
			remote = strings.TrimSpace(src.GitRemote)
		}
		branch := strings.TrimSpace(input.Body.GitBranch)
		if branch == "" {
			branch = strings.TrimSpace(src.GitBranch)
		}
		if branch == "" {
			branch = "main"
		}
		if remote != src.GitRemote || branch != src.GitBranch {
			_ = s.saveLocalStoreChange(ctx, src, func(dst *appstore.Source) {
				dst.GitRemote, dst.GitBranch = remote, branch
			})
		}
		dir := s.localStoreDir(src)
		if _, err := appstore.RebuildLocalIndex(dir, src.Name); err != nil {
			return nil, huma.Error500InternalServerError("重建索引失败: " + err.Error())
		}
		_ = s.saveLocalStoreChange(ctx, src, func(dst *appstore.Source) {
			dst.LastIndexedAt = time.Now().UTC().Format(time.RFC3339)
		})
		pubCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		logOut, err := appstore.GitPublishStore(pubCtx, dir, remote, branch, input.Body.Message)
		cancel()
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}
		nowStr := time.Now().UTC().Format(time.RFC3339)
		_ = s.saveLocalStoreChange(ctx, src, func(dst *appstore.Source) {
			dst.LastPushedAt, dst.LastPublishedAt = nowStr, nowStr
		})
		out := &LocalStoreGitOutput{}
		out.Body.Output = logOut
		out.Body.Git = appstore.GetGitStatus(ctx, dir)
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "pullLocalStoreGit",
		Method:      http.MethodPost,
		Path:        "/api/v1/appstore/local/{storeId}/pull",
		Summary:     "从 Git 远程仓库拉取本地私有商店最新内容",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *LocalStoreAppsInput) (*LocalStoreGitOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		sources := s.loadStoreSources(ctx)
		src, ok := findSourceByID(sources, input.StoreID)
		if !ok || normalizeSourceAdapter(src.Adapter) != "local" {
			return nil, huma.Error404NotFound("未找到该本地私有商店")
		}
		dir := s.localStoreDir(src)
		pullCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		logOut, err := appstore.GitPullStore(pullCtx, dir, src.GitBranch)
		cancel()
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}
		_ = s.saveLocalStoreChange(ctx, src, func(dst *appstore.Source) {
			dst.LastPulledAt = time.Now().UTC().Format(time.RFC3339)
		})
		s.refreshLocalStoreCatalog(src)
		out := &LocalStoreGitOutput{}
		out.Body.Output = logOut
		out.Body.Git = appstore.GetGitStatus(ctx, dir)
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listLocalStoreApps",
		Method:      http.MethodGet,
		Path:        "/api/v1/appstore/local/{storeId}/apps",
		Summary:     "获取本地私有商店中的应用列表及 Compose 模板",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *LocalStoreAppsInput) (*LocalStoreAppsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		sources := s.loadStoreSources(ctx)
		src, ok := findSourceByID(sources, input.StoreID)
		if !ok || normalizeSourceAdapter(src.Adapter) != "local" {
			return nil, huma.Error404NotFound("未找到该本地私有商店")
		}
		items, err := s.listLocalAppDetails(src)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取本地商店失败: " + err.Error())
		}
		out := &LocalStoreAppsOutput{}
		out.Body.StoreID = src.ID
		out.Body.StoreName = src.Name
		out.Body.Items = items
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "createLocalStoreApp",
		Method:      http.MethodPost,
		Path:        "/api/v1/appstore/local/{storeId}/apps",
		Summary:     "向本地私有商店添加应用并自动重建 index.json",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *SaveLocalStoreAppInput) (*LocalStoreAppOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		sources := s.loadStoreSources(ctx)
		src, ok := findSourceByID(sources, input.StoreID)
		if !ok || normalizeSourceAdapter(src.Adapter) != "local" {
			return nil, huma.Error404NotFound("未找到该本地私有商店")
		}
		slug, err := appstore.SaveLocalApp(s.localStoreDir(src), src.Name, input.Body)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		s.refreshLocalStoreCatalog(src)
		items, _ := s.listLocalAppDetails(src)
		out := &LocalStoreAppOutput{}
		out.Body.Slug = slug
		out.Body.Items = items
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "updateLocalStoreApp",
		Method:      http.MethodPut,
		Path:        "/api/v1/appstore/local/{storeId}/apps/{slug}",
		Summary:     "更新本地私有商店中的应用并自动重建 index.json",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *UpdateLocalStoreAppInput) (*LocalStoreAppOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		sources := s.loadStoreSources(ctx)
		src, ok := findSourceByID(sources, input.StoreID)
		if !ok || normalizeSourceAdapter(src.Adapter) != "local" {
			return nil, huma.Error404NotFound("未找到该本地私有商店")
		}
		body := input.Body
		body.Slug = input.Slug
		slug, err := appstore.SaveLocalApp(s.localStoreDir(src), src.Name, body)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		s.refreshLocalStoreCatalog(src)
		items, _ := s.listLocalAppDetails(src)
		out := &LocalStoreAppOutput{}
		out.Body.Slug = slug
		out.Body.Items = items
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteLocalStoreApp",
		Method:      http.MethodDelete,
		Path:        "/api/v1/appstore/local/{storeId}/apps/{slug}",
		Summary:     "删除本地私有商店中的应用并自动重建 index.json",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *DeleteLocalStoreAppInput) (*LocalStoreAppOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		sources := s.loadStoreSources(ctx)
		src, ok := findSourceByID(sources, input.StoreID)
		if !ok || normalizeSourceAdapter(src.Adapter) != "local" {
			return nil, huma.Error404NotFound("未找到该本地私有商店")
		}
		if err := appstore.DeleteLocalApp(s.localStoreDir(src), src.Name, input.Slug); err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		s.refreshLocalStoreCatalog(src)
		items, _ := s.listLocalAppDetails(src)
		out := &LocalStoreAppOutput{}
		out.Body.Slug = input.Slug
		out.Body.Items = items
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listAppStoreApps",
		Method:      http.MethodGet,
		Path:        "/api/v1/appstore/apps",
		Summary:     "检索已缓存与本地私有商店的应用目录",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *ListAppStoreAppsInput) (*ListAppStoreAppsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		sources := s.loadStoreConfig(ctx)
		rt := s.ensureAppStore()
		out := &ListAppStoreAppsOutput{}
		out.Body.Sources = sources

		q := strings.ToLower(strings.TrimSpace(input.Query))
		cat := strings.TrimSpace(input.Category)
		srcFilter := strings.TrimSpace(input.SourceID)
		limit := input.Limit
		if limit <= 0 || limit > 500 {
			limit = 24
		}
		offset := input.Offset
		if offset < 0 {
			offset = 0
		}

		registry := s.activeStoreCategories(sources)
		catCounts := make(map[string]int)
		allCount := 0
		matched := make([]appstore.AppSummary, 0)

		rt.mu.RLock()
		rt.fillStatusLocked(sources)
		now := time.Now()
		for _, src := range sources {
			if src.Syncing {
				out.Body.Syncing = true
			}
			if src.Enabled && normalizeSourceAdapter(src.Adapter) != "local" && rt.sources[src.ID].refreshDue(now) {
				out.Body.RefreshDue = true
			}
			if !src.Enabled && srcFilter == "" {
				continue
			}
			if srcFilter != "" && src.ID != srcFilter {
				continue
			}
			for _, item := range rt.catalog[src.ID] {
				normCat := appstore.NormalizeCategory(item.Category, registry)
				if q != "" {
					hay := strings.ToLower(item.Title + " " + item.TitleZH + " " + item.Tagline + " " + item.TaglineZH + " " + item.Category + " " + normCat + " " + item.Slug)
					if !strings.Contains(hay, q) {
						continue
					}
				}
				allCount++
				catCounts[normCat]++
				if cat != "" && cat != "ALL" && normCat != cat {
					continue
				}
				cp := item
				cp.SourceName = src.Name
				cp.Category = normCat
				matched = append(matched, cp)
			}
		}
		rt.mu.RUnlock()

		cats := make([]string, 0, len(catCounts))
		catsMeta := make([]appstore.CategoryDef, 0, len(catCounts))
		for _, c := range registry {
			if catCounts[c.ID] > 0 {
				cats = append(cats, c.ID)
				catsMeta = append(catsMeta, c)
			}
		}

		total := len(matched)
		if offset > total {
			offset = total
		}
		end := offset + limit
		if end > total {
			end = total
		}
		paged := matched[offset:end]
		out.Body.Items = paged
		out.Body.Categories = cats
		out.Body.CategoriesMeta = catsMeta
		out.Body.CategoryCounts = catCounts
		out.Body.AllCount = allCount
		out.Body.Total = total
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

		sources := s.loadStoreSources(ctx)
		src, ok := findSourceByID(sources, sourceID)
		if !ok {
			return nil, huma.Error404NotFound("未找到对应商店源")
		}
		rt := s.ensureAppStore()
		rt.mu.RLock()
		var found *appstore.AppSummary
		for _, item := range rt.catalog[sourceID] {
			if item.Slug == slug {
				cp := item
				cp.SourceName = src.Name
				found = &cp
				break
			}
		}
		rt.mu.RUnlock()
		if found == nil {
			return nil, huma.Error404NotFound("未找到该应用")
		}
		rawCompose, err := os.ReadFile(s.composeFilePath(src, slug))
		if err != nil {
			return nil, huma.Error404NotFound("未找到该应用的 Compose 模板")
		}
		return &AppStoreDetailOutput{Body: appstore.AppDetail{
			AppSummary:  *found,
			ComposeYAML: string(rawCompose),
		}}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "preflightAppStoreInstall",
		Method:      http.MethodPost,
		Path:        "/api/v1/appstore/preflight",
		Summary:     "部署前只读预检长语法 bind 挂载目录是否存在（不写入磁盘、不修改 Compose）",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *PreflightAppStoreInput) (*PreflightAppStoreOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if !bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "docker") {
			return nil, huma.Error403Forbidden("请先在终端启用 Docker 特权模块：sudo mingyue feature enable docker")
		}
		stackName, err := helper.ValidateComposeName(input.Body.AppID)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		_, rendered, dataRoot, err := s.renderAppStoreCompose(ctx, input.Body.ID, stackName, input.Body.HostPort, input.Body.DataRoot, input.Body.ComposeYAML, input.Body.Vars)
		if err != nil {
			return nil, err
		}

		stackDir := filepath.Join(dataRoot, stackName)
		_, statErr := os.Stat(stackDir)
		missing := appstore.FindMissingBindDirs(rendered, stackDir)
		if missing == nil {
			missing = []string{}
		}
		out := &PreflightAppStoreOutput{}
		out.Body.StackName = stackName
		out.Body.StackDirExists = statErr == nil
		out.Body.MissingBindDirs = missing
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "prepareAppStoreDirs",
		Method:      http.MethodPost,
		Path:        "/api/v1/appstore/prepare-dirs",
		Summary:     "用户确认后显式创建缺失的 Compose 挂载目录（独立特权审计操作）",
		Tags:        []string{"AppStore"},
	}, func(ctx context.Context, input *PrepareAppStoreDirsInput) (*PrepareAppStoreDirsOutput, error) {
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
		stackName, err := helper.ValidateComposeName(input.Body.AppID)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		dataRoot := strings.TrimSpace(input.Body.DataRoot)
		if dataRoot == "" {
			dataRoot = s.appsDataRoot(ctx)
		}
		cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		var res helper.DockerComposePrepareDirsResult
		if err := s.deps.HelperClient.Call(cctx, u.Username, "docker.compose.prepare_dirs", helper.DockerComposePrepareDirsParams{
			Name:        stackName,
			ComposeRoot: dataRoot,
			Paths:       input.Body.Paths,
		}, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		if res.CreatedDirs == nil {
			res.CreatedDirs = []string{}
		}
		out := &PrepareAppStoreDirsOutput{}
		out.Body.PreparationID = res.PreparationID
		out.Body.CreatedDirs = res.CreatedDirs
		out.Body.StackDirCreated = res.StackDirCreated
		return out, nil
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

		stackName, err := helper.ValidateComposeName(input.Body.AppID)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		meta, rendered, dataRoot, err := s.renderAppStoreCompose(ctx, input.Body.ID, stackName, input.Body.HostPort, input.Body.DataRoot, input.Body.ComposeYAML, input.Body.Vars)
		if err != nil {
			return nil, err
		}

		var cmdResp helper.DockerCommandOutput
		params := helper.DockerComposeDeployParams{
			Name:          stackName,
			Content:       rendered,
			ComposeRoot:   dataRoot,
			Deploy:        true,
			PreparationID: input.Body.PreparationID,
		}
		cctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
		if err := s.deps.HelperClient.Call(cctx, u.Username, "docker.compose.deploy", params, &cmdResp); err != nil {
			return nil, huma.Error500InternalServerError("部署 Compose 失败: " + err.Error())
		}

		out := &InstallAppStoreOutput{}
		out.Body.StackName = stackName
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
			icon := resolveStorePortalIcon(meta)
			category := appstore.NormalizeCategory(meta.Category, s.activeStoreCategories(s.loadStoreSources(ctx)))
			isHome := input.Body.AddToHome
			_, _ = s.deps.Store.UpsertAppByComposeStack(ctx, store.PortalAppInput{
				Title:        title,
				Subtitle:     sub,
				URL:          out.Body.PortalURL,
				Icon:         icon,
				Accent:       "white",
				Category:     category,
				OpenMode:     "new_tab",
				IsHome:       &isHome,
				IsDock:       input.Body.AddToDock,
				SortOrder:    80,
				ComposeStack: out.Body.StackName,
				StoreAppID:   input.Body.ID,
			})
		}

		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getPortalAppStackStatuses",
		Method:      http.MethodGet,
		Path:        "/api/v1/portal/apps/status",
		Summary:     "获取商店安装应用对应的 Docker Compose 栈运行状态",
		Tags:        []string{"Portal"},
	}, func(ctx context.Context, _ *struct{}) (*struct {
		Body struct {
			Statuses map[string]string `json:"statuses"`
		}
	}, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		out := &struct {
			Body struct {
				Statuses map[string]string `json:"statuses"`
			}
		}{}
		out.Body.Statuses = make(map[string]string)
		if !bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "docker") || s.deps.HelperClient == nil {
			return out, nil
		}
		cctx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		var stacks []helper.DockerComposeStack
		if err := s.deps.HelperClient.Call(cctx, u.Username, "docker.compose.list", helper.DockerComposeListParams{
			ComposeRoot: s.appsDataRoot(ctx),
		}, &stacks); err != nil {
			return out, nil
		}
		for _, st := range stacks {
			if strings.Contains(strings.ToLower(st.Status), "running") {
				out.Body.Statuses[st.Name] = "running"
			} else {
				out.Body.Statuses[st.Name] = "stopped"
			}
		}
		return out, nil
	})
}

// Downloads outlive the store page. Limit concurrent transfers without making
// the official catalog wait for a slow community source (or vice versa).
func (rt *appStoreRuntime) syncSource(parent context.Context, src appstore.Source) bool {
	select {
	case rt.downloadSlots <- struct{}{}:
		defer func() { <-rt.downloadSlots }()
	case <-parent.Done():
		return false
	}
	ctx, cancel := context.WithTimeout(parent, 3*time.Minute)
	defer cancel()
	// Adapters finish extracting even if the request was canceled after the
	// last network read. Give each worker its own staging area and publish only
	// if the source is still current, so a reused ID never shares scratch files.
	var work, incoming, version string
	var items []appstore.AppSummary
	err := os.MkdirAll(rt.baseDir, 0o755)
	if err == nil {
		work, err = os.MkdirTemp(rt.baseDir, ".sync-")
	}
	if err == nil {
		defer func() {
			// A failed rollback leaves the previous cache outside the scratch
			// directory so it can still be recovered.
			_ = os.RemoveAll(work)
			if err == nil {
				_ = os.RemoveAll(work + ".old")
			}
		}()
		incoming = filepath.Join(work, "incoming")
		items, err = appstore.SyncSource(ctx, src, incoming)
		if err == nil {
			version = catalogVersion(items, incoming)
		}
	}

	rt.mu.Lock()
	defer rt.mu.Unlock()
	st, ok := rt.sources[src.ID]
	if !ok || parent.Err() != nil || st.syncDone != parent.Done() {
		return false // Revoked or superseded reservations must never publish.
	}
	st.cancelSync = nil
	st.syncDone = nil
	if err == nil {
		err = ctx.Err()
	}
	if err == nil {
		err = publishStoreCache(incoming, filepath.Join(rt.baseDir, src.ID), work+".old")
	}
	if err != nil {
		st.lastError = err.Error()
	} else {
		rt.catalog[src.ID] = items
		st.catalogVersion = version
		st.lastSyncedAt = time.Now()
		st.lastError = ""
	}
	rt.sources[src.ID] = st
	return err == nil
}

// Both renames are on the same filesystem under rt.mu. The caller removes
// the old catalog together with the staging area after releasing the lock.
func publishStoreCache(incoming, live, previous string) error {
	if err := os.Rename(live, previous); err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		return os.Rename(incoming, live)
	}
	if err := os.Rename(incoming, live); err != nil {
		if restoreErr := os.Rename(previous, live); restoreErr != nil {
			return fmt.Errorf("%w; 恢复原缓存失败: %v", err, restoreErr)
		}
		return err
	}
	return nil
}

func (s *Server) handleLocalStoreExport(w http.ResponseWriter, r *http.Request) {
	if userFromContext(r.Context()) == nil {
		http.Error(w, `{"title":"Unauthorized","status":401,"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}
	storeID := chi.URLParam(r, "storeId")
	if !appstore.IsValidSlug(storeID) {
		http.NotFound(w, r)
		return
	}
	sources := s.loadStoreSources(r.Context())
	src, ok := findSourceByID(sources, storeID)
	if !ok || normalizeSourceAdapter(src.Adapter) != "local" {
		http.NotFound(w, r)
		return
	}
	dir := s.localStoreDir(src)
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.zip"`, storeID))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_ = appstore.ExportLocalStoreZip(dir, w)
}

func (s *Server) handleAppStoreAsset(w http.ResponseWriter, r *http.Request) {
	sourceID := chi.URLParam(r, "sourceId")
	slug := chi.URLParam(r, "slug")
	filename := strings.ToLower(chi.URLParam(r, "filename"))
	if !appstore.IsValidSlug(sourceID) || !appstore.IsValidSlug(slug) || strings.Contains(filename, "..") || strings.Contains(filename, "/") || strings.Contains(filename, "\\") {
		http.NotFound(w, r)
		return
	}
	rt := s.ensureAppStore()
	fullPath := filepath.Join(rt.baseDir, sourceID, slug, filename)
	if _, err := os.Stat(fullPath); err != nil {
		sources := s.loadStoreSources(r.Context())
		if src, ok := findSourceByID(sources, sourceID); ok && normalizeSourceAdapter(src.Adapter) == "local" {
			localAppDir := filepath.Join(s.localStoreDir(src), "apps", slug)
			cand := filepath.Join(localAppDir, filename)
			if _, e1 := os.Stat(cand); e1 == nil {
				fullPath = cand
			} else {
				cand2 := filepath.Join(localAppDir, "screenshots", filename)
				if _, e2 := os.Stat(cand2); e2 == nil {
					fullPath = cand2
				}
			}
		}
	}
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

func isValidImageExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".png", ".svg", ".webp", ".jpg", ".jpeg":
		return true
	default:
		return false
	}
}

func (s *Server) handleLocalAppIconUpload(w http.ResponseWriter, r *http.Request) {
	if userFromContext(r.Context()) == nil {
		http.Error(w, `{"title":"Unauthorized","status":401,"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}
	storeID := chi.URLParam(r, "storeId")
	slug := chi.URLParam(r, "slug")
	if !appstore.IsValidSlug(storeID) || !appstore.IsValidSlug(slug) {
		http.Error(w, `{"detail":"无效的商店或应用标识"}`, http.StatusBadRequest)
		return
	}
	sources := s.loadStoreSources(r.Context())
	src, ok := findSourceByID(sources, storeID)
	if !ok || normalizeSourceAdapter(src.Adapter) != "local" {
		http.Error(w, `{"detail":"未找到本地私有商店"}`, http.StatusNotFound)
		return
	}
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		http.Error(w, `{"detail":"解析上传文件失败"}`, http.StatusBadRequest)
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"detail":"缺少 file 字段"}`, http.StatusBadRequest)
		return
	}
	defer file.Close()
	ext := strings.ToLower(filepath.Ext(hdr.Filename))
	if !isValidImageExt(ext) {
		http.Error(w, `{"detail":"仅支持 png / svg / webp / jpg / jpeg 图片"}`, http.StatusBadRequest)
		return
	}
	appDir := filepath.Join(s.localStoreDir(src), "apps", slug)
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		http.Error(w, `{"detail":"创建目录失败"}`, http.StatusInternalServerError)
		return
	}
	for _, oldExt := range []string{".png", ".svg", ".webp", ".jpg", ".jpeg"} {
		_ = os.Remove(filepath.Join(appDir, "icon"+oldExt))
	}
	saveName := "icon" + ext
	dst, err := os.OpenFile(filepath.Join(appDir, saveName), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		http.Error(w, `{"detail":"保存图标失败"}`, http.StatusInternalServerError)
		return
	}
	if _, err := io.Copy(dst, io.LimitReader(file, 8<<20)); err != nil {
		_ = dst.Close()
		http.Error(w, `{"detail":"写入图标失败"}`, http.StatusInternalServerError)
		return
	}
	_ = dst.Close()
	s.refreshLocalStoreCatalog(src)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"filename": saveName,
		"url":      fmt.Sprintf("/api/v1/appstore/assets/%s/%s/%s", src.ID, slug, saveName),
	})
}

func (s *Server) handleLocalAppScreenshotUpload(w http.ResponseWriter, r *http.Request) {
	if userFromContext(r.Context()) == nil {
		http.Error(w, `{"title":"Unauthorized","status":401,"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}
	storeID := chi.URLParam(r, "storeId")
	slug := chi.URLParam(r, "slug")
	if !appstore.IsValidSlug(storeID) || !appstore.IsValidSlug(slug) {
		http.Error(w, `{"detail":"无效的商店或应用标识"}`, http.StatusBadRequest)
		return
	}
	sources := s.loadStoreSources(r.Context())
	src, ok := findSourceByID(sources, storeID)
	if !ok || normalizeSourceAdapter(src.Adapter) != "local" {
		http.Error(w, `{"detail":"未找到本地私有商店"}`, http.StatusNotFound)
		return
	}
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		http.Error(w, `{"detail":"解析上传文件失败"}`, http.StatusBadRequest)
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"detail":"缺少 file 字段"}`, http.StatusBadRequest)
		return
	}
	defer file.Close()
	ext := strings.ToLower(filepath.Ext(hdr.Filename))
	if !isValidImageExt(ext) {
		http.Error(w, `{"detail":"仅支持 png / svg / webp / jpg / jpeg 图片"}`, http.StatusBadRequest)
		return
	}
	shotDir := filepath.Join(s.localStoreDir(src), "apps", slug, "screenshots")
	if err := os.MkdirAll(shotDir, 0o755); err != nil {
		http.Error(w, `{"detail":"创建目录失败"}`, http.StatusInternalServerError)
		return
	}
	saveName := fmt.Sprintf("screenshot-%d%s", time.Now().UnixMilli(), ext)
	dst, err := os.OpenFile(filepath.Join(shotDir, saveName), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		http.Error(w, `{"detail":"保存截图失败"}`, http.StatusInternalServerError)
		return
	}
	if _, err := io.Copy(dst, io.LimitReader(file, 8<<20)); err != nil {
		_ = dst.Close()
		http.Error(w, `{"detail":"写入截图失败"}`, http.StatusInternalServerError)
		return
	}
	_ = dst.Close()
	s.refreshLocalStoreCatalog(src)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"filename": saveName,
		"url":      fmt.Sprintf("/api/v1/appstore/assets/%s/%s/%s", src.ID, slug, saveName),
	})
}

func (s *Server) handleLocalAppScreenshotDelete(w http.ResponseWriter, r *http.Request) {
	if userFromContext(r.Context()) == nil {
		http.Error(w, `{"title":"Unauthorized","status":401,"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}
	storeID := chi.URLParam(r, "storeId")
	slug := chi.URLParam(r, "slug")
	filename := strings.ToLower(chi.URLParam(r, "filename"))
	if !appstore.IsValidSlug(storeID) || !appstore.IsValidSlug(slug) || strings.Contains(filename, "..") || strings.Contains(filename, "/") || strings.Contains(filename, "\\") {
		http.Error(w, `{"detail":"无效参数"}`, http.StatusBadRequest)
		return
	}
	sources := s.loadStoreSources(r.Context())
	src, ok := findSourceByID(sources, storeID)
	if !ok || normalizeSourceAdapter(src.Adapter) != "local" {
		http.Error(w, `{"detail":"未找到本地私有商店"}`, http.StatusNotFound)
		return
	}
	_ = os.Remove(filepath.Join(s.localStoreDir(src), "apps", slug, "screenshots", filename))
	s.refreshLocalStoreCatalog(src)
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"ok":true}`))
}

func resolveStorePortalIcon(meta *appstore.AppSummary) string {
	raw := strings.TrimSpace(meta.IconURL)
	if strings.HasPrefix(raw, "/api/v1/") ||
		strings.HasPrefix(raw, "https://") ||
		strings.HasPrefix(raw, "http://") ||
		strings.HasPrefix(raw, "di:") {
		return raw
	}
	return "di:" + strings.ToLower(meta.Slug)
}

func (s *Server) renderAppStoreCompose(ctx context.Context, id, appID, hostPort, dataRoot, composeYAML string, vars map[string]string) (*appstore.AppSummary, string, string, error) {
	parts := strings.SplitN(id, ":", 2)
	if len(parts) != 2 {
		return nil, "", "", huma.Error400BadRequest("无效的应用 ID")
	}
	sourceID, slug := parts[0], parts[1]
	if !appstore.IsValidSlug(sourceID) || !appstore.IsValidSlug(slug) {
		return nil, "", "", huma.Error400BadRequest("无效的应用标识")
	}

	sources := s.loadStoreSources(ctx)
	src, ok := findSourceByID(sources, sourceID)
	if !ok {
		return nil, "", "", huma.Error404NotFound("未找到对应商店源")
	}
	rt := s.ensureAppStore()
	rt.mu.RLock()
	var meta *appstore.AppSummary
	for _, item := range rt.catalog[sourceID] {
		if item.Slug == slug {
			cp := item
			cp.SourceName = src.Name
			meta = &cp
			break
		}
	}
	rt.mu.RUnlock()
	if meta == nil {
		return nil, "", "", huma.Error404NotFound("未找到该应用")
	}

	rawYAML := strings.TrimSpace(composeYAML)
	if rawYAML == "" {
		b, err := os.ReadFile(s.composeFilePath(src, slug))
		if err != nil {
			return nil, "", "", huma.Error404NotFound("读取 Compose 模板失败")
		}
		rawYAML = string(b)
	}

	for _, f := range meta.Fields {
		if !f.Required {
			continue
		}
		val := strings.TrimSpace(vars[f.Key])
		if val == "" {
			val = strings.TrimSpace(f.Default)
		}
		if val == "" {
			label := f.Label["zh_cn"]
			if label == "" {
				label = f.Label["en_us"]
			}
			if label == "" {
				label = f.Key
			}
			return nil, "", "", huma.Error400BadRequest("请填写必填配置项: " + label)
		}
	}

	resolvedRoot := strings.TrimSpace(dataRoot)
	if resolvedRoot == "" {
		resolvedRoot = s.appsDataRoot(ctx)
	}
	rendered := appstore.RenderComposeVars(rawYAML, appID, meta.PortMap, strings.TrimSpace(hostPort), resolvedRoot, meta.Fields, vars)
	return meta, rendered, resolvedRoot, nil
}
