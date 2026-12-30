//go:build !linux

package files

import (
	"context"
	"errors"
	"os"
	"time"
)

func snapshotVersion(os.FileInfo) string { return "" }

// Fail closed where we cannot pin a file without following links.
func readSnapshot(context.Context, string, int64, time.Time, string) ([]byte, error) {
	return nil, errors.ErrUnsupported
}

func openReferenceFile(string) (*os.File, error) {
	return nil, errors.ErrUnsupported
}
