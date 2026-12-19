package helper

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/KOPElan/mingyue/internal/audit"
	"github.com/KOPElan/mingyue/internal/bootstrap"
	"github.com/KOPElan/mingyue/internal/config"
)

// HandlerFunc executes a whitelisted privileged action.
type HandlerFunc func(ctx context.Context, params json.RawMessage) (any, error)

type methodSpec struct {
	RequiredFeature string
	Handler         HandlerFunc
}

// Server is the privileged root helper listening strictly on a local UNIX Domain Socket.
// It NEVER exposes arbitrary shell command execution; every RPC method is whitelisted
// and gated by the root-owned /etc/mingyue/features.json lock file.
type Server struct {
	socketPath   string
	lockFilePath string
	idleTimeout  time.Duration
	auditLogger  audit.Logger
	methods      map[string]methodSpec
	activeConns  atomic.Int32
	lastActivity atomic.Int64
	netRollback  *networkRollbackManager
}

// NewServer constructs a Privileged Helper server with its strict method whitelist.
func NewServer(socketPath, lockFilePath string, auditLogger audit.Logger, idleTimeout time.Duration) *Server {
	s := &Server{
		socketPath:   socketPath,
		lockFilePath: lockFilePath,
		idleTimeout:  idleTimeout,
		auditLogger:  auditLogger,
		methods:      make(map[string]methodSpec),
		netRollback:  newNetworkRollbackManager(60*time.Second, nil),
	}
	s.lastActivity.Store(time.Now().UnixNano())
	s.registerWhitelist()
	return s
}

func (s *Server) registerWhitelist() {
	// Liveness check requires no feature unlock.
	s.methods["helper.ping"] = methodSpec{
		RequiredFeature: "",
		Handler: func(_ context.Context, _ json.RawMessage) (any, error) {
			euid := -1
			if runtime.GOOS != "windows" {
				euid = os.Geteuid()
			}
			return PingResult{
				Alive:   true,
				Version: config.Version,
				EUID:    euid,
				PID:     os.Getpid(),
			}, nil
		},
	}

	// Whitelisted Docker, Disk, Samba/NFS, and Host Ops management (gated by respective feature locks).
	s.registerDockerMethods()
	s.registerDiskMethods()
	s.registerShareMethods()
	s.registerOpsMethods()
	s.methods["docker.probe"] = methodSpec{
		RequiredFeature: "docker",
		Handler: func(ctx context.Context, _ json.RawMessage) (any, error) {
			if !bootstrap.CommandExists("docker") {
				return map[string]any{"installed": false, "running": false}, nil
			}
			// Bound the probe: a hung/slow docker daemon must not stall the RPC past the client timeout.
			pctx, pcancel := context.WithTimeout(ctx, 3*time.Second)
			defer pcancel()
			out, err := exec.CommandContext(pctx, "docker", "info", "--format", "{{.ServerVersion}}").Output()
			if err != nil {
				return map[string]any{"installed": true, "running": false}, nil
			}
			return map[string]any{
				"installed":      true,
				"running":        true,
				"server_version": string(bytesTrimSpace(out)),
			}, nil
		},
	}

	// Whitelisted Disk block devices probe (gated by `disk` feature lock).
	s.methods["disk.probe"] = methodSpec{
		RequiredFeature: "disk",
		Handler: func(_ context.Context, _ json.RawMessage) (any, error) {
			return map[string]any{
				"smartctl": bootstrap.CommandExists("smartctl"),
				"hdparm":   bootstrap.CommandExists("hdparm"),
			}, nil
		},
	}

	// Whitelisted Samba probe (gated by `samba` feature lock).
	s.methods["samba.probe"] = methodSpec{
		RequiredFeature: "samba",
		Handler: func(_ context.Context, _ json.RawMessage) (any, error) {
			return map[string]any{
				"smbd":     bootstrap.CommandExists("smbd"),
				"testparm": bootstrap.CommandExists("testparm"),
			}, nil
		},
	}

	// Whitelisted NFS probe (gated by `nfs` feature lock).
	s.methods["nfs.probe"] = methodSpec{
		RequiredFeature: "nfs",
		Handler: func(_ context.Context, _ json.RawMessage) (any, error) {
			return map[string]any{
				"exportfs": bootstrap.CommandExists("exportfs"),
			}, nil
		},
	}

	// Whitelisted Network probe (gated by `network` feature lock).
	s.methods["network.probe"] = methodSpec{
		RequiredFeature: "network",
		Handler: func(_ context.Context, _ json.RawMessage) (any, error) {
			return map[string]any{
				"ip": bootstrap.CommandExists("ip"),
			}, nil
		},
	}
}

// Run starts serving UNIX socket connections until ctx is cancelled or (when socket-activated) idleTimeout expires.
func (s *Server) Run(ctx context.Context) error {
	ln, socketActivated, err := systemdActivatedListener()
	if err != nil {
		return fmt.Errorf("systemd socket activation failed: %w", err)
	}

	if !socketActivated {
		var cleanup func()
		ln, cleanup, err = listenHelperEndpoint(s.socketPath)
		if err != nil {
			return err
		}
		defer cleanup()
	} else {
		defer ln.Close()
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Close listener when context cancels.
	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()

	// Optional idle auto-exit (ideal for systemd socket activation: 0 MB idle RAM).
	if s.idleTimeout > 0 {
		go func() {
			ticker := time.NewTicker(s.idleTimeout / 4)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					if s.activeConns.Load() == 0 && !s.netRollback.HasActive() {
						idleFor := time.Since(time.Unix(0, s.lastActivity.Load()))
						if idleFor >= s.idleTimeout {
							cancel()
							return
						}
					}
				}
			}
		}()
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		s.activeConns.Add(1)
		s.lastActivity.Store(time.Now().UnixNano())
		go func(c net.Conn) {
			defer func() {
				_ = c.Close()
				s.lastActivity.Store(time.Now().UnixNano())
				s.activeConns.Add(-1)
			}()
			s.handleConn(ctx, c)
		}(conn)
	}
}

func (s *Server) handleConn(ctx context.Context, conn net.Conn) {
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
	if !scanner.Scan() {
		return
	}

	var req Request
	if err := json.Unmarshal(scanner.Bytes(), &req); err != nil {
		s.writeResponse(conn, Response{
			OK:        false,
			ErrorCode: ErrCodeInvalidParams,
			Error:     "invalid JSON-RPC payload",
		})
		return
	}

	resp := s.dispatch(ctx, req)
	s.writeResponse(conn, resp)
}

func (s *Server) dispatch(ctx context.Context, req Request) Response {
	start := time.Now()
	actor := req.Actor
	if actor == "" {
		actor = "local-server"
	}

	spec, ok := s.methods[req.Method]
	if !ok {
		s.recordAudit(actor, "", req.Method, "denied", "method not in whitelist", start)
		return Response{
			ID:        req.ID,
			OK:        false,
			ErrorCode: ErrCodeMethodNotAllowed,
			Error:     fmt.Sprintf("特权方法 %q 不在允许白名单中", req.Method),
		}
	}

	// Enforce root-owned features.json gate on disk on EVERY call!
	if spec.RequiredFeature != "" && !bootstrap.IsFeatureEnabled(s.lockFilePath, spec.RequiredFeature) {
		s.recordAudit(actor, spec.RequiredFeature, req.Method, "denied", "feature locked in features.json", start)
		return Response{
			ID:        req.ID,
			OK:        false,
			ErrorCode: ErrCodeFeatureLocked,
			Error:     fmt.Sprintf("特权模块 [%s] 尚未启用，请在终端执行: sudo mingyue feature enable %s", spec.RequiredFeature, spec.RequiredFeature),
		}
	}

	result, err := spec.Handler(ctx, req.Params)
	if err != nil {
		s.recordAudit(actor, spec.RequiredFeature, req.Method, "error", err.Error(), start)
		return Response{
			ID:        req.ID,
			OK:        false,
			ErrorCode: ErrCodeExecutionFailed,
			Error:     err.Error(),
		}
	}

	rawResult, err := json.Marshal(result)
	if err != nil {
		s.recordAudit(actor, spec.RequiredFeature, req.Method, "error", err.Error(), start)
		return Response{
			ID:        req.ID,
			OK:        false,
			ErrorCode: ErrCodeExecutionFailed,
			Error:     "failed to encode result",
		}
	}

	// Avoid flooding audit log with passive helper.ping health checks.
	if req.Method != "helper.ping" {
		s.recordAudit(actor, spec.RequiredFeature, req.Method, "success", "", start)
	}
	return Response{
		ID:     req.ID,
		OK:     true,
		Result: rawResult,
	}
}

func (s *Server) recordAudit(actor, feature, action, status, detail string, start time.Time) {
	if s.auditLogger == nil {
		return
	}
	_ = s.auditLogger.Record(audit.Entry{
		Timestamp:  time.Now().UTC(),
		Actor:      actor,
		Source:     "helper-socket",
		Feature:    feature,
		Action:     action,
		Status:     status,
		Detail:     detail,
		DurationMs: time.Since(start).Milliseconds(),
	})
}

func (s *Server) writeResponse(conn net.Conn, resp Response) {
	data, err := json.Marshal(resp)
	if err != nil {
		return
	}
	data = append(data, '\n')
	_, _ = conn.Write(data)
}

func bytesTrimSpace(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r' || b[len(b)-1] == ' ') {
		b = b[:len(b)-1]
	}
	return b
}
