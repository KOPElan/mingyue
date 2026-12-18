package files

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileManagerCRUDAndStreamingUpload(t *testing.T) {
	root := t.TempDir()
	mgr := NewManager(root)

	// Mkdir & WriteText & ReadText
	subDir, err := mgr.Mkdir(filepath.Join(root, "docs"))
	if err != nil {
		t.Fatalf("Mkdir failed: %v", err)
	}
	notePath := filepath.Join(subDir, "hello.md")
	if err := mgr.WriteText(notePath, "# 明月文件管理器\n测试内容"); err != nil {
		t.Fatalf("WriteText failed: %v", err)
	}
	txt, size, err := mgr.ReadText(notePath)
	if err != nil || !strings.Contains(txt, "明月") || size == 0 {
		t.Fatalf("ReadText failed: txt=%q size=%d err=%v", txt, size, err)
	}

	// Streaming upload + filename sanitization + duplicate suffixing
	e1, err := mgr.SaveStream(subDir, "../../evil/photo.jpg", bytes.NewBufferString("fake-jpeg-bytes"))
	if err != nil || e1.Name != "photo.jpg" || e1.Category != "image" {
		t.Fatalf("SaveStream 1 failed: %+v err=%v", e1, err)
	}
	e2, err := mgr.SaveStream(subDir, "photo.jpg", bytes.NewBufferString("second-jpeg"))
	if err != nil || e2.Name != "photo (1).jpg" {
		t.Fatalf("SaveStream duplicate rename failed: %+v err=%v", e2, err)
	}

	// Copy & Rename & List
	copiedDir := filepath.Join(root, "docs-backup")
	if err := mgr.Copy(subDir, copiedDir); err != nil {
		t.Fatalf("Copy dir failed: %v", err)
	}
	// Copying a dir into its own child must be rejected
	if err := mgr.Copy(subDir, filepath.Join(subDir, "nested")); err == nil {
		t.Fatalf("expected error copying dir into itself")
	}

	_, entries, err := mgr.List(root)
	if err != nil || len(entries) != 2 {
		t.Fatalf("expected 2 dirs in root, got %d err=%v", len(entries), err)
	}

	// Root deletion protection
	if err := mgr.Delete(root); err == nil {
		t.Fatalf("expected error deleting defaultHome")
	}
	if err := mgr.Delete(copiedDir); err != nil {
		t.Fatalf("Delete backup dir failed: %v", err)
	}
}

func TestFileManagerBatchOperationsAndZip(t *testing.T) {
	root := t.TempDir()
	mgr := NewManager(root)

	srcA := filepath.Join(root, "a.txt")
	srcB := filepath.Join(root, "b.txt")
	subDir := filepath.Join(root, "folder")
	destDir := filepath.Join(root, "dest")
	_, _ = mgr.Mkdir(subDir)
	_, _ = mgr.Mkdir(destDir)
	_ = mgr.WriteText(srcA, "hello A")
	_ = mgr.WriteText(srcB, "hello B")
	_ = mgr.WriteText(filepath.Join(subDir, "nested.txt"), "nested content")

	// StreamZip
	var zipBuf bytes.Buffer
	if err := mgr.StreamZip(&zipBuf, []string{srcA, subDir}); err != nil {
		t.Fatalf("StreamZip failed: %v", err)
	}
	if zipBuf.Len() < 30 {
		t.Fatalf("expected non-empty zip archive, got %d bytes", zipBuf.Len())
	}

	// BatchCopy into destDir
	copyRes, err := mgr.BatchCopy([]string{srcA, srcB, subDir}, destDir)
	if err != nil || copyRes.Succeeded != 3 || len(copyRes.Failed) != 0 {
		t.Fatalf("BatchCopy unexpected result: %+v err=%v", copyRes, err)
	}

	// BatchMove srcA into destDir (auto-renames duplicate a.txt -> a (1).txt)
	moveRes, err := mgr.BatchMove([]string{srcA}, destDir)
	if err != nil || moveRes.Succeeded != 1 {
		t.Fatalf("BatchMove unexpected result: %+v err=%v", moveRes, err)
	}

	// BatchDelete
	delRes := mgr.BatchDelete([]string{srcB, destDir, root})
	if delRes.Succeeded != 2 || len(delRes.Failed) != 1 {
		t.Fatalf("expected 2 deleted and 1 protected root failure, got %+v", delRes)
	}
}
