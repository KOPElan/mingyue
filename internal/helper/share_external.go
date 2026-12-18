package helper

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	defaultMainSmbConf = "/etc/samba/smb.conf"
	defaultSambaConfD  = "/etc/samba/smb.conf.d"
	defaultMainExports = "/etc/exports"
	defaultExportsD    = "/etc/exports.d"
)

var nonSafeNameCharsRe = regexp.MustCompile(`[^a-zA-Z0-9_.-]+`)

// DiscoverExternalSambaShares parses /etc/samba/smb.conf and /etc/samba/smb.conf.d/*.conf
// (excluding MingYue's own snippet) to surface pre-existing host Samba shares.
func DiscoverExternalSambaShares(managedNames map[string]bool) []SambaShare {
	files := collectSambaExternalFiles(defaultMainSmbConf, defaultSambaConfD, defaultSambaSnippet)
	out := make([]SambaShare, 0)
	seen := make(map[string]bool)
	for name := range managedNames {
		seen[strings.ToLower(name)] = true
	}

	for _, f := range files {
		parsed := ParseExternalSambaFile(f)
		for _, sh := range parsed {
			key := strings.ToLower(sh.Name)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, sh)
		}
	}
	return out
}

func collectSambaExternalFiles(mainConf, confDir, mingyueSnippet string) []string {
	var files []string
	if _, err := os.Stat(mainConf); err == nil {
		files = append(files, mainConf)
	}
	entries, err := os.ReadDir(confDir)
	if err == nil {
		cleanMingyue := filepath.Clean(mingyueSnippet)
		for _, de := range entries {
			if de.IsDir() || !strings.HasSuffix(strings.ToLower(de.Name()), ".conf") {
				continue
			}
			full := filepath.Join(confDir, de.Name())
			if filepath.Clean(full) == cleanMingyue {
				continue
			}
			files = append(files, full)
		}
	}
	return files
}

// ParseExternalSambaFile extracts user-defined Samba share sections from a Samba config file.
func ParseExternalSambaFile(filePath string) []SambaShare {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil
	}
	return ParseExternalSambaContent(string(raw), filePath)
}

// ParseExternalSambaContent parses Samba INI share definitions from raw text.
func ParseExternalSambaContent(content, sourceFile string) []SambaShare {
	var out []SambaShare
	var cur *SambaShare

	flush := func() {
		if cur == nil {
			return
		}
		lower := strings.ToLower(cur.Name)
		if cur.Path != "" && lower != "global" && lower != "homes" && lower != "printers" && lower != "print$" {
			out = append(out, *cur)
		}
		cur = nil
	}

	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			flush()
			name := strings.TrimSpace(line[1 : len(line)-1])
			if name == "" {
				continue
			}
			cur = &SambaShare{
				Name:       name,
				Browseable: true,
				Enabled:    true,
				Managed:    false,
				SourceFile: sourceFile,
			}
			continue
		}
		if cur == nil {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(k))
		val := strings.TrimSpace(v)
		switch key {
		case "path":
			cur.Path = val
		case "comment":
			cur.Comment = val
		case "read only":
			cur.ReadOnly = parseSambaBool(val)
		case "writable", "writeable":
			cur.ReadOnly = !parseSambaBool(val)
		case "guest ok", "public":
			cur.GuestOK = parseSambaBool(val)
		case "browseable", "browsable":
			cur.Browseable = parseSambaBool(val)
		case "valid users":
			cur.ValidUsers = val
		case "create mask":
			cur.CreateMask = val
		case "directory mask":
			cur.DirectoryMask = val
		}
	}
	flush()
	return out
}

func parseSambaBool(val string) bool {
	switch strings.ToLower(strings.TrimSpace(val)) {
	case "yes", "true", "1":
		return true
	default:
		return false
	}
}

// isAllowedExternalSambaFile restricts external Samba edits to /etc/samba/smb.conf or /etc/samba/smb.conf.d/*.conf.
func isAllowedExternalSambaFile(filePath string) bool {
	cleaned := filepath.ToSlash(filepath.Clean(filePath))
	if cleaned == filepath.ToSlash(filepath.Clean(defaultMainSmbConf)) {
		return true
	}
	prefix := filepath.ToSlash(filepath.Clean(defaultSambaConfD)) + "/"
	return strings.HasPrefix(cleaned, prefix) &&
		strings.HasSuffix(strings.ToLower(cleaned), ".conf") &&
		cleaned != filepath.ToSlash(filepath.Clean(defaultSambaSnippet))
}

// RemoveSambaSectionFromFile removes [shareName] from an external Samba config file
// (creating a one-time .mingyue.bak backup) and returns original bytes for rollback.
func RemoveSambaSectionFromFile(filePath, shareName string) ([]byte, bool, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, false, err
	}
	updated, removed := StripSambaSection(string(raw), shareName)
	if !removed {
		return raw, false, nil
	}
	_ = ensureOneTimeBackup(filePath, raw)
	if err := writeFileAtomic(filePath, []byte(updated), 0o644); err != nil {
		return raw, false, err
	}
	return raw, true, nil
}

// StripSambaSection removes a named INI section block cleanly from Samba config text.
func StripSambaSection(content, shareName string) (string, bool) {
	lines := strings.Split(content, "\n")
	out := make([]string, 0, len(lines))
	skipping := false
	removed := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			sec := strings.TrimSpace(trimmed[1 : len(trimmed)-1])
			if strings.EqualFold(sec, shareName) {
				skipping = true
				removed = true
				continue
			}
			skipping = false
		}
		if skipping {
			continue
		}
		out = append(out, line)
	}
	if !removed {
		return content, false
	}
	res := strings.TrimRight(strings.Join(out, "\n"), "\n") + "\n"
	return res, true
}

// DiscoverExternalNFSExports parses /etc/exports and /etc/exports.d/*.exports
// (excluding MingYue's snippet) to surface pre-existing host NFS exports.
func DiscoverExternalNFSExports(managed []NFSExport) []NFSExport {
	files := collectNFSExternalFiles(defaultMainExports, defaultExportsD, defaultNFSSnippet)
	seenKey := make(map[string]bool)
	usedNames := make(map[string]bool)
	for _, e := range managed {
		seenKey[e.Path+"|"+e.Hosts] = true
		usedNames[strings.ToLower(e.Name)] = true
	}

	out := make([]NFSExport, 0)
	for _, f := range files {
		for _, ex := range ParseExternalNFSFile(f) {
			key := ex.Path + "|" + ex.Hosts
			if seenKey[key] {
				continue
			}
			seenKey[key] = true
			base := ex.Name
			candidate := base
			suffix := 2
			for usedNames[strings.ToLower(candidate)] {
				candidate = fmt.Sprintf("%s-%d", base, suffix)
				suffix++
			}
			ex.Name = candidate
			usedNames[strings.ToLower(candidate)] = true
			out = append(out, ex)
		}
	}
	return out
}

func collectNFSExternalFiles(mainExports, exportsDir, mingyueSnippet string) []string {
	var files []string
	if _, err := os.Stat(mainExports); err == nil {
		files = append(files, mainExports)
	}
	entries, err := os.ReadDir(exportsDir)
	if err == nil {
		cleanMingyue := filepath.Clean(mingyueSnippet)
		for _, de := range entries {
			if de.IsDir() || !strings.HasSuffix(strings.ToLower(de.Name()), ".exports") {
				continue
			}
			full := filepath.Join(exportsDir, de.Name())
			if filepath.Clean(full) == cleanMingyue {
				continue
			}
			files = append(files, full)
		}
	}
	return files
}

// ParseExternalNFSFile parses NFS export lines from a file.
func ParseExternalNFSFile(filePath string) []NFSExport {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil
	}
	return ParseExternalNFSContent(string(raw), filePath)
}

// ParseExternalNFSContent parses standard /etc/exports entries from raw text.
func ParseExternalNFSContent(content, sourceFile string) []NFSExport {
	var out []NFSExport
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Strip trailing inline comments.
		if idx := strings.Index(line, "#"); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		expPath := strings.Trim(fields[0], `"`)
		if !strings.HasPrefix(expPath, "/") {
			continue
		}
		baseName := sanitizeExternalName(filepath.Base(expPath))
		for _, spec := range fields[1:] {
			host := spec
			optsStr := ""
			if lp := strings.Index(spec, "("); lp >= 0 && strings.HasSuffix(spec, ")") {
				host = spec[:lp]
				optsStr = spec[lp+1 : len(spec)-1]
			}
			if host == "" {
				host = "*"
			}
			readOnly := true
			rootSquash := true
			for _, opt := range strings.Split(optsStr, ",") {
				switch strings.TrimSpace(opt) {
				case "rw":
					readOnly = false
				case "ro":
					readOnly = true
				case "no_root_squash":
					rootSquash = false
				case "root_squash":
					rootSquash = true
				}
			}
			out = append(out, NFSExport{
				Name:       "ext-" + baseName,
				Path:       expPath,
				Hosts:      host,
				ReadOnly:   readOnly,
				RootSquash: rootSquash,
				Enabled:    true,
				Managed:    false,
				SourceFile: sourceFile,
			})
		}
	}
	return out
}

func sanitizeExternalName(raw string) string {
	s := nonSafeNameCharsRe.ReplaceAllString(strings.TrimSpace(raw), "-")
	s = strings.Trim(s, "-.")
	if s == "" {
		return "share"
	}
	if len(s) > 48 {
		s = s[:48]
	}
	return s
}

func isAllowedExternalNFSFile(filePath string) bool {
	cleaned := filepath.ToSlash(filepath.Clean(filePath))
	if cleaned == filepath.ToSlash(filepath.Clean(defaultMainExports)) {
		return true
	}
	prefix := filepath.ToSlash(filepath.Clean(defaultExportsD)) + "/"
	return strings.HasPrefix(cleaned, prefix) &&
		strings.HasSuffix(strings.ToLower(cleaned), ".exports") &&
		cleaned != filepath.ToSlash(filepath.Clean(defaultNFSSnippet))
}

// RemoveNFSExportFromFile removes the matching (path, hosts) export entry from an external NFS file.
func RemoveNFSExportFromFile(filePath, expPath, hosts string) ([]byte, bool, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, false, err
	}
	updated, removed := StripNFSExportEntry(string(raw), expPath, hosts)
	if !removed {
		return raw, false, nil
	}
	_ = ensureOneTimeBackup(filePath, raw)
	if err := writeFileAtomic(filePath, []byte(updated), 0o644); err != nil {
		return raw, false, err
	}
	return raw, true, nil
}

// StripNFSExportEntry removes a specific path+hosts rule from /etc/exports formatted text.
func StripNFSExportEntry(content, expPath, hosts string) (string, bool) {
	lines := strings.Split(content, "\n")
	out := make([]string, 0, len(lines))
	removed := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			out = append(out, line)
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) < 2 || strings.Trim(fields[0], `"`) != expPath {
			out = append(out, line)
			continue
		}
		keptSpecs := make([]string, 0, len(fields)-1)
		lineHit := false
		for _, spec := range fields[1:] {
			specHost := spec
			if lp := strings.Index(spec, "("); lp >= 0 {
				specHost = spec[:lp]
			}
			if !lineHit && specHost == hosts {
				lineHit = true
				removed = true
				continue
			}
			keptSpecs = append(keptSpecs, spec)
		}
		if !lineHit {
			out = append(out, line)
			continue
		}
		if len(keptSpecs) > 0 {
			out = append(out, fields[0]+" "+strings.Join(keptSpecs, " "))
		}
	}
	if !removed {
		return content, false
	}
	return strings.TrimRight(strings.Join(out, "\n"), "\n") + "\n", true
}

func ensureOneTimeBackup(filePath string, original []byte) error {
	bak := filePath + ".mingyue.bak"
	if _, err := os.Stat(bak); err == nil {
		return nil
	}
	return writeFileAtomic(bak, original, 0o600)
}

func validateExternalSource(sourceFile string, kind string) error {
	if sourceFile == "" {
		return errors.New("缺少外部共享来源配置文件路径")
	}
	switch kind {
	case "samba":
		if !isAllowedExternalSambaFile(sourceFile) {
			return fmt.Errorf("不允许修改受保护或非法路径 %q", sourceFile)
		}
	case "nfs":
		if !isAllowedExternalNFSFile(sourceFile) {
			return fmt.Errorf("不允许修改受保护或非法路径 %q", sourceFile)
		}
	}
	return nil
}
