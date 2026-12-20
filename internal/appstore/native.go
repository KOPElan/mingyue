package appstore

import (
	"encoding/json"
	"io"
	"sort"
	"strings"
)

type nativeAdapter struct{}

func init() {
	RegisterAdapter(nativeAdapter{})
}

func (nativeAdapter) Info() AdapterInfo {
	return AdapterInfo{
		ID:          "native",
		Name:        "MingYue Native",
		Description: "明月原生规范（apps/<slug>/app.json + 纯净 docker-compose.yml + screenshots/）",
		Remote:      true,
	}
}

func (nativeAdapter) ExtractTarball(r io.Reader, src Source, cacheDir string) ([]AppSummary, error) {
	ex, cleanup, err := extractAppsTarball(r, cacheDir, true)
	if err != nil {
		return nil, err
	}
	items := make([]AppSummary, 0, len(ex.composeMap))
	for slug := range ex.composeMap {
		metaRaw, ok := ex.manifestMap[slug]
		if !ok {
			// Native adapter strictly reads app.json manifests (skip directories without app.json).
			continue
		}
		items = append(items, ParseNativeApp(src, slug, metaRaw, ex.localAssets[slug]))
	}
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Title) < strings.ToLower(items[j].Title)
	})
	if err := commitCatalog(cacheDir, items, cleanup); err != nil {
		return nil, err
	}
	return items, nil
}

// ParseNativeApp builds an AppSummary from MingYue's native app.json manifest.
func ParseNativeApp(src Source, slug string, raw []byte, assets []string) AppSummary {
	var m NativeAppManifest
	_ = json.Unmarshal(raw, &m)

	appID := sanitizeStackName(m.ID)
	if strings.TrimSpace(m.ID) == "" {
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

	iconURL, thumbURL, screenshots := applyLocalAssets(src, slug, assets, strings.TrimSpace(m.Icon), strings.TrimSpace(m.Thumbnail), m.Screenshots)

	return AppSummary{
		ID:            src.ID + ":" + slug,
		SourceID:      src.ID,
		SourceName:    src.Name,
		SourceAdapter: "native",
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
		Fields:        m.Fields,
	}
}
