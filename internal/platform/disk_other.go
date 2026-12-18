//go:build !linux

package platform

import (
	"context"

	"github.com/shirou/gopsutil/v4/disk"
)

// ListBlockDevices returns mounted volumes via gopsutil on non-Linux local dev machines.
func ListBlockDevices(ctx context.Context) ([]BlockDevice, error) {
	parts, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		return []BlockDevice{}, err
	}
	out := make([]BlockDevice, 0, len(parts))
	for _, p := range parts {
		bd := BlockDevice{
			Name:       p.Device,
			Path:       p.Device,
			Type:       "disk",
			FSType:     p.Fstype,
			MountPoint: p.Mountpoint,
			Children:   []BlockDevice{},
		}
		if du, err := disk.UsageWithContext(ctx, p.Mountpoint); err == nil && du != nil {
			bd.SizeBytes = du.Total
			bd.UsedBytes = du.Used
			bd.AvailBytes = du.Free
			bd.UsedPercent = round1(du.UsedPercent)
		}
		out = append(out, bd)
	}
	return out, nil
}

// ListActiveMounts returns local OS partitions on non-Linux dev machines.
func ListActiveMounts(ctx context.Context, _ string) ([]MountInfo, error) {
	parts, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		return []MountInfo{}, err
	}
	out := make([]MountInfo, 0, len(parts))
	for _, p := range parts {
		mi := MountInfo{
			Source:     p.Device,
			MountPoint: p.Mountpoint,
			FSType:     p.Fstype,
			Options:    "rw",
			Kind:       "local",
			Persistent: true,
		}
		if du, err := disk.UsageWithContext(ctx, p.Mountpoint); err == nil && du != nil {
			mi.TotalBytes = du.Total
			mi.UsedBytes = du.Used
			mi.UsedPercent = round1(du.UsedPercent)
		}
		out = append(out, mi)
	}
	return out, nil
}
