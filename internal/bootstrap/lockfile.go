package bootstrap

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/KOPElan/mingyue/internal/cli"
)

// FeatureLockEntry records the root-controlled authorization state of a privileged feature.
type FeatureLockEntry struct {
	Enabled   bool      `json:"enabled"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by,omitempty"`
}

// FeatureLockFile represents /etc/mingyue/features.json (writable only by root CLI,
// readable by mingyue server and mingyue helper).
type FeatureLockFile struct {
	Version  int                         `json:"version"`
	Features map[string]FeatureLockEntry `json:"features"`
}

// ReadLockFile loads the feature authorization lock file. If the file does not exist,
// all privileged features default to disabled (zero-intrusion default).
func ReadLockFile(path string) (*FeatureLockFile, error) {
	lf := &FeatureLockFile{
		Version:  1,
		Features: make(map[string]FeatureLockEntry),
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return lf, nil
		}
		return nil, fmt.Errorf(cli.T("读取模块锁文件失败: %w"), err)
	}
	if len(data) == 0 {
		return lf, nil
	}
	if err := json.Unmarshal(data, lf); err != nil {
		return nil, fmt.Errorf(cli.T("解析模块锁文件 %s 失败: %w"), path, err)
	}
	if lf.Features == nil {
		lf.Features = make(map[string]FeatureLockEntry)
	}
	return lf, nil
}

// IsFeatureEnabled checks on disk whether featureID is currently unlocked.
func IsFeatureEnabled(path, featureID string) bool {
	lf, err := ReadLockFile(path)
	if err != nil {
		return false
	}
	entry, ok := lf.Features[featureID]
	return ok && entry.Enabled
}

// SetFeatureEnabled atomically updates featureID in the lock file using temp-file + rename.
// File mode is 0644 (root-owned in /etc/mingyue so unprivileged server can read status
// for UI & SSE updates, while kernel prevents non-root modification).
func SetFeatureEnabled(path, featureID string, enabled bool, actor string) error {
	lf, err := ReadLockFile(path)
	if err != nil {
		return err
	}
	lf.Version = 1
	lf.Features[featureID] = FeatureLockEntry{
		Enabled:   enabled,
		UpdatedAt: time.Now().UTC(),
		UpdatedBy: actor,
	}

	data, err := json.MarshalIndent(lf, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf(cli.T("创建配置目录 %s 失败: %w"), dir, err)
	}

	tmp, err := os.CreateTemp(dir, ".features-*.json.tmp")
	if err != nil {
		return fmt.Errorf(cli.T("创建临时锁文件失败: %w"), err)
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	return os.Rename(tmpPath, path)
}
