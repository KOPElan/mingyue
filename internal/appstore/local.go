package appstore

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// LocalAppInput holds fields for creating or updating an app inside a private local store.
type LocalAppInput struct {
	Slug          string        `json:"slug"`
	Title         string        `json:"title"`
	TitleZH       string        `json:"title_zh,omitempty"`
	Tagline       string        `json:"tagline,omitempty"`
	TaglineZH     string        `json:"tagline_zh,omitempty"`
	Description   string        `json:"description,omitempty"`
	DescriptionZH string        `json:"description_zh,omitempty"`
	Category      string        `json:"category,omitempty"`
	Version       string        `json:"version,omitempty"`
	Developer     string        `json:"developer,omitempty"`
	Author        string        `json:"author,omitempty"`
	Icon          string        `json:"icon,omitempty"`
	Thumbnail     string        `json:"thumbnail,omitempty"`
	Screenshots   []string      `json:"screenshots,omitempty"`
	Port          string        `json:"port,omitempty"`
	Scheme        string        `json:"scheme,omitempty"`
	IndexPath     string        `json:"index_path,omitempty"`
	Architectures []string      `json:"architectures,omitempty"`
	Tips          string        `json:"tips,omitempty"`
	Fields        []ConfigField `json:"fields,omitempty"`
	ComposeYAML   string        `json:"compose_yaml"`
}

// InitLocalStore creates a valid MingYue Native Store Spec v1 directory with index.json and apps/.
func InitLocalStore(storeDir, storeName string) error {
	if err := os.MkdirAll(filepath.Join(storeDir, "apps"), 0o755); err != nil {
		return err
	}
	readme := fmt.Sprintf("# %s\n\nPrivate MingYue App Store (Spec v1: `index.json` + `apps/<slug>/app.json` + `docker-compose.yml`).\n", storeName)
	_ = os.WriteFile(filepath.Join(storeDir, "README.md"), []byte(readme), 0o644)
	_, err := RebuildLocalIndex(storeDir, storeName)
	return err
}

// SaveLocalApp writes apps/<slug>/app.json and apps/<slug>/docker-compose.yml and rebuilds index.json.
func SaveLocalApp(storeDir, storeName string, in LocalAppInput) (string, error) {
	slug := sanitizeStackName(in.Slug)
	if slug == "" || !IsValidSlug(slug) {
		return "", errors.New("应用标识 (slug) 无效")
	}
	if strings.TrimSpace(in.Title) == "" && strings.TrimSpace(in.TitleZH) == "" {
		return "", errors.New("应用名称不能为空")
	}
	if strings.TrimSpace(in.ComposeYAML) == "" {
		return "", errors.New("docker-compose.yml 内容不能为空")
	}

	titleEN := strings.TrimSpace(in.Title)
	titleZH := strings.TrimSpace(in.TitleZH)
	if titleEN == "" {
		titleEN = titleZH
	}
	if titleZH == "" {
		titleZH = titleEN
	}

	category := strings.TrimSpace(in.Category)
	if category == "" {
		category = "utilities"
	}
	scheme := strings.ToLower(strings.TrimSpace(in.Scheme))
	if scheme != "https" {
		scheme = "http"
	}
	indexPath := strings.TrimSpace(in.IndexPath)
	if indexPath == "" {
		indexPath = "/"
	} else if !strings.HasPrefix(indexPath, "/") {
		indexPath = "/" + indexPath
	}
	archs := in.Architectures
	if len(archs) == 0 {
		archs = []string{"amd64", "arm64"}
	}
	author := strings.TrimSpace(in.Author)
	if author == "" {
		author = storeName
	}

	manifest := NativeAppManifest{
		ID:            slug,
		Name:          map[string]string{"en_us": titleEN, "zh_cn": titleZH},
		Tagline:       map[string]string{"en_us": strings.TrimSpace(in.Tagline), "zh_cn": strings.TrimSpace(in.TaglineZH)},
		Description:   map[string]string{"en_us": strings.TrimSpace(in.Description), "zh_cn": strings.TrimSpace(in.DescriptionZH)},
		Category:      category,
		Version:       strings.TrimSpace(in.Version),
		Developer:     strings.TrimSpace(in.Developer),
		Author:        author,
		Icon:          strings.TrimSpace(in.Icon),
		Thumbnail:     strings.TrimSpace(in.Thumbnail),
		Screenshots:   in.Screenshots,
		Architectures: archs,
		Scheme:        scheme,
		Port:          strings.TrimSpace(in.Port),
		IndexPath:     indexPath,
		Tips:          strings.TrimSpace(in.Tips),
		Fields:        in.Fields,
	}

	appDir := filepath.Join(storeDir, "apps", slug)
	if err := os.MkdirAll(filepath.Join(appDir, "screenshots"), 0o755); err != nil {
		return "", err
	}
	metaBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(appDir, "app.json"), append(metaBytes, '\n'), 0o644); err != nil {
		return "", err
	}
	compose := strings.TrimRight(in.ComposeYAML, "\r\n") + "\n"
	if err := os.WriteFile(filepath.Join(appDir, "docker-compose.yml"), []byte(compose), 0o644); err != nil {
		return "", err
	}
	if _, err := RebuildLocalIndex(storeDir, storeName); err != nil {
		return "", err
	}
	return slug, nil
}

// DeleteLocalApp removes apps/<slug>/ from a private local store and rebuilds index.json.
func DeleteLocalApp(storeDir, storeName, slug string) error {
	if !IsValidSlug(slug) {
		return errors.New("无效的应用标识")
	}
	if err := os.RemoveAll(filepath.Join(storeDir, "apps", slug)); err != nil {
		return err
	}
	_, err := RebuildLocalIndex(storeDir, storeName)
	return err
}

// RebuildLocalIndex scans apps/*/app.json in storeDir and writes index.json.
func RebuildLocalIndex(storeDir, storeName string) (*StoreIndex, error) {
	appsRoot := filepath.Join(storeDir, "apps")
	entries, _ := os.ReadDir(appsRoot)
	items := make([]StoreIndexApp, 0)
	for _, e := range entries {
		if !e.IsDir() || !IsValidSlug(e.Name()) {
			continue
		}
		metaPath := filepath.Join(appsRoot, e.Name(), "app.json")
		raw, err := os.ReadFile(metaPath)
		if err != nil {
			continue
		}
		var m NativeAppManifest
		if err := json.Unmarshal(raw, &m); err != nil {
			continue
		}
		items = append(items, StoreIndexApp{
			Slug:              e.Name(),
			NativeAppManifest: m,
			Compose:           fmt.Sprintf("apps/%s/docker-compose.yml", e.Name()),
			Manifest:          fmt.Sprintf("apps/%s/app.json", e.Name()),
		})
	}
	sort.Slice(items, func(i, j int) bool {
		ni := items[i].Name["en_us"]
		nj := items[j].Name["en_us"]
		return strings.ToLower(ni) < strings.ToLower(nj)
	})
	idx := &StoreIndex{
		FormatVersion: 1,
		StoreName:     storeName,
		Apps:          items,
	}
	raw, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(storeDir, "index.json"), append(raw, '\n'), 0o644); err != nil {
		return nil, err
	}
	return idx, nil
}

// ScanLocalAppAssets collects local icon, thumbnail, and screenshots inside apps/<slug>/.
func ScanLocalAppAssets(appDir string) []string {
	var assets []string
	if entries, err := os.ReadDir(appDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			lower := strings.ToLower(e.Name())
			if isImageAssetName(lower) {
				assets = append(assets, e.Name())
			}
		}
	}
	if shotEntries, err := os.ReadDir(filepath.Join(appDir, "screenshots")); err == nil {
		for _, e := range shotEntries {
			if e.IsDir() {
				continue
			}
			lower := strings.ToLower(e.Name())
			if isImageAssetName(lower) {
				assets = append(assets, e.Name())
			}
		}
	}
	sort.Strings(assets)
	return assets
}

// LoadLocalApps reads all apps from a local private store as normalized AppSummary items.
func LoadLocalApps(src Source, storeDir string) ([]AppSummary, error) {
	appsRoot := filepath.Join(storeDir, "apps")
	entries, err := os.ReadDir(appsRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return []AppSummary{}, nil
		}
		return nil, err
	}
	items := make([]AppSummary, 0)
	for _, e := range entries {
		if !e.IsDir() || !IsValidSlug(e.Name()) {
			continue
		}
		slug := e.Name()
		appDir := filepath.Join(appsRoot, slug)
		metaRaw, err := os.ReadFile(filepath.Join(appDir, "app.json"))
		if err != nil {
			continue
		}
		assets := ScanLocalAppAssets(appDir)
		item := ParseNativeApp(src, slug, metaRaw, assets)
		item.SourceAdapter = "local"
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Title) < strings.ToLower(items[j].Title)
	})
	return items, nil
}

// ExportLocalStoreZip streams a complete Git-ready ZIP archive of a local private store.
func ExportLocalStoreZip(storeDir string, w io.Writer) error {
	zw := zip.NewWriter(w)
	defer zw.Close()

	return filepath.WalkDir(storeDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(storeDir, p)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		fw, err := zw.Create(rel)
		if err != nil {
			return err
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(fw, f)
		return err
	})
}

// GitStatus describes the local git repository state for a private store.
type GitStatus struct {
	Initialized bool   `json:"initialized"`
	RemoteURL   string `json:"remote_url,omitempty"`
	Branch      string `json:"branch,omitempty"`
	DirtyCount  int    `json:"dirty_count"`
}

// ValidateLocalStoreDir checks that dir is a valid MingYue Native Store Spec v1 directory.
func ValidateLocalStoreDir(dir string) (*StoreIndex, error) {
	clean := strings.TrimSpace(dir)
	if clean == "" {
		return nil, errors.New("本地目录路径不能为空")
	}
	info, err := os.Stat(clean)
	if err != nil {
		return nil, fmt.Errorf("目录不存在或无法访问: %w", err)
	}
	if !info.IsDir() {
		return nil, errors.New("指定路径不是目录")
	}
	indexPath := filepath.Join(clean, "index.json")
	if raw, err := os.ReadFile(indexPath); err == nil {
		var idx StoreIndex
		if err := json.Unmarshal(raw, &idx); err == nil && idx.FormatVersion == 1 {
			return &idx, nil
		}
		return nil, errors.New("index.json 不是有效的 MingYue Store Spec v1 格式（需包含 format_version: 1）")
	}
	appsDir := filepath.Join(clean, "apps")
	entries, err := os.ReadDir(appsDir)
	if err != nil {
		return nil, errors.New("目录不符合 MingYue Store 规范：缺少 index.json 或 apps/ 目录")
	}
	foundManifest := false
	for _, e := range entries {
		if e.IsDir() {
			if _, statErr := os.Stat(filepath.Join(appsDir, e.Name(), "app.json")); statErr == nil {
				foundManifest = true
				break
			}
		}
	}
	if !foundManifest {
		return nil, errors.New("目录的 apps/ 下未找到任何包含 app.json 的 MingYue Store 应用")
	}
	return RebuildLocalIndex(clean, filepath.Base(clean))
}

func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	combined := strings.TrimSpace(outBuf.String())
	if errText := strings.TrimSpace(errBuf.String()); errText != "" {
		if combined != "" {
			combined += "\n" + errText
		} else {
			combined = errText
		}
	}
	if err != nil {
		if combined == "" {
			return "", fmt.Errorf("git %s 失败: %w", strings.Join(args, " "), err)
		}
		return combined, fmt.Errorf("git %s 失败: %s", strings.Join(args, " "), combined)
	}
	return combined, nil
}

// GetGitStatus returns git repository status for storeDir.
func GetGitStatus(ctx context.Context, storeDir string) GitStatus {
	st := GitStatus{}
	if _, err := os.Stat(filepath.Join(storeDir, ".git")); err != nil {
		return st
	}
	st.Initialized = true
	if out, err := runGit(ctx, storeDir, "remote", "get-url", "origin"); err == nil {
		st.RemoteURL = strings.TrimSpace(out)
	}
	if out, err := runGit(ctx, storeDir, "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
		st.Branch = strings.TrimSpace(out)
	}
	if out, err := runGit(ctx, storeDir, "status", "--porcelain"); err == nil && out != "" {
		st.DirtyCount = len(strings.Split(out, "\n"))
	}
	return st
}

// GitCloneStore clones an existing Git repository into destDir.
func GitCloneStore(ctx context.Context, remoteURL, branch, destDir string) error {
	remote := strings.TrimSpace(remoteURL)
	if remote == "" {
		return errors.New("Git 仓库地址不能为空")
	}
	dest := strings.TrimSpace(destDir)
	if dest == "" {
		return errors.New("本地存放目录不能为空")
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("创建父目录失败: %w", err)
	}
	if entries, err := os.ReadDir(dest); err == nil && len(entries) > 0 {
		return errors.New("目标目录已存在且非空，请换一个空目录或使用「导入本地目录」")
	}
	br := strings.TrimSpace(branch)
	if br == "" {
		br = "main"
	}
	args := []string{"clone", "--branch", br, "--single-branch", remote, dest}
	if _, err := runGit(ctx, "", args...); err != nil {
		return err
	}
	return nil
}

// GitPublishStore initializes git if needed, commits all changes, and pushes to remoteURL/branch.
func GitPublishStore(ctx context.Context, storeDir, remoteURL, branch, commitMsg string) (string, error) {
	remote := strings.TrimSpace(remoteURL)
	if remote == "" {
		return "", errors.New("请先配置 Git 远程仓库地址")
	}
	br := strings.TrimSpace(branch)
	if br == "" {
		br = "main"
	}
	msg := strings.TrimSpace(commitMsg)
	if msg == "" {
		msg = "chore: update store index"
	}

	var logs []string
	if _, err := os.Stat(filepath.Join(storeDir, ".git")); err != nil {
		if out, err := runGit(ctx, storeDir, "init", "-b", br); err != nil {
			return out, err
		} else if out != "" {
			logs = append(logs, out)
		}
	}

	if _, err := runGit(ctx, storeDir, "remote", "get-url", "origin"); err == nil {
		_, _ = runGit(ctx, storeDir, "remote", "set-url", "origin", remote)
	} else {
		if out, err := runGit(ctx, storeDir, "remote", "add", "origin", remote); err != nil {
			return out, err
		}
	}

	if out, err := runGit(ctx, storeDir, "add", "-A"); err != nil {
		return out, err
	}

	if statusOut, _ := runGit(ctx, storeDir, "status", "--porcelain"); strings.TrimSpace(statusOut) != "" {
		out, err := runGit(ctx, storeDir, "commit", "-m", msg)
		if err != nil {
			return out, err
		}
		if out != "" {
			logs = append(logs, out)
		}
	} else {
		logs = append(logs, "工作区无新变更，直接推送当前分支")
	}

	pushOut, err := runGit(ctx, storeDir, "push", "-u", "origin", br)
	if err != nil {
		return strings.Join(append(logs, pushOut), "\n"), err
	}
	if pushOut != "" {
		logs = append(logs, pushOut)
	}
	return strings.Join(logs, "\n"), nil
}

// GitPullStore pulls latest changes from origin/<branch> with fast-forward only.
func GitPullStore(ctx context.Context, storeDir, branch string) (string, error) {
	br := strings.TrimSpace(branch)
	if br == "" {
		br = "main"
	}
	return runGit(ctx, storeDir, "pull", "--ff-only", "origin", br)
}
