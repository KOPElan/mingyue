//go:build !linux

package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/KOPElan/mingyue/internal/cli"
)

func newInstallCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "install",
		Short: "将单二进制安装为 Linux systemd 双进程服务 (仅在 Linux 宿主机上执行)",
		RunE: func(_ *cobra.Command, _ []string) error {
			return fmt.Errorf("%s", cli.T("`mingyue install` 仅用于在 Linux 目标服务器上注册 systemd 服务；本地开发请直接运行 `mingyue server --dev`"))
		},
	}
}

func newUninstallCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "uninstall",
		Short: "卸载 Linux systemd 服务 (仅在 Linux 宿主机上执行)",
		RunE: func(_ *cobra.Command, _ []string) error {
			return fmt.Errorf("%s", cli.T("`mingyue uninstall` 仅在 Linux 目标服务器上使用"))
		},
	}
}
