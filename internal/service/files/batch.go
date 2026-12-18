package files

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// BatchFailure records one item that failed during a batch file operation.
type BatchFailure struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

// BatchResult summarizes how many items succeeded and which items failed.
type BatchResult struct {
	Succeeded int            `json:"succeeded"`
	Failed    []BatchFailure `json:"failed"`
}

// BatchDelete removes multiple files/directories while enforcing root safeguards on each item.
func (m *Manager) BatchDelete(paths []string) BatchResult {
	res := BatchResult{Failed: []BatchFailure{}}
	for _, p := range paths {
		if err := m.Delete(p); err != nil {
			res.Failed = append(res.Failed, BatchFailure{Path: p, Error: err.Error()})
			continue
		}
		res.Succeeded++
	}
	return res
}

// BatchMove moves multiple files/directories into destDir.
func (m *Manager) BatchMove(paths []string, destDir string) (BatchResult, error) {
	res := BatchResult{Failed: []BatchFailure{}}
	dstRoot, err := m.NormalizePath(destDir)
	if err != nil {
		return res, err
	}
	info, err := os.Stat(dstRoot)
	if err != nil || !info.IsDir() {
		return res, errors.New("目标目录不存在或不是文件夹")
	}

	for _, rawSrc := range paths {
		src, err := m.NormalizePath(rawSrc)
		if err != nil {
			res.Failed = append(res.Failed, BatchFailure{Path: rawSrc, Error: err.Error()})
			continue
		}
		if isProtectedRoot(src) || src == m.defaultHome {
			res.Failed = append(res.Failed, BatchFailure{Path: src, Error: "安全保护：禁止移动根目录或主目录"})
			continue
		}
		target := filepath.Join(dstRoot, filepath.Base(src))
		if src == target {
			res.Failed = append(res.Failed, BatchFailure{Path: src, Error: "源路径与目标目录相同"})
			continue
		}
		if strings.HasPrefix(target+string(filepath.Separator), src+string(filepath.Separator)) {
			res.Failed = append(res.Failed, BatchFailure{Path: src, Error: "不能将目录移动到其自身子目录中"})
			continue
		}
		if _, err := os.Stat(target); err == nil {
			target = uniqueFilePath(dstRoot, filepath.Base(src))
		}
		if err := os.Rename(src, target); err != nil {
			res.Failed = append(res.Failed, BatchFailure{Path: src, Error: err.Error()})
			continue
		}
		res.Succeeded++
	}
	return res, nil
}

// BatchCopy copies multiple files/directories into destDir (auto-suffixing duplicates).
func (m *Manager) BatchCopy(paths []string, destDir string) (BatchResult, error) {
	res := BatchResult{Failed: []BatchFailure{}}
	dstRoot, err := m.NormalizePath(destDir)
	if err != nil {
		return res, err
	}
	info, err := os.Stat(dstRoot)
	if err != nil || !info.IsDir() {
		return res, errors.New("目标目录不存在或不是文件夹")
	}

	for _, rawSrc := range paths {
		src, err := m.NormalizePath(rawSrc)
		if err != nil {
			res.Failed = append(res.Failed, BatchFailure{Path: rawSrc, Error: err.Error()})
			continue
		}
		target := uniqueFilePath(dstRoot, filepath.Base(src))
		if strings.HasPrefix(target+string(filepath.Separator), src+string(filepath.Separator)) {
			res.Failed = append(res.Failed, BatchFailure{Path: src, Error: "不能将目录复制到其自身子目录中"})
			continue
		}
		if err := copyRecursive(src, target); err != nil {
			res.Failed = append(res.Failed, BatchFailure{Path: src, Error: err.Error()})
			continue
		}
		res.Succeeded++
	}
	return res, nil
}

// StreamZip writes selected files and directories directly into a streaming ZIP archive on w.
// Already-compressed media/archive formats use zip.Store for maximum throughput & minimal CPU.
func (m *Manager) StreamZip(w io.Writer, paths []string) error {
	if len(paths) == 0 {
		return errors.New("未选择要打包下载的文件")
	}

	zw := zip.NewWriter(w)
	defer zw.Close()

	usedNames := make(map[string]int)
	for _, rawPath := range paths {
		target, err := m.NormalizePath(rawPath)
		if err != nil {
			return err
		}
		info, err := os.Stat(target)
		if err != nil {
			return fmt.Errorf("无法读取 %s: %w", rawPath, err)
		}

		baseName := filepath.Base(target)
		if cnt := usedNames[baseName]; cnt > 0 {
			ext := filepath.Ext(baseName)
			stem := strings.TrimSuffix(baseName, ext)
			baseName = fmt.Sprintf("%s (%d)%s", stem, cnt, ext)
		}
		usedNames[filepath.Base(target)]++

		if !info.IsDir() {
			if err := addFileToZip(zw, target, baseName, info); err != nil {
				return err
			}
			continue
		}

		err = filepath.WalkDir(target, func(cur string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil // skip unreadable nested entries gracefully
			}
			rel, err := filepath.Rel(target, cur)
			if err != nil {
				return err
			}
			zipPath := baseName
			if rel != "." {
				zipPath = baseName + "/" + filepath.ToSlash(rel)
			}
			if d.IsDir() {
				if !strings.HasSuffix(zipPath, "/") {
					zipPath += "/"
				}
				_, err := zw.Create(zipPath)
				return err
			}
			fInfo, err := d.Info()
			if err != nil {
				return nil
			}
			if fInfo.Mode()&os.ModeSymlink != 0 {
				return nil
			}
			return addFileToZip(zw, cur, zipPath, fInfo)
		})
		if err != nil {
			return err
		}
	}
	return zw.Close()
}

func addFileToZip(zw *zip.Writer, diskPath, zipPath string, info os.FileInfo) error {
	f, err := os.Open(diskPath)
	if err != nil {
		return err
	}
	defer f.Close()

	hdr, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	hdr.Name = filepath.ToSlash(zipPath)
	if isAlreadyCompressed(diskPath) {
		hdr.Method = zip.Store
	} else {
		hdr.Method = zip.Deflate
	}

	entryWriter, err := zw.CreateHeader(hdr)
	if err != nil {
		return err
	}
	_, err = io.Copy(entryWriter, f)
	return err
}

func isAlreadyCompressed(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif", ".mp4", ".mkv", ".mov", ".webm",
		".mp3", ".aac", ".flac", ".zip", ".gz", ".tgz", ".bz2", ".xz", ".7z", ".rar", ".pdf":
		return true
	default:
		return false
	}
}
