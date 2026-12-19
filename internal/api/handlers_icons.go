package api

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
)

const (
	dashboardIconsRepoURL  = "https://github.com/homarr-labs/dashboard-icons"
	dashboardIconsTarURL   = "https://codeload.github.com/homarr-labs/dashboard-icons/tar.gz/refs/heads/main"
	dashboardIconsMetaKey  = "icons.dashboard.last_synced_at"
	maxDashboardSVGBytes   = 2 << 20 // 2 MiB per SVG safety cap
	maxDashboardIconFiles  = 15000   // safety cap against malformed archives
)

var validDashboardSlugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,127}$`)

type iconLibraryState struct {
	mu           sync.RWMutex
	dir          string
	slugs        []string
	sizeBytes    int64
	lastSyncedAt string
	syncing      bool
	lastError    string
	loaded       bool
}

func (s *Server) ensureIconState() *iconLibraryState {
	if s.iconLib != nil {
		return s.iconLib
	}
	baseDir := ""
	if s.deps.Paths.DBPath != "" && s.deps.Paths.DBPath != ":memory:" {
		baseDir = filepath.Dir(s.deps.Paths.DBPath)
	} else {
		baseDir = filepath.Join(".", "data")
	}
	st := &iconLibraryState{
		dir: filepath.Join(baseDir, "icons", "dashboard"),
	}
	s.iconLib = st
	return st
}

func (st *iconLibraryState) refreshFromDisk(ctx context.Context, s *Server) {
	entries, err := os.ReadDir(st.dir)
	slugs := make([]string, 0)
	var totalBytes int64
	if err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			if !strings.HasSuffix(name, ".svg") {
				continue
			}
			slug := strings.TrimSuffix(name, ".svg")
			if !validDashboardSlugRe.MatchString(slug) {
				continue
			}
			slugs = append(slugs, slug)
			if info, statErr := e.Info(); statErr == nil {
				totalBytes += info.Size()
			}
		}
		sort.Strings(slugs)
	}

	var lastSynced string
	if s != nil && s.deps.Store != nil {
		if v, ok, err := s.deps.Store.GetSetting(ctx, dashboardIconsMetaKey); err == nil && ok {
			lastSynced = v
		}
	}

	st.mu.Lock()
	st.slugs = slugs
	st.sizeBytes = totalBytes
	if lastSynced != "" {
		st.lastSyncedAt = lastSynced
	}
	st.loaded = true
	st.mu.Unlock()
}

type IconStatusOutput struct {
	Body struct {
		Installed    bool   `json:"installed"`
		Format       string `json:"format"`
		Count        int    `json:"count"`
		SizeBytes    int64  `json:"size_bytes"`
		LastSyncedAt string `json:"last_synced_at,omitempty"`
		Syncing      bool   `json:"syncing"`
		LastError    string `json:"last_error,omitempty"`
		SourceURL    string `json:"source_url"`
	}
}

func (s *Server) buildIconStatus(ctx context.Context) *IconStatusOutput {
	st := s.ensureIconState()
	st.mu.RLock()
	loaded := st.loaded
	st.mu.RUnlock()
	if !loaded {
		st.refreshFromDisk(ctx, s)
	}

	st.mu.RLock()
	defer st.mu.RUnlock()

	out := &IconStatusOutput{}
	out.Body.Installed = len(st.slugs) > 0
	out.Body.Format = "svg"
	out.Body.Count = len(st.slugs)
	out.Body.SizeBytes = st.sizeBytes
	out.Body.LastSyncedAt = st.lastSyncedAt
	out.Body.Syncing = st.syncing
	out.Body.LastError = st.lastError
	out.Body.SourceURL = dashboardIconsRepoURL
	return out
}

type IconListInput struct {
	Query string `query:"q" doc:"按图标名称模糊筛选"`
	Limit int    `query:"limit" default:"80" minimum:"1" maximum:"500"`
}

type IconListOutput struct {
	Body struct {
		Items []string `json:"items"`
		Total int      `json:"total"`
	}
}

func (s *Server) registerIconRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getIconLibraryStatus",
		Method:      http.MethodGet,
		Path:        "/api/v1/icons/status",
		Summary:     "获取 dashboard-icons 图标库同步状态",
		Tags:        []string{"Icons"},
	}, func(ctx context.Context, _ *struct{}) (*IconStatusOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		return s.buildIconStatus(ctx), nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listLibraryIcons",
		Method:      http.MethodGet,
		Path:        "/api/v1/icons/list",
		Summary:     "搜索已拉取的 dashboard-icons 图标列表",
		Tags:        []string{"Icons"},
	}, func(ctx context.Context, input *IconListInput) (*IconListOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		st := s.ensureIconState()
		st.mu.RLock()
		loaded := st.loaded
		st.mu.RUnlock()
		if !loaded {
			st.refreshFromDisk(ctx, s)
		}

		q := strings.ToLower(strings.TrimSpace(input.Query))
		limit := input.Limit
		if limit <= 0 || limit > 500 {
			limit = 80
		}

		st.mu.RLock()
		all := st.slugs
		matched := make([]string, 0, min(limit, len(all)))
		total := 0
		if q == "" {
			total = len(all)
			if len(all) > limit {
				matched = append(matched, all[:limit]...)
			} else {
				matched = append(matched, all...)
			}
		} else {
			// Prioritize prefix matches before substring matches.
			prefix := make([]string, 0, 32)
			substr := make([]string, 0, 32)
			for _, slug := range all {
				if strings.HasPrefix(slug, q) {
					total++
					if len(prefix) < limit {
						prefix = append(prefix, slug)
					}
				} else if strings.Contains(slug, q) {
					total++
					if len(prefix)+len(substr) < limit {
						substr = append(substr, slug)
					}
				}
			}
			matched = append(matched, prefix...)
			if len(matched) < limit {
				need := limit - len(matched)
				if need > len(substr) {
					need = len(substr)
				}
				matched = append(matched, substr[:need]...)
			}
		}
		st.mu.RUnlock()

		out := &IconListOutput{}
		out.Body.Items = matched
		out.Body.Total = total
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "syncIconLibrary",
		Method:      http.MethodPost,
		Path:        "/api/v1/icons/sync",
		Summary:     "拉取或更新 homarr-labs/dashboard-icons（SVG 格式）",
		Tags:        []string{"Icons"},
	}, func(ctx context.Context, _ *struct{}) (*IconStatusOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		st := s.ensureIconState()
		st.mu.Lock()
		if st.syncing {
			st.mu.Unlock()
			return s.buildIconStatus(ctx), nil
		}
		st.syncing = true
		st.lastError = ""
		st.mu.Unlock()

		go s.runIconLibrarySync()
		return s.buildIconStatus(ctx), nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "clearIconLibrary",
		Method:      http.MethodDelete,
		Path:        "/api/v1/icons",
		Summary:     "清空本地缓存的 dashboard-icons 图标库",
		Tags:        []string{"Icons"},
	}, func(ctx context.Context, _ *struct{}) (*IconStatusOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		st := s.ensureIconState()
		st.mu.Lock()
		if st.syncing {
			st.mu.Unlock()
			return nil, huma.Error409Conflict("图标库正在同步中，请稍后再试")
		}
		_ = os.RemoveAll(st.dir)
		st.slugs = nil
		st.sizeBytes = 0
		st.lastSyncedAt = ""
		st.lastError = ""
		st.loaded = true
		st.mu.Unlock()

		if s.deps.Store != nil {
			_ = s.deps.Store.SetSetting(ctx, dashboardIconsMetaKey, "")
		}
		return s.buildIconStatus(ctx), nil
	})
}

func (s *Server) runIconLibrarySync() {
	st := s.ensureIconState()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	count, err := syncDashboardIconsFromURL(ctx, dashboardIconsTarURL, st.dir)
	if err != nil {
		st.mu.Lock()
		st.syncing = false
		st.lastError = err.Error()
		st.mu.Unlock()
		return
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if s.deps.Store != nil {
		_ = s.deps.Store.SetSetting(ctx, dashboardIconsMetaKey, now)
	}
	st.refreshFromDisk(ctx, s)

	st.mu.Lock()
	st.syncing = false
	st.lastError = ""
	if count > 0 {
		st.lastSyncedAt = now
	}
	st.mu.Unlock()
}

func syncDashboardIconsFromURL(ctx context.Context, tarURL, targetDir string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tarURL, nil)
	if err != nil {
		return 0, fmt.Errorf("构造请求失败: %w", err)
	}
	req.Header.Set("User-Agent", "MingYue-Portal/3.0")

	client := &http.Client{Timeout: 3 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("连接 GitHub 失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("下载图标库失败: HTTP %d", resp.StatusCode)
	}
	return extractDashboardSVGs(resp.Body, targetDir)
}

func extractDashboardSVGs(r io.Reader, targetDir string) (int, error) {
	gzr, err := gzip.NewReader(r)
	if err != nil {
		return 0, fmt.Errorf("解压 gzip 失败: %w", err)
	}
	defer gzr.Close()

	parent := filepath.Dir(targetDir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return 0, fmt.Errorf("创建图标目录失败: %w", err)
	}
	tmpDir := targetDir + ".tmp"
	oldDir := targetDir + ".old"
	_ = os.RemoveAll(tmpDir)
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return 0, fmt.Errorf("创建临时目录失败: %w", err)
	}

	cleanupTmp := func() {
		_ = os.RemoveAll(tmpDir)
	}

	tr := tar.NewReader(gzr)
	count := 0
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			cleanupTmp()
			return 0, fmt.Errorf("读取归档失败: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		// Expected path: dashboard-icons-main/svg/<slug>.svg
		parts := strings.Split(strings.TrimPrefix(filepath.ToSlash(hdr.Name), "./"), "/")
		if len(parts) != 3 || parts[1] != "svg" || !strings.HasSuffix(parts[2], ".svg") {
			continue
		}
		slug := strings.TrimSuffix(strings.ToLower(parts[2]), ".svg")
		if !validDashboardSlugRe.MatchString(slug) {
			continue
		}
		if hdr.Size <= 0 || hdr.Size > maxDashboardSVGBytes {
			continue
		}
		if count >= maxDashboardIconFiles {
			break
		}

		dstPath := filepath.Join(tmpDir, slug+".svg")
		f, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			cleanupTmp()
			return 0, fmt.Errorf("写入图标文件失败: %w", err)
		}
		_, copyErr := io.Copy(f, io.LimitReader(tr, maxDashboardSVGBytes))
		closeErr := f.Close()
		if copyErr != nil || closeErr != nil {
			cleanupTmp()
			return 0, fmt.Errorf("写入图标内容失败: %v", copyErr)
		}
		count++
	}

	if count == 0 {
		cleanupTmp()
		return 0, errors.New("归档中未找到有效的 SVG 图标")
	}

	_ = os.RemoveAll(oldDir)
	if _, err := os.Stat(targetDir); err == nil {
		if err := os.Rename(targetDir, oldDir); err != nil {
			cleanupTmp()
			return 0, fmt.Errorf("备份旧图标目录失败: %w", err)
		}
	}
	if err := os.Rename(tmpDir, targetDir); err != nil {
		// Attempt rollback
		_ = os.Rename(oldDir, targetDir)
		cleanupTmp()
		return 0, fmt.Errorf("替换图标目录失败: %w", err)
	}
	_ = os.RemoveAll(oldDir)
	return count, nil
}

func (s *Server) handleDashboardIconSVG(w http.ResponseWriter, r *http.Request) {
	name := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "name")))
	if !strings.HasSuffix(name, ".svg") {
		http.NotFound(w, r)
		return
	}
	slug := strings.TrimSuffix(name, ".svg")
	if !validDashboardSlugRe.MatchString(slug) {
		http.NotFound(w, r)
		return
	}
	st := s.ensureIconState()
	fullPath := filepath.Join(st.dir, slug+".svg")
	f, err := os.Open(fullPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()

	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = io.Copy(w, f)
}
