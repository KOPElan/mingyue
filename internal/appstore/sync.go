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
	"regexp"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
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
	// Both adapters build from maps. Equal titles must keep a stable order
	// across refreshes so pagination and catalog versions stay consistent.
	sort.Slice(items, func(i, j int) bool {
		a, b := strings.ToLower(items[i].Title), strings.ToLower(items[j].Title)
		if a == b {
			return items[i].ID < items[j].ID
		}
		return a < b
	})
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

// RenderCompose keeps the CasaOS entry point on the same substitution path.
func RenderCompose(raw, appID, origPort, hostPort, dataRoot string) string {
	return RenderComposeVars(raw, appID, origPort, hostPort, dataRoot, nil, nil)
}

type composeValue struct {
	text string
	set  bool
}

// RenderComposeVars renders values once, before Docker Compose reads the YAML.
func RenderComposeVars(raw, appID, origPort, hostPort, dataRoot string, fields []ConfigField, vars map[string]string) string {
	values := make(map[string]composeValue, len(fields)+len(vars)+6)
	for k, v := range vars {
		values[k] = composeValue{strings.TrimSpace(v), true}
	}
	for _, f := range fields {
		key := strings.TrimSpace(f.Key)
		v, set := vars[key]
		v = strings.TrimSpace(v)
		if v == "" {
			v = strings.TrimSpace(f.Default)
		}
		values[key] = composeValue{v, set || v != ""}
	}
	cleanID := strings.ToLower(strings.TrimSpace(appID))
	// Preserve valid trailing hyphens and underscores in the helper's stack name.
	if !IsValidSlug(cleanID) || strings.Contains(cleanID, ".") {
		cleanID = sanitizeStackName(appID)
	}
	values["AppID"] = composeValue{cleanID, true}
	values["APP_ID"] = values["AppID"]
	values["PUID"] = composeValue{"1000", true}
	values["PGID"] = values["PUID"]
	values["TZ"] = composeValue{"Asia/Shanghai", true}
	values["UMASK"] = composeValue{"022", true}
	cleanRoot := strings.TrimRight(strings.TrimSpace(dataRoot), "/")
	if cleanRoot == "" {
		cleanRoot = "/srv/mingyue/apps"
	}

	return renderComposeYAML(raw, values, cleanRoot+"/"+cleanID, cleanID, origPort, hostPort)
}

func mappingValue(n *yaml.Node, key string) *yaml.Node {
	if n != nil && n.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(n.Content); i += 2 {
			if n.Content[i].Value == key {
				return n.Content[i+1]
			}
		}
	}
	return nil
}

// Override one published port. Prefer the declared CasaOS main service,
// then the application/project name, then the first exact match in YAML order.
func overrideComposePort(root *yaml.Node, appID, from, to string) bool {
	replace := func(service *yaml.Node) bool {
		ports := mappingValue(service, "ports")
		if ports == nil || ports.Kind != yaml.SequenceNode {
			return false
		}
		for _, binding := range ports.Content {
			switch binding.Kind {
			case yaml.MappingNode:
				published := mappingValue(binding, "published")
				if published != nil && published.Kind == yaml.ScalarNode && published.Value == from {
					published.Value = to
					published.Tag = "!!str"
					published.Style = yaml.DoubleQuotedStyle
					return true
				}
			case yaml.ScalarNode:
				// [host IP:]published:target[/protocol]. Split from the right
				// to leave an IPv6 host, protocol and container port untouched.
				end := strings.LastIndexByte(binding.Value, ':')
				if end < 1 {
					continue
				}
				start := strings.LastIndexByte(binding.Value[:end], ':') + 1
				if binding.Value[start:end] == from {
					binding.Value = binding.Value[:start] + to + binding.Value[end:]
					return true
				}
			}
		}
		return false
	}
	services := mappingValue(root, "services")
	if services == nil {
		return replace(root)
	} // Standalone service fragments.
	if services.Kind != yaml.MappingNode {
		return false
	}
	if main := mappingValue(mappingValue(root, "x-casaos"), "main"); main != nil {
		if svc := mappingValue(services, main.Value); svc != nil {
			return replace(svc)
		}
	}
	if replace(mappingValue(services, appID)) {
		return true
	}
	if name := mappingValue(root, "name"); name != nil && replace(mappingValue(services, name.Value)) {
		return true
	}
	for i := 1; i < len(services.Content); i += 2 {
		if replace(services.Content[i]) {
			return true
		}
	}
	return false
}

// Walk values only. Keep comments, keys, aliases and scalar boundaries intact.
// Preserve the original bytes when no substitutions were made.
func renderComposeYAML(raw string, values map[string]composeValue, appDir, appID, origPort, hostPort string) string {
	override := origPort != "" && hostPort != "" && origPort != hostPort
	if !override && !strings.Contains(raw, "$") {
		return raw
	}
	var buf strings.Builder
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	dec := yaml.NewDecoder(strings.NewReader(raw))
	changed := false
	var visit func(*yaml.Node)
	visit = func(n *yaml.Node) {
		if n.Kind == yaml.ScalarNode && strings.Contains(n.Value, "$") {
			if v := expandCompose(n.Value, values, appDir); v != n.Value {
				n.Value = v
				changed = true
			}
		}
		for i, child := range n.Content {
			if n.Kind != yaml.MappingNode || i%2 == 1 {
				visit(child)
			}
		}
	}
	for {
		var doc yaml.Node
		err := dec.Decode(&doc)
		if err == io.EOF {
			break
		}
		if err != nil {
			return raw
		}
		visit(&doc)
		if override && len(doc.Content) > 0 && overrideComposePort(doc.Content[0], appID, origPort, hostPort) {
			changed = true
			override = false
		}
		if enc.Encode(&doc) != nil {
			return raw
		}
	}
	if enc.Close() != nil || !changed {
		return raw
	}
	return buf.String()
}

const composeName = `[A-Za-z_][A-Za-z0-9_]*`

var composeToken = regexp.MustCompile(`\$\$|/DATA/AppData/\$(?:AppID\b|\{AppID\})|` +
	`\$` + composeName + `|\$\{` + composeName + `(?:\}|:?[?+-])|[{}]`)

// Only scan the original template. Nested operands are slices of the output
// buffer. Unknown names and unsatisfied required expressions belong to Compose.
func expandCompose(s string, values map[string]composeValue, appDir string) string {
	type operand struct {
		start, offset int
		key, op       string
	}
	var stack []operand
	var out []byte
	last := 0
	for _, loc := range composeToken.FindAllStringIndex(s, -1) {
		start, end := loc[0], loc[1]
		out = append(out, s[last:start]...)
		last = end
		token := s[start:end]
		var key, op string
		offset := len(out)
		switch {
		case token == "{" && len(stack) > 0:
			// A literal brace pair (e.g. $${X} inside a default) must
			// not terminate its enclosing operator.
			stack = append(stack, operand{start, offset, "", ""})
			out = append(out, '{')
			continue
		case token == "$$" || token == "{" || token == "}" && len(stack) == 0:
			out = append(out, token...)
			continue
		case token[0] == '/':
			out = append(out, strings.ReplaceAll(appDir, "$", "$$")...)
			continue
		case token == "}":
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if top.key == "" {
				out = append(out, '}')
				continue
			}
			start, offset, key, op = top.start, top.offset, top.key, top.op
		case token[1] == '{':
			if token[len(token)-1] != '}' {
				i := strings.IndexAny(token, ":?+-")
				stack = append(stack, operand{start, offset, token[2:i], token[i:]})
				continue
			}
			key = token[2 : len(token)-1]
		default:
			key = token[1:]
		}
		v, known := values[key]
		present := v.set && (!strings.HasPrefix(op, ":") || v.text != "")
		switch {
		case !known || strings.HasSuffix(op, "?") && !present:
			out = append(out[:offset], s[start:end]...)
		case strings.HasSuffix(op, "-") && !present:
			// Keep the expanded default operand.
		case strings.HasSuffix(op, "+"):
			if !present {
				out = out[:offset]
			}
		default:
			out = append(out[:offset], strings.ReplaceAll(v.text, "$", "$$")...)
		}
	}
	if len(stack) > 0 {
		return string(out[:stack[0].offset]) + s[stack[0].start:]
	}
	return string(out) + s[last:]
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
