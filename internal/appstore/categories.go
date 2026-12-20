package appstore

import (
	"encoding/json"
	"os"
	"strings"
)

// CategoryDef describes one canonical store category with localized labels.
type CategoryDef struct {
	ID    string            `json:"id"`
	Label map[string]string `json:"label"`
}

// DefaultCategories returns the fallback official category registry before the first remote sync.
func DefaultCategories() []CategoryDef {
	return []CategoryDef{
		{ID: "media", Label: map[string]string{"en_us": "Media", "zh_cn": "影音媒体", "zh_tw": "影音媒體"}},
		{ID: "photos", Label: map[string]string{"en_us": "Photos", "zh_cn": "相册图库", "zh_tw": "相簿圖庫"}},
		{ID: "cloud", Label: map[string]string{"en_us": "Cloud", "zh_cn": "云存储", "zh_tw": "雲端儲存"}},
		{ID: "downloader", Label: map[string]string{"en_us": "Downloader", "zh_cn": "下载工具", "zh_tw": "下載工具"}},
		{ID: "home-automation", Label: map[string]string{"en_us": "Home Automation", "zh_cn": "智能家居", "zh_tw": "智慧家庭"}},
		{ID: "developer", Label: map[string]string{"en_us": "Developer", "zh_cn": "开发工具", "zh_tw": "開發工具"}},
		{ID: "network", Label: map[string]string{"en_us": "Network", "zh_cn": "网络工具", "zh_tw": "網路工具"}},
		{ID: "security", Label: map[string]string{"en_us": "Security", "zh_cn": "安全隐私", "zh_tw": "安全隱私"}},
		{ID: "monitoring", Label: map[string]string{"en_us": "Monitoring", "zh_cn": "监控运维", "zh_tw": "監控維運"}},
		{ID: "productivity", Label: map[string]string{"en_us": "Productivity", "zh_cn": "效率办公", "zh_tw": "效率辦公"}},
		{ID: "ai", Label: map[string]string{"en_us": "AI", "zh_cn": "人工智能", "zh_tw": "人工智慧"}},
		{ID: "utilities", Label: map[string]string{"en_us": "Utilities", "zh_cn": "实用工具", "zh_tw": "實用工具"}},
		{ID: "other", Label: map[string]string{"en_us": "Other", "zh_cn": "其他", "zh_tw": "其他"}},
	}
}

var externalCategoryAliases = map[string]string{
	"media server":            "media",
	"video":                   "media",
	"music":                   "media",
	"audio":                   "media",
	"entertainment":           "media",
	"gallery":                 "photos",
	"photo":                   "photos",
	"image":                   "photos",
	"cloud storage":           "cloud",
	"file sync":               "cloud",
	"file sharing":            "cloud",
	"file management":         "cloud",
	"download":                "downloader",
	"downloads":               "downloader",
	"torrent":                 "downloader",
	"home":                    "home-automation",
	"smart home":              "home-automation",
	"iot":                     "home-automation",
	"dev":                     "developer",
	"development":             "developer",
	"database":                "developer",
	"databases":               "developer",
	"git":                     "developer",
	"coding":                  "developer",
	"networking":              "network",
	"proxy":                   "network",
	"vpn":                     "network",
	"dns":                     "network",
	"backup":                  "security",
	"privacy":                 "security",
	"password":                "security",
	"authentication":          "security",
	"monitor":                 "monitoring",
	"analytics":               "monitoring",
	"observability":           "monitoring",
	"status":                  "monitoring",
	"office":                  "productivity",
	"notes":                   "productivity",
	"wiki":                    "productivity",
	"document":                "productivity",
	"documents":               "productivity",
	"knowledge":               "productivity",
	"artificial intelligence": "ai",
	"llm":                     "ai",
	"machine learning":        "ai",
	"tools":                   "utilities",
	"tool":                    "utilities",
	"utility":                 "utilities",
	"system":                  "utilities",
	"misc":                    "other",
	"miscellaneous":           "other",
}

// NormalizeCategory maps any native or external English category name onto the official registry ID.
// Unmatched categories always fall back to "other".
func NormalizeCategory(raw string, registry []CategoryDef) string {
	key := strings.ToLower(strings.TrimSpace(raw))
	if key == "" {
		return "other"
	}
	if len(registry) == 0 {
		registry = DefaultCategories()
	}
	for _, c := range registry {
		if strings.ToLower(strings.TrimSpace(c.ID)) == key {
			return c.ID
		}
		if en := strings.ToLower(strings.TrimSpace(c.Label["en_us"])); en != "" && en == key {
			return c.ID
		}
	}
	if mapped, ok := externalCategoryAliases[key]; ok {
		for _, c := range registry {
			if c.ID == mapped {
				return mapped
			}
		}
	}
	return "other"
}

// LoadCategories reads a synced categories.json file, returning nil if missing or invalid.
func LoadCategories(filePath string) []CategoryDef {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil
	}
	var cats []CategoryDef
	if err := json.Unmarshal(raw, &cats); err != nil || len(cats) == 0 {
		return nil
	}
	out := make([]CategoryDef, 0, len(cats))
	for _, c := range cats {
		if id := strings.TrimSpace(c.ID); id != "" {
			c.ID = id
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
