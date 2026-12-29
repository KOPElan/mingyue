package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/user"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/KOPElan/mingyue/internal/audit"
	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/helper"
	"github.com/KOPElan/mingyue/internal/platform"
	"github.com/KOPElan/mingyue/internal/service/cron"
	"github.com/KOPElan/mingyue/internal/store"
)

type OpsProcessesOutput struct {
	Body struct {
		OpsFeatureEnabled bool                   `json:"ops_feature_enabled"`
		HelperReachable   bool                   `json:"helper_reachable"`
		CurrentOSUser     string                 `json:"current_os_user"`
		Processes         []platform.ProcessInfo `json:"processes"`
	}
}

type OpsProcessSignalInput struct {
	PID  int `path:"pid"`
	Body struct {
		Signal string `json:"signal" default:"TERM" doc:"TERM 或 KILL"`
	}
}

type OpsServicesOutput struct {
	Body struct {
		Supported         bool                          `json:"supported"`
		OpsFeatureEnabled bool                          `json:"ops_feature_enabled"`
		HelperReachable   bool                          `json:"helper_reachable"`
		Services          []platform.SystemdServiceInfo `json:"services"`
	}
}

type OpsServiceActionInput struct {
	Unit string `path:"unit"`
	Body struct {
		Action string `json:"action" doc:"start | stop | restart | reload | enable | disable"`
	}
}

type OpsServiceLogsInput struct {
	Unit  string `path:"unit"`
	Lines int    `query:"lines" default:"120" minimum:"10" maximum:"500"`
}

type OpsServiceLogsOutput struct {
	Body struct {
		Unit    string `json:"unit"`
		Lines   int    `json:"lines"`
		Source  string `json:"source"` // helper | local
		Content string `json:"content"`
	}
}

type OpsNetworkOutput struct {
	Body struct {
		NetworkFeatureEnabled bool                            `json:"network_feature_enabled"`
		HelperReachable       bool                            `json:"helper_reachable"`
		Interfaces            []platform.NetworkInterfaceInfo `json:"interfaces"`
		Ports                 []platform.ListeningPortInfo    `json:"ports"`
		Rollback              helper.NetworkRollbackStatus    `json:"rollback"`
	}
}

type OpsNetworkIfaceActionInput struct {
	Name string `path:"name"`
	Body struct {
		Action string `json:"action" doc:"up | down | renew_dhcp"`
	}
}

type OpsNetworkActionOutput struct {
	Body helper.NetworkActionResult
}

type OpsNetworkRollbackInput struct {
	Body helper.NetworkRollbackConfirmParams
}

type OpsNetworkRollbackOutput struct {
	Body struct {
		OK       bool                         `json:"ok"`
		Rollback helper.NetworkRollbackStatus `json:"rollback"`
	}
}

type OpsCronListOutput struct {
	Body struct {
		CurrentOSUser string           `json:"current_os_user"`
		Tasks         []store.CronTask `json:"tasks"`
	}
}

type OpsCronTaskInput struct {
	Body store.CronTaskInput
}

type OpsCronTaskUpdateInput struct {
	ID   int64 `path:"id"`
	Body store.CronTaskInput
}

type OpsCronTaskIDInput struct {
	ID int64 `path:"id"`
}

type OpsCronTaskOutput struct {
	Body store.CronTask
}

type OpsCronRunOutput struct {
	Body store.CronRun
}

type OpsCronRunsInput struct {
	ID    int64 `path:"id"`
	Limit int   `query:"limit" default:"30" minimum:"1" maximum:"100"`
}

type OpsCronRunsOutput struct {
	Body struct {
		Runs []store.CronRun `json:"runs"`
	}
}

func (s *Server) registerOpsRoutes() {
	// ── 1. Processes ──────────────────────────────────────────────────────────
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listOpsProcesses",
		Method:      http.MethodGet,
		Path:        "/api/v1/ops/processes",
		Summary:     "获取宿主机进程快照（只读免特权，按 CPU/内存排序）",
		Tags:        []string{"Ops"},
	}, func(ctx context.Context, _ *struct{}) (*OpsProcessesOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		procs, err := platform.ListProcesses(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取进程列表失败: " + err.Error())
		}
		if procs == nil {
			procs = []platform.ProcessInfo{}
		}
		out := &OpsProcessesOutput{}
		out.Body.OpsFeatureEnabled = bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "ops")
		out.Body.HelperReachable = s.isHelperAlive(ctx)
		out.Body.CurrentOSUser = currentOSUsername()
		out.Body.Processes = procs
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "signalOpsProcess",
		Method:      http.MethodPost,
		Path:        "/api/v1/ops/processes/{pid}/signal",
		Summary:     "向进程发送 TERM / KILL 信号（当前用户进程免特权，跨用户进程需开启 ops 模块）",
		Tags:        []string{"Ops"},
	}, func(ctx context.Context, in *OpsProcessSignalInput) (*SimpleOKOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		sig, err := helper.ValidateProcessSignal(in.PID, in.Body.Signal)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}

		// Own user processes can be signaled directly without helper privilege.
		if platform.IsOwnProcess(ctx, in.PID) {
			start := time.Now()
			if err := platform.SignalOwnProcess(in.PID, sig); err != nil {
				return nil, huma.Error400BadRequest("向本用户进程发送信号失败: " + err.Error())
			}
			s.recordWebAudit(u.Username, "ops", fmt.Sprintf("process.signal.%s", strings.ToLower(sig)), "success", fmt.Sprintf("pid=%d (local)", in.PID), start)
			out := &SimpleOKOutput{}
			out.Body.OK = true
			return out, nil
		}

		// Cross-user processes require the privileged helper & `ops` feature gate.
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		var res map[string]any
		if err := s.deps.HelperClient.Call(ctx, u.Username, "ops.process.signal", helper.ProcessSignalParams{
			PID:    in.PID,
			Signal: sig,
		}, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	// ── 2. Systemd Services & Logs ────────────────────────────────────────────
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listOpsServices",
		Method:      http.MethodGet,
		Path:        "/api/v1/ops/services",
		Summary:     "列出宿主机 Systemd 服务单元（只读免特权，操作需开启 ops 模块）",
		Tags:        []string{"Ops"},
	}, func(ctx context.Context, _ *struct{}) (*OpsServicesOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		services, supported, err := platform.ListSystemdServices(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取 Systemd 服务列表失败: " + err.Error())
		}
		if services == nil {
			services = []platform.SystemdServiceInfo{}
		}
		out := &OpsServicesOutput{}
		out.Body.Supported = supported
		out.Body.OpsFeatureEnabled = bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "ops")
		out.Body.HelperReachable = s.isHelperAlive(ctx)
		out.Body.Services = services
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "actionOpsService",
		Method:      http.MethodPost,
		Path:        "/api/v1/ops/services/{unit}/action",
		Summary:     "对指定 Systemd 服务执行 start/stop/restart/reload/enable/disable",
		Tags:        []string{"Ops"},
	}, func(ctx context.Context, in *OpsServiceActionInput) (*SimpleOKOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		unit, act, err := helper.ValidateServiceAction(in.Unit, in.Body.Action)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		var res map[string]any
		if err := s.deps.HelperClient.Call(ctx, u.Username, "service.action", helper.ServiceActionParams{
			Unit:   unit,
			Action: act,
		}, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getOpsServiceLogs",
		Method:      http.MethodGet,
		Path:        "/api/v1/ops/services/{unit}/logs",
		Summary:     "获取指定 Systemd 服务的 journalctl 最近日志",
		Tags:        []string{"Ops"},
	}, func(ctx context.Context, in *OpsServiceLogsInput) (*OpsServiceLogsOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		unit, err := helper.ValidateSystemdUnit(in.Unit)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		lines := in.Lines
		if lines <= 0 {
			lines = 120
		}

		// Prefer privileged helper when `ops` module is enabled so root-only journals are visible.
		if bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "ops") && s.deps.HelperClient != nil {
			var res helper.ServiceLogsResult
			if err := s.deps.HelperClient.Call(ctx, u.Username, "service.logs", helper.ServiceLogsParams{
				Unit:  unit,
				Lines: lines,
			}, &res); err == nil {
				out := &OpsServiceLogsOutput{}
				out.Body.Unit = res.Unit
				out.Body.Lines = res.Lines
				out.Body.Source = "helper"
				out.Body.Content = res.Content
				return out, nil
			}
		}

		content, err := platform.ReadServiceLogsLocal(ctx, unit, lines)
		if err != nil && content == "" {
			return nil, huma.Error400BadRequest(err.Error())
		}
		out := &OpsServiceLogsOutput{}
		out.Body.Unit = unit
		out.Body.Lines = lines
		out.Body.Source = "local"
		out.Body.Content = content
		return out, nil
	})

	// ── 3. Network Interfaces, Ports & 60s Anti-Lockout Rollback ──────────────
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getOpsNetwork",
		Method:      http.MethodGet,
		Path:        "/api/v1/ops/network",
		Summary:     "获取网卡列表、实时流量计数与监听端口（只读免特权，网卡变更需开启 network 模块）",
		Tags:        []string{"Ops"},
	}, func(ctx context.Context, _ *struct{}) (*OpsNetworkOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		ifaces, ports, err := platform.GetNetworkOverview(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取网络状态失败: " + err.Error())
		}
		netEnabled := bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "network")
		helperAlive := s.isHelperAlive(ctx)

		var rollback helper.NetworkRollbackStatus
		if netEnabled && helperAlive && s.deps.HelperClient != nil {
			_ = s.deps.HelperClient.Call(ctx, u.Username, "network.rollback.status", nil, &rollback)
		}

		out := &OpsNetworkOutput{}
		out.Body.NetworkFeatureEnabled = netEnabled
		out.Body.HelperReachable = helperAlive
		out.Body.Interfaces = ifaces
		out.Body.Ports = ports
		out.Body.Rollback = rollback
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "actionOpsNetworkInterface",
		Method:      http.MethodPost,
		Path:        "/api/v1/ops/network/interfaces/{name}/action",
		Summary:     "启用/关闭网卡或刷新 DHCP（关闭网卡自动开启 60 秒防失联回滚倒计时）",
		Tags:        []string{"Ops"},
	}, func(ctx context.Context, in *OpsNetworkIfaceActionInput) (*OpsNetworkActionOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if _, _, err := helper.ValidateNetworkInterface(in.Name, in.Body.Action); err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		var res helper.NetworkActionResult
		if err := s.deps.HelperClient.Call(ctx, u.Username, "network.iface.action", helper.NetworkIfaceActionParams{
			Interface: in.Name,
			Action:    in.Body.Action,
		}, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		return &OpsNetworkActionOutput{Body: res}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "confirmOpsNetworkRollback",
		Method:      http.MethodPost,
		Path:        "/api/v1/ops/network/rollback/confirm",
		Summary:     "确认当前网络变更保持生效并取消 60 秒自动回滚保护",
		Tags:        []string{"Ops"},
	}, func(ctx context.Context, in *OpsNetworkRollbackInput) (*OpsNetworkRollbackOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		var res struct {
			OK       bool                         `json:"ok"`
			Rollback helper.NetworkRollbackStatus `json:"rollback"`
		}
		if err := s.deps.HelperClient.Call(ctx, u.Username, "network.rollback.confirm", in.Body, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		out := &OpsNetworkRollbackOutput{}
		out.Body.OK = res.OK
		out.Body.Rollback = res.Rollback
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "revertOpsNetworkRollback",
		Method:      http.MethodPost,
		Path:        "/api/v1/ops/network/rollback/revert",
		Summary:     "立即回滚恢复被关闭的网络接口",
		Tags:        []string{"Ops"},
	}, func(ctx context.Context, in *OpsNetworkRollbackInput) (*OpsNetworkRollbackOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if s.deps.HelperClient == nil {
			return nil, huma.Error503ServiceUnavailable("特权 Helper 不可用")
		}
		var res struct {
			OK       bool                         `json:"ok"`
			Rollback helper.NetworkRollbackStatus `json:"rollback"`
		}
		if err := s.deps.HelperClient.Call(ctx, u.Username, "network.rollback.revert", in.Body, &res); err != nil {
			return nil, mapHelperErr(err)
		}
		out := &OpsNetworkRollbackOutput{}
		out.Body.OK = res.OK
		out.Body.Rollback = res.Rollback
		return out, nil
	})

	// ── 4. Built-in Zero-Privilege Cron Scheduler ─────────────────────────────
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listOpsCronTasks",
		Method:      http.MethodGet,
		Path:        "/api/v1/ops/cron",
		Summary:     "列出内置计划任务与下次计划执行时间（零特权）",
		Tags:        []string{"Ops"},
	}, func(ctx context.Context, _ *struct{}) (*OpsCronListOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		tasks, err := s.deps.Store.ListCronTasks(ctx)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取计划任务失败: " + err.Error())
		}
		now := time.Now()
		for i := range tasks {
			tasks[i].NextRunAt = computeNextCronRun(tasks[i], now)
		}
		out := &OpsCronListOutput{}
		out.Body.CurrentOSUser = currentOSUsername()
		out.Body.Tasks = tasks
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "createOpsCronTask",
		Method:      http.MethodPost,
		Path:        "/api/v1/ops/cron",
		Summary:     "创建内置计划任务（支持 Shell 脚本与 HTTP Webhook）",
		Tags:        []string{"Ops"},
	}, func(ctx context.Context, in *OpsCronTaskInput) (*OpsCronTaskOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if _, err := cron.ParseSchedule(in.Body.Schedule); err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		start := time.Now()
		task, err := s.deps.Store.CreateCronTask(ctx, in.Body)
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		task.NextRunAt = computeNextCronRun(*task, time.Now())
		s.recordWebAudit(u.Username, "cron", "cron.create", "success", fmt.Sprintf("task=%s (%s)", task.Name, task.Schedule), start)
		return &OpsCronTaskOutput{Body: *task}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "updateOpsCronTask",
		Method:      http.MethodPut,
		Path:        "/api/v1/ops/cron/{id}",
		Summary:     "更新内置计划任务配置或启停开关",
		Tags:        []string{"Ops"},
	}, func(ctx context.Context, in *OpsCronTaskUpdateInput) (*OpsCronTaskOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if _, err := cron.ParseSchedule(in.Body.Schedule); err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		start := time.Now()
		task, err := s.deps.Store.UpdateCronTask(ctx, in.ID, in.Body)
		if errors.Is(err, store.ErrSystemTask) {
			return nil, huma.Error403Forbidden(err.Error())
		}
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("计划任务不存在")
		}
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		task.NextRunAt = computeNextCronRun(*task, time.Now())
		s.recordWebAudit(u.Username, "cron", "cron.update", "success", fmt.Sprintf("id=%d name=%s enabled=%v", task.ID, task.Name, task.Enabled), start)
		return &OpsCronTaskOutput{Body: *task}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "deleteOpsCronTask",
		Method:      http.MethodDelete,
		Path:        "/api/v1/ops/cron/{id}",
		Summary:     "删除内置计划任务及其执行历史",
		Tags:        []string{"Ops"},
	}, func(ctx context.Context, in *OpsCronTaskIDInput) (*SimpleOKOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		start := time.Now()
		if err := s.deps.Store.DeleteCronTask(ctx, in.ID); err != nil {
			if errors.Is(err, store.ErrSystemTask) {
				return nil, huma.Error403Forbidden(err.Error())
			}
			if errors.Is(err, store.ErrNotFound) {
				return nil, huma.Error404NotFound("计划任务不存在")
			}
			return nil, huma.Error500InternalServerError(err.Error())
		}
		s.recordWebAudit(u.Username, "cron", "cron.delete", "success", fmt.Sprintf("id=%d", in.ID), start)
		out := &SimpleOKOutput{}
		out.Body.OK = true
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "runOpsCronTaskNow",
		Method:      http.MethodPost,
		Path:        "/api/v1/ops/cron/{id}/run",
		Summary:     "立即触发执行一次指定计划任务并返回输出记录",
		Tags:        []string{"Ops"},
	}, func(ctx context.Context, in *OpsCronTaskIDInput) (*OpsCronRunOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		start := time.Now()
		run, err := s.deps.CronScheduler.RunNow(ctx, in.ID)
		if errors.Is(err, store.ErrSystemTask) {
			return nil, huma.Error403Forbidden(err.Error())
		}
		if errors.Is(err, store.ErrNotFound) {
			return nil, huma.Error404NotFound("计划任务不存在")
		}
		if err != nil {
			return nil, huma.Error400BadRequest(err.Error())
		}
		s.recordWebAudit(u.Username, "cron", "cron.run_now", run.Status, fmt.Sprintf("task_id=%d exit=%d", in.ID, run.ExitCode), start)
		return &OpsCronRunOutput{Body: *run}, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "listOpsCronTaskRuns",
		Method:      http.MethodGet,
		Path:        "/api/v1/ops/cron/{id}/runs",
		Summary:     "获取指定计划任务的最近执行历史与输出日志",
		Tags:        []string{"Ops"},
	}, func(ctx context.Context, in *OpsCronRunsInput) (*OpsCronRunsOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		runs, err := s.deps.Store.ListCronRuns(ctx, in.ID, in.Limit)
		if err != nil {
			return nil, huma.Error500InternalServerError("读取执行历史失败: " + err.Error())
		}
		out := &OpsCronRunsOutput{}
		out.Body.Runs = runs
		return out, nil
	})
}

func computeNextCronRun(t store.CronTask, now time.Time) string {
	if !t.Enabled {
		return ""
	}
	sched, err := cron.ParseSchedule(t.Schedule)
	if err != nil {
		return ""
	}
	next := sched.NextRun(now)
	if next.IsZero() {
		return ""
	}
	return next.UTC().Format(time.RFC3339)
}

func currentOSUsername() string {
	if u, err := user.Current(); err == nil && u != nil {
		return u.Username
	}
	return ""
}

func (s *Server) recordWebAudit(actor, feature, action, status, detail string, start time.Time) {
	if s.deps.AuditLogger == nil {
		return
	}
	_ = s.deps.AuditLogger.Record(audit.Entry{
		Timestamp:  time.Now().UTC(),
		Actor:      actor,
		Source:     "web-api",
		Feature:    feature,
		Action:     action,
		Status:     status,
		Detail:     detail,
		DurationMs: time.Since(start).Milliseconds(),
	})
}
