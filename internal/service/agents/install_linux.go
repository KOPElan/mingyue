package agents

import (
	"os/exec"
	"syscall"
)

func isolateInstaller(cmd *exec.Cmd) {
	// Do not let a script prompt on a developer's or administrator's controlling TTY.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
}
