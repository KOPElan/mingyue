package api

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestExtractDashboardSVGs(t *testing.T) {
	var buf bytes.Buffer
	gzw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gzw)

	addFile := func(name, content string) {
		hdr := &tar.Header{
			Name:     name,
			Mode:     0o644,
			Size:     int64(len(content)),
			Typeflag: tar.TypeReg,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("write header %s: %v", name, err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatalf("write body %s: %v", name, err)
		}
	}

	addFile("dashboard-icons-main/svg/jellyfin.svg", "<svg><circle r='1'/></svg>")
	addFile("dashboard-icons-main/svg/nextcloud-light.svg", "<svg><rect width='1' height='1'/></svg>")
	// Should be ignored: non-svg dir, traversal slug, invalid extension
	addFile("dashboard-icons-main/png/jellyfin.png", "PNGDATA")
	addFile("dashboard-icons-main/svg/../evil.svg", "<svg/>")
	addFile("dashboard-icons-main/svg/bad name!.svg", "<svg/>")

	if err := tw.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := gzw.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}

	targetDir := filepath.Join(t.TempDir(), "icons", "dashboard")
	count, err := extractDashboardSVGs(&buf, targetDir)
	if err != nil {
		t.Fatalf("extractDashboardSVGs: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2 extracted SVGs, got %d", count)
	}
	if _, err := os.Stat(filepath.Join(targetDir, "jellyfin.svg")); err != nil {
		t.Fatalf("expected jellyfin.svg to exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(targetDir, "nextcloud-light.svg")); err != nil {
		t.Fatalf("expected nextcloud-light.svg to exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(targetDir, "evil.svg")); err == nil {
		t.Fatalf("evil.svg should not have been extracted")
	}
}
