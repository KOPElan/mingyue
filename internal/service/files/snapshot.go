package files

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// ErrSnapshotChanged means the selected file disappeared or no longer matches.
var ErrSnapshotChanged = errors.New("文件已变化，请重新选择")

// ReadSnapshot copies a selected regular file at confirmation time. Use Size,
// ModTime and Version from List or Stat, and a server-side limit for maxBytes.
func (m *Manager) ReadSnapshot(ctx context.Context, path string, size int64, modified time.Time, version string, maxBytes int64) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !filepath.IsAbs(path) || isProtectedRoot(path) || modified.IsZero() || version == "" {
		return nil, os.ErrInvalid
	}
	if size <= 0 || size > maxBytes || int64(int(size)) != size {
		return nil, os.ErrInvalid
	}
	target, err := m.NormalizePath(path)
	if err != nil {
		return nil, err
	}
	if target != path {
		return nil, os.ErrInvalid // Do not redirect a selection via "..", trimming, etc.
	}
	data, err := readSnapshot(ctx, path, size, modified, version)
	if err != nil {
		return nil, err
	}
	// Access to the selected directory may have been revoked during the copy.
	if _, err := m.NormalizePath(path); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return data, nil
}
