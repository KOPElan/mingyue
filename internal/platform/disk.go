package platform

// BlockDevice represents a physical disk or partition from lsblk (or OS equivalent).
type BlockDevice struct {
	Name        string        `json:"name"`
	Path        string        `json:"path"`
	Type        string        `json:"type"` // disk | part | lvm | crypt | raid
	SizeBytes   uint64        `json:"size_bytes"`
	FSType      string        `json:"fs_type"`
	Label       string        `json:"label"`
	UUID        string        `json:"uuid"`
	Model       string        `json:"model"`
	Serial      string        `json:"serial"`
	MountPoint  string        `json:"mount_point"`
	Removable   bool          `json:"removable"`
	ReadOnly    bool          `json:"read_only"`
	UsedBytes   uint64        `json:"used_bytes"`
	AvailBytes  uint64        `json:"avail_bytes"`
	UsedPercent float64       `json:"used_percent"`
	Children    []BlockDevice `json:"children"`
}

// MountInfo describes an active filesystem mount point (local, CIFS, or NFS).
type MountInfo struct {
	Source      string  `json:"source"`
	MountPoint  string  `json:"mount_point"`
	FSType      string  `json:"fs_type"`
	Options     string  `json:"options"`
	Kind        string  `json:"kind"` // local | cifs | nfs
	TotalBytes  uint64  `json:"total_bytes"`
	UsedBytes   uint64  `json:"used_bytes"`
	UsedPercent float64 `json:"used_percent"`
	Persistent  bool    `json:"persistent"`
}
