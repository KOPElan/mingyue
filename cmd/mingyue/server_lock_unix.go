//go:build !windows

package main

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// Lock the directory inode so symlinks and alternate spellings share ownership.
// Closing the descriptor (including on process death) releases the lock.
func lockServerDataDir(dir string) (*os.File, error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, unix.EWOULDBLOCK) {
			return nil, errDataDirInUse
		}
		return nil, err
	}
	return f, nil
}
