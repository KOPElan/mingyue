package files

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestOpenReference(t *testing.T) {
	home, library := t.TempDir(), t.TempDir()
	m := NewManager(home)
	m.SetAnydropDir(library)
	path := filepath.Join(library, "设计稿.txt")
	for _, content := range []string{"", "one", "replacement"} {
		if err := os.WriteFile(path+".new", []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(path+".new", path); err != nil {
			t.Fatal(err)
		}
		f, info, err := m.OpenReference(t.Context(), path)
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(f)
		f.Close()
		if err != nil || string(data) != content || info.Size() != int64(len(content)) {
			t.Fatalf("latest file = %q, %v", data, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := m.OpenReference(ctx, path); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := os.Symlink(path, home+"/link"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(library, home+"/alias"); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mkfifo(home+"/pipe", 0600); err != nil {
		t.Fatal(err)
	}
	reject := func(name string) {
		t.Helper()
		if f, _, err := m.OpenReference(t.Context(), name); err == nil || f != nil {
			t.Fatalf("allowed %q", name)
		}
	}
	for _, name := range []string{home, home + "/link", home + "/alias/设计稿.txt", home + "/pipe", "file", library + "/./设计稿.txt", path + "\n", "/proc/self/status"} {
		reject(name)
	}
	m.SetAnydropDir(home)
	reject(path)
	m.SetAnydropDir(library)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	reject(path)
}
