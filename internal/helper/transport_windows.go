//go:build windows

package helper

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// On Windows (local UI/dev preview only), Winsock AF_UNIX can be blocked by sandbox/endpoint policies
// and suffers from 108-byte sun_path limits. We bind an ephemeral 127.0.0.1 loopback port and write
// its address into socketPath so local dev preview & unit tests work reliably on Windows.
// Linux builds strictly compile transport_unix.go (pure AF_UNIX + systemd socket activation).
func listenHelperEndpoint(socketPath string) (net.Listener, func(), error) {
	if err := os.MkdirAll(filepath.Dir(socketPath), 0o750); err != nil {
		return nil, nil, fmt.Errorf("create helper endpoint dir: %w", err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, nil, fmt.Errorf("listen local dev helper: %w", err)
	}
	if err := os.WriteFile(socketPath, []byte(ln.Addr().String()), 0o600); err != nil {
		_ = ln.Close()
		return nil, nil, fmt.Errorf("write helper endpoint file: %w", err)
	}
	cleanup := func() {
		_ = ln.Close()
		_ = os.Remove(socketPath)
	}
	return ln, cleanup, nil
}

func dialHelperEndpoint(ctx context.Context, socketPath string, timeout time.Duration) (net.Conn, error) {
	raw, err := os.ReadFile(socketPath)
	if err != nil {
		return nil, fmt.Errorf("helper endpoint (%s) unavailable: %w", socketPath, err)
	}
	addr := strings.TrimSpace(string(raw))
	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("connect local dev helper (%s): %w", addr, err)
	}
	return conn, nil
}
