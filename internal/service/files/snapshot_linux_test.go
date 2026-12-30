package files

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestReadSnapshot(t *testing.T) {
	home := t.TempDir()
	m := NewManager(home)
	path := filepath.Join(home, "文档.txt")
	content := bytes.Repeat([]byte("binary\x00"), 40_000)
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(home, "hard-link")
	if err := os.Link(path, link); err != nil {
		t.Fatal(err)
	}
	entry, err := m.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	size, modified, version := entry.Size, entry.ModTime, entry.Version
	_, entries, err := m.List(home)
	if err != nil || len(entries) != 2 || version == "" || entries[0].Version != version || entries[1].Version != version {
		t.Fatalf("inconsistent file versions: %q, %+v, %v", version, entries, err)
	}
	for _, name := range []string{path, link} {
		got, err := m.ReadSnapshot(t.Context(), name, size, modified, version, size)
		if err != nil || !bytes.Equal(got, content) {
			t.Fatalf("snapshot %s: %d bytes, %v", name, len(got), err)
		}
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if data, err := m.ReadSnapshot(ctx, path, size, modified, version, size); !errors.Is(err, context.Canceled) || data != nil {
		t.Fatalf("canceled request: %d bytes, %v", len(data), err)
	}
	if data, err := m.ReadSnapshot(t.Context(), path, size, modified, "", size); err == nil || data != nil {
		t.Fatalf("missing version: %d bytes, %v", len(data), err)
	}
	if data, err := m.ReadSnapshot(t.Context(), path, size, modified, version, size-1); err == nil || data != nil {
		t.Fatalf("oversized snapshot: %d bytes, %v", len(data), err)
	}
	checkChanged := func(wantSize int64, wantTime time.Time) {
		t.Helper()
		data, err := m.ReadSnapshot(t.Context(), path, wantSize, wantTime, version, size)
		if !errors.Is(err, ErrSnapshotChanged) || data != nil {
			t.Fatalf("expected changed source, got %d bytes, %v", len(data), err)
		}
	}
	checkChanged(size-1, modified)
	checkChanged(size, modified.Add(time.Nanosecond))
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	checkChanged(size, modified)
}

func TestReadSnapshotPolicy(t *testing.T) {
	home, outside := t.TempDir(), t.TempDir()
	m := NewManager(home)
	path := filepath.Join(outside, "file")
	if err := os.WriteFile(path, []byte("data"), 0600); err != nil {
		t.Fatal(err)
	}
	m.SetAnydropDir(outside)
	entry, err := m.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	read := func(name string) ([]byte, error) {
		return m.ReadSnapshot(t.Context(), name, entry.Size, entry.ModTime, entry.Version, 4)
	}
	if data, err := read(path); err != nil || string(data) != "data" {
		t.Fatalf("allowed library: %q, %v", data, err)
	}
	m.SetAnydropDir(home)
	if err := os.Symlink(outside, filepath.Join(home, "dir-link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path, filepath.Join(home, "file-link")); err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(home, "fifo")
	if err := unix.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	_, entries, err := m.List(home)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Version != "" {
			t.Fatalf("non-regular file has a version: %+v", e)
		}
	}
	reject := func(name string) {
		t.Helper()
		if data, err := read(name); err == nil || errors.Is(err, ErrSnapshotChanged) || data != nil {
			t.Fatalf("expected unavailable %q, got %q, %v", name, data, err)
		}
	}
	reject(path) // library access revoked after selection
	m.SetAllowSystemDirs(true)
	for _, name := range []string{
		"file", outside + "/../" + filepath.Base(outside) + "/file", path + "\x00",
		home, filepath.Join(home, "dir-link", "file"), filepath.Join(home, "file-link"),
		fifo, "/", "/dev/null", "/proc/version",
	} {
		reject(name)
	}
}

// Mutate the source at the first cancellation checkpoint in the copy loop
// after opening the file. No scheduling assumptions or timing sleeps.
type snapshotReadContext struct {
	context.Context
	once   sync.Once
	change func()
}

func (c *snapshotReadContext) Err() error {
	c.once.Do(c.change)
	return c.Context.Err()
}

func TestReadSnapshotReplaced(t *testing.T) {
	dir := t.TempDir()
	m := NewManager(dir)
	path, replacement := filepath.Join(dir, "file"), filepath.Join(dir, "replacement")
	stamp := time.Unix(1_650_000_000, 0)
	for name, text := range map[string]string{path: "old", replacement: "new"} {
		if err := os.WriteFile(name, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(name, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	entry, err := m.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := &snapshotReadContext{Context: t.Context(), change: func() {
		if err := os.Rename(replacement, path); err != nil {
			t.Fatal(err)
		}
	}}
	if data, err := readSnapshot(ctx, path, 3, stamp, entry.Version); !errors.Is(err, ErrSnapshotChanged) || data != nil {
		t.Fatalf("path replaced during read with same size and mtime: %q, %v", data, err)
	}
	if data, err := m.ReadSnapshot(t.Context(), path, 3, stamp, entry.Version, 3); !errors.Is(err, ErrSnapshotChanged) || data != nil {
		t.Fatalf("path replaced before read with same size and mtime: %q, %v", data, err)
	}
}
