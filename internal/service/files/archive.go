package files

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxExtractFiles = 4000
	maxExtractBytes = 4 * 1024 * 1024 * 1024 // 4 GiB safety cap
)

// ArchiveResult summarizes an archive creation or extraction operation.
type ArchiveResult struct {
	Path       string `json:"path"`
	EntryCount int    `json:"entry_count"`
	SizeBytes  int64  `json:"size_bytes"`
}

// CreateArchive packs selected paths into a .zip or .tar.gz file on disk.
func (m *Manager) CreateArchive(srcPaths []string, destPath, format string) (*ArchiveResult, error) {
	if len(srcPaths) == 0 {
		return nil, errors.New("请至少选择一个文件或目录")
	}
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		format = "zip"
	}
	if format != "zip" && format != "tar.gz" {
		return nil, fmt.Errorf("仅支持 zip 或 tar.gz 格式，收到: %q", format)
	}

	resolvedDest, err := m.NormalizePath(destPath)
	if err != nil {
		return nil, err
	}
	if format == "zip" && !strings.HasSuffix(strings.ToLower(resolvedDest), ".zip") {
		resolvedDest += ".zip"
	}
	if format == "tar.gz" && !strings.HasSuffix(strings.ToLower(resolvedDest), ".tar.gz") && !strings.HasSuffix(strings.ToLower(resolvedDest), ".tgz") {
		resolvedDest += ".tar.gz"
	}

	resolvedSources := make([]string, 0, len(srcPaths))
	for _, p := range srcPaths {
		rp, err := m.NormalizePath(p)
		if err != nil {
			return nil, err
		}
		if _, err := os.Stat(rp); err != nil {
			return nil, fmt.Errorf("源文件不存在 (%s): %w", p, err)
		}
		resolvedSources = append(resolvedSources, rp)
	}

	if err := os.MkdirAll(filepath.Dir(resolvedDest), 0o755); err != nil {
		return nil, err
	}

	tmpPath := resolvedDest + ".mingyue-tmp"
	f, err := os.Create(tmpPath)
	if err != nil {
		return nil, err
	}

	var count int
	if format == "zip" {
		count, err = writeZipArchive(f, resolvedSources)
	} else {
		count, err = writeTarGzArchive(f, resolvedSources)
	}
	closeErr := f.Close()
	if err != nil {
		_ = os.Remove(tmpPath)
		return nil, err
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return nil, closeErr
	}
	if err := os.Rename(tmpPath, resolvedDest); err != nil {
		_ = os.Remove(tmpPath)
		return nil, err
	}

	info, _ := os.Stat(resolvedDest)
	var size int64
	if info != nil {
		size = info.Size()
	}
	return &ArchiveResult{
		Path:       resolvedDest,
		EntryCount: count,
		SizeBytes:  size,
	}, nil
}

func writeZipArchive(w io.Writer, sources []string) (int, error) {
	zw := zip.NewWriter(w)
	count := 0
	for _, src := range sources {
		baseParent := filepath.Dir(src)
		err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(baseParent, path)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				if rel != "." {
					_, err := zw.Create(strings.TrimSuffix(rel, "/") + "/")
					return err
				}
				return nil
			}
			info, err := d.Info()
			if err != nil || !info.Mode().IsRegular() {
				return nil
			}
			hdr, err := zip.FileInfoHeader(info)
			if err != nil {
				return err
			}
			hdr.Name = rel
			hdr.Method = zip.Deflate
			fw, err := zw.CreateHeader(hdr)
			if err != nil {
				return err
			}
			in, err := os.Open(path)
			if err != nil {
				return err
			}
			defer in.Close()
			if _, err := io.Copy(fw, in); err != nil {
				return err
			}
			count++
			return nil
		})
		if err != nil {
			_ = zw.Close()
			return count, err
		}
	}
	return count, zw.Close()
}

func writeTarGzArchive(w io.Writer, sources []string) (int, error) {
	gzw := gzip.NewWriter(w)
	tw := tar.NewWriter(gzw)
	count := 0
	for _, src := range sources {
		baseParent := filepath.Dir(src)
		err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			if !info.IsDir() && !info.Mode().IsRegular() {
				return nil
			}
			rel, err := filepath.Rel(baseParent, path)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			hdr, err := tar.FileInfoHeader(info, "")
			if err != nil {
				return err
			}
			hdr.Name = rel
			if err := tw.WriteHeader(hdr); err != nil {
				return err
			}
			if info.IsDir() {
				return nil
			}
			in, err := os.Open(path)
			if err != nil {
				return err
			}
			defer in.Close()
			if _, err := io.Copy(tw, in); err != nil {
				return err
			}
			count++
			return nil
		})
		if err != nil {
			_ = tw.Close()
			_ = gzw.Close()
			return count, err
		}
	}
	if err := tw.Close(); err != nil {
		_ = gzw.Close()
		return count, err
	}
	return count, gzw.Close()
}

// ExtractArchive safely unpacks .zip, .tar.gz, .tgz, or .tar into destDir with Zip-Slip protection.
func (m *Manager) ExtractArchive(archivePath, destDir string) (*ArchiveResult, error) {
	resolvedArchive, err := m.NormalizePath(archivePath)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(destDir) == "" {
		destDir = filepath.Dir(resolvedArchive)
	}
	resolvedDest, err := m.NormalizePath(destDir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(resolvedDest, 0o755); err != nil {
		return nil, err
	}

	lower := strings.ToLower(resolvedArchive)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		return extractZip(resolvedArchive, resolvedDest)
	case strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
		return extractTar(resolvedArchive, resolvedDest, true)
	case strings.HasSuffix(lower, ".tar"):
		return extractTar(resolvedArchive, resolvedDest, false)
	default:
		return nil, errors.New("仅支持解压 .zip / .tar.gz / .tgz / .tar 压缩包")
	}
}

func safeJoinExtract(destDir, entryName string) (string, error) {
	cleanEntry := filepath.Clean(strings.ReplaceAll(entryName, `\`, "/"))
	if cleanEntry == "." || cleanEntry == "" {
		return destDir, nil
	}
	if strings.HasPrefix(cleanEntry, "..") || filepath.IsAbs(cleanEntry) {
		return "", fmt.Errorf("检测到非法越权路径: %q", entryName)
	}
	target := filepath.Join(destDir, cleanEntry)
	rel, err := filepath.Rel(destDir, target)
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return "", fmt.Errorf("检测到非法越权路径: %q", entryName)
	}
	return target, nil
}

func extractZip(archivePath, destDir string) (*ArchiveResult, error) {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return nil, fmt.Errorf("打开 ZIP 文件失败: %w", err)
	}
	defer zr.Close()

	var totalBytes int64
	count := 0
	for _, f := range zr.File {
		if count >= maxExtractFiles {
			return nil, errors.New("压缩包内文件数量超过安全上限 (4000)")
		}
		target, err := safeJoinExtract(destDir, f.Name)
		if err != nil {
			return nil, err
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return nil, err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return nil, err
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			_ = rc.Close()
			return nil, err
		}
		n, copyErr := io.Copy(out, io.LimitReader(rc, maxExtractBytes-totalBytes+1))
		_ = out.Close()
		_ = rc.Close()
		if copyErr != nil {
			return nil, copyErr
		}
		totalBytes += n
		if totalBytes > maxExtractBytes {
			return nil, errors.New("解压总大小超过安全上限")
		}
		count++
	}
	return &ArchiveResult{Path: destDir, EntryCount: count, SizeBytes: totalBytes}, nil
}

func extractTar(archivePath, destDir string, gzipped bool) (*ArchiveResult, error) {
	f, err := os.Open(archivePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var r io.Reader = f
	if gzipped {
		gzr, err := gzip.NewReader(f)
		if err != nil {
			return nil, fmt.Errorf("打开 GZIP 流失败: %w", err)
		}
		defer gzr.Close()
		r = gzr
	}

	tr := tar.NewReader(r)
	var totalBytes int64
	count := 0
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("读取 TAR 归档失败: %w", err)
		}
		if count >= maxExtractFiles {
			return nil, errors.New("压缩包内文件数量超过安全上限 (4000)")
		}
		target, err := safeJoinExtract(destDir, hdr.Name)
		if err != nil {
			return nil, err
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return nil, err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return nil, err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
			if err != nil {
				return nil, err
			}
			n, copyErr := io.Copy(out, io.LimitReader(tr, maxExtractBytes-totalBytes+1))
			_ = out.Close()
			if copyErr != nil {
				return nil, copyErr
			}
			totalBytes += n
			if totalBytes > maxExtractBytes {
				return nil, errors.New("解压总大小超过安全上限")
			}
			count++
		}
	}
	return &ArchiveResult{Path: destDir, EntryCount: count, SizeBytes: totalBytes}, nil
}
