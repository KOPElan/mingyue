//go:build !linux

package files

import (
	"context"
	"errors"
	"os"
	"syscall"
	"time"
)

func snapshotVersion(os.FileInfo) string { return "" }

// Fail closed where we cannot pin a file without following links.
func readSnapshot(context.Context, string, int64, time.Time, string) ([]byte, error) {
	return nil, errors.ErrUnsupported
}

func openRegular(string) (*os.File, syscall.Stat_t, error) {
	return nil, syscall.Stat_t{}, errors.ErrUnsupported
}
