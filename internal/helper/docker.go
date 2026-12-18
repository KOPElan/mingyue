package helper

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/KOPElan/mingyue/internal/bootstrap"
)

var (
	safeDockerIDRe  = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.:/@-]{0,127}$`)
	publishedPortRe = regexp.MustCompile(`(?:[\d.]+|\[::\]|::):(\d+)->(\d+)/(tcp|udp)`)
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

func (s *Server) registerDockerMethods() {
	s.methods["docker.summary"] = methodSpec{
		RequiredFeature: "docker",
		Handler:         handleDockerSummary,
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
