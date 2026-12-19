package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/KOPElan/mingyue/internal/config"
	"github.com/KOPElan/mingyue/internal/store"
)

const (
	mingyueRepoURL       = "https://github.com/KOPElan/mingyue"
	mingyueReleasesURL   = "https://github.com/KOPElan/mingyue/releases"
	mingyueLatestAPIURL  = "https://api.github.com/repos/KOPElan/mingyue/releases/latest"
)

type VersionInfoOutput struct {
	Body struct {
		CurrentVersion string `json:"current_version"`
		RepoURL        string `json:"repo_url"`
		ReleasesURL    string `json:"releases_url"`
	}
}

type UpdateCheckOutput struct {
	Body struct {
		CurrentVersion string `json:"current_version"`
		LatestVersion  string `json:"latest_version,omitempty"`
		HasUpdate      bool   `json:"has_update"`
		ReleaseURL     string `json:"release_url,omitempty"`
		PublishedAt    string `json:"published_at,omitempty"`
		Notes          string `json:"notes,omitempty"`
		CheckError     string `json:"check_error,omitempty"`
	}
}

type BackupRestoreInput struct {
	Body store.BackupSnapshot
}

type BackupRestoreOutput struct {
	Body struct {
		RestoredSettings  int `json:"restored_settings"`
		RestoredApps      int `json:"restored_apps"`
		RestoredBookmarks int `json:"restored_bookmarks"`
	}
}

func (s *Server) registerMaintenanceRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getSystemVersion",
		Method:      http.MethodGet,
		Path:        "/api/v1/system/version",
		Summary:     "获取当前系统版本号与项目地址",
		Tags:        []string{"System"},
	}, func(ctx context.Context, _ *struct{}) (*VersionInfoOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		out := &VersionInfoOutput{}
		out.Body.CurrentVersion = config.Version
		out.Body.RepoURL = mingyueRepoURL
		out.Body.ReleasesURL = mingyueReleasesURL
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "checkSystemUpdate",
		Method:      http.MethodGet,
		Path:        "/api/v1/system/update/check",
		Summary:     "检测 GitHub Releases 最新版本",
		Tags:        []string{"System"},
	}, func(ctx context.Context, _ *struct{}) (*UpdateCheckOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		out := &UpdateCheckOutput{}
		out.Body.CurrentVersion = config.Version
		out.Body.ReleaseURL = mingyueReleasesURL

		reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()

		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, mingyueLatestAPIURL, nil)
		if err != nil {
			out.Body.CheckError = err.Error()
			return out, nil
		}
		req.Header.Set("User-Agent", "MingYue-Portal/"+config.Version)
		req.Header.Set("Accept", "application/vnd.github+json")

		resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
		if err != nil {
			out.Body.CheckError = "无法连接 GitHub API: " + err.Error()
			return out, nil
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusNotFound {
			out.Body.LatestVersion = ""
			out.Body.HasUpdate = false
			out.Body.CheckError = "仓库尚未发布正式 Release"
			return out, nil
		}
		if resp.StatusCode != http.StatusOK {
			out.Body.CheckError = fmt.Sprintf("GitHub API 返回状态 %d", resp.StatusCode)
			return out, nil
		}

		var rel struct {
			TagName     string `json:"tag_name"`
			HTMLURL     string `json:"html_url"`
			PublishedAt string `json:"published_at"`
			Body        string `json:"body"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
			out.Body.CheckError = "解析 Release 信息失败"
			return out, nil
		}

		out.Body.LatestVersion = rel.TagName
		if rel.HTMLURL != "" {
			out.Body.ReleaseURL = rel.HTMLURL
		}
		out.Body.PublishedAt = rel.PublishedAt
		if len(rel.Body) > 600 {
			out.Body.Notes = rel.Body[:600] + "..."
		} else {
			out.Body.Notes = rel.Body
		}

		normCur := normalizeVersionTag(config.Version)
		normLatest := normalizeVersionTag(rel.TagName)
		out.Body.HasUpdate = normLatest != "" && normCur != "" && normLatest != normCur && !strings.HasPrefix(normCur, normLatest)
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "restoreSystemBackup",
		Method:      http.MethodPost,
		Path:        "/api/v1/system/backup/restore",
		Summary:     "从 JSON 备份快照恢复门户配置、应用列表与收藏夹（保留账户与登录会话）",
		Tags:        []string{"System"},
	}, func(ctx context.Context, input *BackupRestoreInput) (*BackupRestoreOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		if err := s.deps.Store.RestoreBackup(ctx, &input.Body); err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &BackupRestoreOutput{}
		out.Body.RestoredSettings = len(input.Body.Settings)
		out.Body.RestoredApps = len(input.Body.PortalApps)
		out.Body.RestoredBookmarks = len(input.Body.FileBookmarks)
		return out, nil
	})
}

func (s *Server) handleBackupExport(w http.ResponseWriter, r *http.Request) {
	if userFromContext(r.Context()) == nil {
		http.Error(w, `{"title":"Unauthorized","status":401,"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}
	snap, err := s.deps.Store.ExportBackup(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	filename := fmt.Sprintf("mingyue-backup-%s.json", time.Now().Format("20060102-150405"))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(snap)
}

func normalizeVersionTag(v string) string {
	s := strings.TrimSpace(strings.ToLower(v))
	s = strings.TrimPrefix(s, "v")
	return s
}
