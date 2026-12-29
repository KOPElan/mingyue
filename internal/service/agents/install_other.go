//go:build !linux

package agents

import "os/exec"

func isolateInstaller(cmd *exec.Cmd) {}
