package files

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

func snapshotVersion(info os.FileInfo) string {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.Mode().IsRegular() {
		return ""
	}
	return statVersion(st)
}

// This change token is not an authorization credential.
func statVersion(st *syscall.Stat_t) string {
	return fmt.Sprintf("%x-%x-%x-%x", st.Dev, st.Ino, st.Ctim.Sec, st.Ctim.Nsec)
}

// Pin each component relative to its parent. O_PATH avoids opening a device
// or blocking on a FIFO, even if an entry was swapped since the listing.
func pinSnapshot(path string) (int, syscall.Stat_t, error) {
	const flags = unix.O_PATH | unix.O_NOFOLLOW | unix.O_CLOEXEC
	var st syscall.Stat_t
	fd, err := unix.Open("/", flags, 0)
	if err != nil {
		return -1, st, err
	}
	for part := range strings.SplitSeq(path[1:], "/") {
		next, err := unix.Openat(fd, part, flags, 0)
		unix.Close(fd)
		if err != nil {
			if err == unix.ENOENT {
				return -1, st, ErrSnapshotChanged
			}
			return -1, st, err
		}
		fd = next
	}
	if err := syscall.Fstat(fd, &st); err != nil {
		unix.Close(fd)
		return -1, st, err
	}
	return fd, st, nil
}

// openRegular pins an ordinary disk file and reopens the same inode for
// reading. Callers must first check the normalized path against the policy.
func openRegular(path string) (*os.File, syscall.Stat_t, error) {
	fd, before, err := pinSnapshot(path)
	if err != nil {
		return nil, before, err
	}
	defer unix.Close(fd)
	if before.Mode&unix.S_IFMT != unix.S_IFREG {
		return nil, before, os.ErrInvalid
	}
	// Kernel interfaces can report themselves as regular files.
	var fs unix.Statfs_t
	if err := unix.Fstatfs(fd, &fs); err != nil {
		return nil, before, err
	}
	switch fs.Type {
	case unix.PROC_SUPER_MAGIC, unix.SYSFS_MAGIC, unix.DEBUGFS_MAGIC, unix.TRACEFS_MAGIC,
		unix.SECURITYFS_MAGIC, unix.CGROUP_SUPER_MAGIC, unix.CGROUP2_SUPER_MAGIC:
		return nil, before, os.ErrInvalid
	}
	// Reopen the pinned inode with the service user's read permissions, never
	// the user-provided path. This descriptor remains valid across renames.
	f, err := os.OpenFile("/proc/self/fd/"+strconv.Itoa(fd), os.O_RDONLY|unix.O_NONBLOCK, 0)
	return f, before, err
}

func openReferenceFile(path string) (*os.File, error) {
	f, _, err := openRegular(path)
	return f, err
}

func readSnapshot(ctx context.Context, path string, size int64, modified time.Time, version string) ([]byte, error) {
	f, before, err := openRegular(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if before.Size != size || !time.Unix(before.Mtim.Unix()).Equal(modified) || statVersion(&before) != version {
		return nil, ErrSnapshotChanged
	}

	data := make([]byte, int(size))
	for start := 0; start < len(data); {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		end := start + min(len(data)-start, 128<<10)
		if _, err := io.ReadFull(f, data[start:end]); err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				return nil, ErrSnapshotChanged
			}
			return nil, err
		}
		start = end
	}

	check, after, err := pinSnapshot(path)
	if err != nil {
		return nil, err
	}
	unix.Close(check)
	if before.Dev != after.Dev || before.Ino != after.Ino || before.Size != after.Size ||
		before.Mtim != after.Mtim || before.Ctim != after.Ctim {
		return nil, ErrSnapshotChanged
	}
	return data, nil
}
