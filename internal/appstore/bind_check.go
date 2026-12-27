package appstore

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

var reservedBindPrefixes = []string{
	"/bin",
	"/boot",
	"/dev",
	"/etc",
	"/lib",
	"/lib64",
	"/proc",
	"/run",
	"/sbin",
	"/sys",
	"/usr",
	"/var/run",
	"/var/lib/docker",
}

var likelyFileExtensions = map[string]bool{
	".sock":    true,
	".yml":     true,
	".yaml":    true,
	".json":    true,
	".conf":    true,
	".cfg":     true,
	".ini":     true,
	".toml":    true,
	".env":     true,
	".db":      true,
	".sqlite":  true,
	".sqlite3": true,
	".pem":     true,
	".crt":     true,
	".key":     true,
	".log":     true,
	".txt":     true,
	".sh":      true,
	".xml":     true,
	".html":    true,
	".css":     true,
	".js":      true,
	".pid":     true,
	".lock":    true,
}

var likelyFileBasenames = map[string]bool{
	"localtime": true,
	"timezone":  true,
}

// IsSafeBindDirPath rejects root/system directories and obvious single-file mount targets.
func IsSafeBindDirPath(p string) bool {
	trimmed := strings.TrimSpace(p)
	if trimmed == "" || strings.ContainsRune(trimmed, 0) {
		return false
	}

	var normSlash string
	var base string
	if strings.HasPrefix(trimmed, "/") {
		cleaned := path.Clean(trimmed)
		if cleaned == "/" || cleaned == "." {
			return false
		}
		normSlash = cleaned
		base = strings.ToLower(path.Base(cleaned))
	} else if filepath.IsAbs(trimmed) {
		cleaned := filepath.Clean(trimmed)
		if cleaned == filepath.VolumeName(cleaned)+string(os.PathSeparator) || cleaned == "." {
			return false
		}
		normSlash = strings.ToLower(filepath.ToSlash(cleaned))
		base = strings.ToLower(filepath.Base(cleaned))
	} else {
		return false
	}

	for _, prefix := range reservedBindPrefixes {
		if normSlash == prefix || strings.HasPrefix(normSlash, prefix+"/") {
			return false
		}
	}
	if likelyFileBasenames[base] {
		return false
	}
	ext := strings.ToLower(path.Ext(base))
	if ext != "" && likelyFileExtensions[ext] {
		return false
	}
	return true
}

// FindBindMountDirs inspects a rendered Compose YAML in read-only mode and returns
// host directory paths declared via long-syntax `type: bind` without `bind.create_host_path: true`.
func FindBindMountDirs(composeYAML, stackDir string) []string {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(composeYAML), &doc); err != nil {
		return []string{}
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 {
		return []string{}
	}
	root := doc.Content[0]
	services := mappingValue(root, "services")
	if services == nil || services.Kind != yaml.MappingNode {
		return []string{}
	}

	seen := make(map[string]struct{})
	dirs := make([]string, 0)
	for i := 0; i+1 < len(services.Content); i += 2 {
		svc := services.Content[i+1]
		vols := mappingValue(svc, "volumes")
		if vols == nil || vols.Kind != yaml.SequenceNode {
			continue
		}
		for _, v := range vols.Content {
			if v.Kind != yaml.MappingNode {
				continue
			}
			typeNode := mappingValue(v, "type")
			if typeNode == nil || typeNode.Kind != yaml.ScalarNode || !strings.EqualFold(strings.TrimSpace(typeNode.Value), "bind") {
				continue
			}
			if bindNode := mappingValue(v, "bind"); bindNode != nil && bindNode.Kind == yaml.MappingNode {
				if createNode := mappingValue(bindNode, "create_host_path"); createNode != nil && createNode.Kind == yaml.ScalarNode {
					if strings.EqualFold(strings.TrimSpace(createNode.Value), "true") {
						continue
					}
				}
			}
			srcNode := mappingValue(v, "source")
			if srcNode == nil || srcNode.Kind != yaml.ScalarNode {
				continue
			}
			src := strings.TrimSpace(srcNode.Value)
			if src == "" || strings.Contains(src, "$") {
				continue
			}

			resolved := resolveBindSource(src, stackDir)
			if resolved == "" || !IsSafeBindDirPath(resolved) {
				continue
			}
			if _, ok := seen[resolved]; ok {
				continue
			}
			seen[resolved] = struct{}{}
			dirs = append(dirs, resolved)
		}
	}
	return dirs
}

func resolveBindSource(src, stackDir string) string {
	switch {
	case strings.HasPrefix(src, "/"):
		return path.Clean(src)
	case filepath.IsAbs(src):
		return filepath.Clean(src)
	case src == "." || strings.HasPrefix(src, "./") || strings.HasPrefix(src, "../") || strings.HasPrefix(src, `.\`) || strings.HasPrefix(src, `..\`):
		cleanStack := strings.TrimSpace(stackDir)
		if cleanStack == "" {
			return ""
		}
		if strings.HasPrefix(cleanStack, "/") {
			return path.Clean(cleanStack + "/" + strings.ReplaceAll(src, `\`, "/"))
		}
		return filepath.Clean(filepath.Join(cleanStack, src))
	default:
		// Named Docker volume.
		return ""
	}
}

// FindMissingBindDirs returns only the long-syntax bind directories that do not currently exist on disk.
func FindMissingBindDirs(composeYAML, stackDir string) []string {
	candidates := FindBindMountDirs(composeYAML, stackDir)
	missing := make([]string, 0)
	for _, p := range candidates {
		if _, err := os.Stat(p); errors.Is(err, os.ErrNotExist) {
			missing = append(missing, p)
		}
	}
	return missing
}
