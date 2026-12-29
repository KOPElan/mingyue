package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"golang.org/x/mod/semver"

	"github.com/KOPElan/mingyue/internal/config"
	"github.com/KOPElan/mingyue/internal/store"
)

const (
	mingyueRepoURL      = "https://github.com/KOPElan/mingyue"
	mingyueReleasesURL  = "https://github.com/KOPElan/mingyue/releases"
	mingyueLatestAPIURL = "https://api.github.com/repos/KOPElan/mingyue/releases/latest"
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
		CheckStatus    string `json:"check_status" enum:"development,unknown,unavailable,no_release,invalid_release,current,ahead,available"`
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
		return checkRelease(ctx, http.DefaultClient, config.Version), nil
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
		out.Body.RestoredSettings = input.Body.PortableSettingCount()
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
	w.Header().Set("Cache-Control", "no-store")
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

// Require a full release tag. x/mod also accepts shorthand like "v1".
func normalizeVersionTag(tag string) string {
	tag = strings.TrimSpace(tag)
	if strings.HasPrefix(tag, "V") || strings.HasPrefix(tag, "v") {
		tag = tag[1:]
	}
	tag = "v" + tag
	core, _, _ := strings.Cut(tag, "-")
	core, _, _ = strings.Cut(core, "+")
	if strings.Count(core, ".") != 2 || !semver.IsValid(tag) {
		return ""
	}
	return tag
}

func checkRelease(ctx context.Context, client *http.Client, current string) *UpdateCheckOutput {
	out := &UpdateCheckOutput{}
	b := &out.Body
	b.CurrentVersion, b.ReleaseURL = current, mingyueReleasesURL
	failed := func(status, reason string) *UpdateCheckOutput {
		b.CheckStatus, b.CheckError = status, reason
		return out
	}
	cur := normalizeVersionTag(current)
	pre := strings.ToLower(semver.Prerelease(cur))
	switch strings.ToLower(strings.TrimSpace(current)) {
	case "dev", "devel", "(devel)", "development":
		return failed("development", "当前为开发版，请手动查看发布记录")
	}
	if pre == "-dev" || strings.HasPrefix(pre, "-dev.") || strings.HasPrefix(pre, "-dev-") {
		return failed("development", "当前为开发版，请手动查看发布记录")
	}
	if cur == "" {
		return failed("unknown", "无法识别当前版本，请手动查看发布记录")
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, mingyueLatestAPIURL, nil)
	if err != nil {
		return failed("unavailable", err.Error())
	}
	req.Header.Set("User-Agent", "MingYue-Portal/"+cur)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return failed("unavailable", "无法连接 GitHub API: "+err.Error())
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return failed("no_release", "仓库尚未发布正式 Release")
	}
	if resp.StatusCode != http.StatusOK {
		return failed("unavailable", fmt.Sprintf("GitHub API 返回状态 %d", resp.StatusCode))
	}
	var rel struct {
		TagName     string `json:"tag_name"`
		HTMLURL     string `json:"html_url"`
		PublishedAt string `json:"published_at"`
		Body        string `json:"body"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return failed("invalid_release", "解析 Release 信息失败")
	}
	latest := normalizeVersionTag(rel.TagName)
	if latest == "" {
		return failed("invalid_release", "无法识别发布版本号")
	}
	b.LatestVersion, b.PublishedAt = rel.TagName, rel.PublishedAt
	if rel.HTMLURL != "" {
		b.ReleaseURL = rel.HTMLURL
	}
	b.Notes = rel.Body
	if notes := []rune(rel.Body); len(notes) > 600 {
		b.Notes = string(notes[:600]) + "..."
	}
	switch semver.Compare(cur, latest) {
	case -1:
		b.CheckStatus, b.HasUpdate = "available", true
	case 0:
		b.CheckStatus = "current"
	case 1:
		b.CheckStatus = "ahead"
	}
	return out
}
