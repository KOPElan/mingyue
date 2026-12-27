package helper

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/KOPElan/mingyue/internal/audit"
	"github.com/KOPElan/mingyue/internal/bootstrap"
)

func TestHelperPrivilegeGateAndWhitelist(t *testing.T) {
	// Keep UNIX socket path short (AF_UNIX sun_path has ~108 byte limit on Windows & Linux).
	sockDir, err := os.MkdirTemp("", "myhlp-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(sockDir)

	sockPath := filepath.Join(sockDir, "h.sock")
	lockPath := filepath.Join(sockDir, "features.json")
	auditPath := filepath.Join(sockDir, "audit.log")

	auditLogger := audit.NewFileLogger(auditPath)
	srv := NewServer(sockPath, lockPath, auditLogger, 0)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Run(ctx)
	}()

	client := NewClient(sockPath)
	// Wait briefly for socket to start accepting.
	var ping *PingResult
	for i := 0; i < 30; i++ {
		select {
		case srvErr := <-errCh:
			t.Fatalf("helper server exited early: %v", srvErr)
		default:
		}
		ping, err = client.Ping(ctx)
		if err == nil {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if err != nil || ping == nil || !ping.Alive {
		t.Fatalf("helper Ping failed: %v", err)
	}

	// 1) Locked feature call must be rejected with FEATURE_LOCKED and recorded in audit log.
	var probe map[string]any
	err = client.Call(ctx, "elan", "docker.probe", nil, &probe)
	var rpcErr *RPCError
	if !errors.As(err, &rpcErr) || rpcErr.Code != ErrCodeFeatureLocked {
		t.Fatalf("expected FEATURE_LOCKED, got %v", err)
	}

	// 2) Non-whitelisted method must be rejected with METHOD_NOT_ALLOWED.
	err = client.Call(ctx, "elan", "shell.exec", map[string]string{"cmd": "rm -rf /"}, &probe)
	if !errors.As(err, &rpcErr) || rpcErr.Code != ErrCodeMethodNotAllowed {
		t.Fatalf("expected METHOD_NOT_ALLOWED, got %v", err)
	}

	// 3) Unlocking `docker` in features.json immediately permits `docker.probe`.
	if err := bootstrap.SetFeatureEnabled(lockPath, "docker", true, "sudo:elan"); err != nil {
		t.Fatal(err)
	}
	if err := client.Call(ctx, "elan", "docker.probe", nil, &probe); err != nil {
		t.Fatalf("expected docker.probe to succeed after unlock, got %v", err)
	}

	// 4) Audit trail must contain denied + success records.
	records, err := auditLogger.Recent(10)
	if err != nil || len(records) < 3 {
		t.Fatalf("expected >= 3 audit entries, got %d err=%v", len(records), err)
	}

	cancel()
	select {
	case <-errCh:
	case <-time.After(2 * time.Second):
		t.Fatal("helper server did not shut down cleanly")
	}
}

func TestParsePublishedPorts(t *testing.T) {
	raw := "0.0.0.0:8096->8096/tcp, [::]:8096->8096/tcp, 127.0.0.1:7359->7359/udp, 8920/tcp"
	ports := ParsePublishedPorts(raw)
	if len(ports) != 2 {
		t.Fatalf("expected 2 deduplicated published ports, got %+v", ports)
	}
	if ports[0].HostPort != 8096 || ports[0].Protocol != "tcp" || ports[1].HostPort != 7359 {
		t.Fatalf("unexpected ports parsed: %+v", ports)
	}
}

func TestClientDefaultCallTimeout(t *testing.T) {
	c := NewClient("/tmp/unused.sock")
	cases := []struct {
		method string
		want   time.Duration
	}{
		{"docker.compose.deploy", 10 * time.Minute},
		{"docker.compose.action", 10 * time.Minute},
		{"docker.image.pull", 10 * time.Minute},
		{"docker.compose.delete", 45 * time.Second},
		{"docker.container.action", 45 * time.Second},
		{"docker.image.prune", 45 * time.Second},
		{"docker.image.remove", 45 * time.Second},
		{"helper.ping", 5 * time.Second},
	}
	for _, tc := range cases {
		if got := c.defaultCallTimeout(tc.method); got != tc.want {
			t.Errorf("defaultCallTimeout(%q) = %v, want %v", tc.method, got, tc.want)
		}
	}
}
