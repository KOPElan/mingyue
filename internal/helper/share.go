package helper

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/KOPElan/mingyue/internal/bootstrap"
)

const (
	defaultSharesStatePath = "/etc/mingyue/shares.json"
	defaultSambaSnippet    = "/etc/samba/smb.conf.d/mingyue.conf"
	defaultNFSSnippet      = "/etc/exports.d/mingyue.exports"
)

var (
	safeShareNameRe = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,64}$`)
	safeLinuxUserRe = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)
	safeNFSHostsRe  = regexp.MustCompile(`^[a-zA-Z0-9*.,:/_-]{1,256}$`)
)

// SambaShare defines one managed or discovered SMB share.
type SambaShare struct {
	Name          string `json:"name"`
	Path          string `json:"path"`
	Comment       string `json:"comment,omitempty"`
	ReadOnly      bool   `json:"read_only"`
	GuestOK       bool   `json:"guest_ok"`
	Browseable    bool   `json:"browseable"`
	ValidUsers    string `json:"valid_users,omitempty"`
	CreateMask    string `json:"create_mask,omitempty"`
	DirectoryMask string `json:"directory_mask,omitempty"`
	Enabled       bool   `json:"enabled"`
	Managed       bool   `json:"managed"`
	SourceFile    string `json:"source_file,omitempty"`
}

// SambaUser represents one Samba account from pdbedit -L.
type SambaUser struct {
	Username string `json:"username"`
}

// NFSExport defines one managed or discovered NFS export.
type NFSExport struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	Hosts      string `json:"hosts"` // e.g. "192.168.100.0/24" or "*"
	ReadOnly   bool   `json:"read_only"`
	RootSquash bool   `json:"root_squash"`
	Enabled    bool   `json:"enabled"`
	Managed    bool   `json:"managed"`
	SourceFile string `json:"source_file,omitempty"`
}

// ShareListParams controls whether non-MingYue host shares are also discovered.
type ShareListParams struct {
	IncludeExternal bool `json:"include_external,omitempty"`
}

// SambaUpsertParams carries a share definition plus optional external takeover authorization.
type SambaUpsertParams struct {
	SambaShare
	AllowExternal bool `json:"allow_external,omitempty"`
}

// NFSUpsertParams carries an NFS export definition plus optional external takeover authorization.
type NFSUpsertParams struct {
	NFSExport
	AllowExternal    bool   `json:"allow_external,omitempty"`
	OriginalPath     string `json:"original_path,omitempty"`
	OriginalHosts    string `json:"original_hosts,omitempty"`
}

// ShareDeleteParams deletes a managed share or (when AllowExternal is true) an external share entry.
type ShareDeleteParams struct {
	Name          string `json:"name"`
	AllowExternal bool   `json:"allow_external,omitempty"`
	SourceFile    string `json:"source_file,omitempty"`
	Path          string `json:"path,omitempty"`
	Hosts         string `json:"hosts,omitempty"`
}

// ShareStateFile is persisted atomically at /etc/mingyue/shares.json.
type ShareStateFile struct {
	SambaShares []SambaShare `json:"samba_shares"`
	NFSExports  []NFSExport  `json:"nfs_exports"`
}

type SambaUserUpsertParams struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type NameOnlyParams struct {
	Name string `json:"name"`
}

type SambaListResult struct {
	ServiceActive bool         `json:"service_active"`
	Shares        []SambaShare `json:"shares"`
	Users         []SambaUser  `json:"users"`
}

type NFSListResult struct {
	ServiceActive bool        `json:"service_active"`
	Exports       []NFSExport `json:"exports"`
}

var shareFileMu sync.Mutex

func (s *Server) registerShareMethods() {
	s.methods["samba.list"] = methodSpec{
		RequiredFeature: "samba",
		Handler:         handleSambaList,
	}
	s.methods["samba.upsert"] = methodSpec{
		RequiredFeature: "samba",
		Handler:         handleSambaUpsert,
	}
	s.methods["samba.delete"] = methodSpec{
		RequiredFeature: "samba",
		Handler:         handleSambaDelete,
	}
	s.methods["samba.user.upsert"] = methodSpec{
		RequiredFeature: "samba",
		Handler:         handleSambaUserUpsert,
	}
	s.methods["samba.user.delete"] = methodSpec{
		RequiredFeature: "samba",
		Handler:         handleSambaUserDelete,
	}
	s.methods["nfs.list"] = methodSpec{
		RequiredFeature: "nfs",
		Handler:         handleNFSList,
	}
	s.methods["nfs.upsert"] = methodSpec{
		RequiredFeature: "nfs",
		Handler:         handleNFSUpsert,
	}
	s.methods["nfs.delete"] = methodSpec{
		RequiredFeature: "nfs",
		Handler:         handleNFSDelete,
	}
}

func handleSambaList(ctx context.Context, raw json.RawMessage) (any, error) {
	var p ShareListParams
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &p)
	}
	shareFileMu.Lock()
	state, err := LoadShareState(defaultSharesStatePath)
	shareFileMu.Unlock()
	if err != nil {
		return nil, err
	}

	shares := make([]SambaShare, 0, len(state.SambaShares))
	managedNames := make(map[string]bool, len(state.SambaShares))
	for _, s := range state.SambaShares {
		s.Managed = true
		s.SourceFile = defaultSambaSnippet
		shares = append(shares, s)
		managedNames[strings.ToLower(s.Name)] = true
	}
	if p.IncludeExternal {
		shares = append(shares, DiscoverExternalSambaShares(managedNames)...)
	}

	active := isSystemdUnitActive(ctx, "smbd") || isSystemdUnitActive(ctx, "smb")
	users := listSambaUsers(ctx)
	return SambaListResult{
		ServiceActive: active,
		Shares:        shares,
		Users:         users,
	}, nil
}

func handleSambaUpsert(ctx context.Context, raw json.RawMessage) (any, error) {
	var p SambaUpsertParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("Samba 共享参数格式无效")
	}
	in := p.SambaShare
	if err := normalizeAndValidateSambaShare(&in); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(in.Path, 0o775); err != nil {
		return nil, fmt.Errorf("创建共享目录 %s 失败: %w", in.Path, err)
	}

	shareFileMu.Lock()
	defer shareFileMu.Unlock()

	// If taking over an external share, strip it from the external config file first (with rollback snapshot).
	var extFile string
	var oldExtBytes []byte
	var extRemoved bool
	if p.SourceFile != "" && filepath.Clean(p.SourceFile) != filepath.Clean(defaultSambaSnippet) {
		if !p.AllowExternal {
			return nil, errors.New("当前未开启「纳管系统外部共享」，请在「系统设置 → 应用设置」中开启后再编辑外部共享")
		}
		if err := validateExternalSource(p.SourceFile, "samba"); err != nil {
			return nil, err
		}
		var err error
		oldExtBytes, extRemoved, err = RemoveSambaSectionFromFile(p.SourceFile, in.Name)
		if err != nil {
			return nil, fmt.Errorf("从外部配置文件迁移共享失败: %w", err)
		}
		extFile = p.SourceFile
	}

	in.Managed = true
	in.SourceFile = defaultSambaSnippet

	oldStateBytes, _ := os.ReadFile(defaultSharesStatePath)
	oldSnippetBytes, _ := os.ReadFile(defaultSambaSnippet)

	state, err := LoadShareState(defaultSharesStatePath)
	if err != nil {
		if extRemoved {
			restoreSnapshot(extFile, oldExtBytes, 0o644)
		}
		return nil, err
	}

	updated := false
	for i := range state.SambaShares {
		if strings.EqualFold(state.SambaShares[i].Name, in.Name) {
			state.SambaShares[i] = in
			updated = true
			break
		}
	}
	if !updated {
		state.SambaShares = append(state.SambaShares, in)
	}
	sort.Slice(state.SambaShares, func(i, j int) bool { return state.SambaShares[i].Name < state.SambaShares[j].Name })

	if err := applySambaStateWithRollback(ctx, state, oldStateBytes, oldSnippetBytes); err != nil {
		if extRemoved {
			restoreSnapshot(extFile, oldExtBytes, 0o644)
		}
		return nil, err
	}
	return in, nil
}

func handleSambaDelete(ctx context.Context, raw json.RawMessage) (any, error) {
	var p ShareDeleteParams
	if err := json.Unmarshal(raw, &p); err != nil || !safeShareNameRe.MatchString(p.Name) {
		return nil, errors.New("共享名称无效")
	}

	shareFileMu.Lock()
	defer shareFileMu.Unlock()

	// Deleting an external Samba share directly from its source config file when explicitly enabled.
	if p.SourceFile != "" && filepath.Clean(p.SourceFile) != filepath.Clean(defaultSambaSnippet) {
		if !p.AllowExternal {
			return nil, errors.New("当前未开启「纳管系统外部共享」，无法删除外部配置中的共享")
		}
		if err := validateExternalSource(p.SourceFile, "samba"); err != nil {
			return nil, err
		}
		oldExtBytes, removed, err := RemoveSambaSectionFromFile(p.SourceFile, p.Name)
		if err != nil {
			return nil, fmt.Errorf("移除外部共享失败: %w", err)
		}
		if !removed {
			return nil, fmt.Errorf("未在 %s 中找到共享 %q", p.SourceFile, p.Name)
		}
		if bootstrap.CommandExists("testparm") {
			if out, err := exec.CommandContext(ctx, "testparm", "-s").CombinedOutput(); err != nil {
				restoreSnapshot(p.SourceFile, oldExtBytes, 0o644)
				return nil, fmt.Errorf("Samba 配置校验失败，已自动回滚: %s", strings.TrimSpace(string(out)))
			}
		}
		reloadSambaService(ctx)
		return map[string]any{"ok": true, "name": p.Name}, nil
	}

	oldStateBytes, _ := os.ReadFile(defaultSharesStatePath)
	oldSnippetBytes, _ := os.ReadFile(defaultSambaSnippet)

	state, err := LoadShareState(defaultSharesStatePath)
	if err != nil {
		return nil, err
	}
	next := make([]SambaShare, 0, len(state.SambaShares))
	found := false
	for _, s := range state.SambaShares {
		if strings.EqualFold(s.Name, p.Name) {
			found = true
			continue
		}
		next = append(next, s)
	}
	if !found {
		return nil, fmt.Errorf("未找到共享 %q", p.Name)
	}
	state.SambaShares = next

	if err := applySambaStateWithRollback(ctx, state, oldStateBytes, oldSnippetBytes); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "name": p.Name}, nil
}

func handleSambaUserUpsert(ctx context.Context, raw json.RawMessage) (any, error) {
	var p SambaUserUpsertParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("参数格式无效")
	}
	p.Username = strings.TrimSpace(p.Username)
	if !safeLinuxUserRe.MatchString(p.Username) {
		return nil, errors.New("Samba 用户名不合法（仅允许小写字母、数字、下划线和短横线）")
	}
	if len(p.Password) < 4 || strings.ContainsAny(p.Password, "\n\r\x00") {
		return nil, errors.New("Samba 密码长度需至少 4 位且不能包含换行")
	}

	// Ensure corresponding Linux account exists (nologin) so smbpasswd -a succeeds seamlessly.
	if err := exec.CommandContext(ctx, "id", "-u", p.Username).Run(); err != nil {
		if out, addErr := exec.CommandContext(ctx, "useradd", "--no-create-home", "--shell", "/usr/sbin/nologin", p.Username).CombinedOutput(); addErr != nil {
			return nil, fmt.Errorf("自动创建系统基础账号 %s 失败: %s", p.Username, strings.TrimSpace(string(out)))
		}
	}

	cmd := exec.CommandContext(ctx, "smbpasswd", "-a", "-s", p.Username)
	cmd.Stdin = bytes.NewBufferString(p.Password + "\n" + p.Password + "\n")
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("配置 Samba 账号密码失败: %s", strings.TrimSpace(string(out)))
	}
	_ = exec.CommandContext(ctx, "smbpasswd", "-e", p.Username).Run()
	return map[string]any{"ok": true, "username": p.Username}, nil
}

func handleSambaUserDelete(ctx context.Context, raw json.RawMessage) (any, error) {
	var p NameOnlyParams
	if err := json.Unmarshal(raw, &p); err != nil || !safeLinuxUserRe.MatchString(p.Name) {
		return nil, errors.New("用户名无效")
	}
	if out, err := exec.CommandContext(ctx, "smbpasswd", "-x", p.Name).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("删除 Samba 账号失败: %s", strings.TrimSpace(string(out)))
	}
	return map[string]any{"ok": true, "username": p.Name}, nil
}

func handleNFSList(ctx context.Context, raw json.RawMessage) (any, error) {
	var p ShareListParams
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &p)
	}
	shareFileMu.Lock()
	state, err := LoadShareState(defaultSharesStatePath)
	shareFileMu.Unlock()
	if err != nil {
		return nil, err
	}
	exports := make([]NFSExport, 0, len(state.NFSExports))
	for _, e := range state.NFSExports {
		e.Managed = true
		e.SourceFile = defaultNFSSnippet
		exports = append(exports, e)
	}
	if p.IncludeExternal {
		exports = append(exports, DiscoverExternalNFSExports(exports)...)
	}
	active := isSystemdUnitActive(ctx, "nfs-kernel-server") || isSystemdUnitActive(ctx, "nfs-server")
	return NFSListResult{
		ServiceActive: active,
		Exports:       exports,
	}, nil
}

func handleNFSUpsert(ctx context.Context, raw json.RawMessage) (any, error) {
	var p NFSUpsertParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("NFS 导出参数格式无效")
	}
	in := p.NFSExport
	if err := normalizeAndValidateNFSExport(&in); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(in.Path, 0o755); err != nil {
		return nil, fmt.Errorf("创建导出目录 %s 失败: %w", in.Path, err)
	}

	shareFileMu.Lock()
	defer shareFileMu.Unlock()

	var extFile string
	var oldExtBytes []byte
	var extRemoved bool
	if p.SourceFile != "" && filepath.Clean(p.SourceFile) != filepath.Clean(defaultNFSSnippet) {
		if !p.AllowExternal {
			return nil, errors.New("当前未开启「纳管系统外部共享」，请在「系统设置 → 应用设置」中开启后再编辑外部导出")
		}
		if err := validateExternalSource(p.SourceFile, "nfs"); err != nil {
			return nil, err
		}
		origPath := p.OriginalPath
		if origPath == "" {
			origPath = in.Path
		}
		origHosts := p.OriginalHosts
		if origHosts == "" {
			origHosts = in.Hosts
		}
		var err error
		oldExtBytes, extRemoved, err = RemoveNFSExportFromFile(p.SourceFile, origPath, origHosts)
		if err != nil {
			return nil, fmt.Errorf("迁移外部 NFS 导出失败: %w", err)
		}
		extFile = p.SourceFile
	}

	in.Managed = true
	in.SourceFile = defaultNFSSnippet

	oldStateBytes, _ := os.ReadFile(defaultSharesStatePath)
	oldSnippetBytes, _ := os.ReadFile(defaultNFSSnippet)

	state, err := LoadShareState(defaultSharesStatePath)
	if err != nil {
		if extRemoved {
			restoreSnapshot(extFile, oldExtBytes, 0o644)
		}
		return nil, err
	}
	updated := false
	for i := range state.NFSExports {
		if strings.EqualFold(state.NFSExports[i].Name, in.Name) {
			state.NFSExports[i] = in
			updated = true
			break
		}
	}
	if !updated {
		state.NFSExports = append(state.NFSExports, in)
	}
	sort.Slice(state.NFSExports, func(i, j int) bool { return state.NFSExports[i].Name < state.NFSExports[j].Name })

	if err := applyNFSStateWithRollback(ctx, state, oldStateBytes, oldSnippetBytes); err != nil {
		if extRemoved {
			restoreSnapshot(extFile, oldExtBytes, 0o644)
		}
		return nil, err
	}
	return in, nil
}

func handleNFSDelete(ctx context.Context, raw json.RawMessage) (any, error) {
	var p ShareDeleteParams
	if err := json.Unmarshal(raw, &p); err != nil || !safeShareNameRe.MatchString(p.Name) {
		return nil, errors.New("导出名称无效")
	}

	shareFileMu.Lock()
	defer shareFileMu.Unlock()

	if p.SourceFile != "" && filepath.Clean(p.SourceFile) != filepath.Clean(defaultNFSSnippet) {
		if !p.AllowExternal {
			return nil, errors.New("当前未开启「纳管系统外部共享」，无法删除外部配置中的导出")
		}
		if err := validateExternalSource(p.SourceFile, "nfs"); err != nil {
			return nil, err
		}
		oldExtBytes, removed, err := RemoveNFSExportFromFile(p.SourceFile, p.Path, p.Hosts)
		if err != nil {
			return nil, fmt.Errorf("移除外部 NFS 导出失败: %w", err)
		}
		if !removed {
			return nil, fmt.Errorf("未在 %s 中找到对应导出条目", p.SourceFile)
		}
		if bootstrap.CommandExists("exportfs") {
			if out, err := exec.CommandContext(ctx, "exportfs", "-ra").CombinedOutput(); err != nil {
				restoreSnapshot(p.SourceFile, oldExtBytes, 0o644)
				return nil, fmt.Errorf("重载 NFS 导出失败，已自动回滚: %s", strings.TrimSpace(string(out)))
			}
		}
		return map[string]any{"ok": true, "name": p.Name}, nil
	}

	oldStateBytes, _ := os.ReadFile(defaultSharesStatePath)
	oldSnippetBytes, _ := os.ReadFile(defaultNFSSnippet)

	state, err := LoadShareState(defaultSharesStatePath)
	if err != nil {
		return nil, err
	}
	next := make([]NFSExport, 0, len(state.NFSExports))
	found := false
	for _, e := range state.NFSExports {
		if strings.EqualFold(e.Name, p.Name) {
			found = true
			continue
		}
		next = append(next, e)
	}
	if !found {
		return nil, fmt.Errorf("未找到 NFS 导出 %q", p.Name)
	}
	state.NFSExports = next

	if err := applyNFSStateWithRollback(ctx, state, oldStateBytes, oldSnippetBytes); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "name": p.Name}, nil
}

// RenderSambaSnippet generates the isolated /etc/samba/smb.conf.d/mingyue.conf content.
func RenderSambaSnippet(shares []SambaShare) string {
	var b strings.Builder
	b.WriteString("# Managed by MingYue — do not edit manually\n\n")
	for _, s := range shares {
		if !s.Enabled {
			continue
		}
		b.WriteString(fmt.Sprintf("[%s]\n", s.Name))
		b.WriteString(fmt.Sprintf("   path = %s\n", s.Path))
		if s.Comment != "" {
			b.WriteString(fmt.Sprintf("   comment = %s\n", s.Comment))
		}
		b.WriteString(fmt.Sprintf("   browseable = %s\n", yesNo(s.Browseable)))
		b.WriteString(fmt.Sprintf("   read only = %s\n", yesNo(s.ReadOnly)))
		b.WriteString(fmt.Sprintf("   guest ok = %s\n", yesNo(s.GuestOK)))
		if s.ValidUsers != "" {
			b.WriteString(fmt.Sprintf("   valid users = %s\n", s.ValidUsers))
		}
		if s.CreateMask != "" {
			b.WriteString(fmt.Sprintf("   create mask = %s\n", s.CreateMask))
		}
		if s.DirectoryMask != "" {
			b.WriteString(fmt.Sprintf("   directory mask = %s\n", s.DirectoryMask))
		}
		b.WriteString("\n")
	}
	return b.String()
}

// RenderNFSSnippet generates the isolated /etc/exports.d/mingyue.exports content.
func RenderNFSSnippet(exports []NFSExport) string {
	var b strings.Builder
	b.WriteString("# Managed by MingYue — do not edit manually\n")
	for _, e := range exports {
		if !e.Enabled {
			continue
		}
		rw := "rw"
		if e.ReadOnly {
			rw = "ro"
		}
		squash := "no_root_squash"
		if e.RootSquash {
			squash = "root_squash"
		}
		b.WriteString(fmt.Sprintf("%s %s(%s,sync,no_subtree_check,%s)\n", e.Path, e.Hosts, rw, squash))
	}
	return b.String()
}

func LoadShareState(path string) (*ShareStateFile, error) {
	st := &ShareStateFile{
		SambaShares: []SambaShare{},
		NFSExports:  []NFSExport{},
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return st, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return st, nil
	}
	if err := json.Unmarshal(data, st); err != nil {
		return nil, err
	}
	if st.SambaShares == nil {
		st.SambaShares = []SambaShare{}
	}
	if st.NFSExports == nil {
		st.NFSExports = []NFSExport{}
	}
	return st, nil
}

func saveShareState(path string, st *ShareStateFile) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writeFileAtomic(path, data, 0o640)
}

func applySambaStateWithRollback(ctx context.Context, st *ShareStateFile, oldState, oldSnippet []byte) error {
	rollback := func() {
		restoreSnapshot(defaultSharesStatePath, oldState, 0o640)
		restoreSnapshot(defaultSambaSnippet, oldSnippet, 0o644)
	}

	if err := saveShareState(defaultSharesStatePath, st); err != nil {
		return err
	}
	if err := writeFileAtomic(defaultSambaSnippet, []byte(RenderSambaSnippet(st.SambaShares)), 0o644); err != nil {
		rollback()
		return err
	}
	if bootstrap.CommandExists("testparm") {
		if out, err := exec.CommandContext(ctx, "testparm", "-s").CombinedOutput(); err != nil {
			rollback()
			return fmt.Errorf("Samba 配置校验 (testparm) 失败，已自动回滚: %s", strings.TrimSpace(string(out)))
		}
	}
	if bootstrap.CommandExists("smbcontrol") {
		if out, err := exec.CommandContext(ctx, "smbcontrol", "all", "reload-config").CombinedOutput(); err != nil {
			// Fallback to systemctl reload smbd if smbcontrol complains about no running workers.
			if reloadErr := exec.CommandContext(ctx, "systemctl", "reload-or-restart", "smbd").Run(); reloadErr != nil {
				rollback()
				return fmt.Errorf("重载 Samba 服务失败，已自动回滚: %s", strings.TrimSpace(string(out)))
			}
		}
	}
	return nil
}

func applyNFSStateWithRollback(ctx context.Context, st *ShareStateFile, oldState, oldSnippet []byte) error {
	rollback := func() {
		restoreSnapshot(defaultSharesStatePath, oldState, 0o640)
		restoreSnapshot(defaultNFSSnippet, oldSnippet, 0o644)
	}

	if err := saveShareState(defaultSharesStatePath, st); err != nil {
		return err
	}
	if err := writeFileAtomic(defaultNFSSnippet, []byte(RenderNFSSnippet(st.NFSExports)), 0o644); err != nil {
		rollback()
		return err
	}
	if bootstrap.CommandExists("exportfs") {
		if out, err := exec.CommandContext(ctx, "exportfs", "-ra").CombinedOutput(); err != nil {
			rollback()
			return fmt.Errorf("重载 NFS 导出 (exportfs -ra) 失败，已自动回滚: %s", strings.TrimSpace(string(out)))
		}
	}
	return nil
}

func reloadSambaService(ctx context.Context) {
	if bootstrap.CommandExists("smbcontrol") {
		if err := exec.CommandContext(ctx, "smbcontrol", "all", "reload-config").Run(); err == nil {
			return
		}
	}
	if bootstrap.CommandExists("systemctl") {
		_ = exec.CommandContext(ctx, "systemctl", "reload-or-restart", "smbd").Run()
	}
}

func restoreSnapshot(path string, old []byte, perm os.FileMode) {
	if len(old) == 0 {
		_ = os.Remove(path)
		return
	}
	_ = writeFileAtomic(path, old, perm)
}

func normalizeAndValidateSambaShare(s *SambaShare) error {
	s.Name = strings.TrimSpace(s.Name)
	s.Path = filepath.Clean(strings.TrimSpace(s.Path))
	s.Comment = strings.TrimSpace(s.Comment)
	s.ValidUsers = strings.TrimSpace(s.ValidUsers)
	if !safeShareNameRe.MatchString(s.Name) {
		return errors.New("共享名称仅允许字母、数字、点、下划线和短横线")
	}
	lower := strings.ToLower(s.Name)
	if lower == "global" || lower == "homes" || lower == "printers" {
		return errors.New("共享名称不能使用 Samba 保留字 (global/homes/printers)")
	}
	if !filepath.IsAbs(s.Path) || s.Path == "/" || strings.ContainsAny(s.Path, "\n\r\x00") {
		return errors.New("共享路径必须是合法的绝对目录路径（且不能是 /）")
	}
	if strings.ContainsAny(s.Comment+s.ValidUsers, "\n\r\x00") {
		return errors.New("备注或允许用户列表不能包含换行符")
	}
	if s.CreateMask == "" {
		s.CreateMask = "0664"
	}
	if s.DirectoryMask == "" {
		s.DirectoryMask = "0775"
	}
	return nil
}

func normalizeAndValidateNFSExport(e *NFSExport) error {
	e.Name = strings.TrimSpace(e.Name)
	e.Path = filepath.Clean(strings.TrimSpace(e.Path))
	e.Hosts = strings.TrimSpace(e.Hosts)
	if !safeShareNameRe.MatchString(e.Name) {
		return errors.New("导出名称仅允许字母、数字、点、下划线和短横线")
	}
	if !filepath.IsAbs(e.Path) || e.Path == "/" || strings.ContainsAny(e.Path, " \t\n\r\x00") {
		return errors.New("导出路径必须是无空格的绝对目录路径（且不能是 /）")
	}
	if e.Hosts == "" {
		e.Hosts = "*"
	}
	if !safeNFSHostsRe.MatchString(e.Hosts) {
		return errors.New("允许客户端网段格式无效（示例：192.168.100.0/24 或 *）")
	}
	return nil
}

func listSambaUsers(ctx context.Context) []SambaUser {
	out, err := exec.CommandContext(ctx, "pdbedit", "-L").Output()
	if err != nil {
		return []SambaUser{}
	}
	users := make([]SambaUser, 0)
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		name, _, ok := strings.Cut(line, ":")
		if ok && name != "" {
			users = append(users, SambaUser{Username: name})
		}
	}
	return users
}

func isSystemdUnitActive(ctx context.Context, unit string) bool {
	if !bootstrap.CommandExists("systemctl") {
		return false
	}
	return exec.CommandContext(ctx, "systemctl", "is-active", "--quiet", unit).Run() == nil
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
