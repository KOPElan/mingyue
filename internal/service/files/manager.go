package files

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

const MaxTextEditBytes = 2 * 1024 * 1024 // 2 MB limit for inline browser code/text editor

// FileEntry describes one file or directory item returned by the File Manager.
type FileEntry struct {
	Name      string    `json:"name"`
	Path      string    `json:"path"`
	Size      int64     `json:"size"`
	Mode      string    `json:"mode"`
	ModeOctal string    `json:"mode_octal"`
	ModTime   time.Time `json:"mod_time"`
	Version   string    `json:"version,omitempty"`
	IsDir     bool      `json:"is_dir"`
	IsSymlink bool      `json:"is_symlink"`
	Category  string    `json:"category"` // dir | image | video | audio | pdf | text | archive | other
	MimeType  string    `json:"mime_type"`
}

// QuickRoot describes a built-in quick navigation root directory.
type QuickRoot struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// Manager implements unprivileged streaming filesystem operations under the host user account.
type Manager struct {
	mu              sync.RWMutex
	defaultHome     string
	anydropDir      string
	allowSystemDirs bool
}

// NewManager creates a File Manager anchored by default at the running user's home directory.
func NewManager(defaultHome string) *Manager {
	if defaultHome == "" {
		if h, err := os.UserHomeDir(); err == nil && h != "" {
			defaultHome = h
		} else {
			defaultHome = "."
		}
	}
	abs, err := filepath.Abs(defaultHome)
	if err == nil {
		defaultHome = abs
	}
	return &Manager{
		defaultHome:     defaultHome,
		anydropDir:      filepath.Join(defaultHome, "Anydrop"),
		allowSystemDirs: false,
	}
}

// SetAllowSystemDirs toggles whether Linux system directories outside user/data roots can be accessed.
func (m *Manager) SetAllowSystemDirs(allow bool) {
	m.mu.Lock()
	m.allowSystemDirs = allow
	m.mu.Unlock()
}

// AllowSystemDirs reports whether system directory browsing is currently allowed.
func (m *Manager) AllowSystemDirs() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.allowSystemDirs
}

// SetAnydropDir updates the active Anydrop library path shown in quick roots and allowed by policy.
func (m *Manager) SetAnydropDir(dir string) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	m.mu.Lock()
	m.anydropDir = filepath.Clean(dir)
	m.mu.Unlock()
}

// DefaultHome returns the default starting directory (e.g. /home/elan on Linux).
func (m *Manager) DefaultHome() string {
	return m.defaultHome
}

// QuickRoots returns convenient top-level shortcuts for the current OS.
func (m *Manager) QuickRoots() []QuickRoot {
	m.mu.RLock()
	allowSys := m.allowSystemDirs
	anydropDir := m.anydropDir
	m.mu.RUnlock()

	roots := []QuickRoot{
		{Name: "主目录 (~)", Path: m.defaultHome},
	}
	if anydropDir != "" {
		if info, err := os.Stat(anydropDir); err == nil && info.IsDir() {
			roots = append(roots, QuickRoot{Name: "Anydrop 文件库", Path: anydropDir})
		}
	}
	if runtime.GOOS == "linux" {
		candidates := []QuickRoot{
			{Name: "挂载点 (/mnt)", Path: "/mnt"},
			{Name: "移动介质 (/media)", Path: "/media"},
			{Name: "服务数据 (/srv)", Path: "/srv"},
		}
		if allowSys {
			candidates = append(candidates, QuickRoot{Name: "系统根目录 (/)", Path: "/"})
		}
		for _, c := range candidates {
			if info, err := os.Stat(c.Path); err == nil && info.IsDir() {
				roots = append(roots, c)
			}
		}
	}
	return roots
}

// NormalizePath resolves an input path (empty defaults to user's home dir),
// blocks NUL bytes, and enforces the system-directory access policy on Linux.
func (m *Manager) NormalizePath(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "" || p == "~" {
		return m.defaultHome, nil
	}
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, "~\\") {
		p = filepath.Join(m.defaultHome, p[2:])
	}
	if strings.ContainsRune(p, 0) {
		return "", errors.New("路径包含非法空字符")
	}
	cleaned := filepath.Clean(p)
	if !filepath.IsAbs(cleaned) {
		cleaned = filepath.Join(m.defaultHome, cleaned)
	}
	if runtime.GOOS == "linux" {
		m.mu.RLock()
		allowSys := m.allowSystemDirs
		anydropDir := m.anydropDir
		m.mu.RUnlock()
		if !IsPathAllowedByPolicy(cleaned, m.defaultHome, anydropDir, allowSys) {
			return "", errors.New("当前已关闭系统目录访问权限（仅允许访问主目录、Anydrop 目录及 /mnt、/media、/srv），可在「系统设置 → 应用设置」中开启")
		}
	}
	return cleaned, nil
}

// IsPathAllowedByPolicy checks whether cleanedAbsPath falls within allowed user/data roots
// when allowSystemDirs is false.
func IsPathAllowedByPolicy(cleanedAbsPath, homeDir, anydropDir string, allowSystemDirs bool) bool {
	if allowSystemDirs {
		return true
	}
	allowedRoots := []string{
		filepath.Clean(homeDir),
		"/mnt",
		"/media",
		"/srv",
	}
	if strings.TrimSpace(anydropDir) != "" {
		allowedRoots = append(allowedRoots, filepath.Clean(anydropDir))
	}
	target := filepath.ToSlash(filepath.Clean(cleanedAbsPath))
	for _, root := range allowedRoots {
		if root == "" || root == "." || root == "/" {
			continue
		}
		r := filepath.ToSlash(filepath.Clean(root))
		if target == r || strings.HasPrefix(target, r+"/") {
			return true
		}
	}
	return false
}

// ParentPath returns the parent directory of cleanedPath, or empty string if already at root.
func ParentPath(cleanedPath string) string {
	parent := filepath.Dir(cleanedPath)
	if parent == cleanedPath {
		return ""
	}
	return parent
}

// List reads directory entries sorted directories-first, then case-insensitive name.
func (m *Manager) List(dirPath string) (string, []FileEntry, error) {
	target, err := m.NormalizePath(dirPath)
	if err != nil {
		return "", nil, err
	}
	dirEntries, err := os.ReadDir(target)
	if err != nil {
		return target, nil, fmt.Errorf("无法读取目录 %s: %w", target, err)
	}

	out := make([]FileEntry, 0, len(dirEntries))
	for _, de := range dirEntries {
		full := filepath.Join(target, de.Name())
		linfo, err := de.Info()
		if err != nil {
			continue
		}
		isSymlink := linfo.Mode()&os.ModeSymlink != 0
		isDir := de.IsDir()
		size := linfo.Size()
		modTime := linfo.ModTime()
		mode := linfo.Mode()

		// Resolve symlink target for accurate directory/size display.
		if isSymlink {
			if targetInfo, err := os.Stat(full); err == nil {
				isDir = targetInfo.IsDir()
				size = targetInfo.Size()
			}
		}

		cat, mimeType := classifyEntry(de.Name(), isDir)
		out = append(out, FileEntry{
			Name:      de.Name(),
			Path:      full,
			Size:      size,
			Mode:      mode.String(),
			ModeOctal: fmt.Sprintf("%04o", mode.Perm()),
			ModTime:   modTime.UTC(),
			Version:   snapshotVersion(linfo),
			IsDir:     isDir,
			IsSymlink: isSymlink,
			Category:  cat,
			MimeType:  mimeType,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})

	return target, out, nil
}

// Stat returns metadata for a single file or directory.
func (m *Manager) Stat(p string) (*FileEntry, error) {
	target, err := m.NormalizePath(p)
	if err != nil {
		return nil, err
	}
	linfo, err := os.Lstat(target)
	if err != nil {
		return nil, err
	}
	isSymlink := linfo.Mode()&os.ModeSymlink != 0
	info := linfo
	if isSymlink {
		if resolved, err := os.Stat(target); err == nil {
			info = resolved
		}
	}
	cat, mimeType := classifyEntry(info.Name(), info.IsDir())
	return &FileEntry{
		Name:      info.Name(),
		Path:      target,
		Size:      info.Size(),
		Mode:      info.Mode().String(),
		ModeOctal: fmt.Sprintf("%04o", info.Mode().Perm()),
		ModTime:   info.ModTime().UTC(),
		Version:   snapshotVersion(linfo),
		IsDir:     info.IsDir(),
		IsSymlink: isSymlink,
		Category:  cat,
		MimeType:  mimeType,
	}, nil
}

// ReadText reads a UTF-8 text file up to MaxTextEditBytes for inline editing.
func (m *Manager) ReadText(p string) (string, int64, error) {
	target, err := m.NormalizePath(p)
	if err != nil {
		return "", 0, err
	}
	info, err := os.Stat(target)
	if err != nil {
		return "", 0, err
	}
	if info.IsDir() {
		return "", 0, errors.New("目标是一个目录，无法作为文本打开")
	}
	if info.Size() > MaxTextEditBytes {
		return "", info.Size(), fmt.Errorf("文件大小超过 2 MB，请使用下载或流式预览")
	}
	data, err := os.ReadFile(target)
	if err != nil {
		return "", 0, err
	}
	return string(data), info.Size(), nil
}

// WriteText writes UTF-8 text content atomically to target path.
func (m *Manager) WriteText(p, content string) error {
	target, err := m.NormalizePath(p)
	if err != nil {
		return err
	}
	perm := os.FileMode(0o644)
	if info, err := os.Stat(target); err == nil {
		if info.IsDir() {
			return errors.New("目标路径是目录，无法覆盖为文件")
		}
		perm = info.Mode().Perm()
	}

	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".mingyue-edit-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	if _, err := tmp.WriteString(content); err != nil {
		_ = tmp.Close()
		return err
	}
	_ = tmp.Chmod(perm)
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, target)
}

// Mkdir creates a directory (including missing parents).
func (m *Manager) Mkdir(p string) (string, error) {
	target, err := m.NormalizePath(p)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return "", err
	}
	return target, nil
}

// Rename moves or renames a file or directory.
func (m *Manager) Rename(src, dst string) error {
	s, err := m.NormalizePath(src)
	if err != nil {
		return err
	}
	d, err := m.NormalizePath(dst)
	if err != nil {
		return err
	}
	if isProtectedRoot(s) || isProtectedRoot(d) {
		return errors.New("禁止对系统根目录执行移动或重命名操作")
	}
	if err := os.MkdirAll(filepath.Dir(d), 0o755); err != nil {
		return err
	}
	return os.Rename(s, d)
}

// Copy recursively copies a file or directory from src to dst.
func (m *Manager) Copy(src, dst string) error {
	s, err := m.NormalizePath(src)
	if err != nil {
		return err
	}
	d, err := m.NormalizePath(dst)
	if err != nil {
		return err
	}
	if s == d {
		return errors.New("源路径与目标路径相同")
	}
	// Prevent infinite recursion when copying a directory into its own descendant.
	if strings.HasPrefix(d+string(filepath.Separator), s+string(filepath.Separator)) {
		return errors.New("不能将目录复制到其自身子目录中")
	}
	return copyRecursive(s, d)
}

// Delete removes a file or directory recursively (with root directory safeguard).
func (m *Manager) Delete(p string) error {
	target, err := m.NormalizePath(p)
	if err != nil {
		return err
	}
	if isProtectedRoot(target) || target == m.defaultHome {
		return errors.New("安全保护：禁止删除系统根目录或用户主目录本身")
	}
	return os.RemoveAll(target)
}

// SaveStream writes a streamed upload directly to disk using constant 32KB memory buffer.
func (m *Manager) SaveStream(dirPath, rawFilename string, r io.Reader) (*FileEntry, error) {
	dir, err := m.NormalizePath(dirPath)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	safeName := SanitizeFilename(rawFilename)
	dstPath := uniqueFilePath(dir, safeName)

	f, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, err
	}
	_, copyErr := io.Copy(f, r)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(dstPath)
		return nil, copyErr
	}
	if closeErr != nil {
		_ = os.Remove(dstPath)
		return nil, closeErr
	}
	return m.Stat(dstPath)
}

// SanitizeFilename strips directory traversal prefixes and dangerous characters.
func SanitizeFilename(name string) string {
	// Normalize Windows/Unix separators before taking Base.
	name = strings.ReplaceAll(name, "\\", "/")
	name = filepath.Base(name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return fmt.Sprintf("upload-%d.bin", time.Now().Unix())
	}
	return name
}

func uniqueFilePath(dir, filename string) string {
	candidate := filepath.Join(dir, filename)
	if _, err := os.Stat(candidate); os.IsNotExist(err) {
		return candidate
	}
	ext := filepath.Ext(filename)
	base := strings.TrimSuffix(filename, ext)
	for i := 1; i <= 9999; i++ {
		next := filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, i, ext))
		if _, err := os.Stat(next); os.IsNotExist(err) {
			return next
		}
	}
	return filepath.Join(dir, fmt.Sprintf("%s-%d%s", base, time.Now().UnixNano(), ext))
}

func isProtectedRoot(p string) bool {
	cleaned := filepath.Clean(p)
	if cleaned == "/" || cleaned == `\` {
		return true
	}
	// Windows drive roots like C:\
	if len(cleaned) <= 3 && strings.HasSuffix(cleaned, `:\`) {
		return true
	}
	return false
}

func copyRecursive(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return copySingleFile(src, dst, info.Mode().Perm())
	}
	if err := os.MkdirAll(dst, info.Mode().Perm()); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := copyRecursive(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

func copySingleFile(src, dst string, perm os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(dst)
		return copyErr
	}
	return closeErr
}

func classifyEntry(name string, isDir bool) (category, mimeType string) {
	if isDir {
		return "dir", "inode/directory"
	}
	ext := strings.ToLower(filepath.Ext(name))
	mt := mime.TypeByExtension(ext)

	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".bmp", ".ico", ".avif":
		if mt == "" {
			mt = "image/" + strings.TrimPrefix(ext, ".")
		}
		return "image", mt
	case ".mp4", ".webm", ".mkv", ".mov", ".avi", ".m4v":
		if mt == "" {
			mt = "video/mp4"
		}
		return "video", mt
	case ".mp3", ".wav", ".flac", ".ogg", ".m4a", ".aac":
		if mt == "" {
			mt = "audio/mpeg"
		}
		return "audio", mt
	case ".pdf":
		return "pdf", "application/pdf"
	case ".zip", ".tar", ".gz", ".tgz", ".bz2", ".xz", ".7z", ".rar":
		return "archive", "application/octet-stream"
	case ".txt", ".md", ".json", ".yaml", ".yml", ".toml", ".ini", ".conf", ".cfg",
		".env", ".log", ".sh", ".bash", ".zsh", ".go", ".ts", ".tsx", ".js", ".jsx",
		".vue", ".html", ".css", ".py", ".rs", ".java", ".c", ".cpp", ".h", ".sql", ".xml", ".csv",
		".dockerfile", ".service", ".socket":
		if mt == "" {
			mt = "text/plain; charset=utf-8"
		}
		return "text", mt
	}

	lowerName := strings.ToLower(name)
	if lowerName == "dockerfile" || lowerName == "makefile" || lowerName == ".gitignore" || lowerName == "caddyfile" {
		return "text", "text/plain; charset=utf-8"
	}
	if strings.HasPrefix(mt, "text/") {
		return "text", mt
	}
	if mt == "" {
		mt = "application/octet-stream"
	}
	return "other", mt
}
