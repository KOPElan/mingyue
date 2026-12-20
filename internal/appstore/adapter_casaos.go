package appstore

import (
	"io"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// CasaOS compatibility adapter — completely isolated in this single file.
// Remove this file to drop CasaOS AppStore support with zero impact on core engine.
type casaOSAdapter struct{}

func init() {
	RegisterAdapter(casaOSAdapter{})
}

func (casaOSAdapter) Info() AdapterInfo {
	return AdapterInfo{
		ID:          "casaos",
		Name:        "CasaOS Compatible",
		Description: "兼容 CasaOS AppStore 格式（Apps/<App>/docker-compose.yml + x-casaos）",
		Remote:      true,
	}
}

func (casaOSAdapter) ExtractTarball(r io.Reader, src Source, cacheDir string) ([]AppSummary, error) {
	ex, cleanup, err := extractAppsTarball(r, cacheDir, false)
	if err != nil {
		return nil, err
	}
	items := make([]AppSummary, 0, len(ex.composeMap))
	for slug, raw := range ex.composeMap {
		items = append(items, ParseCasaOSCompose(src, slug, raw, ex.localAssets[slug]))
	}
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Title) < strings.ToLower(items[j].Title)
	})
	if err := commitCatalog(cacheDir, items, cleanup); err != nil {
		return nil, err
	}
	return items, nil
}

// ParseCasaOSCompose extracts x-casaos metadata from a CasaOS-style docker-compose.yml.
func ParseCasaOSCompose(src Source, slug string, raw []byte, assets []string) AppSummary {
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

	iconURL, thumbURL, screenshots := applyLocalAssets(src, slug, assets, strings.TrimSpace(meta.Icon), strings.TrimSpace(meta.Thumbnail), meta.Screenshots)

	tips := ""
	if len(meta.Tips.BeforeInstall) > 0 {
		_, zhTip := pickLocalizedPair(meta.Tips.BeforeInstall, "")
		tips = zhTip
	}

	return AppSummary{
		ID:            src.ID + ":" + slug,
		SourceID:      src.ID,
		SourceName:    src.Name,
		SourceAdapter: "casaos",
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
