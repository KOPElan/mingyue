//go:build !windows

package terminal

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/creack/pty"
)

type unixPTY struct {
	ptmx    *os.File
	cmd     *exec.Cmd
	shell   string
	workDir string
	once    sync.Once
}

// ResolveDefaultShell picks the user's preferred interactive shell on Unix/Linux.
func ResolveDefaultShell() string {
	candidates := []string{
		strings.TrimSpace(os.Getenv("SHELL")),
		"/bin/bash",
		"/usr/bin/bash",
		"/bin/zsh",
		"/bin/sh",
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	return "/bin/sh"
}

// SpawnPTY launches an interactive login shell bound to a fresh Linux PTY.
func SpawnPTY(cols, rows uint16) (PTYHandle, error) {
	if cols < 20 {
		cols = 80
	}
	if rows < 5 {
		rows = 24
	}
	if cols > 400 {
		cols = 400
	}
	if rows > 150 {
		rows = 150
	}

	shell := ResolveDefaultShell()
	homeDir, _ := os.UserHomeDir()
	if homeDir == "" {
		if u, err := user.Current(); err == nil && u != nil && u.HomeDir != "" {
			homeDir = u.HomeDir
		} else {
			homeDir = "/"
		}
	}

	var args []string
	if strings.HasSuffix(shell, "/bash") || strings.HasSuffix(shell, "/zsh") {
		args = []string{"-l"}
	}

	cmd := exec.Command(shell, args...)
	cmd.Dir = homeDir
	cmd.Env = buildShellEnv(shell, homeDir)

	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{
		Rows: rows,
		Cols: cols,
	})
	if err != nil {
		return nil, fmt.Errorf("启动本地终端 PTY 失败: %w", err)
	}

	return &unixPTY{
		ptmx:    ptmx,
		cmd:     cmd,
		shell:   shell,
		workDir: homeDir,
	}, nil
}

func buildShellEnv(shell, homeDir string) []string {
	env := os.Environ()
	overrides := map[string]string{
		"TERM":      "xterm-256color",
		"COLORTERM": "truecolor",
		"SHELL":     shell,
		"HOME":      homeDir,
	}
	if os.Getenv("LANG") == "" {
		overrides["LANG"] = "C.UTF-8"
	}

	out := make([]string, 0, len(env)+len(overrides))
	seen := make(map[string]bool, len(overrides))
	for _, kv := range env {
		k, _, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		if v, exists := overrides[k]; exists {
			out = append(out, k+"="+v)
			seen[k] = true
			continue
		}
		out = append(out, kv)
	}
	for k, v := range overrides {
		if !seen[k] {
			out = append(out, k+"="+v)
		}
	}
	return out
}

func (p *unixPTY) Read(b []byte) (int, error) {
	return p.ptmx.Read(b)
}

func (p *unixPTY) Write(b []byte) (int, error) {
	return p.ptmx.Write(b)
}

func (p *unixPTY) Resize(cols, rows uint16) error {
	if cols < 10 || rows < 3 || cols > 500 || rows > 200 {
		return nil
	}
	return pty.Setsize(p.ptmx, &pty.Winsize{Rows: rows, Cols: cols})
}

func (p *unixPTY) Wait() error {
	if p.cmd == nil {
		return nil
	}
	return p.cmd.Wait()
}

func (p *unixPTY) Shell() string {
	return p.shell
}

func (p *unixPTY) WorkDir() string {
	return p.workDir
}

// Close closes the master PTY and cleanly terminates the entire child process group
// (SIGHUP -> grace period -> SIGKILL) so interactive tools like htop/tail never leak.
func (p *unixPTY) Close() error {
	var closeErr error
	p.once.Do(func() {
		if p.ptmx != nil {
			closeErr = p.ptmx.Close()
		}
		if p.cmd != nil && p.cmd.Process != nil {
			pid := p.cmd.Process.Pid
			// pty.StartWithSize starts the child in its own session & process group (pgid == pid).
			_ = syscall.Kill(-pid, syscall.SIGHUP)
			done := make(chan struct{})
			go func() {
				_, _ = p.cmd.Process.Wait()
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(600 * time.Millisecond):
				_ = syscall.Kill(-pid, syscall.SIGKILL)
				_ = p.cmd.Process.Kill()
			}
		}
	})
	return closeErr
}
