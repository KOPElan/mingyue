package helper

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/KOPElan/mingyue/internal/bootstrap"
)

const (
	defaultFstabPath     = "/etc/fstab"
	defaultCIFSCredsDir  = "/etc/mingyue/cifs-credentials"
	managedBlockComment  = "# Managed by MingYue"
)

var (
	safeBlockDeviceRe = regexp.MustCompile(`^/dev/(sd[a-z]+|nvme\d+n\d+|vd[a-z]+|hd[a-z]+|xvd[a-z]+)$`)
	safeMountOptRe    = regexp.MustCompile(`^[a-zA-Z0-9_=.,:/@-]*$`)
)

// DiskMountParams defines the strongly-typed payload for disk.mount.
type DiskMountParams struct {
	Kind       string `json:"kind"` // local | cifs | nfs
	Source     string `json:"source"`
	MountPoint string `json:"mount_point"`
	FSType     string `json:"fs_type,omitempty"`
	ReadOnly   bool   `json:"read_only,omitempty"`
	Options    string `json:"options,omitempty"`
	Username   string `json:"username,omitempty"`
	Password   string `json:"password,omitempty"`
	Domain     string `json:"domain,omitempty"`
	Persistent bool   `json:"persistent,omitempty"`
	ChownUser  string `json:"chown_user,omitempty"`
}

// DiskUmountParams defines the payload for disk.umount.
type DiskUmountParams struct {
	MountPoint  string `json:"mount_point"`
	RemoveFstab bool   `json:"remove_fstab,omitempty"`
}

// DiskDeviceParams targets a physical disk for SMART or power control.
type DiskDeviceParams struct {
	Device string `json:"device"`
}

// DiskPowerSetParams targets a physical disk power state change.
type DiskPowerSetParams struct {
	Device string `json:"device"`
	Action string `json:"action"` // standby | sleep
}

// SmartAttribute summarizes one ATA/NVMe SMART attribute row.
type SmartAttribute struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Value int    `json:"value"`
	Worst int    `json:"worst"`
	Raw   string `json:"raw"`
}

// SmartInfo is returned by disk.smart.
type SmartInfo struct {
	Device       string           `json:"device"`
	Model        string           `json:"model"`
	Serial       string           `json:"serial"`
	HealthOK     bool             `json:"health_ok"`
	TemperatureC int              `json:"temperature_c"`
	PowerOnHours int64            `json:"power_on_hours"`
	PowerCycles  int64            `json:"power_cycles"`
	Attributes   []SmartAttribute `json:"attributes"`
}

// DiskPowerInfo is returned by disk.power.get.
type DiskPowerInfo struct {
	Device    string `json:"device"`
	PowerMode string `json:"power_mode"` // active/idle | standby | sleeping | unknown
}

func (s *Server) registerDiskMethods() {
	s.methods["disk.mount"] = methodSpec{
		RequiredFeature: "disk",
		Handler:         handleDiskMount,
	}
	s.methods["disk.umount"] = methodSpec{
		RequiredFeature: "disk",
		Handler:         handleDiskUmount,
	}
	s.methods["disk.smart"] = methodSpec{
		RequiredFeature: "disk",
		Handler:         handleDiskSmart,
	}
	s.methods["disk.power.get"] = methodSpec{
		RequiredFeature: "disk",
		Handler:         handleDiskPowerGet,
	}
	s.methods["disk.power.set"] = methodSpec{
		RequiredFeature: "disk",
		Handler:         handleDiskPowerSet,
	}
}

func handleDiskMount(ctx context.Context, raw json.RawMessage) (any, error) {
	var p DiskMountParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("挂载参数格式无效")
	}

	p.Kind = strings.ToLower(strings.TrimSpace(p.Kind))
	p.Source = strings.TrimSpace(p.Source)
	p.MountPoint = filepath.Clean(strings.TrimSpace(p.MountPoint))
	p.FSType = strings.TrimSpace(p.FSType)
	p.Options = strings.TrimSpace(p.Options)

	if err := validateMountParams(p); err != nil {
		return nil, err
	}

	if err := os.MkdirAll(p.MountPoint, 0o755); err != nil {
		return nil, fmt.Errorf("创建挂载目录 %s 失败: %w", p.MountPoint, err)
	}

	var mountArgs []string
	var fstabFSType, fstabOpts, credFile string

	switch p.Kind {
	case "cifs":
		src := normalizeCIFSSource(p.Source)
		p.Source = src
		fstabFSType = "cifs"

		opts := make([]string, 0, 5)
		if p.ReadOnly {
			opts = append(opts, "ro")
		}
		if p.Options != "" {
			opts = append(opts, p.Options)
		}

		if p.Username != "" {
			cf, err := writeCIFSCredFile(defaultCIFSCredsDir, p.MountPoint, p.Username, p.Password, p.Domain)
			if err != nil {
				return nil, fmt.Errorf("写入 CIFS 凭据文件失败: %w", err)
			}
			credFile = cf
			if !p.Persistent {
				defer os.Remove(credFile)
			}
			opts = append(opts, "credentials="+credFile)
		} else {
			opts = append(opts, "guest")
		}

		// Map CIFS file ownership to daily user if provided.
		if p.ChownUser != "" {
			if u, err := user.Lookup(p.ChownUser); err == nil {
				opts = append(opts, "uid="+u.Uid, "gid="+u.Gid)
			}
		}

		fstabOpts = strings.Join(append(append([]string{}, opts...), "_netdev", "nofail"), ",")
		mountArgs = []string{"-t", "cifs", "-o", strings.Join(opts, ","), p.Source, p.MountPoint}

	case "nfs":
		fstabFSType = "nfs"
		opts := make([]string, 0, 3)
		if p.ReadOnly {
			opts = append(opts, "ro")
		}
		if p.Options != "" {
			opts = append(opts, p.Options)
		}
		mountArgs = []string{"-t", "nfs"}
		if len(opts) > 0 {
			mountArgs = append(mountArgs, "-o", strings.Join(opts, ","))
			fstabOpts = strings.Join(append(opts, "_netdev", "nofail"), ",")
		} else {
			fstabOpts = "defaults,_netdev,nofail"
		}
		mountArgs = append(mountArgs, p.Source, p.MountPoint)

	default: // local
		fstabFSType = p.FSType
		if fstabFSType == "" {
			fstabFSType = "auto"
		}
		opts := make([]string, 0, 3)
		if p.ReadOnly {
			opts = append(opts, "ro")
		}
		if p.Options != "" {
			opts = append(opts, p.Options)
		}
		mountArgs = []string{}
		if fstabFSType != "auto" {
			mountArgs = append(mountArgs, "-t", fstabFSType)
		}
		if len(opts) > 0 {
			mountArgs = append(mountArgs, "-o", strings.Join(opts, ","))
			fstabOpts = strings.Join(append(opts, "nofail"), ",")
		} else {
			fstabOpts = "defaults,nofail"
		}
		mountArgs = append(mountArgs, p.Source, p.MountPoint)
	}

	if out, err := exec.CommandContext(ctx, "mount", mountArgs...).CombinedOutput(); err != nil {
		if credFile != "" && p.Persistent {
			_ = os.Remove(credFile)
		}
		return nil, fmt.Errorf("挂载失败: %s", strings.TrimSpace(string(out)))
	}

	// Align local disk mount root ownership to the daily MingYue user so File Manager can write cleanly.
	if p.Kind == "local" && p.ChownUser != "" && !p.ReadOnly {
		if u, err := user.Lookup(p.ChownUser); err == nil {
			uid, _ := strconv.Atoi(u.Uid)
			gid, _ := strconv.Atoi(u.Gid)
			_ = os.Chown(p.MountPoint, uid, gid)
		}
	}

	if p.Persistent {
		entry := fmt.Sprintf("%s %s %s %s 0 0", p.Source, p.MountPoint, fstabFSType, fstabOpts)
		if err := UpsertFstabManagedEntry(defaultFstabPath, p.MountPoint, entry); err != nil {
			return nil, fmt.Errorf("挂载成功，但写入 /etc/fstab 持久化托管块失败: %w", err)
		}
	}

	return map[string]any{
		"ok":          true,
		"mount_point": p.MountPoint,
		"persistent":  p.Persistent,
	}, nil
}

func handleDiskUmount(ctx context.Context, raw json.RawMessage) (any, error) {
	var p DiskUmountParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("卸载参数格式无效")
	}
	mp := filepath.Clean(strings.TrimSpace(p.MountPoint))
	if !isAllowedMountTarget(mp) {
		return nil, fmt.Errorf("安全保护：禁止卸载系统关键路径 %s", mp)
	}

	if out, err := exec.CommandContext(ctx, "umount", mp).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("卸载 %s 失败: %s", mp, strings.TrimSpace(string(out)))
	}

	if p.RemoveFstab {
		_ = RemoveFstabManagedEntry(defaultFstabPath, mp)
		_ = os.Remove(cifsCredPathForMount(defaultCIFSCredsDir, mp))
	}

	return map[string]any{"ok": true, "mount_point": mp}, nil
}

func handleDiskSmart(ctx context.Context, raw json.RawMessage) (any, error) {
	var p DiskDeviceParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("参数格式无效")
	}
	dev := strings.TrimSpace(p.Device)
	if !safeBlockDeviceRe.MatchString(dev) {
		return nil, fmt.Errorf("非法的块设备路径 %q（仅支持物理整盘如 /dev/sda 或 /dev/nvme0n1）", dev)
	}
	if !bootstrap.CommandExists("smartctl") {
		return nil, errors.New("未安装 smartctl，请先在终端执行: sudo mingyue feature enable disk")
	}

	// smartctl returns bitmask exit codes even when outputting valid JSON telemetry.
	out, runErr := exec.CommandContext(ctx, "smartctl", "-j", "-i", "-H", "-A", dev).Output()
	if len(out) == 0 && runErr != nil {
		return nil, fmt.Errorf("读取 %s SMART 信息失败: %v", dev, runErr)
	}
	return ParseSmartctlJSON(dev, out)
}

func handleDiskPowerGet(ctx context.Context, raw json.RawMessage) (any, error) {
	var p DiskDeviceParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("参数格式无效")
	}
	dev := strings.TrimSpace(p.Device)
	if !safeBlockDeviceRe.MatchString(dev) {
		return nil, fmt.Errorf("非法的块设备路径 %q", dev)
	}
	if !bootstrap.CommandExists("hdparm") {
		return nil, errors.New("未安装 hdparm，请先执行: sudo mingyue feature enable disk")
	}
	out, err := exec.CommandContext(ctx, "hdparm", "-C", dev).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("查询电源状态失败: %s", strings.TrimSpace(string(out)))
	}
	lower := strings.ToLower(string(out))
	mode := "unknown"
	switch {
	case strings.Contains(lower, "active/idle"):
		mode = "active/idle"
	case strings.Contains(lower, "standby"):
		mode = "standby"
	case strings.Contains(lower, "sleeping"):
		mode = "sleeping"
	}
	return DiskPowerInfo{Device: dev, PowerMode: mode}, nil
}

func handleDiskPowerSet(ctx context.Context, raw json.RawMessage) (any, error) {
	var p DiskPowerSetParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("参数格式无效")
	}
	dev := strings.TrimSpace(p.Device)
	if !safeBlockDeviceRe.MatchString(dev) {
		return nil, fmt.Errorf("非法的块设备路径 %q", dev)
	}
	if !bootstrap.CommandExists("hdparm") {
		return nil, errors.New("未安装 hdparm，请先执行: sudo mingyue feature enable disk")
	}
	var flag string
	switch p.Action {
	case "standby":
		flag = "-y"
	case "sleep":
		flag = "-Y"
	default:
		return nil, fmt.Errorf("不支持的电源动作 %q（仅支持 standby / sleep）", p.Action)
	}
	out, err := exec.CommandContext(ctx, "hdparm", flag, dev).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("执行磁盘休眠失败: %s", strings.TrimSpace(string(out)))
	}
	return map[string]any{"ok": true, "device": dev, "action": p.Action}, nil
}

// ParseSmartctlJSON parses `smartctl -j -i -H -A` JSON for both ATA/SATA and NVMe drives.
func ParseSmartctlJSON(device string, data []byte) (*SmartInfo, error) {
	var raw struct {
		ModelName    string `json:"model_name"`
		SerialNumber string `json:"serial_number"`
		SmartStatus  *struct {
			Passed bool `json:"passed"`
		} `json:"smart_status"`
		Temperature *struct {
			Current int `json:"current"`
		} `json:"temperature"`
		PowerOnTime *struct {
			Hours int64 `json:"hours"`
		} `json:"power_on_time"`
		PowerCycleCount int64 `json:"power_cycle_count"`
		ATAAttributes   *struct {
			Table []struct {
				ID    int    `json:"id"`
				Name  string `json:"name"`
				Value int    `json:"value"`
				Worst int    `json:"worst"`
				Raw   struct {
					String string `json:"string"`
				} `json:"raw"`
			} `json:"table"`
		} `json:"ata_smart_attributes"`
		NVMeLog *struct {
			Temperature     int   `json:"temperature"`
			PowerOnHours    int64 `json:"power_on_hours"`
			PowerCycles     int64 `json:"power_cycles"`
			PercentageUsed  int   `json:"percentage_used"`
			AvailableSpare  int   `json:"available_spare"`
			MediaErrors     int64 `json:"media_errors"`
		} `json:"nvme_smart_health_information_log"`
	}

	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("解析 smartctl 输出失败: %w", err)
	}

	info := &SmartInfo{
		Device:       device,
		Model:        raw.ModelName,
		Serial:       raw.SerialNumber,
		HealthOK:     true,
		PowerCycles:  raw.PowerCycleCount,
		Attributes:   []SmartAttribute{},
	}
	if raw.SmartStatus != nil {
		info.HealthOK = raw.SmartStatus.Passed
	}
	if raw.Temperature != nil {
		info.TemperatureC = raw.Temperature.Current
	}
	if raw.PowerOnTime != nil {
		info.PowerOnHours = raw.PowerOnTime.Hours
	}

	if raw.ATAAttributes != nil {
		for _, a := range raw.ATAAttributes.Table {
			info.Attributes = append(info.Attributes, SmartAttribute{
				ID:    a.ID,
				Name:  a.Name,
				Value: a.Value,
				Worst: a.Worst,
				Raw:   a.Raw.String,
			})
		}
	} else if raw.NVMeLog != nil {
		if info.TemperatureC == 0 {
			info.TemperatureC = raw.NVMeLog.Temperature
		}
		if info.PowerOnHours == 0 {
			info.PowerOnHours = raw.NVMeLog.PowerOnHours
		}
		if info.PowerCycles == 0 {
			info.PowerCycles = raw.NVMeLog.PowerCycles
		}
		info.Attributes = append(info.Attributes,
			SmartAttribute{ID: 1, Name: "NVMe_Available_Spare", Value: raw.NVMeLog.AvailableSpare, Worst: raw.NVMeLog.AvailableSpare, Raw: fmt.Sprintf("%d%%", raw.NVMeLog.AvailableSpare)},
			SmartAttribute{ID: 2, Name: "NVMe_Percentage_Used", Value: raw.NVMeLog.PercentageUsed, Worst: raw.NVMeLog.PercentageUsed, Raw: fmt.Sprintf("%d%%", raw.NVMeLog.PercentageUsed)},
			SmartAttribute{ID: 3, Name: "NVMe_Media_Errors", Value: 0, Worst: 0, Raw: strconv.FormatInt(raw.NVMeLog.MediaErrors, 10)},
		)
	}
	return info, nil
}

// UpsertFstabManagedEntry atomically inserts or replaces a mount entry strictly inside
// MingYue's fenced block in /etc/fstab, leaving all host OS entries untouched.
func UpsertFstabManagedEntry(fstabPath, mountPoint, entryLine string) error {
	if _, err := bootstrap.EnsureFstabManagedBlock(fstabPath); err != nil {
		return err
	}
	raw, err := os.ReadFile(fstabPath)
	if err != nil {
		return err
	}
	lines := strings.Split(string(raw), "\n")
	beginIdx, endIdx := findFstabMarkers(lines)
	if beginIdx < 0 || endIdx < 0 || endIdx <= beginIdx {
		return errors.New("/etc/fstab 中未找到有效的 MingYue 托管区块")
	}

	managed := make([]string, 0)
	replaced := false
	for _, line := range lines[beginIdx+1 : endIdx] {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) >= 2 && fields[1] == mountPoint {
			managed = append(managed, entryLine)
			replaced = true
		} else {
			managed = append(managed, line)
		}
	}
	if !replaced {
		managed = append(managed, entryLine)
	}

	var out []string
	out = append(out, lines[:beginIdx+1]...)
	out = append(out, managed...)
	out = append(out, lines[endIdx:]...)

	content := strings.TrimRight(strings.Join(out, "\n"), "\n") + "\n"
	return writeFileAtomic(fstabPath, []byte(content), 0o644)
}

// RemoveFstabManagedEntry deletes a mount entry strictly inside MingYue's managed fstab block.
func RemoveFstabManagedEntry(fstabPath, mountPoint string) error {
	raw, err := os.ReadFile(fstabPath)
	if err != nil {
		return err
	}
	lines := strings.Split(string(raw), "\n")
	beginIdx, endIdx := findFstabMarkers(lines)
	if beginIdx < 0 || endIdx < 0 || endIdx <= beginIdx {
		return nil
	}

	managed := make([]string, 0)
	for _, line := range lines[beginIdx+1 : endIdx] {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) >= 2 && fields[1] == mountPoint {
			continue
		}
		if strings.TrimSpace(line) != "" {
			managed = append(managed, line)
		}
	}

	var out []string
	out = append(out, lines[:beginIdx+1]...)
	out = append(out, managed...)
	out = append(out, lines[endIdx:]...)

	content := strings.TrimRight(strings.Join(out, "\n"), "\n") + "\n"
	return writeFileAtomic(fstabPath, []byte(content), 0o644)
}

func findFstabMarkers(lines []string) (beginIdx, endIdx int) {
	beginIdx, endIdx = -1, -1
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if t == bootstrap.FstabBeginMarker && beginIdx == -1 {
			beginIdx = i
		} else if t == bootstrap.FstabEndMarker && beginIdx != -1 {
			endIdx = i
			break
		}
	}
	return beginIdx, endIdx
}

func validateMountParams(p DiskMountParams) error {
	if p.Kind != "local" && p.Kind != "cifs" && p.Kind != "nfs" {
		return errors.New("挂载类型必须是 local、cifs 或 nfs")
	}
	if p.Source == "" || strings.ContainsAny(p.Source, " \t\n\r\x00") {
		return errors.New("挂载源路径不能为空且不能包含空格或换行")
	}
	if !isAllowedMountTarget(p.MountPoint) {
		return errors.New("安全保护：挂载点必须位于 /mnt/、/media/、/srv/ 或 /home/ 下的子目录")
	}
	if strings.ContainsAny(p.MountPoint, " \t\n\r\x00") {
		return errors.New("挂载点路径不能包含空格或换行")
	}
	if !safeMountOptRe.MatchString(p.Options) {
		return errors.New("挂载选项包含非法字符")
	}
	if strings.ContainsAny(p.Username+p.Password+p.Domain, "\n\r\x00") {
		return errors.New("凭据字段不能包含换行符")
	}
	return nil
}

func isAllowedMountTarget(mp string) bool {
	if mp == "" || mp == "/" {
		return false
	}
	allowedPrefixes := []string{"/mnt/", "/media/", "/srv/", "/home/"}
	for _, prefix := range allowedPrefixes {
		if strings.HasPrefix(mp, prefix) && len(mp) > len(prefix) {
			return true
		}
	}
	return false
}

func normalizeCIFSSource(src string) string {
	s := strings.ReplaceAll(strings.TrimSpace(src), `\`, "/")
	if !strings.HasPrefix(s, "//") {
		s = "//" + strings.TrimLeft(s, "/")
	}
	return s
}

func cifsCredPathForMount(credsDir, mountPoint string) string {
	sum := sha256.Sum256([]byte(mountPoint))
	return filepath.Join(credsDir, hex.EncodeToString(sum[:8])+".cred")
}

func writeCIFSCredFile(credsDir, mountPoint, username, password, domain string) (string, error) {
	if err := os.MkdirAll(credsDir, 0o700); err != nil {
		return "", err
	}
	credPath := cifsCredPathForMount(credsDir, mountPoint)
	var b strings.Builder
	b.WriteString("username=" + username + "\n")
	b.WriteString("password=" + password + "\n")
	if domain != "" {
		b.WriteString("domain=" + domain + "\n")
	}
	if err := writeFileAtomic(credPath, []byte(b.String()), 0o600); err != nil {
		return "", err
	}
	return credPath, nil
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".mingyue-atomic-*.tmp")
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
