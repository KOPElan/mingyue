//go:build windows

package platform

import (
	"fmt"
	"os"
)

func signalLocalProcess(pid int, sigName string) error {
	if sigName != "TERM" && sigName != "KILL" {
		return fmt.Errorf("不支持的信号: %s", sigName)
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return p.Kill()
}
