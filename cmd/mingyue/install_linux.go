//go:build linux

package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/KOPElan/mingyue/internal/bootstrap"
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
				return fmt.Errorf("请使用 sudo 执行安装: sudo ./mingyue install")
			}

			if runUser == "" {
				runUser = os.Getenv("SUDO_USER")
			}
			if runUser == "" || runUser == "root" {
				return fmt.Errorf("为了保证最小权限与日常文件属主一致，请通过普通账号 sudo ./mingyue install 或显式指定 --user <你的常用用户名>")
			}

			u, err := user.Lookup(runUser)
			if err != nil {
				return fmt.Errorf("未找到系统用户 %q: %w", runUser, err)
			}
			uid, _ := strconv.Atoi(u.Uid)
			gid, _ := strconv.Atoi(u.Gid)
			grp, err := user.LookupGroupId(u.Gid)
			groupName := runUser
			if err == nil && grp != nil {
				groupName = grp.Name
			}

			exePath, err := os.Executable()
			if err != nil {
				return err
			}
			targetBin := "/usr/local/bin/mingyue"
			if exePath != targetBin {
				if err := copyBinary(exePath, targetBin); err != nil {
					return fmt.Errorf("安装二进制到 %s 失败: %w", targetBin, err)
				}
			}

			// Create FHS directories with strict ownership separation:
			// - /etc/mingyue: owned by root:root (unprivileged web server can read features.json, cannot modify!)
			// - /var/lib/mingyue: owned by <runUser>:<groupName> (SQLite & user state)
			// - /var/log/mingyue: owned by root:<groupName> 0770 (audit log writable by both helper and server)
			if err := os.MkdirAll("/etc/mingyue", 0o755); err != nil {
				return err
			}
			if err := os.MkdirAll("/var/lib/mingyue", 0o750); err != nil {
				return err
			}
			if err := os.Chown("/var/lib/mingyue", uid, gid); err != nil {
				return err
			}
			if err := os.MkdirAll("/var/log/mingyue", 0o770); err != nil {
				return err
			}
			_ = os.Chown("/var/log/mingyue", 0, gid)
			// Set setgid bit (2770) so files created by root helper/CLI inherit the server's group.
			_ = os.Chmod("/var/log/mingyue", os.ModeSetgid|0o770)
			// Ensure privileged-audit.log exists and is group-readable/writable by both root helper and unprivileged server.
			auditFile := "/var/log/mingyue/privileged-audit.log"
			if af, err := os.OpenFile(auditFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o660); err == nil {
				_ = af.Close()
			}
			_ = os.Chown(auditFile, 0, gid)
			_ = os.Chmod(auditFile, 0o660)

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
`, runUser, groupName, targetBin, listenAddr)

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
`, groupName)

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

			units := map[string]string{
				"/etc/systemd/system/mingyue.service":        webUnit,
				"/etc/systemd/system/mingyue-helper.socket":  helperSocketUnit,
				"/etc/systemd/system/mingyue-helper.service": helperServiceUnit,
			}
			for path, content := range units {
				if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
					return fmt.Errorf("写入 %s 失败: %w", path, err)
				}
			}

			if cmd.Flags().Changed("allow-terminal-sudo") {
				if _, err := bootstrap.SetTerminalSudoDropIn(bootstrap.TerminalSudoDropInPath, allowTerminalSudo); err != nil {
					return err
				}
			}

			for _, args := range [][]string{
				{"daemon-reload"},
				{"enable", "--now", "mingyue-helper.socket"},
				{"enable", "mingyue.service"},
				{"restart", "mingyue.service"},
			} {
				if out, err := exec.Command("systemctl", args...).CombinedOutput(); err != nil {
					return fmt.Errorf("systemctl %v 失败: %v\n%s", args, err, string(out))
				}
			}
			_ = exec.Command("systemctl", "try-restart", "mingyue-helper.service").Run()

			fmt.Println("✔ MingYue 安装成功！(双进程特权分离架构已就绪)")
			fmt.Printf("  • Web 主服务运行身份 : %s:%s (NoNewPrivileges=true，文件属主与日常账号天然一致)\n", runUser, groupName)
			fmt.Printf("  • 特权 Helper 监听   : /run/mingyue/helper.sock (systemd 按需唤醒，空闲 0 内存占用)\n")
			fmt.Printf("  • 门户访问地址       : http://<服务器IP>%s\n", listenAddr)
			fmt.Println("  • 按需解锁特权模块   : sudo mingyue feature list")
			return nil
		},
	}

	cmd.Flags().StringVar(&runUser, "user", "", "指定运行非特权 Web 服务的日常宿主用户名 (默认自动取 SUDO_USER)")
	cmd.Flags().StringVar(&listenAddr, "listen", ":7070", "Web 服务监听地址")
	cmd.Flags().BoolVar(&allowTerminalSudo, "allow-terminal-sudo", false, "显式允许网页终端内手输系统密码执行 sudo (默认关闭，保持 NoNewPrivileges=true)")
	return cmd
}

func newUninstallCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "uninstall",
		Short: "停止并移除 MingYue systemd 服务与二进制文件 (保留 /var/lib/mingyue 数据)",
		RunE: func(_ *cobra.Command, _ []string) error {
			if os.Geteuid() != 0 {
				return fmt.Errorf("请使用 sudo 执行卸载: sudo mingyue uninstall")
			}
			for _, u := range []string{"mingyue.service", "mingyue-helper.service", "mingyue-helper.socket"} {
				_ = exec.Command("systemctl", "disable", "--now", u).Run()
				_ = os.Remove("/etc/systemd/system/" + u)
			}
			_, _ = bootstrap.SetTerminalSudoDropIn(bootstrap.TerminalSudoDropInPath, false)
			_ = exec.Command("systemctl", "daemon-reload").Run()
			_ = os.Remove("/usr/local/bin/mingyue")
			fmt.Println("✔ MingYue systemd 服务与二进制已卸载。(数据目录 /var/lib/mingyue 与 /etc/mingyue 已保留)")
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
