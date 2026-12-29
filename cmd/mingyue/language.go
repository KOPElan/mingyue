package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/KOPElan/mingyue/internal/cli"
)

func exactArgs(n int) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) != n {
			return fmt.Errorf(cli.T("需要 %d 个参数，实际收到 %d 个"), n, len(args))
		}
		return nil
	}
}

// Cobra handles --help before PreRun. Translate the requested command only
// after persistent flags have been parsed, including "help <command>".
func localizeHelp(cmd *cobra.Command) {
	t := cli.T
	cmd.Short = t(cmd.Short)
	for _, child := range cmd.Commands() {
		switch child.Name() {
		case "help":
			child.Short = t("查看命令帮助")
		case "completion":
			child.Short = t("生成 Shell 自动补全脚本")
		default:
			child.Short = t(child.Short)
		}
	}
	if cmd.Name() == "completion" {
		cmd.Short = t("生成 Shell 自动补全脚本")
		cmd.Long = ""
		for _, child := range cmd.Commands() {
			child.Short = fmt.Sprintf(t("生成 %s 自动补全脚本"), child.Name())
		}
	}
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		if f.Name == "help" {
			f.Usage = fmt.Sprintf(t("显示 %s 的帮助"), cmd.Name())
		} else {
			f.Usage = t(f.Usage)
		}
	})
	if cli.Output == cli.English {
		return
	}
	// Keep Cobra's template actions intact.
	const hint = `Use "{{.CommandPath}} [command] --help" for more information about a command.`
	cmd.SetUsageTemplate(strings.NewReplacer(
		hint, t(`执行 "{{.CommandPath}} [command] --help" 查看命令帮助。`),
		"Usage:", t("用法")+"：",
		"Available Commands:", t("可用命令")+"：",
		"Global Flags:", t("全局选项")+"：",
		"Flags:", t("选项")+"：",
		"[command]", t("[命令]"),
	).Replace(cmd.UsageTemplate()))
}
