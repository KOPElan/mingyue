package agents

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/KOPElan/mingyue/internal/store"
)

type cliSpec struct {
	binary, url, redirect, shell string
	override                     func(store.AgentSettings) string
}

var cliSpecs = map[string]cliSpec{
	"codex":       {"codex", "https://chatgpt.com/codex/install.sh", "https://releases.openai.com/codex/install.sh", "sh", func(c store.AgentSettings) string { return c.CodexBin }},
	"copilot":     {"copilot", "https://gh.io/copilot-install", "https://raw.githubusercontent.com/github/copilot-cli/refs/heads/main/install.sh", "bash", func(c store.AgentSettings) string { return c.CopilotBin }},
	"antigravity": {"agy", "https://antigravity.google/cli/install.sh", "", "bash", func(c store.AgentSettings) string { return c.AntigravityBin }},
}

func (s cliSpec) command() string { return "curl -fsSL " + s.url + " | " + s.shell }

type CLIInstallStatus struct {
	CLI     string `json:"cli_type"`
	Stage   string `json:"stage"`
	Reason  string `json:"reason,omitempty"`
	Version string `json:"version,omitempty"`
}

// Run at most one installer across all CLIs, including across tabs. Callers
// cannot supply a command, URL, home directory, PATH or script arguments.
type cliInstaller struct {
	mu        sync.Mutex
	status    CLIInstallStatus
	cancel    context.CancelFunc
	transport http.RoundTripper
}

func (m *Manager) InstallStatus() CLIInstallStatus {
	m.installer.mu.Lock()
	defer m.installer.mu.Unlock()
	return m.installer.status
}

func (i *cliInstaller) stop() {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.cancel != nil {
		i.cancel()
	}
}

func installBlock(spec cliSpec, cfg store.AgentSettings) string {
	if runtime.GOOS != "linux" || (runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64") {
		return "platform"
	}
	if os.Geteuid() <= 0 {
		return "root"
	}
	if strings.TrimSpace(spec.override(cfg)) != "" {
		return "custom_path"
	}
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) || home == "/" {
		return "home"
	}
	if _, err = os.Lstat(filepath.Join(home, ".local", "bin", spec.binary)); err == nil {
		return "exists"
	} else if !os.IsNotExist(err) {
		return "home"
	}
	for _, bin := range []string{"/bin/" + spec.shell, "/usr/bin/tar", "/usr/bin/curl"} {
		if info, err := os.Stat(bin); err != nil || info.Mode()&0111 == 0 {
			return "dependencies"
		}
	}
	return ""
}

func (m *Manager) StartCLIInstall(ctx context.Context, cli string) (CLIInstallStatus, error) {
	return m.StartCLIInstallWithProgress(ctx, cli, nil)
}

// StartCLIInstallWithProgress reports stage names only, never installer output.
// The callback runs on the installation goroutine outside both manager locks.
func (m *Manager) StartCLIInstallWithProgress(ctx context.Context, cli string, report func(string)) (CLIInstallStatus, error) {
	spec, ok := cliSpecs[cli]
	if !ok {
		return CLIInstallStatus{}, errors.New("未知的 CLI")
	}
	cfg, err := m.store.GetAgentSettings(ctx)
	if err != nil {
		return CLIInstallStatus{}, err
	}
	if reason := installBlock(spec, cfg); reason != "" {
		return CLIInstallStatus{CLI: cli, Stage: "failed", Reason: reason}, nil
	}
	if _, found := ResolveBinary(spec.binary, "", cfg); found {
		return CLIInstallStatus{CLI: cli, Stage: "failed", Reason: "exists"}, nil
	}
	m.dispatchMu.Lock()
	defer m.dispatchMu.Unlock()
	if m.stopping || (m.dispatchAllowed != nil && !m.dispatchAllowed()) {
		return CLIInstallStatus{}, errors.New("Agent Hub 不可用")
	}
	i := &m.installer
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.cancel != nil {
		return CLIInstallStatus{}, errors.New("已有安装任务正在执行")
	}
	runCtx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	i.cancel = cancel
	i.status = CLIInstallStatus{CLI: cli, Stage: "downloading"}
	go func() {
		defer cancel()
		if report == nil {
			report = func(string) {}
		}
		report("downloading")
		stage := func(s string) {
			i.mu.Lock()
			i.status.Stage = s
			i.mu.Unlock()
			report(s)
		}
		reason, version := m.runInstaller(runCtx, cli, spec, stage)
		i.mu.Lock()
		i.cancel = nil
		i.status.Stage = "success"
		i.status.Version = version
		if reason != "" {
			if runCtx.Err() != nil {
				reason = "timeout"
			}
			i.status.Stage = "failed"
			i.status.Reason = reason
		}
		final := i.status.Stage
		i.mu.Unlock()
		report(final)
	}()
	return i.status, nil
}

// Only accept the vendor's known HTTPS redirect. Never interpret a partial
// transfer, HTML error page or an unbounded response as a shell program.
func (i *cliInstaller) download(ctx context.Context, spec cliSpec) ([]byte, error) {
	client := http.Client{Transport: i.transport, Timeout: 30 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) != 1 || spec.redirect == "" || req.URL.String() != spec.redirect {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, spec.url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("installer HTTP %d", resp.StatusCode)
	}
	const maxBytes = 512 << 10
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil || len(b) > maxBytes || !bytes.HasPrefix(b, []byte("#!")) || bytes.IndexByte(b, 0) >= 0 {
		return nil, errors.New("invalid installer")
	}
	return b, nil
}

func (m *Manager) installerAllowed() bool {
	m.dispatchMu.Lock()
	defer m.dispatchMu.Unlock()
	return !m.stopping && (m.dispatchAllowed == nil || m.dispatchAllowed())
}

func (m *Manager) runInstaller(ctx context.Context, cli string, spec cliSpec, stage func(string)) (string, string) {
	home, _ := os.UserHomeDir()
	dir, err := os.MkdirTemp(home, ".mingyue-install-")
	if err != nil {
		return "home", ""
	}
	defer os.RemoveAll(dir)
	script, err := m.installer.download(ctx, spec)
	if err != nil {
		return "download", ""
	}
	if !m.installerAllowed() {
		return "disabled", ""
	}
	// Recording progress can block. Recheck the destination afterwards and
	// check the live feature guard immediately before each process launch.
	stage("installing")
	cfg, err := m.store.GetAgentSettings(ctx)
	if err != nil {
		return "settings", ""
	}
	if reason := installBlock(spec, cfg); reason != "" {
		return reason, ""
	}
	// Resolving the binary can itself launch a login shell to inspect PATH.
	if !m.installerAllowed() {
		return "disabled", ""
	}
	if _, found := ResolveBinary(spec.binary, "", cfg); found {
		return "exists", ""
	}
	cmd := exec.CommandContext(ctx, "/bin/"+spec.shell)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(script)
	// Do not pass profile secrets, shell startup variables or arbitrary binary overrides.
	cmd.Env = []string{"HOME=" + home, "PATH=/usr/local/bin:/usr/bin:/bin", "SHELL=/bin/bash", "CODEX_NON_INTERACTIVE=1"}
	for _, key := range []string{"HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "http_proxy", "https_proxy", "no_proxy", "SSL_CERT_FILE", "SSL_CERT_DIR"} {
		if v, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+v)
		}
	}
	cmd.WaitDelay = 2 * time.Second
	isolateInstaller(cmd)
	if !m.installerAllowed() {
		return "disabled", ""
	}
	if err := cmd.Run(); err != nil {
		return "script", ""
	}
	stage("verifying")
	if !m.installerAllowed() {
		return "disabled", ""
	}
	info := m.adapters[cli].Detect(ctx, cfg)
	if !info.Installed || info.Error != "" || info.Version == "" {
		return "verify", ""
	}
	return "", info.Version
}
