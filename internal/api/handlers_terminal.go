package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/danielgtaylor/huma/v2"

	"github.com/KOPElan/mingyue/internal/audit"
	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/ratelimit"
	"github.com/KOPElan/mingyue/internal/service/terminal"
)

type TerminalStatusOutput struct {
	Body struct {
		Enabled           bool   `json:"enabled"`
		Supported         bool   `json:"supported"`
		AllowSudo         bool   `json:"allow_sudo"`
		OSUser            string `json:"os_user"`
		Shell             string `json:"shell"`
		HomeDir           string `json:"home_dir"`
		ActiveSessions    int    `json:"active_sessions"`
		MaxSessions       int    `json:"max_sessions"`
		IdleTimeoutSec    int    `json:"idle_timeout_sec"`
		EnableCommand     string `json:"enable_command"`
		EnableSudoCommand string `json:"enable_sudo_command"`
		DisableCommand    string `json:"disable_command"`
	}
}

type TerminalTicketOutput struct {
	Body struct {
		Ticket    string `json:"ticket"`
		ExpiresAt string `json:"expires_at"`
	}
}

type terminalControlMsg struct {
	Type   string `json:"type"`
	Cols   uint16 `json:"cols,omitempty"`
	Rows   uint16 `json:"rows,omitempty"`
	Reason string `json:"reason,omitempty"`
}

func (s *Server) registerTerminalRoutes() {
	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "getTerminalStatus",
		Method:      http.MethodGet,
		Path:        "/api/v1/terminal/status",
		Summary:     "获取网页终端启用状态、内核 NoNewPrivs 状态与活跃会话数",
		Tags:        []string{"Terminal"},
	}, func(ctx context.Context, _ *struct{}) (*TerminalStatusOutput, error) {
		if _, err := requireAuth(ctx); err != nil {
			return nil, err
		}
		osUser, shell, homeDir, supported := terminal.RuntimeInfo()
		out := &TerminalStatusOutput{}
		out.Body.Enabled = bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "terminal")
		out.Body.Supported = supported
		out.Body.AllowSudo = bootstrap.ProcessAllowsSudo()
		out.Body.OSUser = osUser
		out.Body.Shell = shell
		out.Body.HomeDir = homeDir
		out.Body.ActiveSessions = s.deps.TerminalManager.ActiveCount()
		out.Body.MaxSessions = s.deps.TerminalManager.MaxSessions()
		out.Body.IdleTimeoutSec = int(terminal.DefaultIdleTimeout.Seconds())
		out.Body.EnableCommand = "sudo mingyue feature enable terminal"
		out.Body.EnableSudoCommand = "sudo mingyue feature enable terminal --allow-sudo"
		out.Body.DisableCommand = "sudo mingyue feature disable terminal"
		return out, nil
	})

	huma.Register(s.HumaAPI, huma.Operation{
		OperationID: "createTerminalTicket",
		Method:      http.MethodPost,
		Path:        "/api/v1/terminal/tickets",
		Summary:     "签发 15 秒一次性终端 WebSocket 连接凭证 (防 CSWSH)",
		Tags:        []string{"Terminal"},
	}, func(ctx context.Context, _ *struct{}) (*TerminalTicketOutput, error) {
		u, err := requireAuth(ctx)
		if err != nil {
			return nil, err
		}
		if !bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "terminal") {
			return nil, huma.Error403Forbidden("网页终端默认锁定，请先在服务器终端执行: sudo mingyue feature enable terminal")
		}
		_, _, _, supported := terminal.RuntimeInfo()
		if !supported {
			return nil, huma.Error400BadRequest(terminal.ErrUnsupportedOS.Error())
		}

		tok, exp, err := s.deps.TerminalManager.IssueTicket(u.Username, "web")
		if err != nil {
			if errors.Is(err, terminal.ErrSessionLimitReached) {
				return nil, huma.Error429TooManyRequests(err.Error())
			}
			return nil, huma.Error500InternalServerError(err.Error())
		}
		out := &TerminalTicketOutput{}
		out.Body.Ticket = tok
		out.Body.ExpiresAt = exp.Format(time.RFC3339)
		return out, nil
	})
}

func (s *Server) handleTerminalWS(w http.ResponseWriter, r *http.Request) {
	u := userFromContext(r.Context())
	if u == nil {
		http.Error(w, `{"title":"Unauthorized","status":401,"detail":"请先登录"}`, http.StatusUnauthorized)
		return
	}

	// Defense-in-depth CSWSH checks before WebSocket upgrade.
	if sfs := r.Header.Get("Sec-Fetch-Site"); sfs == "cross-site" {
		http.Error(w, "cross-site websocket blocked", http.StatusForbidden)
		return
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		parsed, err := url.Parse(origin)
		if err != nil || !strings.EqualFold(parsed.Host, r.Host) {
			http.Error(w, "origin mismatch", http.StatusForbidden)
			return
		}
	}

	if !bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "terminal") {
		http.Error(w, "terminal feature is disabled", http.StatusForbidden)
		return
	}

	ticket := strings.TrimSpace(r.URL.Query().Get("ticket"))
	if _, err := s.deps.TerminalManager.ConsumeTicket(ticket, u.Username); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	cols := parseUint16Query(r.URL.Query().Get("cols"), 100)
	rows := parseUint16Query(r.URL.Query().Get("rows"), 30)
	remoteIP := ratelimit.ClientIP(r)

	sessInfo, releaseSlot, err := s.deps.TerminalManager.AcquireSession(u.Username, remoteIP)
	if err != nil {
		http.Error(w, err.Error(), http.StatusTooManyRequests)
		return
	}
	defer releaseSlot()

	ptyHandle, err := terminal.SpawnPTY(cols, rows)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer ptyHandle.Close()

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		CompressionMode: websocket.CompressionDisabled,
	})
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(64 * 1024)

	allowSudo := bootstrap.ProcessAllowsSudo()
	s.recordTerminalAudit(u.Username, "terminal.open", sessInfo.ID, "success",
		fmt.Sprintf("ip=%s shell=%s allow_sudo=%v", remoteIP, ptyHandle.Shell(), allowSudo))

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	var lastActivity atomic.Int64
	lastActivity.Store(time.Now().UnixNano())

	// Watchdog: enforce idle timeout and live feature lock revocation.
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if !bootstrap.IsFeatureEnabled(s.deps.Paths.FeaturesFile, "terminal") {
					_ = sendTerminalControl(ctx, conn, terminalControlMsg{
						Type:   "exit",
						Reason: "管理员已在终端禁用网页终端模块",
					})
					cancel()
					return
				}
				idle := time.Since(time.Unix(0, lastActivity.Load()))
				if idle >= terminal.DefaultIdleTimeout {
					_ = sendTerminalControl(ctx, conn, terminalControlMsg{
						Type:   "exit",
						Reason: "终端空闲超过 30 分钟已自动安全断开",
					})
					cancel()
					return
				}
			}
		}
	}()

	// Pump PTY stdout -> WebSocket binary frames.
	ptyDone := make(chan struct{})
	go func() {
		defer close(ptyDone)
		buf := make([]byte, 8192)
		for {
			n, rerr := ptyHandle.Read(buf)
			if n > 0 {
				lastActivity.Store(time.Now().UnixNano())
				writeCtx, wCancel := context.WithTimeout(ctx, 10*time.Second)
				werr := conn.Write(writeCtx, websocket.MessageBinary, buf[:n])
				wCancel()
				if werr != nil {
					cancel()
					return
				}
			}
			if rerr != nil {
				if !errors.Is(rerr, io.EOF) {
					// Normal on PTY close/shell exit.
				}
				_ = sendTerminalControl(ctx, conn, terminalControlMsg{
					Type:   "exit",
					Reason: "Shell 进程已退出",
				})
				cancel()
				return
			}
		}
	}()

	// Pump WebSocket frames -> PTY stdin / resize control.
	for {
		msgType, data, rerr := conn.Read(ctx)
		if rerr != nil {
			break
		}
		lastActivity.Store(time.Now().UnixNano())

		switch msgType {
		case websocket.MessageBinary:
			if len(data) > 0 {
				if _, werr := ptyHandle.Write(data); werr != nil {
					cancel()
				}
			}
		case websocket.MessageText:
			var ctrl terminalControlMsg
			if err := json.Unmarshal(data, &ctrl); err != nil {
				continue
			}
			switch ctrl.Type {
			case "resize":
				_ = ptyHandle.Resize(ctrl.Cols, ctrl.Rows)
			case "ping":
				_ = sendTerminalControl(ctx, conn, terminalControlMsg{Type: "pong"})
			}
		}
	}

	cancel()
	_ = ptyHandle.Close()
	<-ptyDone
	_ = conn.Close(websocket.StatusNormalClosure, "session closed")

	dur := time.Since(sessInfo.StartedAt).Round(time.Second)
	s.recordTerminalAudit(u.Username, "terminal.close", sessInfo.ID, "success",
		fmt.Sprintf("ip=%s duration=%s allow_sudo=%v", remoteIP, dur, allowSudo))
}

func sendTerminalControl(ctx context.Context, conn *websocket.Conn, msg terminalControlMsg) error {
	raw, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	wCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return conn.Write(wCtx, websocket.MessageText, raw)
}

func (s *Server) recordTerminalAudit(actor, action, target, status, detail string) {
	if s.deps.AuditLogger == nil {
		return
	}
	_ = s.deps.AuditLogger.Record(audit.Entry{
		Actor:   actor,
		Source:  "web",
		Feature: "terminal",
		Action:  action,
		Target:  target,
		Status:  status,
		Detail:  detail,
	})
}

func parseUint16Query(raw string, fallback uint16) uint16 {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v <= 0 || v > 500 {
		return fallback
	}
	return uint16(v)
}
