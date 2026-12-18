//go:build linux

package platform

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"

	"github.com/shirou/gopsutil/v4/disk"
)

type lsblkOutput struct {
	Blockdevices []lsblkDevice `json:"blockdevices"`
}

type lsblkDevice struct {
	Name       string        `json:"name"`
	Path       string        `json:"path"`
	Type       string        `json:"type"`
	Size       any           `json:"size"`
	FSType     *string       `json:"fstype"`
	Label      *string       `json:"label"`
	UUID       *string       `json:"uuid"`
	Model      *string       `json:"model"`
	Serial     *string       `json:"serial"`
	MountPoint *string       `json:"mountpoint"`
	RM         any           `json:"rm"`
	RO         any           `json:"ro"`
	Children   []lsblkDevice `json:"children"`
}

// ListBlockDevices inspects physical disks & partitions via lsblk without requiring root.
func ListBlockDevices(ctx context.Context) ([]BlockDevice, error) {
	out, err := exec.CommandContext(
		ctx, "lsblk", "-J", "-b", "-o",
		"NAME,PATH,TYPE,SIZE,FSTYPE,LABEL,UUID,MODEL,SERIAL,MOUNTPOINT,RM,RO",
	).Output()
	if err != nil {
		return []BlockDevice{}, err
	}
	var parsed lsblkOutput
	if err := json.Unmarshal(out, &parsed); err != nil {
		return []BlockDevice{}, err
	}
	return filterBlockDevices(ctx, parsed.Blockdevices), nil
}

func filterBlockDevices(ctx context.Context, raw []lsblkDevice) []BlockDevice {
	res := make([]BlockDevice, 0, len(raw))
	for _, d := range raw {
		t := strings.ToLower(d.Type)
		if t == "loop" || t == "ram" || t == "zram" || t == "rom" || strings.HasPrefix(strings.ToLower(d.Name), "loop") {
			continue
		}
		devPath := d.Path
		if devPath == "" {
			devPath = "/dev/" + d.Name
		}
		mp := ptrStr(d.MountPoint)
		bd := BlockDevice{
			Name:       d.Name,
			Path:       devPath,
			Type:       t,
			SizeBytes:  parseUint64Any(d.Size),
			FSType:     ptrStr(d.FSType),
			Label:      ptrStr(d.Label),
			UUID:       ptrStr(d.UUID),
			Model:      strings.TrimSpace(ptrStr(d.Model)),
			Serial:     strings.TrimSpace(ptrStr(d.Serial)),
			MountPoint: mp,
			Removable:  parseBoolAny(d.RM),
			ReadOnly:   parseBoolAny(d.RO),
			Children:   filterBlockDevices(ctx, d.Children),
		}
		if mp != "" {
			if du, err := disk.UsageWithContext(ctx, mp); err == nil && du != nil {
				bd.UsedBytes = du.Used
				bd.AvailBytes = du.Free
				bd.UsedPercent = round1(du.UsedPercent)
			}
		}
		res = append(res, bd)
	}
	return res
}

// ListActiveMounts parses /proc/mounts for real local, CIFS, and NFS mounts (skipping pseudo-FS).
func ListActiveMounts(ctx context.Context, fstabPath string) ([]MountInfo, error) {
	persistentTargets := readFstabTargets(fstabPath)

	f, err := os.Open("/proc/mounts")
	if err != nil {
		return []MountInfo{}, err
	}
	defer f.Close()

	out := make([]MountInfo, 0)
	seen := make(map[string]struct{})
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 {
			continue
		}
		source := unescapeMountField(fields[0])
		target := unescapeMountField(fields[1])
		fsType := fields[2]
		opts := fields[3]

		kind := classifyMountKind(source, fsType)
		if kind == "" {
			continue
		}
		if strings.HasPrefix(target, "/snap/") || strings.HasPrefix(target, "/run/") || strings.HasPrefix(target, "/sys/") || strings.HasPrefix(target, "/proc/") {
			continue
		}
		if _, dup := seen[target]; dup {
			continue
		}
		seen[target] = struct{}{}

		mi := MountInfo{
			Source:     source,
			MountPoint: target,
			FSType:     fsType,
			Options:    opts,
			Kind:       kind,
			Persistent: persistentTargets[target],
		}
		if du, err := disk.UsageWithContext(ctx, target); err == nil && du != nil {
			mi.TotalBytes = du.Total
			mi.UsedBytes = du.Used
			mi.UsedPercent = round1(du.UsedPercent)
		}
		out = append(out, mi)
	}
	return out, scanner.Err()
}

func classifyMountKind(source, fsType string) string {
	ft := strings.ToLower(fsType)
	switch ft {
	case "cifs", "smb3":
		return "cifs"
	case "nfs", "nfs4":
		return "nfs"
	case "ext2", "ext3", "ext4", "xfs", "btrfs", "zfs", "vfat", "exfat", "ntfs", "ntfs3", "fuseblk", "f2fs":
		if strings.HasPrefix(source, "/dev/") || strings.HasPrefix(source, "UUID=") {
			return "local"
		}
	}
	return ""
}

func readFstabTargets(fstabPath string) map[string]bool {
	out := make(map[string]bool)
	if fstabPath == "" {
		fstabPath = "/etc/fstab"
	}
	data, err := os.ReadFile(fstabPath)
	if err != nil {
		return out
	}
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			out[unescapeMountField(fields[1])] = true
		}
	}
	return out
}

func unescapeMountField(s string) string {
	r := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	return r.Replace(s)
}

func ptrStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func parseUint64Any(v any) uint64 {
	switch x := v.(type) {
	case float64:
		if x > 0 {
			return uint64(x)
		}
	case json.Number:
		if n, err := x.Int64(); err == nil && n > 0 {
			return uint64(n)
		}
	}
	return 0
}

func parseBoolAny(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case float64:
		return x != 0
	case string:
		return x == "1" || strings.EqualFold(x, "true")
	}
	return false
}
