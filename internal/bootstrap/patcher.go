package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/KOPElan/mingyue/internal/cli"
)

const (
	FstabBeginMarker       = "# BEGIN MINGYUE MANAGED — DO NOT EDIT THIS BLOCK MANUALLY"
	FstabEndMarker         = "# END MINGYUE MANAGED"
	SambaIncludeLine       = "include = /etc/samba/smb.conf.d/mingyue.conf"
	TerminalSudoDropInPath = "/etc/systemd/system/mingyue.service.d/10-terminal-sudo.conf"
)

const terminalSudoDropInContent = "# Managed by MingYue CLI — allows password-authenticated sudo in Web Terminal\n[Service]\nNoNewPrivileges=false\n"

// SetTerminalSudoDropIn creates or removes the non-invasive systemd drop-in that
// relaxes NoNewPrivileges on mingyue.service when the administrator explicitly
// opts in via `sudo mingyue feature enable terminal --allow-sudo` or `install --allow-terminal-sudo`.
func SetTerminalSudoDropIn(dropInPath string, allow bool) (changed bool, err error) {
	if !allow {
		if err := os.Remove(dropInPath); err != nil {
			if os.IsNotExist(err) {
				return false, nil
			}
			return false, fmt.Errorf(cli.T("移除 systemd drop-in 失败: %w"), err)
		}
		_ = os.Remove(filepath.Dir(dropInPath))
		return true, nil
	}

	if err := os.MkdirAll(filepath.Dir(dropInPath), 0o755); err != nil {
		return false, fmt.Errorf(cli.T("创建 systemd drop-in 目录失败: %w"), err)
	}
	if existing, err := os.ReadFile(dropInPath); err == nil && string(existing) == terminalSudoDropInContent {
		return false, nil
	}
	if err := atomicWriteFile(dropInPath, []byte(terminalSudoDropInContent), 0o644); err != nil {
		return false, fmt.Errorf(cli.T("写入 systemd drop-in 失败: %w"), err)
	}
	return true, nil
}

// ParseProcNoNewPrivs parses the NoNewPrivs flag from Linux /proc/self/status text.
func ParseProcNoNewPrivs(statusContent string) (noNewPrivs bool, ok bool) {
	for _, line := range strings.Split(statusContent, "\n") {
		if !strings.HasPrefix(line, "NoNewPrivs:") {
			continue
		}
		val := strings.TrimSpace(strings.TrimPrefix(line, "NoNewPrivs:"))
		switch val {
		case "1":
			return true, true
		case "0":
			return false, true
		}
	}
	return false, false
}

// ProcessAllowsSudo inspects the live Linux kernel /proc/self/status flag to report
// whether the current mingyue server process can invoke setuid binaries such as sudo.
func ProcessAllowsSudo() bool {
	raw, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return false
	}
	noNewPrivs, ok := ParseProcNoNewPrivs(string(raw))
	if !ok {
		return false
	}
	return !noNewPrivs
}

// EnsureFstabManagedBlock idempotently ensures /etc/fstab contains a fenced
// MingYue managed section (creating a .mingyue.bak backup on first modification).
func EnsureFstabManagedBlock(fstabPath string) (changed bool, err error) {
	raw, err := os.ReadFile(fstabPath)
	if err != nil {
		return false, fmt.Errorf(cli.T("读取 %s 失败: %w"), fstabPath, err)
	}
	content := string(raw)
	if strings.Contains(content, FstabBeginMarker) && strings.Contains(content, FstabEndMarker) {
		return false, nil
	}

	if err := backupOnce(fstabPath, raw); err != nil {
		return false, err
	}

	var b strings.Builder
	b.WriteString(strings.TrimRight(content, "\n"))
	b.WriteString("\n\n")
	b.WriteString(FstabBeginMarker)
	b.WriteString("\n")
	b.WriteString(FstabEndMarker)
	b.WriteString("\n")

	if err := atomicWriteFile(fstabPath, []byte(b.String()), 0o644); err != nil {
		return false, err
	}
	return true, nil
}

// PatchSambaInclude ensures /etc/samba/smb.conf includes /etc/samba/smb.conf.d/mingyue.conf
// inside [global] (or at end of file) and creates the snippet file if absent.
func PatchSambaInclude(smbConfPath, snippetPath string) (changed bool, err error) {
	if err := os.MkdirAll(filepath.Dir(snippetPath), 0o755); err != nil {
		return false, fmt.Errorf(cli.T("创建目录 %s 失败: %w"), filepath.Dir(snippetPath), err)
	}
	if _, err := os.Stat(snippetPath); os.IsNotExist(err) {
		header := "# Managed by MingYue — custom Samba share definitions\n"
		if err := atomicWriteFile(snippetPath, []byte(header), 0o644); err != nil {
			return false, err
		}
	}

	slashSnippet := filepath.ToSlash(snippetPath)
	includeLine := "include = " + slashSnippet

	raw, err := os.ReadFile(smbConfPath)
	if err != nil {
		return false, fmt.Errorf(cli.T("读取 %s 失败: %w"), smbConfPath, err)
	}
	content := string(raw)
	if strings.Contains(content, slashSnippet) {
		return false, nil
	}

	if err := backupOnce(smbConfPath, raw); err != nil {
		return false, err
	}

	// Inject right after [global] header if present; otherwise append to end.
	lines := strings.Split(content, "\n")
	injected := false
	outLines := make([]string, 0, len(lines)+2)
	for _, line := range lines {
		outLines = append(outLines, line)
		if !injected && strings.EqualFold(strings.TrimSpace(line), "[global]") {
			outLines = append(outLines, "   "+includeLine)
			injected = true
		}
	}
	if !injected {
		outLines = append(outLines, "", "[global]", "   "+includeLine)
	}

	updated := strings.Join(outLines, "\n")
	if !strings.HasSuffix(updated, "\n") {
		updated += "\n"
	}
	if err := atomicWriteFile(smbConfPath, []byte(updated), 0o644); err != nil {
		return false, err
	}
	return true, nil
}

func backupOnce(targetPath string, original []byte) error {
	bakPath := targetPath + ".mingyue.bak"
	if _, err := os.Stat(bakPath); err == nil {
		return nil
	}
	return atomicWriteFile(bakPath, original, 0o600)
}

func atomicWriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".mingyue-patch-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
