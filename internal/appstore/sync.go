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
	"path/filepath"
	"strings"
	"time"
)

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

// SyncSource downloads a remote store tarball and delegates parsing to its configured adapter.
func SyncSource(ctx context.Context, src Source, cacheDir string) ([]AppSummary, error) {
	adapter, ok := GetAdapter(src.Adapter)
	if !ok {
		return nil, fmt.Errorf("未找到商店适配器: %s", src.Adapter)
	}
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
	return adapter.ExtractTarball(resp.Body, src, cacheDir)
}

type extractedArchive struct {
	composeMap    map[string][]byte
	manifestMap   map[string][]byte
	localAssets   map[string][]string
	categoriesRaw []byte
}

func extractAppsTarball(r io.Reader, cacheDir string, wantManifest bool) (*extractedArchive, func(), error) {
	gzr, err := gzip.NewReader(r)
	if err != nil {
		return nil, nil, fmt.Errorf("解压 gzip 失败: %w", err)
	}
	defer gzr.Close()

	parent := filepath.Dir(cacheDir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return nil, nil, err
	}
	tmpDir := cacheDir + ".tmp"
	_ = os.RemoveAll(tmpDir)
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return nil, nil, err
	}
	cleanup := func() { _ = os.RemoveAll(tmpDir) }

	res := &extractedArchive{
		composeMap:  make(map[string][]byte),
		manifestMap: make(map[string][]byte),
		localAssets: make(map[string][]string),
	}

	tr := tar.NewReader(gzr)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			cleanup()
			return nil, nil, fmt.Errorf("读取归档失败: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		parts := strings.Split(strings.TrimPrefix(filepath.ToSlash(hdr.Name), "./"), "/")
		if len(parts) == 2 && strings.ToLower(parts[1]) == "categories.json" && hdr.Size > 0 && hdr.Size <= maxComposeBytes {
			if raw, err := io.ReadAll(io.LimitReader(tr, maxComposeBytes)); err == nil {
				res.categoriesRaw = raw
				_ = os.WriteFile(filepath.Join(tmpDir, "categories.json"), raw, 0o644)
			}
			continue
		}
		if len(parts) != 4 && len(parts) != 5 {
			continue
		}
		if strings.ToLower(parts[1]) != "apps" {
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
		isManifest := wantManifest && !isNestedScreenshot && lowerFile == "app.json"
		isAsset := isImageAssetName(lowerFile)
		if !isCompose && !isManifest && !isAsset {
			continue
		}
		if len(res.composeMap) >= maxAppsPerStore && isCompose {
			continue
		}

		appDir := filepath.Join(tmpDir, slug)
		if err := os.MkdirAll(appDir, 0o755); err != nil {
			cleanup()
			return nil, nil, err
		}

		if isCompose {
			if hdr.Size <= 0 || hdr.Size > maxComposeBytes {
				continue
			}
			raw, err := io.ReadAll(io.LimitReader(tr, maxComposeBytes))
			if err != nil {
				cleanup()
				return nil, nil, err
			}
			if err := os.WriteFile(filepath.Join(appDir, "docker-compose.yml"), raw, 0o644); err != nil {
				cleanup()
				return nil, nil, err
			}
			res.composeMap[slug] = raw
		} else if isManifest {
			if hdr.Size <= 0 || hdr.Size > maxComposeBytes {
				continue
			}
			raw, err := io.ReadAll(io.LimitReader(tr, maxComposeBytes))
			if err != nil {
				cleanup()
				return nil, nil, err
			}
			if err := os.WriteFile(filepath.Join(appDir, "app.json"), raw, 0o644); err != nil {
				cleanup()
				return nil, nil, err
			}
			res.manifestMap[slug] = raw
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
			res.localAssets[slug] = append(res.localAssets[slug], saveName)
		}
	}
	return res, cleanup, nil
}

func commitCatalog(cacheDir string, items []AppSummary, cleanup func()) error {
	tmpDir := cacheDir + ".tmp"
	oldDir := cacheDir + ".old"
	raw, err := json.Marshal(items)
	if err != nil {
		cleanup()
		return err
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "catalog.json"), raw, 0o644); err != nil {
		cleanup()
		return err
	}
	_ = os.RemoveAll(oldDir)
	if _, err := os.Stat(cacheDir); err == nil {
		if err := os.Rename(cacheDir, oldDir); err != nil {
			cleanup()
			return err
		}
	}
	if err := os.Rename(tmpDir, cacheDir); err != nil {
		_ = os.Rename(oldDir, cacheDir)
		cleanup()
		return err
	}
	_ = os.RemoveAll(oldDir)
	return nil
}

// RenderCompose substitutes common store placeholders and optional port override into a compose YAML.
func RenderCompose(raw, appID, origPort, hostPort, dataRoot string) string {
	out := raw
	cleanID := sanitizeStackName(appID)
	cleanRoot := strings.TrimRight(strings.TrimSpace(dataRoot), "/")
	if cleanRoot == "" {
		cleanRoot = "/srv/mingyue/apps"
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
	out = strings.ReplaceAll(out, "$UMASK", "022")
	out = strings.ReplaceAll(out, "${UMASK}", "022")
	out = strings.ReplaceAll(out, "$APP_ID", cleanID)
	out = strings.ReplaceAll(out, "${APP_ID}", cleanID)

	if origPort != "" && hostPort != "" && origPort != hostPort {
		out = strings.Replace(out, fmt.Sprintf(`published: "%s"`, origPort), fmt.Sprintf(`published: "%s"`, hostPort), 1)
		out = strings.Replace(out, fmt.Sprintf(`published: %s`, origPort), fmt.Sprintf(`published: "%s"`, hostPort), 1)
		out = strings.Replace(out, fmt.Sprintf(`"%s:%s"`, origPort, origPort), fmt.Sprintf(`"%s:%s"`, hostPort, origPort), 1)
	}
	return out
}

// RenderComposeVars substitutes built-in placeholders, port override, and user-configured field variables.
func RenderComposeVars(raw, appID, origPort, hostPort, dataRoot string, fields []ConfigField, vars map[string]string) string {
	out := RenderCompose(raw, appID, origPort, hostPort, dataRoot)
	resolved := make(map[string]string, len(fields)+len(vars))
	for _, f := range fields {
		key := strings.TrimSpace(f.Key)
		if key == "" {
			continue
		}
		val := strings.TrimSpace(vars[key])
		if val == "" {
			val = strings.TrimSpace(f.Default)
		}
		resolved[key] = val
	}
	for k, v := range vars {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		if _, exists := resolved[key]; !exists {
			resolved[key] = strings.TrimSpace(v)
		}
	}
	for key, val := range resolved {
		out = strings.ReplaceAll(out, "${"+key+"}", val)
		out = strings.ReplaceAll(out, "$"+key, val)
	}
	return out
}

// LoadCachedCatalog reads a previously synced catalog.json from disk.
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
