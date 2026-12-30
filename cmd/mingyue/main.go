package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/KOPElan/mingyue/internal/api"
	"github.com/KOPElan/mingyue/internal/audit"
	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/cli"
	"github.com/KOPElan/mingyue/internal/config"
	"github.com/KOPElan/mingyue/internal/events"
	"github.com/KOPElan/mingyue/internal/helper"
	"github.com/KOPElan/mingyue/internal/platform"
	"github.com/KOPElan/mingyue/internal/store"
)

type globalFlags struct {
	devMode      bool
	dataDir      string
	featuresFile string
	helperSocket string
}

func (g globalFlags) resolvePaths() config.Paths {
	return config.ResolvePaths(g.devMode, g.dataDir, g.featuresFile, g.helperSocket)
}

func main() {
	var gf globalFlags
	cli.Output = cli.Detect()

	rootCmd := &cobra.Command{
		Use:           "mingyue",
		Short:         "明月 (MingYue) — 单二进制私人 Linux 服务器管家与个人云门户",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	rootCmd.PersistentFlags().Var(&cli.Output, "lang", "输出语言 (zh-CN, zh-TW, en-US)")
	rootCmd.PersistentFlags().BoolVar(&gf.devMode, "dev", false, "使用本地开发目录 (.mingyue-dev) 代替系统 FHS 路径")
	rootCmd.PersistentFlags().StringVar(&gf.dataDir, "data-dir", "", "覆盖数据与 SQLite 存储目录")
	rootCmd.PersistentFlags().StringVar(&gf.featuresFile, "features-file", "", "覆盖特权模块锁文件路径 (默认 /etc/mingyue/features.json)")
	rootCmd.PersistentFlags().StringVar(&gf.helperSocket, "helper-socket", "", "覆盖特权 Helper UNIX Socket 路径")

	rootCmd.AddCommand(
		newServerCmd(&gf),
		newHelperCmd(&gf),
		newDoctorCmd(&gf),
		newFeatureCmd(&gf),
		newUserCmd(&gf),
		newOpenAPICmd(&gf),
		newInstallCmd(),
		newUninstallCmd(),
		newVersionCmd(),
	)

	withMoonHelp(rootCmd)
	if err := rootCmd.Execute(); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			err = errors.New(cli.T("未找到用户"))
		}
		fmt.Fprintf(os.Stderr, cli.T("错误: %v\n"), cli.T(err.Error()))
		os.Exit(1)
	}
}

var errDataDirInUse = errors.New("该数据目录已有明月服务正在运行")

func newServerCmd(gf *globalFlags) *cobra.Command {
	var listenAddr string
	var spawnDevHelper bool

	cmd := &cobra.Command{
		Use:   "server",
		Short: "启动非特权 Web 门户与 API 服务 (日常宿主用户运行)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			// A second launch on an occupied port must not interrupt the live
			// server's jobs, replace its helper socket or start another scheduler.
			listener, err := net.Listen("tcp", listenAddr)
			if err != nil {
				return err
			}
			defer listener.Close()

			paths := gf.resolvePaths()
			// Recovery is destructive for a live server, even on another port.
			// Take ownership before opening SQLite or starting a local helper.
			if err := os.MkdirAll(paths.DataDir, 0o750); err != nil {
				return err
			}
			owner, err := lockServerDataDir(paths.DataDir)
			if err != nil {
				return err
			}
			defer owner.Close()
			st, err := store.Open(paths.DBPath)
			if err != nil {
				return err
			}
			defer st.Close()

			auditLogger := audit.NewFileLogger(paths.AuditLogPath)
			helperClient := helper.NewClient(paths.HelperSocket)

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			if gf.devMode || spawnDevHelper {
				hlp := helper.NewServer(paths.HelperSocket, paths.FeaturesFile, auditLogger, 0)
				go func() {
					if err := hlp.Run(ctx); err != nil {
						fmt.Fprintf(os.Stderr, "[dev-helper] warning: %v\n", err)
					}
				}()
			}

			appSrv, err := api.NewServer(api.Dependencies{
				Paths:        paths,
				Store:        st,
				Monitor:      platform.NewMonitor(),
				HelperClient: helperClient,
				AuditLogger:  auditLogger,
				EventHub:     events.NewHub(),
			})
			if err != nil {
				return err
			}
			backgroundDone := appSrv.StartBackgroundPublisher(ctx)

			httpSrv := &http.Server{
				Addr:              listenAddr,
				BaseContext:       func(net.Listener) context.Context { return ctx },
				Handler:           appSrv.Router,
				ReadHeaderTimeout: 10 * time.Second,
			}

			httpDone := make(chan struct{})
			go func() {
				defer close(httpDone)
				<-ctx.Done()
				shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = httpSrv.Shutdown(shutCtx)
			}()

			fmt.Printf(cli.T("🌙 MingYue Server (%s) 已启动，监听地址: http://%s\n"), config.Version, displayListenAddr(listenAddr))
			fmt.Printf(cli.T("   数据目录: %s | 特权锁: %s\n"), paths.DataDir, paths.FeaturesFile)
			err = httpSrv.Serve(listener)
			// Serve returns as soon as the listener closes. Keep the database
			// and the directory lock alive while handlers and Agent runs exit.
			stop()
			<-httpDone
			<-backgroundDone
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				return err
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&listenAddr, "listen", "l", ":7070", "HTTP 监听地址与端口")
	cmd.Flags().BoolVar(&spawnDevHelper, "with-local-helper", false, "在同生命周期内自动拉起本地 Helper Socket (适合无 systemd 调试)")
	return cmd
}

func newHelperCmd(gf *globalFlags) *cobra.Command {
	var idleTimeout time.Duration

	cmd := &cobra.Command{
		Use:   "helper",
		Short: "启动受控特权 UNIX Socket 执行器 (由 systemd Socket 按需以 root 唤醒)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			paths := gf.resolvePaths()
			auditLogger := audit.NewFileLogger(paths.AuditLogPath)
			srv := helper.NewServer(paths.HelperSocket, paths.FeaturesFile, auditLogger, idleTimeout)

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			return srv.Run(ctx)
		},
	}
	cmd.Flags().DurationVar(&idleTimeout, "idle-timeout", 0, "空闲自动退出时长 (systemd socket 唤醒推荐 60s，0 表示常驻)")
	return cmd
}

func newDoctorCmd(gf *globalFlags) *cobra.Command {
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "全面体检宿主机发行版、特权 Helper 通道与各模块软件依赖",
		RunE: func(cmd *cobra.Command, _ []string) error {
			paths := gf.resolvePaths()
			features, distro, err := bootstrap.InspectAll(paths.FeaturesFile)
			if err != nil {
				return err
			}

			helperAlive := false
			helperEUID := -1
			pingCtx, cancel := context.WithTimeout(cmd.Context(), 1200*time.Millisecond)
			defer cancel()
			if ping, err := helper.NewClient(paths.HelperSocket).Ping(pingCtx); err == nil && ping != nil {
				helperAlive = ping.Alive
				helperEUID = ping.EUID
			}

			if asJSON {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(map[string]any{
					"version":          config.Version,
					"distro":           distro,
					"paths":            paths,
					"helper_reachable": helperAlive,
					"helper_euid":      helperEUID,
					"features":         features,
				})
			}

			heading := cli.T("🌙 MingYue Doctor 环境体检")
			if !printMoon(cmd.OutOrStdout(), productName()) {
				heading += " (" + config.Version + ")"
			}
			fmt.Println(heading)
			fmt.Println("────────────────────────────────────────────────────────────")
			fmt.Printf(cli.T("系统环境    : %s (包管理器: %s, systemd: %v)\n"), distro.PrettyName, distro.PackageManager, distro.HasSystemd)
			fmt.Printf(cli.T("特权锁文件  : %s\n"), paths.FeaturesFile)
			if helperAlive {
				fmt.Printf(cli.T("Helper 通道 : ✔ 在线 (%s, EUID=%d)\n"), paths.HelperSocket, helperEUID)
			} else {
				fmt.Printf(cli.T("Helper 通道 : ○ 未连接 (%s)\n"), paths.HelperSocket)
			}
			fmt.Println()

			w := tabwriter.NewWriter(os.Stdout, 0, 4, 3, ' ', 0)
			fmt.Fprintln(w, cli.T("模块 ID\t名称\t特权门禁\t依赖就绪\t缺失命令"))
			for _, f := range features {
				gate := cli.T("🔒 未启用")
				if f.Enabled {
					gate = cli.T("✔ 已启用")
				}
				dep := cli.T("✔ 完整")
				missing := "-"
				if !f.DepsSatisfied {
					dep = cli.T("⚠ 缺失")
					missing = fmt.Sprintf("%v", f.MissingBins)
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", f.ID, cli.T(f.Title), gate, dep, missing)
			}
			return w.Flush()
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "以 JSON 格式输出体检报告")
	return cmd
}

func newFeatureCmd(gf *globalFlags) *cobra.Command {
	featureCmd := &cobra.Command{
		Use:   "feature",
		Short: "管理受控特权模块 (自动检测安装依赖、注入安全配置补丁、开关特权门禁)",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "列出所有可插拔特权模块及状态",
		RunE: func(_ *cobra.Command, _ []string) error {
			paths := gf.resolvePaths()
			features, _, err := bootstrap.InspectAll(paths.FeaturesFile)
			if err != nil {
				return err
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 4, 3, ' ', 0)
			fmt.Fprintln(w, cli.T("ID\t分类\t状态\t启用命令"))
			for _, f := range features {
				state := "未启用"
				if f.Enabled {
					state = "已启用"
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", f.ID, cli.T(f.Category), cli.T(state), f.EnableCommand)
			}
			return w.Flush()
		},
	}

	var assumeYes bool
	var allowSudo bool
	enableCmd := &cobra.Command{
		Use:   "enable <module>",
		Short: "一键安装缺失依赖、注入隔离配置补丁并解锁指定特权模块",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			paths := gf.resolvePaths()
			err := bootstrap.EnableFeature(cmd.Context(), args[0], bootstrap.EnableOptions{
				LockFilePath: paths.FeaturesFile,
				AssumeYes:    assumeYes,
				AllowSudo:    allowSudo,
				DevSimulate:  gf.devMode,
				In:           os.Stdin,
				Out:          os.Stdout,
			})
			status := "success"
			detail := ""
			if err != nil {
				status = "error"
				detail = err.Error()
			} else if args[0] == "terminal" && allowSudo {
				detail = "allow_sudo=true"
			}
			_ = audit.NewFileLogger(paths.AuditLogPath).Record(audit.Entry{
				Actor:   currentCLIActor(),
				Source:  "cli",
				Feature: args[0],
				Action:  "feature.enable",
				Status:  status,
				Detail:  detail,
			})
			return err
		},
	}
	enableCmd.Flags().BoolVarP(&assumeYes, "yes", "y", false, "自动确认安装缺失的系统依赖包")
	enableCmd.Flags().BoolVar(&allowSudo, "allow-sudo", false, "仅对 terminal 模块有效：显式放开 NoNewPrivileges 以允许在网页终端内手输密码执行 sudo")

	disableCmd := &cobra.Command{
		Use:   "disable <module>",
		Short: "立即锁定指定特权模块，关闭 Web 端对应特权通道",
		Args:  exactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			paths := gf.resolvePaths()
			err := bootstrap.DisableFeature(args[0], paths.FeaturesFile, gf.devMode, os.Stdout)
			status := "success"
			detail := ""
			if err != nil {
				status = "error"
				detail = err.Error()
			}
			_ = audit.NewFileLogger(paths.AuditLogPath).Record(audit.Entry{
				Actor:   currentCLIActor(),
				Source:  "cli",
				Feature: args[0],
				Action:  "feature.disable",
				Status:  status,
				Detail:  detail,
			})
			return err
		},
	}

	featureCmd.AddCommand(listCmd, enableCmd, disableCmd)
	return featureCmd
}

func newUserCmd(gf *globalFlags) *cobra.Command {
	userCmd := &cobra.Command{
		Use:   "user",
		Short: "管理员账户应急运维命令",
	}

	resetCmd := &cobra.Command{
		Use:   "reset-password <username> <new-password>",
		Short: "重置管理员登录密码并吊销所有历史会话",
		Args:  exactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			paths := gf.resolvePaths()
			st, err := store.Open(paths.DBPath)
			if err != nil {
				return err
			}
			defer st.Close()

			if err := st.ResetPasswordByUsername(cmd.Context(), args[0], args[1]); err != nil {
				return err
			}
			_ = audit.NewFileLogger(paths.AuditLogPath).Record(audit.Entry{
				Actor:  currentCLIActor(),
				Source: "cli",
				Action: "user.reset_password",
				Target: args[0],
				Status: "success",
			})
			fmt.Printf(cli.T("✔ 用户 %q 的密码已重置，所有旧会话已失效。\n"), args[0])
			return nil
		},
	}

	userCmd.AddCommand(resetCmd)
	return userCmd
}

func newOpenAPICmd(gf *globalFlags) *cobra.Command {
	var outPath string

	cmd := &cobra.Command{
		Use:   "openapi",
		Short: "导出 OpenAPI 3.1 JSON 规范文件 (供前端生成 100% 对齐的 TypeScript 类型)",
		RunE: func(_ *cobra.Command, _ []string) error {
			st, err := store.Open(":memory:")
			if err != nil {
				return err
			}
			defer st.Close()

			appSrv, err := api.NewServer(api.Dependencies{
				Paths: gf.resolvePaths(),
				Store: st,
			})
			if err != nil {
				return err
			}

			specBytes, err := json.MarshalIndent(appSrv.HumaAPI.OpenAPI(), "", "  ")
			if err != nil {
				return err
			}
			specBytes = append(specBytes, '\n')

			if outPath == "" || outPath == "-" {
				_, err = os.Stdout.Write(specBytes)
				return err
			}
			if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(outPath, specBytes, 0o644); err != nil {
				return err
			}
			fmt.Printf(cli.T("✔ OpenAPI 3.1 规范已导出至 %s (%d bytes)\n"), outPath, len(specBytes))
			return nil
		},
	}
	cmd.Flags().StringVarP(&outPath, "out", "o", "web/openapi.json", "输出文件路径 ('-' 输出到 stdout)")
	return cmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "打印版本与构建信息",
		Run: func(_ *cobra.Command, _ []string) {
			fmt.Printf("mingyue %s (commit: %s, built: %s)\n", config.Version, config.Commit, config.BuildTime)
		},
	}
}

func displayListenAddr(addr string) string {
	if len(addr) > 0 && addr[0] == ':' {
		return "127.0.0.1" + addr
	}
	return addr
}

func currentCLIActor() string {
	if su := os.Getenv("SUDO_USER"); su != "" {
		return "sudo:" + su
	}
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	if u := os.Getenv("USERNAME"); u != "" {
		return u
	}
	return "local-cli"
}
