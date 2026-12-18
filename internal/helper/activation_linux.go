//go:build linux

package helper

import (
	"net"
	"os"
	"strconv"
)

const sdListenFdsStart = 3

// systemdActivatedListener returns a net.Listener inherited from systemd socket activation
// (LISTEN_FDS >= 1) if present, or nil when launched directly.
func systemdActivatedListener() (net.Listener, bool, error) {
	pidStr := os.Getenv("LISTEN_PID")
	fdsStr := os.Getenv("LISTEN_FDS")
	if pidStr == "" || fdsStr == "" {
		return nil, false, nil
	}
	pid, err := strconv.Atoi(pidStr)
	if err != nil || pid != os.Getpid() {
		return nil, false, nil
	}
	fds, err := strconv.Atoi(fdsStr)
	if err != nil || fds < 1 {
		return nil, false, nil
	}

	f := os.NewFile(uintptr(sdListenFdsStart), "systemd-helper-socket")
	if f == nil {
		return nil, false, nil
	}
	defer f.Close()

	ln, err := net.FileListener(f)
	if err != nil {
		return nil, false, err
	}
	return ln, true, nil
}
