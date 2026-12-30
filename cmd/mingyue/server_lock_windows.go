package main

import (
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// Windows byte-range locks require a file. Leave it in place on close so
// another server never races a stale lock-file removal.
func lockServerDataDir(dir string) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(dir, ".mingyue-server.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	flags := uint32(windows.LOCKFILE_EXCLUSIVE_LOCK | windows.LOCKFILE_FAIL_IMMEDIATELY)
	if err := windows.LockFileEx(windows.Handle(f.Fd()), flags, 0, 1, 0, &windows.Overlapped{}); err != nil {
		f.Close()
		if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
			return nil, errDataDirInUse
		}
		return nil, err
	}
	return f, nil
}
