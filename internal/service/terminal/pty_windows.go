//go:build windows

package terminal

// ResolveDefaultShell returns a placeholder label on Windows development hosts.
func ResolveDefaultShell() string {
	return "linux-shell-only"
}

// SpawnPTY is unsupported on Windows; MingYue's Web PTY targets Linux servers.
func SpawnPTY(_, _ uint16) (PTYHandle, error) {
	return nil, ErrUnsupportedOS
}
