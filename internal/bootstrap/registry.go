package bootstrap

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/KOPElan/mingyue/internal/cli"
)

// FeatureSpec defines a pluggable privileged system module managed via `sudo mingyue feature`.
type FeatureSpec struct {
	ID            string                      `json:"id"`
	Title         string                      `json:"title"`
	Summary       string                      `json:"summary"`
	Category      string                      `json:"category"`
	RequiredBins  []string                    `json:"required_bins"`
	PackagesByMgr map[PackageManager][]string `json:"packages_by_mgr"`
	ConfigNotes   string                      `json:"config_notes"`
}

// FeatureStatus is the live health & authorization state returned to `mingyue doctor` and Web UI.
type FeatureStatus struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	Summary        string   `json:"summary"`
	Category       string   `json:"category"`
	Enabled        bool     `json:"enabled"`
	DepsSatisfied  bool     `json:"deps_satisfied"`
	MissingBins    []string `json:"missing_bins"`
	InstallPkgs    []string `json:"install_pkgs"`
	EnableCommand  string   `json:"enable_command"`
	DisableCommand string   `json:"disable_command"`
	ConfigNotes    string   `json:"config_notes"`
	UpdatedAt      string   `json:"updated_at,omitempty"`
}

// Registry returns the canonical list of privileged features supported by MingYue.
func Registry() []FeatureSpec {
	return []FeatureSpec{
		{
			ID:           "docker",
			Title:        "Docker 容器与快捷发布",
			Summary:      "通过受控特权通道管理容器生命周期、实时日志流，并支持一键提取端口上墙到门户桌面。",
			Category:     "容器与应用",
			RequiredBins: []string{"docker"},
			PackagesByMgr: map[PackageManager][]string{
				PkgMgrApt:    {"docker.io", "docker-compose-v2"},
				PkgMgrDnf:    {"docker", "docker-compose"},
				PkgMgrPacman: {"docker", "docker-compose"},
			},
			ConfigNotes: "无需将 Web 运行账号粗暴加入等同 root 的 docker 组，由 mingyue-helper 受控代理 Docker API。",
		},
		{
			ID:           "disk",
			Title:        "磁盘挂载、SMART 与电源管理",
			Summary:      "支持本地块设备与 CIFS/NFS 网络挂载、/etc/fstab 隔离区块持久化、SMART 健康检测与硬盘休眠。",
			Category:     "轻 NAS 存储",
			RequiredBins: []string{"lsblk", "mount", "smartctl", "hdparm"},
			PackagesByMgr: map[PackageManager][]string{
				PkgMgrApt:    {"util-linux", "smartmontools", "hdparm", "cifs-utils", "nfs-common"},
				PkgMgrDnf:    {"util-linux", "smartmontools", "hdparm", "cifs-utils", "nfs-utils"},
				PkgMgrPacman: {"util-linux", "smartmontools", "hdparm", "cifs-utils", "nfs-utils"},
			},
			ConfigNotes: "自动初始化 /etc/mingyue/cifs-credentials (0700) 与 /etc/fstab 的 # BEGIN MINGYUE MANAGED 隔离托管块。",
		},
		{
			ID:           "samba",
			Title:        "Samba (SMB/CIFS) 局域网共享",
			Summary:      "可视化管理 Windows / macOS / 手机局域网文件共享及独立 Samba 访问账户。",
			Category:     "轻 NAS 存储",
			RequiredBins: []string{"smbd", "smbcontrol", "smbpasswd", "testparm"},
			PackagesByMgr: map[PackageManager][]string{
				PkgMgrApt:    {"samba", "samba-common-bin"},
				PkgMgrDnf:    {"samba", "samba-common-tools"},
				PkgMgrPacman: {"samba"},
			},
			ConfigNotes: "自动创建 /etc/samba/smb.conf.d/mingyue.conf 并向主配置安全注入 include，绝不破坏原有共享配置。",
		},
		{
			ID:           "nfs",
			Title:        "NFS 高速网络导出",
			Summary:      "可视化管理 Linux / 影音播放器高速 NFS 目录导出与网段白名单。",
			Category:     "轻 NAS 存储",
			RequiredBins: []string{"exportfs"},
			PackagesByMgr: map[PackageManager][]string{
				PkgMgrApt:    {"nfs-kernel-server"},
				PkgMgrDnf:    {"nfs-utils"},
				PkgMgrPacman: {"nfs-utils"},
			},
			ConfigNotes: "采用 /etc/exports.d/mingyue.exports 独立片段托管并执行 exportfs -ra 热重载。",
		},
		{
			ID:           "network",
			Title:        "宿主机网络变更与防失联保护",
			Summary:      "解锁网卡启停与 DHCP 租约刷新，内置 60 秒心跳确认防失联自动回滚保护。",
			Category:     "宿主运维",
			RequiredBins: []string{"ip"},
			PackagesByMgr: map[PackageManager][]string{
				PkgMgrApt:    {"iproute2"},
				PkgMgrDnf:    {"iproute"},
				PkgMgrPacman: {"iproute2"},
			},
			ConfigNotes: "网卡与端口只读监控默认免特权可用；仅在执行网卡变更动作时才需要开启本模块。",
		},
		{
			ID:           "ops",
			Title:        "宿主运维（进程控制与 Systemd 服务）",
			Summary:      "解锁跨用户终止进程、Systemd 服务启停/开机自启配置及受限系统日志查看。",
			Category:     "宿主运维",
			RequiredBins: []string{"systemctl", "journalctl"},
			PackagesByMgr: map[PackageManager][]string{
				PkgMgrApt:    {"systemd"},
				PkgMgrDnf:    {"systemd"},
				PkgMgrPacman: {"systemd"},
			},
			ConfigNotes: "进程列表与服务状态只读浏览默认免特权可用；内置保护机制禁止停止/禁用 mingyue 自身核心服务及 PID 1。",
		},
		{
			ID:            "terminal",
			Title:         "网页仿真终端 (Web PTY)",
			Summary:       "在浏览器内开启本机日常普通用户交互式 Shell（xterm.js），适合日常查询、看日志与应急排查；默认禁止 sudo 提权。",
			Category:      "宿主运维",
			RequiredBins:  []string{},
			PackagesByMgr: map[PackageManager][]string{},
			ConfigNotes:   "默认受 NoNewPrivileges 硬约束禁止 sudo；如需允许应急手输系统密码执行 sudo，请在终端显式执行 `sudo mingyue feature enable terminal --allow-sudo`。",
		},
		{
			ID:            "agents",
			Title:         "Agent Hub 任务工作台",
			Summary:       "通过 Web 端向本机已安装的 AI CLI（Codex、Antigravity、Copilot 等）派发异步任务、实时查看进度与交互式权限审批。",
			Category:      "AI 与自动化",
			RequiredBins:  []string{},
			PackagesByMgr: map[PackageManager][]string{},
			ConfigNotes:   "Agent 以宿主机当前普通用户身份运行，自动复用用户目录下的 CLI 登录态与配置；请确保工作目录权限合理。",
		},
	}
}

// FindSpec looks up a FeatureSpec by ID.
func FindSpec(id string) (FeatureSpec, bool) {
	for _, s := range Registry() {
		if s.ID == id {
			return s, true
		}
	}
	return FeatureSpec{}, false
}

var dockerComposeFallbackPaths = []string{
	"/usr/libexec/docker/cli-plugins/docker-compose",
	"/usr/local/lib/docker/cli-plugins/docker-compose",
	"/usr/lib/docker/cli-plugins/docker-compose",
	"/usr/local/libexec/docker/cli-plugins/docker-compose",
	"/usr/local/bin/docker-compose",
}

var hasDockerComposeFunc = HasDockerCompose

// HasDockerCompose reports whether either `docker compose` (v2 plugin) or standalone `docker-compose` is available.
func HasDockerCompose() bool {
	if CommandExists("docker") {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		err := exec.CommandContext(ctx, "docker", "compose", "version").Run()
		cancel()
		if err == nil {
			return true
		}
	}
	if CommandExists("docker-compose") {
		return true
	}
	for _, p := range dockerComposeFallbackPaths {
		info, err := os.Stat(p)
		if err == nil && !info.IsDir() && info.Mode().Perm()&0o111 != 0 {
			return true
		}
	}
	return false
}

func missingFeatureBins(spec FeatureSpec) []string {
	var missing []string
	for _, bin := range spec.RequiredBins {
		if !CommandExists(bin) {
			missing = append(missing, bin)
		}
	}
	if spec.ID == "docker" && !hasDockerComposeFunc() {
		missing = append(missing, "docker-compose")
	}
	return missing
}

func containsString(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}

func parseAptPolicyHasCandidate(output string) bool {
	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "Candidate:") {
			continue
		}
		val := strings.TrimSpace(strings.TrimPrefix(line, "Candidate:"))
		return val != "" && val != "(none)"
	}
	return false
}

func packageAvailable(ctx context.Context, pm PackageManager, pkg string) bool {
	switch pm {
	case PkgMgrApt:
		pctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		out, err := exec.CommandContext(pctx, "apt-cache", "policy", pkg).Output()
		if err != nil {
			return false
		}
		return parseAptPolicyHasCandidate(string(out))
	case PkgMgrDnf:
		pctx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		return exec.CommandContext(pctx, "dnf", "-q", "list", "--available", pkg).Run() == nil
	case PkgMgrPacman:
		return true
	default:
		return false
	}
}

func resolveDockerInstallPackages(pm PackageManager, missing []string, hasPkg func(string) bool) []string {
	needDocker := containsString(missing, "docker")
	needCompose := containsString(missing, "docker-compose")
	var pkgs []string

	if needDocker {
		switch pm {
		case PkgMgrApt:
			pkgs = append(pkgs, "docker.io")
		case PkgMgrDnf, PkgMgrPacman:
			pkgs = append(pkgs, "docker")
		}
	}

	if needCompose {
		switch pm {
		case PkgMgrApt:
			candidates := []string{"docker-compose-plugin", "docker-compose-v2", "docker-compose"}
			picked := ""
			for _, c := range candidates {
				if hasPkg != nil && hasPkg(c) {
					picked = c
					break
				}
			}
			if picked == "" {
				picked = "docker-compose-v2"
			}
			pkgs = append(pkgs, picked)
		case PkgMgrDnf:
			candidates := []string{"docker-compose-plugin", "docker-compose"}
			picked := ""
			for _, c := range candidates {
				if hasPkg != nil && hasPkg(c) {
					picked = c
					break
				}
			}
			if picked == "" {
				picked = "docker-compose"
			}
			pkgs = append(pkgs, picked)
		case PkgMgrPacman:
			pkgs = append(pkgs, "docker-compose")
		}
	}

	return pkgs
}

// InspectAll evaluates every registered feature against the current OS binaries and lockfile.
func InspectAll(lockFilePath string) ([]FeatureStatus, DistroInfo, error) {
	distro := DetectDistro()
	lf, err := ReadLockFile(lockFilePath)
	if err != nil {
		return nil, distro, err
	}

	specs := Registry()
	out := make([]FeatureStatus, 0, len(specs))
	for _, sp := range specs {
		var missing []string
		if runtime.GOOS == "linux" {
			missing = missingFeatureBins(sp)
		}
		lockEntry, hasEntry := lf.Features[sp.ID]
		updatedAt := ""
		if hasEntry && !lockEntry.UpdatedAt.IsZero() {
			updatedAt = lockEntry.UpdatedAt.Format("2006-01-02 15:04:05 UTC")
		}
		pkgs := sp.PackagesByMgr[distro.PackageManager]
		if pkgs == nil {
			pkgs = []string{}
		}
		if missing == nil {
			missing = []string{}
		}
		out = append(out, FeatureStatus{
			ID:             sp.ID,
			Title:          sp.Title,
			Summary:        sp.Summary,
			Category:       sp.Category,
			Enabled:        hasEntry && lockEntry.Enabled,
			DepsSatisfied:  len(missing) == 0,
			MissingBins:    missing,
			InstallPkgs:    pkgs,
			EnableCommand:  fmt.Sprintf("sudo mingyue feature enable %s", sp.ID),
			DisableCommand: fmt.Sprintf("sudo mingyue feature disable %s", sp.ID),
			ConfigNotes:    sp.ConfigNotes,
			UpdatedAt:      updatedAt,
		})
	}
	return out, distro, nil
}

// EnableOptions controls how `mingyue feature enable <id>` runs package installation & config patches.
type EnableOptions struct {
	LockFilePath string
	AssumeYes    bool
	AllowSudo    bool
	DevSimulate  bool
	In           io.Reader
	Out          io.Writer
}

// EnableFeature runs the full closed-loop CLI workflow:
// 1) verify feature exists & privileges (or DevSimulate on non-Linux dev machine),
// 2) detect missing binaries & optionally auto-install via distro package manager,
// 3) apply non-invasive host configuration patches & self-checks,
// 4) atomically unlock the feature in features.json.
func EnableFeature(ctx context.Context, featureID string, opts EnableOptions) error {
	spec, ok := FindSpec(featureID)
	if !ok {
		return fmt.Errorf(cli.T("未知的特权模块 %q（执行 `mingyue feature list` 查看可用模块）"), featureID)
	}
	if opts.Out == nil {
		opts.Out = os.Stdout
	}
	if opts.In == nil {
		opts.In = os.Stdin
	}

	distro := DetectDistro()
	if runtime.GOOS == "linux" && !opts.DevSimulate && !distro.IsRoot {
		return fmt.Errorf(cli.T("启用特权模块必须使用 root 权限，请执行: sudo mingyue feature enable %s"), featureID)
	}

	fmt.Fprintf(opts.Out, cli.T("▶ 正在检查模块 [%s] (%s)...\n"), spec.ID, cli.T(spec.Title))

	if runtime.GOOS == "linux" && !opts.DevSimulate {
		missing := missingFeatureBins(spec)

		if len(missing) > 0 {
			pkgs := spec.PackagesByMgr[distro.PackageManager]
			if spec.ID == "docker" {
				pkgs = resolveDockerInstallPackages(distro.PackageManager, missing, func(pkg string) bool {
					return packageAvailable(ctx, distro.PackageManager, pkg)
				})
			}
			fmt.Fprintf(opts.Out, cli.T("  发现缺失依赖命令: %s\n"), strings.Join(missing, ", "))
			if _, _, err := BuildInstallArgs(distro.PackageManager, pkgs); err != nil {
				return err
			}

			if !opts.AssumeYes {
				fmt.Fprintf(opts.Out, cli.T("  检测到发行版 %s (%s)，是否自动安装软件包 [%s]? [y/N]: "),
					distro.PrettyName, distro.PackageManager, strings.Join(pkgs, " "))
				reader := bufio.NewReader(opts.In)
				line, _ := reader.ReadString('\n')
				ans := strings.ToLower(strings.TrimSpace(line))
				if ans != "y" && ans != "yes" {
					return fmt.Errorf(cli.T("已取消安装，模块 [%s] 未启用"), featureID)
				}
			}

			if distro.PackageManager == PkgMgrApt {
				fmt.Fprintln(opts.Out, cli.T("  正在刷新 apt 软件源索引 (如遇后台自动更新占锁，将自动等待最多 120 秒)..."))
				upd := exec.CommandContext(ctx, "apt-get", "-o", "DPkg::Lock::Timeout=120", "update", "-qq")
				upd.Stdout = opts.Out
				upd.Stderr = opts.Out
				if err := upd.Run(); err != nil {
					return fmt.Errorf(cli.T("apt-get update 失败: %w"), err)
				}
			}

			if spec.ID == "docker" {
				pkgs = resolveDockerInstallPackages(distro.PackageManager, missing, func(pkg string) bool {
					return packageAvailable(ctx, distro.PackageManager, pkg)
				})
			}
			cmdName, cmdArgs, err := BuildInstallArgs(distro.PackageManager, pkgs)
			if err != nil {
				return err
			}

			fmt.Fprintf(opts.Out, cli.T("  正在安装依赖: %s %s\n"), cmdName, strings.Join(cmdArgs, " "))
			installCmd := exec.CommandContext(ctx, cmdName, cmdArgs...)
			installCmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
			installCmd.Stdout = opts.Out
			installCmd.Stderr = opts.Out
			if err := installCmd.Run(); err != nil {
				return fmt.Errorf(cli.T("自动安装软件包失败: %w"), err)
			}
		}

		if err := applyFeatureHostSetup(ctx, spec.ID, opts, opts.Out); err != nil {
			return err
		}
	} else {
		fmt.Fprint(opts.Out, cli.T("  [本地开发模拟模式] 跳过 Linux 宿主机装包与系统服务补丁。\n"))
	}

	actor := "root-cli"
	if su := os.Getenv("SUDO_USER"); su != "" {
		actor = "sudo:" + su
	}
	if err := SetFeatureEnabled(opts.LockFilePath, spec.ID, true, actor); err != nil {
		return fmt.Errorf(cli.T("写入特权能力锁文件失败: %w"), err)
	}

	fmt.Fprintf(opts.Out, cli.T("✔ 模块 [%s] 已成功启用并写入 %s！Web 界面将自动实时解锁。\n"), spec.ID, opts.LockFilePath)
	return nil
}

// DisableFeature locks featureID in features.json so mingyue-helper immediately rejects RPC calls for it.
func DisableFeature(featureID, lockFilePath string, devSimulate bool, out io.Writer) error {
	spec, ok := FindSpec(featureID)
	if !ok {
		return fmt.Errorf(cli.T("未知的特权模块 %q"), featureID)
	}
	if out == nil {
		out = os.Stdout
	}
	if runtime.GOOS == "linux" && !devSimulate && !isEffectiveRoot() {
		return fmt.Errorf(cli.T("禁用特权模块必须使用 root 权限，请执行: sudo mingyue feature disable %s"), featureID)
	}
	actor := "root-cli"
	if su := os.Getenv("SUDO_USER"); su != "" {
		actor = "sudo:" + su
	}
	if err := SetFeatureEnabled(lockFilePath, spec.ID, false, actor); err != nil {
		return err
	}
	if spec.ID == "terminal" && runtime.GOOS == "linux" && !devSimulate {
		changed, err := SetTerminalSudoDropIn(TerminalSudoDropInPath, false)
		if err != nil {
			fmt.Fprintf(out, cli.T("  ⚠ 清理终端 sudo drop-in 警告: %v\n"), err)
		} else if changed && CommandExists("systemctl") {
			_ = exec.Command("systemctl", "daemon-reload").Run()
			_ = exec.Command("systemctl", "try-restart", "mingyue.service").Run()
			fmt.Fprintln(out, cli.T("  已自动移除终端 sudo 放行配置并恢复 mingyue.service 的 NoNewPrivileges=true 保护。"))
		}
	}
	fmt.Fprintf(out, cli.T("✔ 模块 [%s] (%s) 已锁定禁用，Web 端特权通道已关闭。\n"), spec.ID, cli.T(spec.Title))
	return nil
}

func applyFeatureHostSetup(ctx context.Context, featureID string, opts EnableOptions, out io.Writer) error {
	switch featureID {
	case "disk":
		if err := os.MkdirAll("/etc/mingyue/cifs-credentials", 0o700); err != nil {
			return fmt.Errorf(cli.T("创建 CIFS 凭据目录失败: %w"), err)
		}
		if _, err := os.Stat("/etc/fstab"); err == nil {
			changed, err := EnsureFstabManagedBlock("/etc/fstab")
			if err != nil {
				return err
			}
			if changed {
				fmt.Fprintln(out, cli.T("  已在 /etc/fstab 初始化 MingYue 安全隔离托管区块 (原文件备份为 /etc/fstab.mingyue.bak)"))
			}
		}
	case "samba":
		if _, err := os.Stat("/etc/samba/smb.conf"); err == nil {
			changed, err := PatchSambaInclude("/etc/samba/smb.conf", "/etc/samba/smb.conf.d/mingyue.conf")
			if err != nil {
				return err
			}
			if changed {
				fmt.Fprintln(out, cli.T("  已向 /etc/samba/smb.conf 注入 include = /etc/samba/smb.conf.d/mingyue.conf"))
			}
		}
		if CommandExists("testparm") {
			if outBytes, err := exec.CommandContext(ctx, "testparm", "-s").CombinedOutput(); err != nil {
				return fmt.Errorf(cli.T("Samba 配置语法自检 (testparm) 失败: %v\n%s"), err, string(outBytes))
			}
		}
		if CommandExists("systemctl") {
			_ = exec.CommandContext(ctx, "systemctl", "enable", "--now", "smbd").Run()
		}
	case "nfs":
		if err := os.MkdirAll("/etc/exports.d", 0o755); err != nil {
			return fmt.Errorf(cli.T("创建 /etc/exports.d 失败: %w"), err)
		}
		if CommandExists("systemctl") {
			_ = exec.CommandContext(ctx, "systemctl", "enable", "--now", "nfs-kernel-server").Run()
			_ = exec.CommandContext(ctx, "systemctl", "enable", "--now", "nfs-server").Run()
		}
	case "docker":
		if CommandExists("systemctl") {
			_ = exec.CommandContext(ctx, "systemctl", "enable", "--now", "docker").Run()
		}
	case "terminal":
		changed, err := SetTerminalSudoDropIn(TerminalSudoDropInPath, opts.AllowSudo)
		if err != nil {
			return err
		}
		if opts.AllowSudo {
			fmt.Fprintln(out, cli.T("  已写入 systemd 隔离配置 (/etc/systemd/system/mingyue.service.d/10-terminal-sudo.conf)，允许网页终端手输密码执行 sudo。"))
		} else {
			fmt.Fprintln(out, cli.T("  终端保持安全受限模式 (NoNewPrivileges=true，禁止 sudo 提权)。如需应急放开，可追加 --allow-sudo 参数。"))
		}
		if changed && CommandExists("systemctl") {
			fmt.Fprintln(out, cli.T("  正在重载 systemd 并平滑重启 mingyue.service 以生效进程权限标志..."))
			_ = exec.CommandContext(ctx, "systemctl", "daemon-reload").Run()
			_ = exec.CommandContext(ctx, "systemctl", "try-restart", "mingyue.service").Run()
		}
	}
	return nil
}
