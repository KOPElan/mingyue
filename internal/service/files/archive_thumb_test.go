package files

import (
	"archive/zip"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestFileArchiveAndExtractZipAndTarGz(t *testing.T) {
	root := t.TempDir()
	mgr := NewManager(root)

	sub := filepath.Join(root, "docs")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	srcFile := filepath.Join(sub, "hello.txt")
	if err := os.WriteFile(srcFile, []byte("mingyue-archive-ok"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. Create & extract ZIP
	zipDest := filepath.Join(root, "out")
	resZip, err := mgr.CreateArchive([]string{sub}, zipDest, "zip")
	if err != nil || resZip.EntryCount != 1 {
		t.Fatalf("CreateArchive zip: res=%+v err=%v", resZip, err)
	}
	extZipDir := filepath.Join(root, "ext-zip")
	if _, err := mgr.ExtractArchive(resZip.Path, extZipDir); err != nil {
		t.Fatalf("ExtractArchive zip: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(extZipDir, "docs", "hello.txt"))
	if err != nil || string(got) != "mingyue-archive-ok" {
		t.Fatalf("extracted zip content=%q err=%v", string(got), err)
	}

	// 2. Create & extract tar.gz
	tgzDest := filepath.Join(root, "out")
	resTgz, err := mgr.CreateArchive([]string{sub}, tgzDest, "tar.gz")
	if err != nil || resTgz.EntryCount != 1 {
		t.Fatalf("CreateArchive tar.gz: res=%+v err=%v", resTgz, err)
	}
	extTgzDir := filepath.Join(root, "ext-tgz")
	if _, err := mgr.ExtractArchive(resTgz.Path, extTgzDir); err != nil {
		t.Fatalf("ExtractArchive tar.gz: %v", err)
	}
	got2, err := os.ReadFile(filepath.Join(extTgzDir, "docs", "hello.txt"))
	if err != nil || string(got2) != "mingyue-archive-ok" {
		t.Fatalf("extracted tar.gz content=%q err=%v", string(got2), err)
	}

	// 3. Zip-Slip traversal must be blocked
	evilZip := filepath.Join(root, "evil.zip")
	ef, err := os.Create(evilZip)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(ef)
	w, _ := zw.Create("../escape.txt")
	_, _ = w.Write([]byte("pwn"))
	_ = zw.Close()
	_ = ef.Close()

	if _, err := mgr.ExtractArchive(evilZip, filepath.Join(root, "safe-target")); err == nil {
		t.Fatalf("expected Zip-Slip archive to be rejected")
	}
}

func TestFileThumbnailCache(t *testing.T) {
	root := t.TempDir()
	cacheDir := filepath.Join(root, "thumb-cache")
	mgr := NewManager(root)

	imgPath := filepath.Join(root, "sample.png")
	src := image.NewRGBA(image.Rect(0, 0, 500, 250))
	for y := 0; y < 250; y++ {
		for x := 0; x < 500; x++ {
			src.SetRGBA(x, y, color.RGBA{R: 40, G: 140, B: 220, A: 255})
		}
	}
	f, err := os.Create(imgPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, src); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	thumb1, ok, err := mgr.GetOrCreateThumbnail(imgPath, cacheDir)
	if err != nil || !ok || thumb1 == "" {
		t.Fatalf("GetOrCreateThumbnail failed: path=%q ok=%v err=%v", thumb1, ok, err)
	}
	tf, err := os.Open(thumb1)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := jpeg.DecodeConfig(tf)
	_ = tf.Close()
	if err != nil {
		t.Fatalf("decode cached jpeg: %v", err)
	}
	if cfg.Width != 240 || cfg.Height != 120 {
		t.Errorf("thumbnail size = %dx%d, want 240x120", cfg.Width, cfg.Height)
	}

	// Second call hits disk cache cleanly.
	thumb2, ok2, err := mgr.GetOrCreateThumbnail(imgPath, cacheDir)
	if err != nil || !ok2 || thumb2 != thumb1 {
		t.Fatalf("expected cache hit %q, got %q (ok=%v err=%v)", thumb1, thumb2, ok2, err)
	}
}
