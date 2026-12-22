package agents

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/KOPElan/mingyue/internal/store"
)

var structuredMentionPattern = regexp.MustCompile(`@\{agent:([a-z0-9][a-z0-9_-]{0,31})\}`)

// ParseMentionedAgent extracts the first explicit structured @{agent:<slug>} token from user text.
// Plain '@' characters (such as emails or code annotations) are intentionally ignored to avoid ambiguity.
func ParseMentionedAgent(text string) string {
	m := structuredMentionPattern.FindStringSubmatch(text)
	if len(m) >= 2 {
		return strings.ToLower(strings.TrimSpace(m[1]))
	}
	return ""
}

// RenderPromptText replaces structured @{agent:<slug>} tokens with human-readable @<slug> text for LLMs.
func RenderPromptText(text string) string {
	return structuredMentionPattern.ReplaceAllString(text, "@$1")
}

// BuildProcessEnv constructs an environment slice with enriched PATH and optional custom env vars.
func BuildProcessEnv(cfg store.AgentSettings) []string {
	base := os.Environ()
	envMap := make(map[string]string, len(base)+len(cfg.CustomEnv)+1)
	order := make([]string, 0, len(base)+len(cfg.CustomEnv)+1)

	setEnv := func(k, v string) {
		if _, exists := envMap[k]; !exists {
			order = append(order, k)
		}
		envMap[k] = v
	}

	for _, kv := range base {
		if idx := strings.IndexByte(kv, '='); idx > 0 {
			setEnv(kv[:idx], kv[idx+1:])
		}
	}

	pathKey := "PATH"
	if runtime.GOOS == "windows" {
		for k := range envMap {
			if strings.EqualFold(k, "PATH") {
				pathKey = k
				break
			}
		}
	}

	mergedPath := buildSearchPath(envMap[pathKey], cfg.ExtraPaths)
	setEnv(pathKey, mergedPath)

	for k, v := range cfg.CustomEnv {
		k = strings.TrimSpace(k)
		if k != "" {
			setEnv(k, v)
		}
	}

	out := make([]string, 0, len(order))
	for _, k := range order {
		out = append(out, k+"="+envMap[k])
	}
	return out
}

// ResolveBinary finds a CLI executable across explicit override, enriched PATH, and common user locations.
func ResolveBinary(name string, explicitOverride string, cfg store.AgentSettings) (string, bool) {
	if explicitOverride = strings.TrimSpace(explicitOverride); explicitOverride != "" {
		if info, err := os.Stat(explicitOverride); err == nil && !info.IsDir() {
			return explicitOverride, true
		}
		if p, err := exec.LookPath(explicitOverride); err == nil {
			return p, true
		}
		return "", false
	}

	searchPath := buildSearchPath(os.Getenv("PATH"), cfg.ExtraPaths)
	candidates := []string{name}
	if runtime.GOOS == "windows" && !strings.HasSuffix(strings.ToLower(name), ".exe") && !strings.HasSuffix(strings.ToLower(name), ".cmd") {
		candidates = []string{name + ".exe", name + ".cmd", name + ".bat", name}
	}

	for _, dir := range filepath.SplitList(searchPath) {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		for _, cand := range candidates {
			full := filepath.Join(dir, cand)
			if info, err := os.Stat(full); err == nil && !info.IsDir() {
				if runtime.GOOS == "windows" || info.Mode()&0o111 != 0 {
					return full, true
				}
			}
		}
	}

	if p, err := exec.LookPath(name); err == nil {
		return p, true
	}
	return "", false
}

func buildSearchPath(currentPath string, extraPaths []string) string {
	dirs := make([]string, 0, 16)
	seen := make(map[string]bool)
	addDir := func(d string) {
		d = strings.TrimSpace(d)
		if d == "" {
			return
		}
		if strings.HasPrefix(d, "~/") {
			if home, err := os.UserHomeDir(); err == nil {
				d = filepath.Join(home, d[2:])
			}
		}
		clean := filepath.Clean(d)
		if seen[clean] {
			return
		}
		seen[clean] = true
		dirs = append(dirs, clean)
	}

	for _, d := range extraPaths {
		addDir(d)
	}
	for _, d := range filepath.SplitList(currentPath) {
		addDir(d)
	}

	if home, err := os.UserHomeDir(); err == nil && home != "" {
		common := []string{
			filepath.Join(home, ".local", "bin"),
			filepath.Join(home, ".npm-global", "bin"),
			filepath.Join(home, ".pnpm-global", "bin"),
			filepath.Join(home, ".volta", "bin"),
			filepath.Join(home, ".cargo", "bin"),
			filepath.Join(home, "bin"),
		}
		for _, d := range common {
			addDir(d)
		}
		// Detect active nvm node bin directories under ~/.nvm/versions/node/*/bin
		if matches, err := filepath.Glob(filepath.Join(home, ".nvm", "versions", "node", "*", "bin")); err == nil {
			for i := len(matches) - 1; i >= 0; i-- {
				addDir(matches[i])
			}
		}
		// Detect fnm default bin directory
		if matches, err := filepath.Glob(filepath.Join(home, ".local", "share", "fnm", "node-versions", "*", "installation", "bin")); err == nil {
			for i := len(matches) - 1; i >= 0; i-- {
				addDir(matches[i])
			}
		}
	}

	// Best-effort probe of login shell PATH on Unix when systemd starts with minimal PATH.
	if runtime.GOOS != "windows" {
		if shellPath := probeLoginShellPath(); shellPath != "" {
			for _, d := range filepath.SplitList(shellPath) {
				addDir(d)
			}
		}
	}

	return strings.Join(dirs, string(os.PathListSeparator))
}

func probeLoginShellPath() string {
	shell := strings.TrimSpace(os.Getenv("SHELL"))
	if shell == "" {
		shell = "/bin/bash"
	}
	if _, err := os.Stat(shell); err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	out, err := exec.CommandContext(ctx, shell, "-lc", "printf %s \"$PATH\"").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
