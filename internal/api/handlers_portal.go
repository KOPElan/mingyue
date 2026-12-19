package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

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

type ReorderPortalAppsInput struct {
	Body struct {
		Target     string  `json:"target" enum:"desktop,dock" doc:"排序目标区域: desktop (门户桌面卡片) 或 dock (底部 Dock 栏)"`
		OrderedIDs []int64 `json:"ordered_ids" doc:"按期望展示顺序排列的应用 ID 列表"`
	}
}

type ReorderPortalAppsOutput struct {
	Body struct {
		Apps []store.PortalApp `json:"apps"`
	}
}

type UpdatePortalWidgetsInput struct {
	Body struct {
		Widgets []store.PortalWidget `json:"widgets"`
	}
}

type UpdatePortalWidgetsOutput struct {
	Body struct {
		Widgets []store.PortalWidget `json:"widgets"`
	}
}

type BatchPortalAppsInput struct {
	Body struct {
		Action string  `json:"action" enum:"add_home,remove_home,add_dock,remove_dock,delete"`
		IDs    []int64 `json:"ids" minItems:"1"`
	}
}

type BatchPortalAppsOutput struct {
	Body struct {
		Affected int               `json:"affected"`
		Apps     []store.PortalApp `json:"apps"`
	}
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
		if errors.Is(err, store.ErrSystemAppProtected) {
			return nil, huma.Error400BadRequest(err.Error())
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("删除失败")
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "reorderPortalApps",
		Method:      http.MethodPut,
		Path:        "/api/v1/portal/apps/reorder",
		Summary:     "批量拖拽重排门户桌面卡片或底部 Dock 图标顺序",
		Tags:        []string{"Portal"},
	}, func(ctx context.Context, in *ReorderPortalAppsInput) (*ReorderPortalAppsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		apps, err := s.deps.Store.ReorderApps(ctx, in.Body.Target, in.Body.OrderedIDs)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &ReorderPortalAppsOutput{}
		out.Body.Apps = apps
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "updatePortalWidgets",
		Method:      http.MethodPut,
		Path:        "/api/v1/portal/widgets",
		Summary:     "保存首页 6 格信息卡片布局（支持增删与拖拽排序，允许全部删除）",
		Tags:        []string{"Portal"},
	}, func(ctx context.Context, in *UpdatePortalWidgetsInput) (*UpdatePortalWidgetsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		saved, err := s.deps.Store.UpdatePortalWidgets(ctx, in.Body.Widgets)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &UpdatePortalWidgetsOutput{}
		out.Body.Widgets = saved
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "batchPortalApps",
		Method:      http.MethodPost,
		Path:        "/api/v1/portal/apps/batch",
		Summary:     "对多个应用执行批量操作（添加到主页/移出主页/添加到Dock/移出Dock/删除）",
		Tags:        []string{"Portal"},
	}, func(ctx context.Context, in *BatchPortalAppsInput) (*BatchPortalAppsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		apps, affected, err := s.deps.Store.BatchAppsAction(ctx, in.Body.Action, in.Body.IDs)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &BatchPortalAppsOutput{}
		out.Body.Affected = affected
		out.Body.Apps = apps
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deletePortalWallpaper",
		Method:      http.MethodDelete,
		Path:        "/api/v1/portal/wallpaper",
		Summary:     "清除已上传的自定义背景图片并恢复默认背景",
		Tags:        []string{"Portal"},
	}, func(ctx context.Context, _ *struct{}) (*PortalSettingsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		s.removeUploadedWallpapers()
		cur, err := s.deps.Store.GetPortalSettings(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取门户设置失败")
		}
		cur.WallpaperURL = ""
		updated, err := s.deps.Store.UpdatePortalSettings(ctx, cur)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		return &PortalSettingsOutput{Body: updated}, nil
	})
}

const maxWallpaperBytes = 15 << 20 // 15 MB

var allowedWallpaperExtByMIME = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
	"image/avif": ".avif",
}

func (s *Server) wallpaperDir() string {
	if s.deps.Paths.DataDir != "" {
		return s.deps.Paths.DataDir
	}
	return os.TempDir()
}

func (s *Server) findUploadedWallpaper() string {
	dir := s.wallpaperDir()
	for _, ext := range []string{".jpg", ".png", ".webp", ".gif", ".avif"} {
		p := filepath.Join(dir, "wallpaper"+ext)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}

func (s *Server) removeUploadedWallpapers() {
	dir := s.wallpaperDir()
	for _, ext := range []string{".jpg", ".png", ".webp", ".gif", ".avif"} {
		_ = os.Remove(filepath.Join(dir, "wallpaper"+ext))
	}
}

func (s *Server) handleWallpaperUpload(w http.ResponseWriter, r *http.Request) {
	if userFromContext(r.Context()) == nil {
		http.Error(w, `{"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxWallpaperBytes+64*1024)
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		http.Error(w, `{"detail":"图片大小不能超过 15 MB"}`, http.StatusBadRequest)
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, `{"detail":"未找到上传的图片文件"}`, http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxWallpaperBytes+1))
	if err != nil {
		http.Error(w, `{"detail":"读取上传图片失败"}`, http.StatusBadRequest)
		return
	}
	if len(data) == 0 || len(data) > maxWallpaperBytes {
		http.Error(w, `{"detail":"图片不能为空且不能超过 15 MB"}`, http.StatusBadRequest)
		return
	}

	ct := http.DetectContentType(data)
	ext, ok := allowedWallpaperExtByMIME[ct]
	if !ok {
		// Handle AVIF magic bytes (ftypavif) which net/http may detect as application/octet-stream.
		if len(data) >= 12 && string(data[4:8]) == "ftyp" && strings.Contains(string(data[8:12]), "avif") {
			ext = ".avif"
			ok = true
		}
	}
	if !ok {
		http.Error(w, `{"detail":"仅支持 JPG、PNG、WebP、GIF、AVIF 格式图片"}`, http.StatusBadRequest)
		return
	}

	dir := s.wallpaperDir()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		http.Error(w, `{"detail":"无法创建壁纸存储目录"}`, http.StatusInternalServerError)
		return
	}
	s.removeUploadedWallpapers()

	target := filepath.Join(dir, "wallpaper"+ext)
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, data, 0o640); err != nil {
		http.Error(w, `{"detail":"保存壁纸文件失败"}`, http.StatusInternalServerError)
		return
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		http.Error(w, `{"detail":"保存壁纸文件失败"}`, http.StatusInternalServerError)
		return
	}

	cur, err := s.deps.Store.GetPortalSettings(r.Context())
	if err != nil {
		http.Error(w, `{"detail":"读取门户配置失败"}`, http.StatusInternalServerError)
		return
	}
	cur.WallpaperURL = fmt.Sprintf("/api/v1/portal/wallpaper?v=%d", time.Now().UnixMilli())
	updated, err := s.deps.Store.UpdatePortalSettings(r.Context(), cur)
	if err != nil {
		http.Error(w, `{"detail":"更新壁纸配置失败"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(updated)
}

func (s *Server) handleWallpaperServe(w http.ResponseWriter, r *http.Request) {
	if userFromContext(r.Context()) == nil {
		http.Error(w, `{"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}
	wpPath := s.findUploadedWallpaper()
	if wpPath == "" {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(wpPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if r.URL.Query().Get("v") != "" {
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	http.ServeContent(w, r, filepath.Base(wpPath), info.ModTime(), f)
}
