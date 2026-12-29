package helper

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/KOPElan/mingyue/internal/bootstrap"
)

var (
	safeDockerIDRe    = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.:/@-]{0,127}$`)
	safeComposeNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
	publishedPortRe   = regexp.MustCompile(`(?:[\d.]+|\[::\]|::):(\d+)->(\d+)/(tcp|udp)`)
)

// DockerPortBinding describes one host-published port extracted for Portal quick publishing.
type DockerPortBinding struct {
	HostPort      int    `json:"host_port"`
	ContainerPort int    `json:"container_port"`
	Protocol      string `json:"protocol"`
}

// DockerContainer summarizes one container returned by docker ps -a.
type DockerContainer struct {
	ID         string              `json:"id"`
	Name       string              `json:"name"`
	Image      string              `json:"image"`
	State      string              `json:"state"`
	Status     string              `json:"status"`
	CreatedAt  string              `json:"created_at"`
	PortsRaw   string              `json:"ports_raw"`
	Ports      []DockerPortBinding `json:"ports"`
	ComposePrj string              `json:"compose_project,omitempty"`
}

// DockerImage summarizes one local Docker image.
type DockerImage struct {
	ID         string `json:"id"`
	Repository string `json:"repository"`
	Tag        string `json:"tag"`
	Size       string `json:"size"`
	Created    string `json:"created"`
}

// DockerSummary is returned by the whitelisted docker.summary helper RPC.
type DockerSummary struct {
	Installed     bool              `json:"installed"`
	Running       bool              `json:"running"`
	ServerVersion string            `json:"server_version,omitempty"`
	Containers    []DockerContainer `json:"containers"`
	Images        []DockerImage     `json:"images"`
}

type DockerActionParams struct {
	ContainerID string `json:"container_id"`
	Action      string `json:"action"` // start | stop | restart | remove
}

type DockerLogsParams struct {
	ContainerID string `json:"container_id"`
	Tail        int    `json:"tail"`
}

type DockerLogsResult struct {
	ContainerID string `json:"container_id"`
	Logs        string `json:"logs"`
}

type DockerImageRemoveParams struct {
	ImageID string `json:"image_id"`
	Force   bool   `json:"force"`
}

// DockerContainerStats captures one container's live CPU/memory/IO snapshot.
type DockerContainerStats struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	CPUPerc  string `json:"cpu_perc"`
	MemUsage string `json:"mem_usage"`
	MemPerc  string `json:"mem_perc"`
	NetIO    string `json:"net_io"`
	BlockIO  string `json:"block_io"`
	PIDs     string `json:"pids"`
}

type DockerImagePullParams struct {
	Image string `json:"image"`
}

type DockerCommandOutput struct {
	OK     bool   `json:"ok"`
	Output string `json:"output"`
}

// DockerComposeStack describes one managed or discovered Docker Compose project.
type DockerComposeStack struct {
	Name        string `json:"name"`
	Status      string `json:"status"`
	ConfigFiles string `json:"config_files"`
	ManagedDir  string `json:"managed_dir,omitempty"`
	Managed     bool   `json:"managed"`
	Content     string `json:"content,omitempty"`
}

type DockerComposeListParams struct {
	ComposeRoot string `json:"compose_root,omitempty"`
}

type DockerComposeGetParams struct {
	Name        string `json:"name"`
	ComposeRoot string `json:"compose_root,omitempty"`
}

type DockerComposeDeployParams struct {
	PreparationID     string   `json:"preparation_id,omitempty"`
	Name              string   `json:"name"`
	Content           string   `json:"content"`
	ComposeRoot       string   `json:"compose_root,omitempty"`
	Deploy            bool     `json:"deploy"`
	Pull              bool     `json:"pull,omitempty"`
	RollbackOnFailure bool     `json:"rollback_on_failure,omitempty"`
	CreatedDirs       []string `json:"created_dirs,omitempty"`
}

type DockerComposePrepareDirsParams struct {
	Name        string   `json:"name"`
	ComposeRoot string   `json:"compose_root,omitempty"`
	Paths       []string `json:"paths"`
}

type DockerComposePrepareDirsResult struct {
	PreparationID   string   `json:"preparation_id,omitempty"`
	CreatedDirs     []string `json:"created_dirs"`
	StackDirCreated bool     `json:"stack_dir_created"`
}

type DockerComposeActionParams struct {
	Name        string `json:"name"`
	Action      string `json:"action"` // up | stop | down | restart | pull
	ComposeRoot string `json:"compose_root,omitempty"`
}

type DockerComposeDeleteParams struct {
	ExpectedDir string `json:"expected_dir,omitempty"`
	Name        string `json:"name"`
	ComposeRoot string `json:"compose_root,omitempty"`
}

func (s *Server) registerDockerMethods() {
	s.methods["docker.summary"] = methodSpec{
		RequiredFeature: "docker",
		Handler:         handleDockerSummary,
	}
	s.methods["docker.stats"] = methodSpec{
		RequiredFeature: "docker",
		Handler:         handleDockerStats,
	}
	s.methods["docker.container.action"] = methodSpec{
		RequiredFeature: "docker",
		Handler:         handleDockerContainerAction,
	}
	s.methods["docker.container.logs"] = methodSpec{
		RequiredFeature: "docker",
		Handler:         handleDockerContainerLogs,
	}
	s.methods["docker.image.remove"] = methodSpec{
		RequiredFeature: "docker",
		Handler:         handleDockerImageRemove,
	}
	s.methods["docker.image.pull"] = methodSpec{
		RequiredFeature: "docker",
		Handler:         handleDockerImagePull,
	}
	s.methods["docker.image.prune"] = methodSpec{
		RequiredFeature: "docker",
		Handler:         handleDockerImagePrune,
	}
	s.methods["docker.compose.list"] = methodSpec{
		RequiredFeature: "docker",
		Handler:         handleDockerComposeList,
	}
	s.methods["docker.compose.get"] = methodSpec{
		RequiredFeature: "docker",
		Handler:         handleDockerComposeGet,
	}
	s.methods["docker.compose.prepare_dirs"] = methodSpec{
		RequiredFeature: "docker",
		Handler:         handleDockerComposePrepareDirs,
	}
	s.methods["docker.compose.deploy"] = methodSpec{
		RequiredFeature: "docker",
		Handler:         handleDockerComposeDeploy,
	}
	s.methods["docker.compose.action"] = methodSpec{
		RequiredFeature: "docker",
		Handler:         handleDockerComposeAction,
	}
	s.methods["docker.compose.delete"] = methodSpec{
		RequiredFeature: "docker",
		Handler:         handleDockerComposeDelete,
	}
}

func handleDockerSummary(ctx context.Context, _ json.RawMessage) (any, error) {
	summary := DockerSummary{
		Containers: []DockerContainer{},
		Images:     []DockerImage{},
	}
	if !bootstrap.CommandExists("docker") {
		return summary, nil
	}
	summary.Installed = true

	ictx, icancel := context.WithTimeout(ctx, 3*time.Second)
	defer icancel()
	verBytes, err := exec.CommandContext(ictx, "docker", "info", "--format", "{{.ServerVersion}}").Output()
	if err != nil {
		return summary, nil
	}
	summary.Running = true
	summary.ServerVersion = strings.TrimSpace(string(verBytes))

	if psOut, err := exec.CommandContext(ctx, "docker", "ps", "-a", "--no-trunc", "--format", "{{json .}}").Output(); err == nil {
		summary.Containers = parseDockerPS(psOut)
	}
	if imgOut, err := exec.CommandContext(ctx, "docker", "images", "--format", "{{json .}}").Output(); err == nil {
		summary.Images = parseDockerImages(imgOut)
	}
	return summary, nil
}

func handleDockerContainerAction(ctx context.Context, raw json.RawMessage) (any, error) {
	var p DockerActionParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("参数格式无效")
	}
	if !safeDockerIDRe.MatchString(p.ContainerID) {
		return nil, errors.New("容器 ID 包含非法字符")
	}

	var args []string
	switch p.Action {
	case "start":
		args = []string{"start", p.ContainerID}
	case "stop":
		args = []string{"stop", p.ContainerID}
	case "restart":
		args = []string{"restart", p.ContainerID}
	case "remove":
		args = []string{"rm", "-f", p.ContainerID}
	default:
		return nil, fmt.Errorf("不支持的容器操作: %s", p.Action)
	}

	out, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("docker %s 失败: %s", p.Action, strings.TrimSpace(string(out)))
	}
	return map[string]any{"ok": true, "container_id": p.ContainerID, "action": p.Action}, nil
}

func handleDockerContainerLogs(ctx context.Context, raw json.RawMessage) (any, error) {
	var p DockerLogsParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("参数格式无效")
	}
	if !safeDockerIDRe.MatchString(p.ContainerID) {
		return nil, errors.New("容器 ID 包含非法字符")
	}
	if p.Tail <= 0 {
		p.Tail = 150
	}
	if p.Tail > 1000 {
		p.Tail = 1000
	}

	out, err := exec.CommandContext(ctx, "docker", "logs", "--timestamps", "--tail", strconv.Itoa(p.Tail), p.ContainerID).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("读取容器日志失败: %s", strings.TrimSpace(string(out)))
	}
	return DockerLogsResult{
		ContainerID: p.ContainerID,
		Logs:        string(out),
	}, nil
}

func handleDockerImageRemove(ctx context.Context, raw json.RawMessage) (any, error) {
	var p DockerImageRemoveParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("参数格式无效")
	}
	if !safeDockerIDRe.MatchString(p.ImageID) {
		return nil, errors.New("镜像 ID 包含非法字符")
	}
	args := []string{"rmi"}
	if p.Force {
		args = append(args, "-f")
	}
	args = append(args, p.ImageID)
	out, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("删除镜像失败: %s", strings.TrimSpace(string(out)))
	}
	return map[string]any{"ok": true, "image_id": p.ImageID}, nil
}

func parseDockerPS(out []byte) []DockerContainer {
	containers := make([]DockerContainer, 0)
	scanner := bufio.NewScanner(bytes.NewReader(out))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var raw struct {
			ID        string `json:"ID"`
			Names     string `json:"Names"`
			Image     string `json:"Image"`
			State     string `json:"State"`
			Status    string `json:"Status"`
			CreatedAt string `json:"CreatedAt"`
			Ports     string `json:"Ports"`
			Labels    string `json:"Labels"`
		}
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			continue
		}
		shortID := raw.ID
		if len(shortID) > 12 {
			shortID = shortID[:12]
		}
		containers = append(containers, DockerContainer{
			ID:         shortID,
			Name:       strings.TrimPrefix(raw.Names, "/"),
			Image:      raw.Image,
			State:      strings.ToLower(raw.State),
			Status:     raw.Status,
			CreatedAt:  raw.CreatedAt,
			PortsRaw:   raw.Ports,
			Ports:      ParsePublishedPorts(raw.Ports),
			ComposePrj: extractComposeProject(raw.Labels),
		})
	}
	return containers
}

func parseDockerImages(out []byte) []DockerImage {
	images := make([]DockerImage, 0)
	scanner := bufio.NewScanner(bytes.NewReader(out))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var raw struct {
			ID           string `json:"ID"`
			Repository   string `json:"Repository"`
			Tag          string `json:"Tag"`
			Size         string `json:"Size"`
			CreatedSince string `json:"CreatedSince"`
		}
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			continue
		}
		images = append(images, DockerImage{
			ID:         raw.ID,
			Repository: raw.Repository,
			Tag:        raw.Tag,
			Size:       raw.Size,
			Created:    raw.CreatedSince,
		})
	}
	return images
}

// ParsePublishedPorts extracts unique host->container port mappings from docker ps Ports output.
func ParsePublishedPorts(portsRaw string) []DockerPortBinding {
	matches := publishedPortRe.FindAllStringSubmatch(portsRaw, -1)
	if len(matches) == 0 {
		return []DockerPortBinding{}
	}
	seen := make(map[string]struct{})
	out := make([]DockerPortBinding, 0, len(matches))
	for _, m := range matches {
		hp, _ := strconv.Atoi(m[1])
		cp, _ := strconv.Atoi(m[2])
		proto := m[3]
		key := fmt.Sprintf("%d->%d/%s", hp, cp, proto)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, DockerPortBinding{
			HostPort:      hp,
			ContainerPort: cp,
			Protocol:      proto,
		})
	}
	return out
}

func extractComposeProject(labels string) string {
	for _, kv := range strings.Split(labels, ",") {
		k, v, ok := strings.Cut(kv, "=")
		if ok && strings.TrimSpace(k) == "com.docker.compose.project" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// ValidateComposeName enforces a safe lowercase Docker Compose project name.
func ValidateComposeName(name string) (string, error) {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" || !safeComposeNameRe.MatchString(n) {
		return "", fmt.Errorf("Compose 栈名称不合法（仅允许小写字母、数字、-、_，且以字母或数字开头）: %q", name)
	}
	return n, nil
}

func resolveComposeRoot(root string) string {
	r := strings.TrimSpace(root)
	if r == "" {
		r = "/var/lib/mingyue/compose"
	}
	return filepath.Clean(r)
}

type dockerComposeCmd struct {
	bin    string
	prefix []string
	isV2   bool
}

var (
	dockerComposeResolver = resolveDockerCompose
	dockerComposeRunner   = func(ctx context.Context, bin string, args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, bin, args...).CombinedOutput()
	}
)

var dockerComposeFallbackPaths = []string{
	"/usr/libexec/docker/cli-plugins/docker-compose",
	"/usr/local/lib/docker/cli-plugins/docker-compose",
	"/usr/lib/docker/cli-plugins/docker-compose",
	"/usr/local/libexec/docker/cli-plugins/docker-compose",
	"/usr/local/bin/docker-compose",
}

func isExecutableFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	return info.Mode().Perm()&0o111 != 0
}

func resolveDockerCompose(ctx context.Context) (dockerComposeCmd, error) {
	if bootstrap.CommandExists("docker") {
		pctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		_, err := dockerComposeRunner(pctx, "docker", "compose", "version")
		cancel()
		if err == nil {
			return dockerComposeCmd{bin: "docker", prefix: []string{"compose"}, isV2: true}, nil
		}
	}

	var candidates []string
	if p, err := exec.LookPath("docker-compose"); err == nil && p != "" {
		candidates = append(candidates, p)
	}
	for _, p := range dockerComposeFallbackPaths {
		if isExecutableFile(p) {
			candidates = append(candidates, p)
		}
	}

	for _, bin := range candidates {
		pctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		out, err := dockerComposeRunner(pctx, bin, "--version")
		cancel()
		if err == nil {
			ver := strings.ToLower(string(out))
			isV2 := strings.Contains(ver, "v2.") || strings.Contains(ver, "version 2.")
			return dockerComposeCmd{bin: bin, isV2: isV2}, nil
		}
	}

	return dockerComposeCmd{}, errors.New("宿主机未安装 Docker Compose 插件（docker compose / docker-compose）。请在服务器安装：Ubuntu/Debian 可执行 sudo apt install -y docker-compose-plugin 或 sudo apt install -y docker-compose-v2")
}

func stripComposePullAlways(args []string) ([]string, bool) {
	filtered := make([]string, 0, len(args))
	stripped := false
	for i := 0; i < len(args); i++ {
		if args[i] == "--pull" && i+1 < len(args) && args[i+1] == "always" {
			stripped = true
			i++
			continue
		}
		filtered = append(filtered, args[i])
	}
	return filtered, stripped
}

func composeSubcommandPrefix(args []string) ([]string, bool) {
	for i, a := range args {
		if a == "up" {
			return append([]string(nil), args[:i]...), true
		}
	}
	return nil, false
}

func runDockerCompose(ctx context.Context, args ...string) ([]byte, error) {
	cmd, err := dockerComposeResolver(ctx)
	if err != nil {
		return nil, err
	}

	execArgs := args
	if !cmd.isV2 {
		var hadPullAlways bool
		execArgs, hadPullAlways = stripComposePullAlways(args)
		if hadPullAlways {
			if prefixArgs, hasUp := composeSubcommandPrefix(execArgs); hasUp {
				pullArgs := append(append([]string(nil), cmd.prefix...), prefixArgs...)
				pullArgs = append(pullArgs, "pull")
				if out, err := dockerComposeRunner(ctx, cmd.bin, pullArgs...); err != nil {
					return out, err
				}
			}
		}
	}

	fullArgs := append(append([]string(nil), cmd.prefix...), execArgs...)
	return dockerComposeRunner(ctx, cmd.bin, fullArgs...)
}

func formatCmdFailure(out []byte, err error) string {
	if msg := strings.TrimSpace(string(out)); msg != "" {
		return msg
	}
	if err != nil {
		return err.Error()
	}
	return "未知错误"
}

func handleDockerStats(ctx context.Context, _ json.RawMessage) (any, error) {
	if !bootstrap.CommandExists("docker") {
		return []DockerContainerStats{}, nil
	}
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, "docker", "stats", "--no-stream", "--format", "{{json .}}").Output()
	if err != nil {
		return []DockerContainerStats{}, nil
	}
	stats := make([]DockerContainerStats, 0)
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var raw struct {
			ID       string `json:"ID"`
			Name     string `json:"Name"`
			CPUPerc  string `json:"CPUPerc"`
			MemUsage string `json:"MemUsage"`
			MemPerc  string `json:"MemPerc"`
			NetIO    string `json:"NetIO"`
			BlockIO  string `json:"BlockIO"`
			PIDs     string `json:"PIDs"`
		}
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			continue
		}
		shortID := raw.ID
		if len(shortID) > 12 {
			shortID = shortID[:12]
		}
		stats = append(stats, DockerContainerStats{
			ID:       shortID,
			Name:     strings.TrimPrefix(raw.Name, "/"),
			CPUPerc:  raw.CPUPerc,
			MemUsage: raw.MemUsage,
			MemPerc:  raw.MemPerc,
			NetIO:    raw.NetIO,
			BlockIO:  raw.BlockIO,
			PIDs:     raw.PIDs,
		})
	}
	return stats, nil
}

func handleDockerImagePull(ctx context.Context, raw json.RawMessage) (any, error) {
	var p DockerImagePullParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("参数格式无效")
	}
	img := strings.TrimSpace(p.Image)
	if !safeDockerIDRe.MatchString(img) || strings.HasPrefix(img, "-") {
		return nil, fmt.Errorf("非法的镜像名称: %q", p.Image)
	}
	cctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(cctx, "docker", "pull", img).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("拉取镜像 %s 失败: %s", img, strings.TrimSpace(string(out)))
	}
	return DockerCommandOutput{
		OK:     true,
		Output: strings.TrimSpace(string(out)),
	}, nil
}

func handleDockerImagePrune(ctx context.Context, _ json.RawMessage) (any, error) {
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, "docker", "image", "prune", "-f").CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("清理悬空镜像失败: %s", strings.TrimSpace(string(out)))
	}
	return DockerCommandOutput{
		OK:     true,
		Output: strings.TrimSpace(string(out)),
	}, nil
}

func handleDockerComposeList(ctx context.Context, raw json.RawMessage) (any, error) {
	var p DockerComposeListParams
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &p)
	}
	root := resolveComposeRoot(p.ComposeRoot)

	byName := make(map[string]DockerComposeStack)

	// 1. Scan MingYue-managed stacks on disk.
	if entries, err := os.ReadDir(root); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			name := e.Name()
			if _, err := ValidateComposeName(name); err != nil {
				continue
			}
			ymlPath := filepath.Join(root, name, "compose.yml")
			if _, err := os.Stat(ymlPath); err == nil {
				byName[name] = DockerComposeStack{
					Name:        name,
					Status:      "stopped",
					ConfigFiles: ymlPath,
					ManagedDir:  filepath.Dir(ymlPath),
					Managed:     true,
				}
			}
		}
	}

	// 2. Merge live `docker compose ls --all --format json`.
	cctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if out, err := runDockerCompose(cctx, "ls", "--all", "--format", "json"); err == nil {
		var live []struct {
			Name        string `json:"Name"`
			Status      string `json:"Status"`
			ConfigFiles string `json:"ConfigFiles"`
		}
		if err := json.Unmarshal(bytes.TrimSpace(out), &live); err == nil {
			for _, item := range live {
				if item.Name == "" {
					continue
				}
				if existing, ok := byName[item.Name]; ok {
					existing.Status = item.Status
					if item.ConfigFiles != "" {
						existing.ConfigFiles = item.ConfigFiles
					}
					byName[item.Name] = existing
				} else {
					byName[item.Name] = DockerComposeStack{
						Name:        item.Name,
						Status:      item.Status,
						ConfigFiles: item.ConfigFiles,
						Managed:     false,
					}
				}
			}
		}
	}

	res := make([]DockerComposeStack, 0, len(byName))
	for _, st := range byName {
		res = append(res, st)
	}
	sort.Slice(res, func(i, j int) bool {
		if res[i].Managed != res[j].Managed {
			return res[i].Managed
		}
		return res[i].Name < res[j].Name
	})
	return res, nil
}

func handleDockerComposeGet(_ context.Context, raw json.RawMessage) (any, error) {
	var p DockerComposeGetParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("参数格式无效")
	}
	name, err := ValidateComposeName(p.Name)
	if err != nil {
		return nil, err
	}
	root := resolveComposeRoot(p.ComposeRoot)
	ymlPath := filepath.Join(root, name, "compose.yml")
	data, err := os.ReadFile(ymlPath)
	if err != nil {
		return nil, fmt.Errorf("未找到托管的 Compose 文件 (%s): %w", ymlPath, err)
	}
	return DockerComposeStack{
		Name:        name,
		ConfigFiles: ymlPath,
		ManagedDir:  filepath.Dir(ymlPath),
		Managed:     true,
		Content:     string(data),
	}, nil
}

var reservedPreparePrefixes = []string{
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

var blockedPrepareFileExts = map[string]bool{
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

func helperPathExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func normalizePrepareDirPath(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.ContainsRune(trimmed, 0) {
		return "", false
	}

	var cleaned string
	var normSlash string
	var base string
	if strings.HasPrefix(trimmed, "/") && runtime.GOOS != "windows" {
		cleaned = filepath.Clean(trimmed)
		if cleaned == "/" || cleaned == "." {
			return "", false
		}
		normSlash = cleaned
		base = strings.ToLower(filepath.Base(cleaned))
	} else if filepath.IsAbs(trimmed) {
		cleaned = filepath.Clean(trimmed)
		volRoot := filepath.VolumeName(cleaned) + string(os.PathSeparator)
		if cleaned == volRoot || cleaned == "." {
			return "", false
		}
		normSlash = filepath.ToSlash(cleaned)
		if runtime.GOOS == "windows" {
			normSlash = strings.ToLower(normSlash)
		}
		base = strings.ToLower(filepath.Base(cleaned))
	} else {
		return "", false
	}

	for _, prefix := range reservedPreparePrefixes {
		if normSlash == prefix || strings.HasPrefix(normSlash, prefix+"/") {
			return "", false
		}
	}
	if base == "localtime" || base == "timezone" {
		return "", false
	}
	ext := strings.ToLower(path.Ext(base))
	if ext != "" && blockedPrepareFileExts[ext] {
		return "", false
	}
	return cleaned, true
}

func collectMissingAncestors(dir string) []string {
	var missing []string
	cur := filepath.Clean(dir)
	for {
		if helperPathExists(cur) {
			break
		}
		missing = append(missing, cur)
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	return missing
}

func handleDockerComposePrepareDirs(_ context.Context, raw json.RawMessage) (any, error) {
	var p DockerComposePrepareDirsParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("参数格式无效")
	}
	name, err := ValidateComposeName(p.Name)
	if err != nil {
		return nil, err
	}
	if len(p.Paths) == 0 {
		return DockerComposePrepareDirsResult{CreatedDirs: []string{}, StackDirCreated: false}, nil
	}
	if len(p.Paths) > 64 {
		return nil, errors.New("单次最多创建 64 个挂载目录")
	}

	validated := make([]string, 0, len(p.Paths))
	for _, item := range p.Paths {
		cleaned, ok := normalizePrepareDirPath(item)
		if !ok {
			return nil, fmt.Errorf("拒绝创建不安全或无效的目录路径: %q", item)
		}
		validated = append(validated, cleaned)
	}

	root := resolveComposeRoot(p.ComposeRoot)
	stackDir := filepath.Join(root, name)
	created := make(composeDirectories)
	for _, dir := range validated {
		missing := collectMissingAncestors(dir)
		for i := len(missing) - 1; i >= 0; i-- {
			if err := created.mkdir(missing[i]); err != nil {
				created.cleanup()
				return nil, fmt.Errorf("创建挂载目录 %s 失败: %w", dir, err)
			}
		}
	}
	result := DockerComposePrepareDirsResult{CreatedDirs: make([]string, 0, len(created)), StackDirCreated: created[stackDir] != nil}
	if len(created) > 0 {
		for dir := range created {
			result.CreatedDirs = append(result.CreatedDirs, dir)
		}
		sort.Strings(result.CreatedDirs)
		result.PreparationID = rand.Text()
		key := composePreparation{stackDir, result.PreparationID}
		preparedComposeDirs.Store(key, created)
		time.AfterFunc(5*time.Minute, func() { preparedComposeDirs.Delete(key) })
	}
	return result, nil
}

// Only the helper can attest to which directories it created. A client-supplied
// path list or rollback flag is never permission to remove existing data.
type composePreparation struct{ stackDir, id string }

var preparedComposeDirs sync.Map

type composeDirectories map[string]os.FileInfo

func (dirs composeDirectories) mkdir(dir string) error {
	err := os.Mkdir(dir, 0755)
	if err != nil && !os.IsExist(err) {
		return err
	}
	info, statErr := os.Lstat(dir)
	if statErr != nil {
		return statErr
	}
	if !info.IsDir() {
		return fmt.Errorf("%s 不是目录", dir)
	}
	if err == nil {
		dirs[dir] = info
	}
	return nil
}

func (dirs composeDirectories) cleanup() {
	paths := make([]string, 0, len(dirs))
	for path := range dirs {
		paths = append(paths, path)
	}
	sort.Slice(paths, func(i, j int) bool { return len(paths[i]) > len(paths[j]) })
	for _, path := range paths {
		info, err := os.Lstat(path)
		if err == nil && info.IsDir() && os.SameFile(info, dirs[path]) {
			_ = os.Remove(path) // Leave non-empty directories, including newly written data, intact.
		}
	}
}

func handleDockerComposeDeploy(ctx context.Context, raw json.RawMessage) (any, error) {
	var p DockerComposeDeployParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("参数格式无效")
	}
	name, err := ValidateComposeName(p.Name)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.Content) == "" {
		return nil, errors.New("compose.yml 内容不能为空")
	}
	if len(p.Content) > 256*1024 {
		return nil, errors.New("compose.yml 内容不能超过 256KB")
	}

	root := resolveComposeRoot(p.ComposeRoot)
	stackDir := filepath.Join(root, name)
	ymlPath := filepath.Join(stackDir, "compose.yml")
	created := make(composeDirectories)
	if p.PreparationID != "" {
		dirs, ok := preparedComposeDirs.LoadAndDelete(composePreparation{stackDir, p.PreparationID})
		if !ok {
			return nil, errors.New("目录准备记录失效或栈不匹配，请重新预检")
		}
		created = dirs.(composeDirectories)
		for dir, original := range created {
			if current, err := os.Lstat(dir); err != nil || !os.SameFile(current, original) {
				return nil, errors.New("已准备的目录发生变化，请重新预检")
			}
		}
	}
	if err := os.MkdirAll(root, 0755); err != nil {
		return nil, err
	}
	if err := created.mkdir(stackDir); err != nil {
		return nil, fmt.Errorf("创建 Compose 目录失败: %w", err)
	}
	completed := false
	defer func() {
		if !completed {
			created.cleanup()
		}
	}()

	// Keep the original file until the replacement is completely written.
	prev, err := os.Lstat(ymlPath)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	var original []byte
	mode := os.FileMode(0o640)
	if prev != nil {
		mode = prev.Mode().Perm()
		if !prev.Mode().IsRegular() || prev.Size() > 256*1024 {
			return nil, errors.New("已有 compose.yml 不是常规文件或超过 256KB")
		}
		original, err = os.ReadFile(ymlPath)
		if err != nil {
			return nil, err
		}
	}
	if err := writeFileAtomic(ymlPath, []byte(p.Content), mode); err != nil {
		return nil, fmt.Errorf("写入 compose.yml 失败: %w", err)
	}
	if !p.Deploy {
		completed = true
		return DockerCommandOutput{OK: true, Output: "已保存 " + ymlPath}, nil
	}

	written, err := os.Lstat(ymlPath)
	if err != nil {
		return nil, err
	}
	args := []string{"-p", name, "-f", ymlPath, "up", "-d", "--remove-orphans"}
	if p.Pull {
		args = append(args, "--pull", "always")
	}
	cctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	out, err := runDockerCompose(cctx, args...)
	if err != nil {
		// Never tear down an existing deployment or overwrite a replacement file.
		unchanged := func() bool {
			current, e := os.Lstat(ymlPath)
			if e != nil || !os.SameFile(current, written) || current.Size() != int64(len(p.Content)) {
				return false
			}
			data, e := os.ReadFile(ymlPath)
			return e == nil && string(data) == p.Content
		}
		if unchanged() {
			if prev == nil {
				if created[stackDir] != nil {
					downCtx, downCancel := context.WithTimeout(context.Background(), 20*time.Second)
					_, _ = runDockerCompose(downCtx, "-p", name, "-f", ymlPath, "down", "--remove-orphans")
					downCancel()
				}
				if unchanged() {
					_ = os.Remove(ymlPath)
				}
			} else if restoreErr := writeFileAtomic(ymlPath, original, prev.Mode().Perm()); restoreErr != nil {
				return nil, fmt.Errorf("部署 Compose 栈 %s 失败: %s，恢复配置失败: %w", name, formatCmdFailure(out, err), restoreErr)
			}
		}
		return nil, fmt.Errorf("部署 Compose 栈 %s 失败: %s", name, formatCmdFailure(out, err))
	}
	completed = true
	return DockerCommandOutput{OK: true, Output: strings.TrimSpace(string(out))}, nil
}

func handleDockerComposeAction(ctx context.Context, raw json.RawMessage) (any, error) {
	var p DockerComposeActionParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("参数格式无效")
	}
	name, err := ValidateComposeName(p.Name)
	if err != nil {
		return nil, err
	}
	act := strings.ToLower(strings.TrimSpace(p.Action))
	root := resolveComposeRoot(p.ComposeRoot)
	ymlPath := filepath.Join(root, name, "compose.yml")

	baseArgs := []string{"-p", name}
	if _, err := os.Stat(ymlPath); err == nil {
		baseArgs = append(baseArgs, "-f", ymlPath)
	}

	var args []string
	switch act {
	case "up":
		args = append(baseArgs, "up", "-d")
	case "stop", "down":
		args = append(baseArgs, act)
	case "restart":
		args = append(baseArgs, "restart")
	case "pull":
		args = append(baseArgs, "pull")
	default:
		return nil, fmt.Errorf("不支持的 Compose 操作: %q", p.Action)
	}

	cctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	out, err := runDockerCompose(cctx, args...)
	if err != nil {
		return nil, fmt.Errorf("执行 compose %s 失败: %s", act, formatCmdFailure(out, err))
	}
	return DockerCommandOutput{OK: true, Output: strings.TrimSpace(string(out))}, nil
}

func handleDockerComposeDelete(ctx context.Context, raw json.RawMessage) (any, error) {
	var p DockerComposeDeleteParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("参数格式无效")
	}
	name, err := ValidateComposeName(p.Name)
	if err != nil {
		return nil, err
	}
	root := resolveComposeRoot(p.ComposeRoot)
	stackDir := filepath.Join(root, name)
	ymlPath := filepath.Join(stackDir, "compose.yml")

	// Never redirect a destructive operation to a different stack or data root.
	if p.Name != name || (p.ExpectedDir != "" && p.ExpectedDir != stackDir) {
		return nil, errors.New("托管目录已变化，请刷新后重新确认")
	}
	dir, err := os.Lstat(stackDir)
	if err != nil || !dir.IsDir() {
		return nil, fmt.Errorf("找不到托管目录或目录类型异常: %s", stackDir)
	}
	config, err := os.Lstat(ymlPath)
	if err != nil || !config.Mode().IsRegular() {
		return nil, fmt.Errorf("找不到托管配置或文件类型异常: %s", ymlPath)
	}

	cctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	out, err := runDockerCompose(cctx, "-p", name, "-f", ymlPath, "down")
	if err != nil {
		return nil, fmt.Errorf("停止 Compose 栈失败，已保留目录: %s", formatCmdFailure(out, err))
	}
	// The command can take several seconds. A new stack may now occupy this path.
	currentDir, dirErr := os.Lstat(stackDir)
	currentConfig, configErr := os.Lstat(ymlPath)
	if dirErr != nil || configErr != nil || !os.SameFile(dir, currentDir) || !os.SameFile(config, currentConfig) ||
		config.Size() != currentConfig.Size() || !config.ModTime().Equal(currentConfig.ModTime()) {
		return nil, errors.New("托管目录或配置已变化，已取消删除")
	}
	if err := cctx.Err(); err != nil {
		return nil, fmt.Errorf("操作已取消，已保留目录: %w", err)
	}
	if err := os.RemoveAll(stackDir); err != nil {
		return nil, fmt.Errorf("删除 Compose 栈目录失败: %w", err)
	}
	return DockerCommandOutput{OK: true, Output: "已移除 Compose 栈 " + name}, nil
}
