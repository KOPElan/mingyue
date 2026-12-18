//go:build !windows

package helper

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
)

func listenHelperEndpoint(socketPath string) (net.Listener, func(), error) {
	if err := os.MkdirAll(filepath.Dir(socketPath), 0o755); err != nil {
		return nil, nil, fmt.Errorf("create socket dir: %w", err)
	}
	_ = os.Remove(socketPath)
	ln, err := net.Listen("unix", socketPath)
	if err != nil {
		return nil, nil, fmt.Errorf("listen unix %s: %w", socketPath, err)
	}
	_ = os.Chmod(socketPath, 0o660)

	cleanup := func() {
		_ = ln.Close()
		_ = os.Remove(socketPath)
	}
	return ln, cleanup, nil
}

func dialHelperEndpoint(ctx context.Context, socketPath string, timeout time.Duration) (net.Conn, error) {
	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "unix", socketPath)
	if err != nil {
		return nil, fmt.Errorf("connect helper socket (%s): %w", socketPath, err)
	}
	return conn, nil
}
