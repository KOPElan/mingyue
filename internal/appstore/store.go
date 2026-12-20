package appstore

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	maxComposeBytes = 1 << 20 // 1 MiB
	maxAssetBytes   = 8 << 20 // 8 MiB per icon/screenshot
	maxAppsPerStore = 3000
)

var (
	validSlugRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$`)
	githubURLRe = regexp.MustCompile(`^https?://github\.com/([A-Za-z0-9._-]+)/([A-Za-z0-9._-]+?)(?:\.git)?/?$`)
)

// Source represents one remote GitHub App Store repository (CasaOS-compatible).
type Source struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	RepoURL      string `json:"repo_url"`
	Branch       string `json:"branch"`
	Enabled      bool   `json:"enabled"`
	BuiltIn      bool   `json:"built_in"`
	AppCount     int    `json:"app_count"`
	LastSyncedAt string `json:"last_synced_at,omitempty"`
	Syncing      bool   `json:"syncing"`
	LastError    string `json:"last_error,omitempty"`
}

// DefaultSources returns the preconfigured official MingYue store and optional CasaOS community store.
func DefaultSources() []Source {
	return []Source{
		{
			ID:      "mingyue-official",
			Name:    "MingYue Official Store",
			RepoURL: "https://github.com/KOPElan/mingyue-store",
			Branch:  "main",
			Enabled: true,
			BuiltIn: true,
		},
		{
			ID:      "casaos-community",
			Name:    "CasaOS AppStore",
			RepoURL: "https://github.com/IceWhaleTech/CasaOS-AppStore",
			Branch:  "main",
			Enabled: true,
			BuiltIn: true,
		},
	}
}

// AppSummary is a lightweight catalog item returned in store listing/search APIs.
type AppSummary struct {
	ID            string   `json:"id"`         // "<source_id>:<slug>"
	SourceID      string   `json:"source_id"`
	SourceName    string   `json:"source_name"`
	Slug          string   `json:"slug"`
	AppID         string   `json:"app_id"`     // suggested docker compose stack name
	Title         string   `json:"title"`
	TitleZH       string   `json:"title_zh,omitempty"`
	Tagline       string   `json:"tagline"`
	TaglineZH     string   `json:"tagline_zh,omitempty"`
	Description   string   `json:"description,omitempty"`
	DescriptionZH string   `json:"description_zh,omitempty"`
	Category      string   `json:"category"`
	IconURL       string   `json:"icon_url,omitempty"`
	ThumbnailURL  string   `json:"thumbnail_url,omitempty"`
	Screenshots   []string `json:"screenshots,omitempty"`
	Architectures []string `json:"architectures,omitempty"`
	Developer     string   `json:"developer,omitempty"`
	Author        string   `json:"author,omitempty"`
	Version       string   `json:"version,omitempty"`
	Scheme        string   `json:"scheme"`
	PortMap       string   `json:"port_map,omitempty"`
	IndexPath     string   `json:"index_path"`
	Tips          string   `json:"tips,omitempty"`
}

// AppDetail extends AppSummary with the raw docker-compose.yml template.
type AppDetail struct {
	AppSummary
	ComposeYAML string `json:"compose_yaml"`
}

// BuildTarballURL converts a GitHub repo URL + branch into its codeload tar.gz endpoint.
func BuildTarballURL(repoURL, branch string) (string, error) {
	u := strings.TrimSpace(repoURL)
	br := strings.TrimSpace(branch)
	if br == "" {
		br = "main"
	}
	if m := githubURLRe.FindStringSubmatch(u); len(m) == 3 {
		return fmt.Sprintf("https://codeload.github.com/%s/%s/tar.gz/refs/heads/%s", m[1], m[2], br), nil
	}
	if strings.HasPrefix(u, "https://") && (strings.HasSuffix(u, ".tar.gz") || strings.HasSuffix(u, ".tgz")) {
		return u, nil
	}
	return "", errors.New("商店地址仅支持 GitHub 仓库 URL 或 https://*.tar.gz")
}

// SyncSource downloads a CasaOS-compatible store tarball and extracts compose files + local assets + catalog.json.
func SyncSource(ctx context.Context, src Source, cacheDir string) ([]AppSummary, error) {
	tarURL, err := BuildTarballURL(src.RepoURL, src.Branch)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tarURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MingYue-Portal/3.0")

	resp, err := (&http.Client{Timeout: 3 * time.Minute}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("连接商店源失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, errors.New("仓库或分支不存在（HTTP 404）")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("下载商店源失败: HTTP %d", resp.StatusCode)
	}
	return ExtractStoreTarball(resp.Body, src, cacheDir)
}

// ExtractStoreTarball extracts Apps/<slug>/docker-compose.yml (and icons/screenshots) into cacheDir atomically.
func ExtractStoreTarball(r io.Reader, src Source, cacheDir string) ([]AppSummary, error) {
	gzr, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("解压 gzip 失败: %w", err)
	}
	defer gzr.Close()

	parent := filepath.Dir(cacheDir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return nil, err
	}
	tmpDir := cacheDir + ".tmp"
	oldDir := cacheDir + ".old"
	_ = os.RemoveAll(tmpDir)
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return nil, err
	}
	cleanup := func() { _ = os.RemoveAll(tmpDir) }

	tr := tar.NewReader(gzr)
	composeMap := make(map[string][]byte)
	nativeMetaMap := make(map[string][]byte)
	localAssets := make(map[string][]string)

	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			cleanup()
			return nil, fmt.Errorf("读取归档失败: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		// Match:
		//   <repo>/apps/<slug>/<file>              (MingYue native & CasaOS)
		//   <repo>/apps/<slug>/screenshots/<file>  (MingYue native screenshots)
		parts := strings.Split(strings.TrimPrefix(filepath.ToSlash(hdr.Name), "./"), "/")
		if len(parts) != 4 && len(parts) != 5 {
			continue
		}
		dirBucket := strings.ToLower(parts[1])
		if dirBucket != "apps" {
			continue
		}
		slug := parts[2]
		if !validSlugRe.MatchString(slug) {
			continue
		}

		isNestedScreenshot := len(parts) == 5 && strings.ToLower(parts[3]) == "screenshots"
		fileName := parts[len(parts)-1]
		if strings.Contains(fileName, "..") || strings.Contains(fileName, "/") {
			continue
		}

		lowerFile := strings.ToLower(fileName)
		isCompose := !isNestedScreenshot && (lowerFile == "docker-compose.yml" || lowerFile == "docker-compose.yaml")
		isNativeMeta := !isNestedScreenshot && lowerFile == "app.json"
		isAsset := isImageAssetName(lowerFile)
		if !isCompose && !isNativeMeta && !isAsset {
			continue
		}

		if len(composeMap) >= maxAppsPerStore && isCompose {
			continue
		}

		appDir := filepath.Join(tmpDir, slug)
		if err := os.MkdirAll(appDir, 0o755); err != nil {
			cleanup()
			return nil, err
		}

		if isCompose {
			if hdr.Size <= 0 || hdr.Size > maxComposeBytes {
				continue
			}
			raw, err := io.ReadAll(io.LimitReader(tr, maxComposeBytes))
			if err != nil {
				cleanup()
				return nil, err
			}
			if err := os.WriteFile(filepath.Join(appDir, "docker-compose.yml"), raw, 0o644); err != nil {
				cleanup()
				return nil, err
			}
			composeMap[slug] = raw
		} else if isNativeMeta {
			if hdr.Size <= 0 || hdr.Size > maxComposeBytes {
				continue
			}
			raw, err := io.ReadAll(io.LimitReader(tr, maxComposeBytes))
			if err != nil {
				cleanup()
				return nil, err
			}
			if err := os.WriteFile(filepath.Join(appDir, "app.json"), raw, 0o644); err != nil {
				cleanup()
				return nil, err
			}
			nativeMetaMap[slug] = raw
		} else if isAsset {
			if hdr.Size <= 0 || hdr.Size > maxAssetBytes {
				continue
			}
			saveName := lowerFile
			if isNestedScreenshot && !strings.HasPrefix(saveName, "screenshot") {
				saveName = "screenshot-" + saveName
			}
			dst := filepath.Join(appDir, saveName)
			f, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
			if err != nil {
				continue
			}
			_, _ = io.Copy(f, io.LimitReader(tr, maxAssetBytes))
			_ = f.Close()
			localAssets[slug] = append(localAssets[slug], saveName)
		}
	}

	items := make([]AppSummary, 0, len(composeMap))
	for slug, raw := range composeMap {
		var item AppSummary
		if metaRaw, hasNative := nativeMetaMap[slug]; hasNative {
			item = ParseNativeApp(src, slug, metaRaw, localAssets[slug])
		} else {
			item = ParseComposeApp(src, slug, raw, localAssets[slug])
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Title) < strings.ToLower(items[j].Title)
	})

	catalogRaw, err := json.Marshal(items)
	if err != nil {
		cleanup()
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "catalog.json"), catalogRaw, 0o644); err != nil {
		cleanup()
		return nil, err
	}

	_ = os.RemoveAll(oldDir)
	if _, err := os.Stat(cacheDir); err == nil {
		if err := os.Rename(cacheDir, oldDir); err != nil {
			cleanup()
			return nil, err
		}
	}
	if err := os.Rename(tmpDir, cacheDir); err != nil {
		_ = os.Rename(oldDir, cacheDir)
		cleanup()
		return nil, err
	}
	_ = os.RemoveAll(oldDir)
	return items, nil
}

// NativeAppManifest is MingYue's own first-class app.json schema for mingyue-store.
type NativeAppManifest struct {
	ID            string            `json:"id"`
	Name          map[string]string `json:"name"`
	Tagline       map[string]string `json:"tagline"`
	Description   map[string]string `json:"description"`
	Category      string            `json:"category"`
	Version       string            `json:"version"`
	Developer     string            `json:"developer"`
	Author        string            `json:"author"`
	Icon          string            `json:"icon"`
	Thumbnail     string            `json:"thumbnail,omitempty"`
	Screenshots   []string          `json:"screenshots,omitempty"`
	Architectures []string          `json:"architectures,omitempty"`
	Scheme        string            `json:"scheme"`
	Port          string            `json:"port"`
	IndexPath     string            `json:"index_path"`
	Tips          string            `json:"tips,omitempty"`
}

// ParseNativeApp builds an AppSummary from MingYue's native app.json manifest.
func ParseNativeApp(src Source, slug string, raw []byte, assets []string) AppSummary {
	var m NativeAppManifest
	_ = json.Unmarshal(raw, &m)

	appID := sanitizeStackName(m.ID)
	if m.ID == "" {
		appID = sanitizeStackName(slug)
	}
	titleEN, titleZH := pickLocalizedPair(m.Name, slug)
	tagEN, tagZH := pickLocalizedPair(m.Tagline, "")
	descEN, descZH := pickLocalizedPair(m.Description, "")

	category := strings.TrimSpace(m.Category)
	if category == "" {
		category = "Utilities"
	}
	scheme := strings.ToLower(strings.TrimSpace(m.Scheme))
	if scheme != "https" {
		scheme = "http"
	}
	indexPath := strings.TrimSpace(m.IndexPath)
	if indexPath == "" {
		indexPath = "/"
	} else if !strings.HasPrefix(indexPath, "/") {
		indexPath = "/" + indexPath
	}

	iconURL := strings.TrimSpace(m.Icon)
	thumbURL := strings.TrimSpace(m.Thumbnail)
	screenshots := m.Screenshots
	var localScreenshots []string
	for _, a := range assets {
		assetURL := fmt.Sprintf("/api/v1/appstore/assets/%s/%s/%s", src.ID, slug, a)
		base := strings.TrimSuffix(a, path.Ext(a))
		switch {
		case base == "icon":
			iconURL = assetURL
		case base == "thumbnail":
			thumbURL = assetURL
		case strings.HasPrefix(base, "screenshot"):
			localScreenshots = append(localScreenshots, assetURL)
		}
	}
	if len(localScreenshots) > 0 {
		sort.Strings(localScreenshots)
		screenshots = localScreenshots
	}

	return AppSummary{
		ID:            src.ID + ":" + slug,
		SourceID:      src.ID,
		SourceName:    src.Name,
		Slug:          slug,
		AppID:         appID,
		Title:         titleEN,
		TitleZH:       titleZH,
		Tagline:       tagEN,
		TaglineZH:     tagZH,
		Description:   descEN,
		DescriptionZH: descZH,
		Category:      category,
		IconURL:       iconURL,
		ThumbnailURL:  thumbURL,
		Screenshots:   screenshots,
		Architectures: m.Architectures,
		Developer:     strings.TrimSpace(m.Developer),
		Author:        strings.TrimSpace(m.Author),
		Version:       strings.TrimSpace(m.Version),
		Scheme:        scheme,
		PortMap:       strings.TrimSpace(m.Port),
		IndexPath:     indexPath,
		Tips:          strings.TrimSpace(m.Tips),
	}
}

// ParseComposeApp extracts CasaOS x-casaos metadata from a docker-compose.yml buffer.
func ParseComposeApp(src Source, slug string, raw []byte, assets []string) AppSummary {
	type casaOSTips struct {
		BeforeInstall map[string]string `yaml:"before_install"`
		Custom        string            `yaml:"custom"`
	}
	type casaOSMeta struct {
		ID            string            `yaml:"id"`
		Main          string            `yaml:"main"`
		Architectures []string          `yaml:"architectures"`
		Category      string            `yaml:"category"`
		Author        string            `yaml:"author"`
		Developer     string            `yaml:"developer"`
		Icon          string            `yaml:"icon"`
		Thumbnail     string            `yaml:"thumbnail"`
		Screenshots   []string          `yaml:"screenshot_link"`
		Title         map[string]string `yaml:"title"`
		Tagline       map[string]string `yaml:"tagline"`
		Description   map[string]string `yaml:"description"`
		Version       string            `yaml:"version"`
		Scheme        string            `yaml:"scheme"`
		PortMap       string            `yaml:"port_map"`
		Index         string            `yaml:"index"`
		Tips          casaOSTips        `yaml:"tips"`
	}
	var doc struct {
		Name    string     `yaml:"name"`
		XCasaOS casaOSMeta `yaml:"x-casaos"`
	}
	_ = yaml.Unmarshal(raw, &doc)
	meta := doc.XCasaOS

	appID := strings.ToLower(strings.TrimSpace(doc.Name))
	if appID == "" {
		appID = strings.ToLower(strings.TrimSpace(meta.Main))
	}
	if appID == "" {
		appID = strings.ToLower(slug)
	}
	appID = sanitizeStackName(appID)

	titleEN, titleZH := pickLocalizedPair(meta.Title, slug)
	tagEN, tagZH := pickLocalizedPair(meta.Tagline, "")
	descEN, descZH := pickLocalizedPair(meta.Description, "")

	category := strings.TrimSpace(meta.Category)
	if category == "" {
		category = "Utilities"
	}
	scheme := strings.ToLower(strings.TrimSpace(meta.Scheme))
	if scheme != "https" {
		scheme = "http"
	}
	indexPath := strings.TrimSpace(meta.Index)
	if indexPath == "" {
		indexPath = "/"
	} else if !strings.HasPrefix(indexPath, "/") {
		indexPath = "/" + indexPath
	}

	// Prefer local extracted icon/screenshots when available
	iconURL := strings.TrimSpace(meta.Icon)
	thumbURL := strings.TrimSpace(meta.Thumbnail)
	screenshots := meta.Screenshots
	var localScreenshots []string
	for _, a := range assets {
		assetURL := fmt.Sprintf("/api/v1/appstore/assets/%s/%s/%s", src.ID, slug, a)
		base := strings.TrimSuffix(a, path.Ext(a))
		switch {
		case base == "icon":
			iconURL = assetURL
		case base == "thumbnail":
			thumbURL = assetURL
		case strings.HasPrefix(base, "screenshot"):
			localScreenshots = append(localScreenshots, assetURL)
		}
	}
	if len(localScreenshots) > 0 {
		sort.Strings(localScreenshots)
		screenshots = localScreenshots
	}

	tips := ""
	if len(meta.Tips.BeforeInstall) > 0 {
		_, zhTip := pickLocalizedPair(meta.Tips.BeforeInstall, "")
		tips = zhTip
	}

	return AppSummary{
		ID:            src.ID + ":" + slug,
		SourceID:      src.ID,
		SourceName:    src.Name,
		Slug:          slug,
		AppID:         appID,
		Title:         titleEN,
		TitleZH:       titleZH,
		Tagline:       tagEN,
		TaglineZH:     tagZH,
		Description:   descEN,
		DescriptionZH: descZH,
		Category:      category,
		IconURL:       iconURL,
		ThumbnailURL:  thumbURL,
		Screenshots:   screenshots,
		Architectures: meta.Architectures,
		Developer:     strings.TrimSpace(meta.Developer),
		Author:        strings.TrimSpace(meta.Author),
		Version:       strings.TrimSpace(meta.Version),
		Scheme:        scheme,
		PortMap:       strings.TrimSpace(meta.PortMap),
		IndexPath:     indexPath,
		Tips:          tips,
	}
}

// RenderCompose substitutes common CasaOS variables and optional port override into a raw compose YAML.
func RenderCompose(raw, appID, origPort, hostPort, dataRoot string) string {
	out := raw
	cleanID := sanitizeStackName(appID)
	cleanRoot := strings.TrimRight(strings.TrimSpace(dataRoot), "/")
	if cleanRoot == "" {
		cleanRoot = "/DATA/AppData"
	}

	out = strings.ReplaceAll(out, "/DATA/AppData/$AppID", cleanRoot+"/"+cleanID)
	out = strings.ReplaceAll(out, "/DATA/AppData/${AppID}", cleanRoot+"/"+cleanID)
	out = strings.ReplaceAll(out, "$AppID", cleanID)
	out = strings.ReplaceAll(out, "${AppID}", cleanID)
	out = strings.ReplaceAll(out, "$PUID", "1000")
	out = strings.ReplaceAll(out, "${PUID}", "1000")
	out = strings.ReplaceAll(out, "$PGID", "1000")
	out = strings.ReplaceAll(out, "${PGID}", "1000")
	out = strings.ReplaceAll(out, "$TZ", "Asia/Shanghai")
	out = strings.ReplaceAll(out, "${TZ}", "Asia/Shanghai")

	if origPort != "" && hostPort != "" && origPort != hostPort {
		out = strings.Replace(out, fmt.Sprintf(`published: "%s"`, origPort), fmt.Sprintf(`published: "%s"`, hostPort), 1)
		out = strings.Replace(out, fmt.Sprintf(`published: %s`, origPort), fmt.Sprintf(`published: "%s"`, hostPort), 1)
		out = strings.Replace(out, fmt.Sprintf(`"%s:%s"`, origPort, origPort), fmt.Sprintf(`"%s:%s"`, hostPort, origPort), 1)
	}
	return out
}

func LoadCachedCatalog(cacheDir string) ([]AppSummary, error) {
	raw, err := os.ReadFile(filepath.Join(cacheDir, "catalog.json"))
	if err != nil {
		return nil, err
	}
	var items []AppSummary
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func pickLocalizedPair(m map[string]string, fallback string) (en string, zh string) {
	if len(m) == 0 {
		return fallback, ""
	}
	for k, v := range m {
		lk := strings.ToLower(strings.TrimSpace(k))
		tv := strings.TrimSpace(v)
		if tv == "" {
			continue
		}
		if lk == "en_us" || lk == "en-us" || lk == "en" {
			en = tv
		}
		if lk == "zh_cn" || lk == "zh-cn" || lk == "zh" {
			zh = tv
		}
	}
	if en == "" && zh != "" {
		en = zh
	}
	if en == "" {
		for _, v := range m {
			if tv := strings.TrimSpace(v); tv != "" {
				en = tv
				break
			}
		}
	}
	if en == "" {
		en = fallback
	}
	return en, zh
}

func sanitizeStackName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else if r == ' ' || r == '.' {
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-_")
	if out == "" {
		return "app"
	}
	return out
}

func isImageAssetName(lower string) bool {
	return strings.HasSuffix(lower, ".png") ||
		strings.HasSuffix(lower, ".svg") ||
		strings.HasSuffix(lower, ".webp") ||
		strings.HasSuffix(lower, ".jpg") ||
		strings.HasSuffix(lower, ".jpeg")
}

// IsValidSlug reports whether a slug is safe for filesystem access.
func IsValidSlug(s string) bool {
	return validSlugRe.MatchString(s)
}
