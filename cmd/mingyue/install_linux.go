//go:build linux

package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/spf13/cobra"

	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/cli"
)

func newInstallCmd() *cobra.Command {
	var runUser string
	var listenAddr string
	var allowTerminalSudo bool

	cmd := &cobra.Command{
		Use:   "install",
		Short: "一键将单二进制安装为双进程特权分离的 systemd 服务 (非特权 Web + Socket 按需唤醒 Root Helper)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if os.Geteuid() != 0 {
				return fmt.Errorf("%s", cli.T("请使用 sudo 执行安装: sudo ./mingyue install"))
			}

			// Resolve and validate all existing identity/data information before
			// replacing the binary, units or changing directory permissions.
			if err := ensureInstallConfigDir("/etc/mingyue"); err != nil {
				return err
			}
			saved, err := readInstallSettings(installStatePath)
			if err != nil {
				return err
			}
			unit, err := readLegacyInstallUnit(installWebUnitPath)
			if err != nil {
				return err
			}
			owner, err := inspectInstallDataDir(installDataDir)
			if err != nil {
				return err
			}
			if cmd.Flags().Changed("user") && runUser == "" {
				return fmt.Errorf("%s", cli.T("--user 不能为空"))
			}
			if cmd.Flags().Changed("listen") && listenAddr == "" {
				return fmt.Errorf("%s", cli.T("--listen 不能为空"))
			}
			requestedListen := ""
			if cmd.Flags().Changed("listen") {
				requestedListen = listenAddr
			}
			settings, err := resolveInstallSettings(systemInstallAccounts, saved, unit, owner, runUser, requestedListen, os.Getenv("SUDO_USER"))
			if err != nil {
				return err
			}
			if err := validateInstallDatabase(installDataDir, settings.UID); err != nil {
				return err
			}
			if err := ensureInstallDataDir(installDataDir, owner, settings); err != nil {
				return err
			}
			// Persist even on a fresh install, so an interrupted install or
			// uninstall can be retried with a different administrative account.
			if err := writeInstallSettings(installStatePath, settings); err != nil {
				return err
			}
			if err := ensureInstallAudit("/var/log/mingyue", settings.UID, settings.GID); err != nil {
				return err
			}
			runUser, groupName, listenAddr := settings.User, settings.Group, settings.Listen

			exePath, err := os.Executable()
			if err != nil {
				return err
			}
			targetBin := "/usr/local/bin/mingyue"
			if exePath != targetBin {
				if err := copyBinary(exePath, targetBin); err != nil {
					return fmt.Errorf(cli.T("安装二进制到 %s 失败: %w"), targetBin, err)
				}
			}

			units := renderInstallUnits(settings, targetBin)
			for path, content := range units {
				if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
					return fmt.Errorf(cli.T("写入 %s 失败: %w"), path, err)
				}
			}

			if cmd.Flags().Changed("allow-terminal-sudo") {
				if _, err := bootstrap.SetTerminalSudoDropIn(bootstrap.TerminalSudoDropInPath, allowTerminalSudo); err != nil {
					return err
				}
			}

			for _, args := range installSystemctlCommands() {
				if out, err := exec.Command("systemctl", args...).CombinedOutput(); err != nil {
					return fmt.Errorf(cli.T("systemctl %v 失败: %v\n%s"), args, err, string(out))
				}
			}

			printInstallSuccess(cmd.OutOrStdout())
			fmt.Printf(cli.T("  • Web 主服务运行身份 : %s:%s\n"), runUser, groupName)
			fmt.Print(cli.T("  • 特权 Helper 监听   : /run/mingyue/helper.sock (systemd 按需唤醒，空闲 0 内存占用)\n"))
			fmt.Printf(cli.T("  • Web 监听地址       : %s\n"), listenAddr)
			fmt.Println(cli.T("  • 按需解锁特权模块   : sudo mingyue feature list"))
			return nil
		},
	}

	cmd.Flags().StringVar(&runUser, "user", "", "首次安装指定非特权 Web 服务用户（默认 SUDO_USER；升级沿用已绑定用户）")
	cmd.Flags().StringVar(&listenAddr, "listen", defaultInstallListen, "Web 服务监听地址（首次默认 :7070，升级默认保留现有地址）")
	cmd.Flags().BoolVar(&allowTerminalSudo, "allow-terminal-sudo", false, "显式允许网页终端内手输系统密码执行 sudo (默认关闭，保持 NoNewPrivileges=true)")
	return cmd
}

func printInstallSuccess(w io.Writer) {
	// Keep the version in the success line even when the logo is suppressed.
	printMoon(w, "")
	fmt.Fprintf(w, cli.T("✔ %s 安装成功！(双进程特权分离架构已就绪)\n"), productName())
}

func renderInstallUnits(settings installSettings, targetBin string) map[string]string {
	webUnit := fmt.Sprintf(`[Unit]
Description=MingYue Private Server Portal (Unprivileged Web & API)
After=network-online.target mingyue-helper.socket
Wants=network-online.target mingyue-helper.socket

[Service]
Type=simple
User=%s
Group=%s
ExecStart=%s server --listen %s
Restart=on-failure
RestartSec=3s
NoNewPrivileges=true
PrivateTmp=true
StandardOutput=journal
StandardError=journal
SyslogIdentifier=mingyue

[Install]
WantedBy=multi-user.target
`, settings.User, settings.Group, targetBin, settings.Listen)

	helperSocketUnit := fmt.Sprintf(`[Unit]
Description=MingYue Privileged Helper UNIX Socket (On-Demand Activation)

[Socket]
ListenStream=/run/mingyue/helper.sock
RuntimeDirectory=mingyue
SocketUser=root
SocketGroup=%s
SocketMode=0660

[Install]
WantedBy=sockets.target
`, settings.Group)

	helperServiceUnit := fmt.Sprintf(`[Unit]
Description=MingYue Privileged Root Helper (Whitelisted Operations Only)
Requires=mingyue-helper.socket

[Service]
Type=simple
User=root
Group=root
ExecStart=%s helper --idle-timeout 60s
NoNewPrivileges=true
PrivateTmp=true
StandardOutput=journal
StandardError=journal
SyslogIdentifier=mingyue-helper
`, targetBin)

	return map[string]string{
		installWebUnitPath:                           webUnit,
		"/etc/systemd/system/mingyue-helper.socket":  helperSocketUnit,
		"/etc/systemd/system/mingyue-helper.service": helperServiceUnit,
	}
}

func installSystemctlCommands() [][]string {
	return [][]string{
		{"daemon-reload"},
		// Stop both endpoints to rebind the Socket with current
		// permissions and prevent a stale privileged helper binary.
		{"stop", "mingyue.service", "mingyue-helper.socket", "mingyue-helper.service"},
		{"enable", "--now", "mingyue-helper.socket"},
		{"enable", "mingyue.service"},
		{"restart", "mingyue.service"},
	}
}

func newUninstallCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "uninstall",
		Short: "停止并移除 MingYue systemd 服务与二进制文件 (保留 /var/lib/mingyue 数据)",
		RunE: func(_ *cobra.Command, _ []string) error {
			if os.Geteuid() != 0 {
				return fmt.Errorf("%s", cli.T("请使用 sudo 执行卸载: sudo mingyue uninstall"))
			}
			for _, u := range []string{"mingyue.service", "mingyue-helper.service", "mingyue-helper.socket"} {
				_ = exec.Command("systemctl", "disable", "--now", u).Run()
				_ = os.Remove("/etc/systemd/system/" + u)
			}
			_, _ = bootstrap.SetTerminalSudoDropIn(bootstrap.TerminalSudoDropInPath, false)
			_ = exec.Command("systemctl", "daemon-reload").Run()
			_ = os.Remove("/usr/local/bin/mingyue")
			fmt.Println(cli.T("✔ MingYue systemd 服务与二进制已卸载。(数据目录 /var/lib/mingyue 与 /etc/mingyue 已保留)"))
			return nil
		},
	}
}

func copyBinary(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp := dst + ".new"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}
