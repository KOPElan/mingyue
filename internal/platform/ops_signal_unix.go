//go:build !windows

package platform

import (
	"fmt"
	"syscall"
)

func signalLocalProcess(pid int, sigName string) error {
	var sig syscall.Signal
	switch sigName {
	case "TERM":
		sig = syscall.SIGTERM
	case "KILL":
		sig = syscall.SIGKILL
	default:
		return fmt.Errorf("不支持的信号: %s", sigName)
	}
	return syscall.Kill(pid, sig)
}
