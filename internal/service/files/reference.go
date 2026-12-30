package files

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// OpenReference resolves a live path under the current directory policy on
// every use. The caller owns the descriptor, never the underlying file.
func (m *Manager) OpenReference(ctx context.Context, path string) (*os.File, os.FileInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if len(path) > 4096 || !utf8.ValidString(path) || strings.IndexFunc(path, unicode.IsControl) >= 0 ||
		!filepath.IsAbs(path) || isProtectedRoot(path) {
		return nil, nil, os.ErrInvalid
	}
	target, err := m.NormalizePath(path)
	if err != nil {
		return nil, nil, err
	}
	if target != path {
		return nil, nil, os.ErrInvalid
	}
	f, err := openReferenceFile(path)
	if err != nil {
		if errors.Is(err, ErrSnapshotChanged) {
			err = os.ErrNotExist
		}
		return nil, nil, err
	}
	info, err := f.Stat()
	if err == nil {
		_, err = m.NormalizePath(path)
	}
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	return f, info, nil
}
