package helper

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/KOPElan/mingyue/internal/bootstrap"
)

var (
	safeSystemdUnitRe = regexp.MustCompile(`^[a-zA-Z0-9@_.-]{1,120}\.service$`)
	safeIfaceNameRe   = regexp.MustCompile(`^[a-zA-Z0-9._:-]{1,32}$`)
)

// ProcessSignalParams defines the payload for ops.process.signal.
type ProcessSignalParams struct {
	PID    int    `json:"pid"`
	Signal string `json:"signal"` // TERM | KILL
}

// ServiceActionParams defines the payload for service.action.
type ServiceActionParams struct {
	Unit   string `json:"unit"`
	Action string `json:"action"` // start | stop | restart | reload | enable | disable
}

// ServiceLogsParams defines the payload for service.logs.
type ServiceLogsParams struct {
	Unit  string `json:"unit"`
	Lines int    `json:"lines,omitempty"`
}

// ServiceLogsResult is returned by service.logs.
type ServiceLogsResult struct {
	Unit    string `json:"unit"`
	Lines   int    `json:"lines"`
	Content string `json:"content"`
}

// NetworkIfaceActionParams defines the payload for network.iface.action.
type NetworkIfaceActionParams struct {
	Interface string `json:"interface"`
	Action    string `json:"action"` // up | down | renew_dhcp
}

// NetworkRollbackStatus reports any active 60-second anti-lockout rollback guard.
type NetworkRollbackStatus struct {
	Active       bool   `json:"active"`
	Token        string `json:"token,omitempty"`
	Interface    string `json:"interface,omitempty"`
	RevertAction string `json:"revert_action,omitempty"`
	StartedAt    string `json:"started_at,omitempty"`
	ExpiresAt    string `json:"expires_at,omitempty"`
	RemainingSec int    `json:"remaining_sec"`
}

// NetworkRollbackConfirmParams confirms or reverts a pending network rollback.
type NetworkRollbackConfirmParams struct {
	Token string `json:"token,omitempty"`
}

// NetworkActionResult is returned by network.iface.action.
type NetworkActionResult struct {
	OK       bool                  `json:"ok"`
	Message  string                `json:"message"`
	Rollback NetworkRollbackStatus `json:"rollback"`
}

type execRunner func(ctx context.Context, name string, args ...string) ([]byte, error)

func defaultExecRunner(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).CombinedOutput()
}

type pendingNetworkRollback struct {
	token        string
	iface        string
	revertAction string
	startedAt    time.Time
	expiresAt    time.Time
	timer        *time.Timer
}

type networkRollbackManager struct {
	mu      sync.Mutex
	ttl     time.Duration
	runCmd  execRunner
	pending *pendingNetworkRollback
}

func newNetworkRollbackManager(ttl time.Duration, runCmd execRunner) *networkRollbackManager {
	if ttl <= 0 {
		ttl = 60 * time.Second
	}
	if runCmd == nil {
		runCmd = defaultExecRunner
	}
	return &networkRollbackManager{
		ttl:    ttl,
		runCmd: runCmd,
	}
}

func (m *networkRollbackManager) HasActive() bool {
	if m == nil {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.pending != nil
}

func (m *networkRollbackManager) Status() NetworkRollbackStatus {
	if m == nil {
		return NetworkRollbackStatus{}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.statusLocked()
}

func (m *networkRollbackManager) statusLocked() NetworkRollbackStatus {
	if m.pending == nil {
		return NetworkRollbackStatus{Active: false, RemainingSec: 0}
	}
	rem := int(math.Ceil(time.Until(m.pending.expiresAt).Seconds()))
	if rem < 0 {
		rem = 0
	}
	return NetworkRollbackStatus{
		Active:       true,
		Token:        m.pending.token,
		Interface:    m.pending.iface,
		RevertAction: m.pending.revertAction,
		StartedAt:    m.pending.startedAt.UTC().Format(time.RFC3339),
		ExpiresAt:    m.pending.expiresAt.UTC().Format(time.RFC3339),
		RemainingSec: rem,
	}
}

func (m *networkRollbackManager) ArmLinkUp(iface string) (NetworkRollbackStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.pending != nil {
		return NetworkRollbackStatus{}, fmt.Errorf("网卡 %s 已有待确认的防失联保护倒计时，请先确认或立即回滚", m.pending.iface)
	}
	token := randomHexToken(12)
	now := time.Now().UTC()
	exp := now.Add(m.ttl)
	p := &pendingNetworkRollback{
		token:        token,
		iface:        iface,
		revertAction: "up",
		startedAt:    now,
		expiresAt:    exp,
	}
	p.timer = time.AfterFunc(m.ttl, func() {
		m.autoRevert(token)
	})
	m.pending = p
	return m.statusLocked(), nil
}

func (m *networkRollbackManager) autoRevert(token string) {
	m.mu.Lock()
	if m.pending == nil || m.pending.token != token {
		m.mu.Unlock()
		return
	}
	iface := m.pending.iface
	action := m.pending.revertAction
	m.pending = nil
	m.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, _ = m.runCmd(ctx, "ip", "link", "set", "dev", iface, action)
}

func (m *networkRollbackManager) Confirm(token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.pending == nil {
		return nil
	}
	if token != "" && m.pending.token != token {
		return errors.New("确认令牌不匹配或已过期")
	}
	if m.pending.timer != nil {
		m.pending.timer.Stop()
	}
	m.pending = nil
	return nil
}

func (m *networkRollbackManager) RevertNow(ctx context.Context, token string) (string, error) {
	m.mu.Lock()
	if m.pending == nil {
		m.mu.Unlock()
		return "", errors.New("当前没有进行中的网络防失联回滚任务")
	}
	if token != "" && m.pending.token != token {
		m.mu.Unlock()
		return "", errors.New("回滚令牌不匹配或已过期")
	}
	iface := m.pending.iface
	action := m.pending.revertAction
	if m.pending.timer != nil {
		m.pending.timer.Stop()
	}
	m.pending = nil
	m.mu.Unlock()

	if out, err := m.runCmd(ctx, "ip", "link", "set", "dev", iface, action); err != nil {
		return iface, fmt.Errorf("回滚恢复网卡 %s 失败: %v (%s)", iface, err, strings.TrimSpace(string(out)))
	}
	return iface, nil
}

func randomHexToken(nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

func (s *Server) registerOpsMethods() {
	// Service & process control feature probe + RPCs (`service` feature lock).
	s.methods["service.probe"] = methodSpec{
		RequiredFeature: "service",
		Handler: func(_ context.Context, _ json.RawMessage) (any, error) {
			return map[string]any{
				"systemctl":  bootstrap.CommandExists("systemctl"),
				"journalctl": bootstrap.CommandExists("journalctl"),
			}, nil
		},
	}
	s.methods["service.action"] = methodSpec{
		RequiredFeature: "service",
		Handler:         handleServiceAction,
	}
	s.methods["service.logs"] = methodSpec{
		RequiredFeature: "service",
		Handler:         handleServiceLogs,
	}
	s.methods["ops.process.signal"] = methodSpec{
		RequiredFeature: "service",
		Handler:         handleOpsProcessSignal,
	}

	// Network interface control & 60s anti-lockout rollback (`network` feature lock).
	s.methods["network.iface.action"] = methodSpec{
		RequiredFeature: "network",
		Handler:         s.handleNetworkIfaceAction,
	}
	s.methods["network.rollback.status"] = methodSpec{
		RequiredFeature: "network",
		Handler: func(_ context.Context, _ json.RawMessage) (any, error) {
			return s.netRollback.Status(), nil
		},
	}
	s.methods["network.rollback.confirm"] = methodSpec{
		RequiredFeature: "network",
		Handler: func(_ context.Context, raw json.RawMessage) (any, error) {
			var p NetworkRollbackConfirmParams
			if len(raw) > 0 {
				_ = json.Unmarshal(raw, &p)
			}
			if err := s.netRollback.Confirm(strings.TrimSpace(p.Token)); err != nil {
				return nil, err
			}
			return map[string]any{"ok": true, "rollback": s.netRollback.Status()}, nil
		},
	}
	s.methods["network.rollback.revert"] = methodSpec{
		RequiredFeature: "network",
		Handler: func(ctx context.Context, raw json.RawMessage) (any, error) {
			var p NetworkRollbackConfirmParams
			if len(raw) > 0 {
				_ = json.Unmarshal(raw, &p)
			}
			iface, err := s.netRollback.RevertNow(ctx, strings.TrimSpace(p.Token))
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"ok":        true,
				"interface": iface,
				"rollback":  s.netRollback.Status(),
			}, nil
		},
	}
}

// ValidateSystemdUnit ensures unit is a safe *.service name without path traversal or shell chars.
func ValidateSystemdUnit(unit string) (string, error) {
	u := strings.TrimSpace(unit)
	if u == "" {
		return "", errors.New("服务单元名称不能为空")
	}
	lower := strings.ToLower(u)
	if strings.HasSuffix(lower, ".socket") || strings.HasSuffix(lower, ".target") || strings.HasSuffix(lower, ".timer") || strings.HasSuffix(lower, ".mount") {
		return "", fmt.Errorf("仅支持操作 .service 服务单元，收到: %q", unit)
	}
	if !strings.HasSuffix(u, ".service") {
		u += ".service"
	}
	if strings.Contains(u, "..") || !safeSystemdUnitRe.MatchString(u) {
		return "", fmt.Errorf("非法的 Systemd 服务名称: %q", unit)
	}
	return u, nil
}

// ValidateServiceAction validates both the unit name and action against safety guards.
func ValidateServiceAction(unit, action string) (string, string, error) {
	u, err := ValidateSystemdUnit(unit)
	if err != nil {
		return "", "", err
	}
	act := strings.ToLower(strings.TrimSpace(action))
	switch act {
	case "start", "stop", "restart", "reload", "enable", "disable":
	default:
		return "", "", fmt.Errorf("不支持的服务操作: %q", action)
	}

	// Prevent self-lockout by blocking stop/disable on MingYue core units.
	protected := map[string]bool{
		"mingyue.service":        true,
		"mingyue-helper.service": true,
		"mingyue-helper.socket":  true,
	}
	if protected[strings.ToLower(u)] && (act == "stop" || act == "disable") {
		return "", "", fmt.Errorf("为防止管理通道失联，禁止通过 Web 界面停止或禁用核心服务 %s", u)
	}
	return u, act, nil
}

func handleServiceAction(ctx context.Context, raw json.RawMessage) (any, error) {
	var p ServiceActionParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("服务操作参数格式无效")
	}
	unit, act, err := ValidateServiceAction(p.Unit, p.Action)
	if err != nil {
		return nil, err
	}
	if !bootstrap.CommandExists("systemctl") {
		return nil, errors.New("宿主机未找到 systemctl 命令")
	}

	cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, "systemctl", act, unit).CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("执行 systemctl %s %s 失败: %s", act, unit, msg)
	}
	return map[string]any{
		"ok":     true,
		"unit":   unit,
		"action": act,
	}, nil
}

func handleServiceLogs(ctx context.Context, raw json.RawMessage) (any, error) {
	var p ServiceLogsParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("日志查询参数格式无效")
	}
	unit, err := ValidateSystemdUnit(p.Unit)
	if err != nil {
		return nil, err
	}
	lines := p.Lines
	if lines <= 0 {
		lines = 120
	}
	if lines > 500 {
		lines = 500
	}
	if !bootstrap.CommandExists("journalctl") {
		return nil, errors.New("宿主机未找到 journalctl 命令")
	}

	cctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, "journalctl", "-u", unit, "-n", fmt.Sprintf("%d", lines), "--no-pager", "-o", "short-iso").CombinedOutput()
	if err != nil && len(out) == 0 {
		return nil, fmt.Errorf("读取服务日志失败: %w", err)
	}
	return ServiceLogsResult{
		Unit:    unit,
		Lines:   lines,
		Content: string(out),
	}, nil
}

// ValidateProcessSignal enforces PID > 1 and allowed signal names.
func ValidateProcessSignal(pid int, sig string) (string, error) {
	if pid <= 1 {
		return "", errors.New("禁止对 PID <= 1 的系统核心初始化进程发送信号")
	}
	if pid == os.Getpid() {
		return "", errors.New("禁止向特权 Helper 自身进程发送终止信号")
	}
	s := strings.ToUpper(strings.TrimSpace(sig))
	s = strings.TrimPrefix(s, "SIG")
	if s == "" {
		s = "TERM"
	}
	if s != "TERM" && s != "KILL" {
		return "", fmt.Errorf("仅允许发送 TERM 或 KILL 信号，收到: %q", sig)
	}
	return s, nil
}

func handleOpsProcessSignal(_ context.Context, raw json.RawMessage) (any, error) {
	var p ProcessSignalParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("进程信号参数格式无效")
	}
	sig, err := ValidateProcessSignal(p.PID, p.Signal)
	if err != nil {
		return nil, err
	}
	if err := sendOSSignal(p.PID, sig); err != nil {
		return nil, err
	}
	return map[string]any{
		"ok":     true,
		"pid":    p.PID,
		"signal": sig,
	}, nil
}

// ValidateNetworkInterface validates Linux interface names and forbids disabling loopback.
func ValidateNetworkInterface(iface, action string) (string, string, error) {
	name := strings.TrimSpace(iface)
	if name == "" || !safeIfaceNameRe.MatchString(name) {
		return "", "", fmt.Errorf("非法的网络接口名称: %q", iface)
	}
	act := strings.ToLower(strings.TrimSpace(action))
	switch act {
	case "up", "down", "renew_dhcp":
	default:
		return "", "", fmt.Errorf("不支持的网卡操作: %q", action)
	}
	if name == "lo" && (act == "down" || act == "renew_dhcp") {
		return "", "", errors.New("禁止关闭或重置本地环回接口 lo")
	}
	return name, act, nil
}

func (s *Server) handleNetworkIfaceAction(ctx context.Context, raw json.RawMessage) (any, error) {
	var p NetworkIfaceActionParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("网卡操作参数格式无效")
	}
	iface, act, err := ValidateNetworkInterface(p.Interface, p.Action)
	if err != nil {
		return nil, err
	}

	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	switch act {
	case "up":
		if !bootstrap.CommandExists("ip") {
			return nil, errors.New("宿主机未找到 ip 命令")
		}
		out, err := s.netRollback.runCmd(cctx, "ip", "link", "set", "dev", iface, "up")
		if err != nil {
			return nil, fmt.Errorf("启用网卡 %s 失败: %v (%s)", iface, err, strings.TrimSpace(string(out)))
		}
		// If this interface had a pending rollback, clear it now that link is back up.
		st := s.netRollback.Status()
		if st.Active && st.Interface == iface {
			_ = s.netRollback.Confirm(st.Token)
		}
		return NetworkActionResult{
			OK:       true,
			Message:  fmt.Sprintf("已启用网络接口 %s", iface),
			Rollback: s.netRollback.Status(),
		}, nil

	case "down":
		if !bootstrap.CommandExists("ip") {
			return nil, errors.New("宿主机未找到 ip 命令")
		}
		// Arm the 60s anti-lockout auto-rollback BEFORE dropping the link!
		rollbackSt, err := s.netRollback.ArmLinkUp(iface)
		if err != nil {
			return nil, err
		}
		out, err := s.netRollback.runCmd(cctx, "ip", "link", "set", "dev", iface, "down")
		if err != nil {
			_ = s.netRollback.Confirm(rollbackSt.Token)
			return nil, fmt.Errorf("关闭网卡 %s 失败: %v (%s)", iface, err, strings.TrimSpace(string(out)))
		}
		return NetworkActionResult{
			OK:       true,
			Message:  fmt.Sprintf("已关闭网络接口 %s，60 秒防失联自动回滚保护已启动", iface),
			Rollback: rollbackSt,
		}, nil

	case "renew_dhcp":
		var out []byte
		switch {
		case bootstrap.CommandExists("networkctl"):
			out, err = s.netRollback.runCmd(cctx, "networkctl", "renew", iface)
		case bootstrap.CommandExists("nmcli"):
			out, err = s.netRollback.runCmd(cctx, "nmcli", "device", "reapply", iface)
		case bootstrap.CommandExists("dhclient"):
			out, err = s.netRollback.runCmd(cctx, "dhclient", "-v", iface)
		default:
			return nil, errors.New("宿主机未检测到 networkctl / nmcli / dhclient，无法刷新 DHCP 租约")
		}
		if err != nil {
			return nil, fmt.Errorf("刷新网卡 %s DHCP 租约失败: %v (%s)", iface, err, strings.TrimSpace(string(out)))
		}
		return NetworkActionResult{
			OK:       true,
			Message:  fmt.Sprintf("已触发网络接口 %s 的 DHCP 租约刷新", iface),
			Rollback: s.netRollback.Status(),
		}, nil
	}

	return nil, errors.New("未处理的操作")
}
