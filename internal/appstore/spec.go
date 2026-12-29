package appstore

import (
	"fmt"
	"io"
	"path"
	"regexp"
	"sort"
	"strings"
	"sync"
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

// Source represents one configured App Store source (remote GitHub repo or local private store).
type Source struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Adapter      string `json:"adapter"` // "native" | "casaos" | "local"
	RepoURL      string `json:"repo_url,omitempty"`
	Branch       string `json:"branch,omitempty"`
	LocalPath    string `json:"local_path,omitempty"`
	GitRemote    string `json:"git_remote,omitempty"`
	GitBranch    string `json:"git_branch,omitempty"`
	Enabled      bool   `json:"enabled"`
	BuiltIn      bool   `json:"built_in"`
	AppCount        int    `json:"app_count"`
	CatalogVersion  string `json:"catalog_version,omitempty"`
	LastSyncedAt    string `json:"last_synced_at,omitempty"`
	LastIndexedAt   string `json:"last_indexed_at,omitempty"`
	LastPulledAt    string `json:"last_pulled_at,omitempty"`
	LastPushedAt    string `json:"last_pushed_at,omitempty"`
	LastPublishedAt string `json:"last_published_at,omitempty"`
	Syncing         bool   `json:"syncing"`
	LastError    string `json:"last_error,omitempty"`
}

// AdapterInfo describes one registered store format adapter exposed to the UI.
type AdapterInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Remote      bool   `json:"remote"`
}

// ConfigField declares one user-configurable Compose variable rendered by the install wizard.
type ConfigField struct {
	Key         string            `json:"key"`
	Type        string            `json:"type"` // "path" | "text" | "password" | "number"
	Label       map[string]string `json:"label"`
	Description map[string]string `json:"description,omitempty"`
	Default     string            `json:"default,omitempty"`
	Placeholder string            `json:"placeholder,omitempty"`
	Required    bool              `json:"required,omitempty"`
}

// NativeAppManifest is MingYue's own first-class app.json schema for mingyue-store and local private stores.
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
	Fields        []ConfigField     `json:"fields,omitempty"`
}

// AppSummary is the normalized catalog item shared across all store adapters.
type AppSummary struct {
	ID            string   `json:"id"` // "<source_id>:<slug>"
	SourceID      string   `json:"source_id"`
	SourceName    string   `json:"source_name"`
	SourceAdapter string   `json:"source_adapter"`
	Slug          string   `json:"slug"`
	AppID         string   `json:"app_id"`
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
	IndexPath     string        `json:"index_path"`
	Tips          string        `json:"tips,omitempty"`
	Fields        []ConfigField `json:"fields,omitempty"`
}

// AppDetail extends AppSummary with raw docker-compose.yml template.
type AppDetail struct {
	AppSummary
	ComposeYAML string `json:"compose_yaml"`
}

// StoreIndex is the format_version=1 index.json written by native & local private stores.
type StoreIndex struct {
	FormatVersion int             `json:"format_version"`
	StoreName     string          `json:"store_name"`
	Categories    []CategoryDef   `json:"categories,omitempty"`
	Apps          []StoreIndexApp `json:"apps"`
}

// StoreIndexApp embeds NativeAppManifest with relative repo paths.
type StoreIndexApp struct {
	Slug string `json:"slug"`
	NativeAppManifest
	Compose  string `json:"compose"`
	Manifest string `json:"manifest"`
}

// Adapter parses a remote store archive into normalized AppSummary items.
type Adapter interface {
	Info() AdapterInfo
	ExtractTarball(r io.Reader, src Source, cacheDir string) ([]AppSummary, error)
}

var (
	adaptersMu sync.RWMutex
	adapters   = map[string]Adapter{}
)

// RegisterAdapter registers a store format adapter by its ID.
func RegisterAdapter(a Adapter) {
	adaptersMu.Lock()
	defer adaptersMu.Unlock()
	adapters[a.Info().ID] = a
}

// GetAdapter retrieves a registered adapter by ID (defaults to "native" if empty).
func GetAdapter(id string) (Adapter, bool) {
	adaptersMu.RLock()
	defer adaptersMu.RUnlock()
	key := strings.ToLower(strings.TrimSpace(id))
	if key == "" {
		key = "native"
	}
	a, ok := adapters[key]
	return a, ok
}

// ListAdapters returns all registered store adapters sorted deterministically.
func ListAdapters() []AdapterInfo {
	adaptersMu.RLock()
	defer adaptersMu.RUnlock()
	out := make([]AdapterInfo, 0, len(adapters)+1)
	for _, a := range adapters {
		out = append(out, a.Info())
	}
	out = append(out, AdapterInfo{
		ID:          "local",
		Name:        "MingYue Local Private Store",
		Description: "本地私有商店（按原生 app.json + docker-compose.yml 规范维护，可一键导出 ZIP）",
		Remote:      false,
	})
	sort.Slice(out, func(i, j int) bool {
		order := map[string]int{"native": 0, "casaos": 1, "local": 2}
		oi, oki := order[out[i].ID]
		oj, okj := order[out[j].ID]
		if !oki {
			oi = 99
		}
		if !okj {
			oj = 99
		}
		if oi != oj {
			return oi < oj
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// DefaultSources returns the preconfigured official MingYue store and optional CasaOS community adapter source.
func DefaultSources() []Source {
	return []Source{
		{
			ID:      "mingyue-official",
			Name:    "MingYue Official Store",
			Adapter: "native",
			RepoURL: "https://github.com/KOPElan/mingyue-store",
			Branch:  "main",
			Enabled: true,
			BuiltIn: true,
		},
		{
			ID:      "casaos-community",
			Name:    "CasaOS AppStore",
			Adapter: "casaos",
			RepoURL: "https://github.com/IceWhaleTech/CasaOS-AppStore",
			Branch:  "main",
			Enabled: true,
			BuiltIn: true,
		},
	}
}

// IsValidSlug reports whether a slug is safe for filesystem access.
func IsValidSlug(s string) bool {
	return validSlugRe.MatchString(s)
}

func SanitizeSlug(s string) string {
	return sanitizeStackName(s)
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

func applyLocalAssets(src Source, slug string, assets []string, iconURL, thumbURL string, screenshots []string) (string, string, []string) {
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
	return iconURL, thumbURL, screenshots
}
