//go:build windows

package helper

import (
	"fmt"
	"os"
)

func sendOSSignal(pid int, sigName string) error {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("查找进程 %d 失败: %w", pid, err)
	}
	switch sigName {
	case "TERM", "KILL":
		if err := proc.Kill(); err != nil {
			return fmt.Errorf("结束进程 %d 失败: %w", pid, err)
		}
		return nil
	default:
		return fmt.Errorf("不支持的信号类型: %s", sigName)
	}
}
