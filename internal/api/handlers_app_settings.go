package api

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/KOPElan/mingyue/internal/audit"
	"github.com/KOPElan/mingyue/internal/service/anydrop"
	"github.com/KOPElan/mingyue/internal/store"
)

type AppSettingsOutput struct {
	Body struct {
		store.AppSettings
		DefaultAnydropDir    string `json:"default_anydrop_dir"`
		DefaultAppsDataRoot  string `json:"default_apps_data_root"`
		AppsDataRootLocked   bool   `json:"apps_data_root_locked"`
		AppsDataRootAppCount int    `json:"apps_data_root_app_count"`
	}
}

type UpdateAppSettingsInput struct {
	Body store.AppSettings
}

type MigrateAnydropDirInput struct {
	Body struct {
		TargetDir string `json:"target_dir" doc:"新的 Anydrop 附件存储目录绝对路径"`
		MoveFiles bool   `json:"move_files" doc:"是否同时迁移旧目录下的已有附件并更新数据库索引"`
	}
}

type MigrateAnydropDirOutput struct {
	Body anydrop.MigrateResult
}

func (s *Server) defaultAnydropDir() string {
	return filepath.Join(s.deps.FileManager.DefaultHome(), "Anydrop")
}

func (s *Server) appsDataRoot(ctx context.Context) string {
	if s.deps.Store != nil {
		if cfg, err := s.deps.Store.GetAppSettings(ctx, s.defaultAnydropDir()); err == nil && cfg.AppsDataRoot != "" {
			return cfg.AppsDataRoot
		}
	}
	return store.DefaultAppsDataRoot
}

func countAppsDataRootEntries(dir string) int {
	clean := strings.TrimSpace(dir)
	if clean == "" {
		return 0
	}
	entries, err := os.ReadDir(clean)
	if err != nil {
		return 0
	}
	count := 0
	for _, e := range entries {
		if e.IsDir() {
			count++
		}
	}
	return count
}

func fillAppSettingsOutput(out *AppSettingsOutput, cfg store.AppSettings, defDir string) {
	count := countAppsDataRootEntries(cfg.AppsDataRoot)
	out.Body.AppSettings = cfg
	out.Body.DefaultAnydropDir = defDir
	out.Body.DefaultAppsDataRoot = store.DefaultAppsDataRoot
	out.Body.AppsDataRootAppCount = count
	out.Body.AppsDataRootLocked = count > 0
}

func (s *Server) applyAppSettingsRuntime(cfg store.AppSettings) {
	if s.deps.FileManager != nil {
		s.deps.FileManager.SetAllowSystemDirs(cfg.FilesAllowSystemDirs)
		if cfg.AnydropStorageDir != "" {
			s.deps.FileManager.SetAnydropDir(cfg.AnydropStorageDir)
		}
	}
	if s.deps.AnydropService != nil && cfg.AnydropStorageDir != "" {
		s.deps.AnydropService.SetStorageDir(cfg.AnydropStorageDir)
	}
}

func (s *Server) registerAppSettingsRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getAppSettings",
		Method:      http.MethodGet,
		Path:        "/api/v1/settings/apps",
		Summary:     "获取核心应用集中设置（文件管理、Anydrop 存储、共享外部纳管策略）",
		Tags:        []string{"Settings"},
	}, func(ctx context.Context, _ *struct{}) (*AppSettingsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		defDir := s.defaultAnydropDir()
		cfg, err := s.deps.Store.GetAppSettings(ctx, defDir)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取应用设置失败")
		}
		out := &AppSettingsOutput{}
		fillAppSettingsOutput(out, cfg, defDir)
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "updateAppSettings",
		Method:      http.MethodPut,
		Path:        "/api/v1/settings/apps",
		Summary:     "保存核心应用集中设置并实时热生效",
		Tags:        []string{"Settings"},
	}, func(ctx context.Context, in *UpdateAppSettingsInput) (*AppSettingsOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		defDir := s.defaultAnydropDir()
		curCfg, err := s.deps.Store.GetAppSettings(ctx, defDir)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取当前应用设置失败")
		}
		nextRoot := strings.TrimSpace(in.Body.AppsDataRoot)
		if nextRoot == "" {
			nextRoot = store.DefaultAppsDataRoot
		} else {
			nextRoot = filepath.Clean(nextRoot)
		}
		if nextRoot != curCfg.AppsDataRoot {
			if used := countAppsDataRootEntries(curCfg.AppsDataRoot); used > 0 {
				return nil, huma.Error409Conflict(fmt.Sprintf("当前应用数据目录已被使用（存在 %d 个应用目录），请先删除所有相关容器并清理应用目录后再修改", used))
			}
		}
		saved, err := s.deps.Store.UpdateAppSettings(ctx, in.Body, defDir)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		s.applyAppSettingsRuntime(saved)
		if s.deps.AuditLogger != nil {
			_ = s.deps.AuditLogger.Record(audit.Entry{
				Actor:  u.Username,
				Source: "web",
				Action: "settings.apps.update",
				Status: "success",
			})
		}
		out := &AppSettingsOutput{}
		fillAppSettingsOutput(out, saved, defDir)
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "migrateAnydropStorageDir",
		Method:      http.MethodPost,
		Path:        "/api/v1/settings/apps/anydrop/migrate",
		Summary:     "切换 Anydrop 附件存储目录并可选一键迁移历史文件与数据库路径",
		Tags:        []string{"Settings"},
	}, func(ctx context.Context, in *MigrateAnydropDirInput) (*MigrateAnydropDirOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		res, err := s.deps.AnydropService.MigrateStorageDir(ctx, in.Body.TargetDir, in.Body.MoveFiles)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}

		defDir := s.defaultAnydropDir()
		cfg, err := s.deps.Store.GetAppSettings(ctx, defDir)
		if err == nil {
			cfg.AnydropStorageDir = res.NewDir
			saved, uerr := s.deps.Store.UpdateAppSettings(ctx, cfg, defDir)
			if uerr == nil {
				s.applyAppSettingsRuntime(saved)
			}
		}

		if s.deps.AuditLogger != nil {
			_ = s.deps.AuditLogger.Record(audit.Entry{
				Actor:  u.Username,
				Source: "web",
				Action: "anydrop.storage.migrate",
				Target: res.NewDir,
				Status: "success",
			})
		}
		return &MigrateAnydropDirOutput{Body: *res}, nil
	})
}
