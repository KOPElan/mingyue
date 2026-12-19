//go:build !windows

package helper

import (
	"fmt"
	"syscall"
)

func sendOSSignal(pid int, sigName string) error {
	var sig syscall.Signal
	switch sigName {
	case "TERM":
		sig = syscall.SIGTERM
	case "KILL":
		sig = syscall.SIGKILL
	default:
		return fmt.Errorf("不支持的信号类型: %s", sigName)
	}
	if err := syscall.Kill(pid, sig); err != nil {
		return fmt.Errorf("向进程 %d 发送 %s 失败: %w", pid, sigName, err)
	}
	return nil
}
