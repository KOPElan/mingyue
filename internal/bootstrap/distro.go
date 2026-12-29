package bootstrap

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/KOPElan/mingyue/internal/cli"
)

// PackageManager identifies the detected Linux package manager family.
type PackageManager string

const (
	PkgMgrUnknown PackageManager = "unknown"
	PkgMgrApt     PackageManager = "apt"
	PkgMgrDnf     PackageManager = "dnf"
	PkgMgrPacman  PackageManager = "pacman"
)

// DistroInfo summarizes detected OS distribution and package manager capabilities.
type DistroInfo struct {
	OS             string         `json:"os"`
	ID             string         `json:"id"`
	IDLike         string         `json:"id_like"`
	PrettyName     string         `json:"pretty_name"`
	VersionID      string         `json:"version_id"`
	PackageManager PackageManager `json:"package_manager"`
	HasSystemd     bool           `json:"has_systemd"`
	IsRoot         bool           `json:"is_root"`
}

// DetectDistro inspects /etc/os-release and standard binaries to identify the host distro.
func DetectDistro() DistroInfo {
	info := DistroInfo{
		OS:             runtime.GOOS,
		ID:             runtime.GOOS,
		PrettyName:     runtime.GOOS,
		PackageManager: PkgMgrUnknown,
		IsRoot:         isEffectiveRoot(),
	}
	if runtime.GOOS != "linux" {
		info.PrettyName = fmt.Sprintf("%s (%s local dev)", runtime.GOOS, runtime.GOARCH)
		return info
	}

	if data, err := os.ReadFile("/etc/os-release"); err == nil {
		parsed := ParseOSRelease(string(data))
		if v := parsed["ID"]; v != "" {
			info.ID = strings.ToLower(v)
		}
		if v := parsed["ID_LIKE"]; v != "" {
			info.IDLike = strings.ToLower(v)
		}
		if v := parsed["PRETTY_NAME"]; v != "" {
			info.PrettyName = v
		}
		if v := parsed["VERSION_ID"]; v != "" {
			info.VersionID = v
		}
	}

	info.PackageManager = ResolvePackageManager(info.ID, info.IDLike, CommandExists)
	info.HasSystemd = CommandExists("systemctl")
	return info
}

// ParseOSRelease parses key=value lines from /etc/os-release content.
func ParseOSRelease(content string) map[string]string {
	out := make(map[string]string)
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		out[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"'`)
	}
	return out
}

// ResolvePackageManager maps distro IDs and available binaries to a PackageManager.
func ResolvePackageManager(id, idLike string, hasCmd func(string) bool) PackageManager {
	combined := id + " " + idLike
	switch {
	case strings.Contains(combined, "debian") || strings.Contains(combined, "ubuntu"):
		if hasCmd("apt-get") {
			return PkgMgrApt
		}
	case strings.Contains(combined, "fedora") || strings.Contains(combined, "rhel") ||
		strings.Contains(combined, "centos") || strings.Contains(combined, "rocky") ||
		strings.Contains(combined, "almalinux"):
		if hasCmd("dnf") {
			return PkgMgrDnf
		}
	case strings.Contains(combined, "arch") || strings.Contains(combined, "manjaro"):
		if hasCmd("pacman") {
			return PkgMgrPacman
		}
	}
	// Fallback probing by binary presence.
	switch {
	case hasCmd("apt-get"):
		return PkgMgrApt
	case hasCmd("dnf"):
		return PkgMgrDnf
	case hasCmd("pacman"):
		return PkgMgrPacman
	default:
		return PkgMgrUnknown
	}
}

// BuildInstallArgs returns the exact command and arguments to install packages non-interactively.
func BuildInstallArgs(pm PackageManager, pkgs []string) (string, []string, error) {
	if len(pkgs) == 0 {
		return "", nil, nil
	}
	switch pm {
	case PkgMgrApt:
		args := append([]string{"-o", "DPkg::Lock::Timeout=120", "install", "-y"}, pkgs...)
		return "apt-get", args, nil
	case PkgMgrDnf:
		args := append([]string{"install", "-y"}, pkgs...)
		return "dnf", args, nil
	case PkgMgrPacman:
		args := append([]string{"-S", "--noconfirm", "--needed"}, pkgs...)
		return "pacman", args, nil
	default:
		return "", nil, fmt.Errorf(cli.T("未识别的包管理器 (%s)，请手动安装依赖: %s"), pm, strings.Join(pkgs, ", "))
	}
}

// CommandExists reports whether binary name is available in PATH.
func CommandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func isEffectiveRoot() bool {
	if runtime.GOOS == "windows" {
		return false
	}
	return os.Geteuid() == 0
}
