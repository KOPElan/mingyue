package appstore

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LocalAppInput holds fields for creating or updating an app inside a private local store.
type LocalAppInput struct {
	Slug          string   `json:"slug"`
	Title         string   `json:"title"`
	TitleZH       string   `json:"title_zh,omitempty"`
	Tagline       string   `json:"tagline,omitempty"`
	TaglineZH     string   `json:"tagline_zh,omitempty"`
	Description   string   `json:"description,omitempty"`
	DescriptionZH string   `json:"description_zh,omitempty"`
	Category      string   `json:"category,omitempty"`
	Version       string   `json:"version,omitempty"`
	Developer     string   `json:"developer,omitempty"`
	Icon          string   `json:"icon,omitempty"`
	Port          string   `json:"port,omitempty"`
	Scheme        string   `json:"scheme,omitempty"`
	IndexPath     string   `json:"index_path,omitempty"`
	Architectures []string `json:"architectures,omitempty"`
	ComposeYAML   string   `json:"compose_yaml"`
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
		category = "Utilities"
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

	manifest := NativeAppManifest{
		ID:            slug,
		Name:          map[string]string{"en_us": titleEN, "zh_cn": titleZH},
		Tagline:       map[string]string{"en_us": strings.TrimSpace(in.Tagline), "zh_cn": strings.TrimSpace(in.TaglineZH)},
		Description:   map[string]string{"en_us": strings.TrimSpace(in.Description), "zh_cn": strings.TrimSpace(in.DescriptionZH)},
		Category:      category,
		Version:       strings.TrimSpace(in.Version),
		Developer:     strings.TrimSpace(in.Developer),
		Author:        storeName,
		Icon:          strings.TrimSpace(in.Icon),
		Architectures: archs,
		Scheme:        scheme,
		Port:          strings.TrimSpace(in.Port),
		IndexPath:     indexPath,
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
		metaRaw, err := os.ReadFile(filepath.Join(appsRoot, slug, "app.json"))
		if err != nil {
			continue
		}
		item := ParseNativeApp(src, slug, metaRaw, nil)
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
