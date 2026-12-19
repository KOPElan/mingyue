package files

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
)

const maxThumbDim = 240

// GetOrCreateThumbnail generates (or serves from disk cache) a 240px JPEG thumbnail for JPEG/PNG/GIF files.
// Returns (cachePath, isJPEG, err). If the image format is unsupported (e.g. webp/svg), returns ("", false, nil)
// so callers can fall back to serving the original image.
func (m *Manager) GetOrCreateThumbnail(rawPath, cacheDir string) (string, bool, error) {
	resolved, err := m.NormalizePath(rawPath)
	if err != nil {
		return "", false, err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", false, err
	}
	if info.IsDir() {
		return "", false, fmt.Errorf("不能为目录生成缩略图")
	}

	ext := strings.ToLower(filepath.Ext(resolved))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif":
	default:
		return "", false, nil
	}
	// Skip decoding huge files (> 30MB) to protect memory on small boxes.
	if info.Size() > 30*1024*1024 || info.Size() == 0 {
		return "", false, nil
	}

	if err := os.MkdirAll(cacheDir, 0o750); err != nil {
		return "", false, err
	}
	keyHash := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d", resolved, info.Size(), info.ModTime().UnixNano())))
	cachePath := filepath.Join(cacheDir, hex.EncodeToString(keyHash[:16])+".jpg")
	if _, err := os.Stat(cachePath); err == nil {
		return cachePath, true, nil
	}

	f, err := os.Open(resolved)
	if err != nil {
		return "", false, err
	}
	defer f.Close()

	src, _, err := image.Decode(f)
	if err != nil {
		return "", false, nil
	}

	dst := resizeThumbnail(src, maxThumbDim)
	tmpPath := cachePath + ".tmp"
	out, err := os.Create(tmpPath)
	if err != nil {
		return "", false, err
	}
	if err := jpeg.Encode(out, dst, &jpeg.Options{Quality: 78}); err != nil {
		_ = out.Close()
		_ = os.Remove(tmpPath)
		return "", false, err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return "", false, err
	}
	if err := os.Rename(tmpPath, cachePath); err != nil {
		_ = os.Remove(tmpPath)
		return "", false, err
	}
	return cachePath, true, nil
}

// resizeThumbnail scales src down with bilinear interpolation so max(w, h) <= maxDim.
func resizeThumbnail(src image.Image, maxDim int) *image.RGBA {
	bounds := src.Bounds()
	sw, sh := bounds.Dx(), bounds.Dy()
	if sw <= 0 || sh <= 0 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	dw, dh := sw, sh
	if sw > maxDim || sh > maxDim {
		if sw >= sh {
			dw = maxDim
			dh = (sh * maxDim) / sw
		} else {
			dh = maxDim
			dw = (sw * maxDim) / sh
		}
	}
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}

	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	scaleX := float64(sw) / float64(dw)
	scaleY := float64(sh) / float64(dh)

	for y := 0; y < dh; y++ {
		sy := float64(bounds.Min.Y) + (float64(y)+0.5)*scaleY - 0.5
		y0 := int(sy)
		if y0 < bounds.Min.Y {
			y0 = bounds.Min.Y
		}
		y1 := y0 + 1
		if y1 >= bounds.Max.Y {
			y1 = bounds.Max.Y - 1
		}
		fy := sy - float64(y0)
		if fy < 0 {
			fy = 0
		}

		for x := 0; x < dw; x++ {
			sx := float64(bounds.Min.X) + (float64(x)+0.5)*scaleX - 0.5
			x0 := int(sx)
			if x0 < bounds.Min.X {
				x0 = bounds.Min.X
			}
			x1 := x0 + 1
			if x1 >= bounds.Max.X {
				x1 = bounds.Max.X - 1
			}
			fx := sx - float64(x0)
			if fx < 0 {
				fx = 0
			}

			r00, g00, b00, a00 := src.At(x0, y0).RGBA()
			r10, g10, b10, a10 := src.At(x1, y0).RGBA()
			r01, g01, b01, a01 := src.At(x0, y1).RGBA()
			r11, g11, b11, a11 := src.At(x1, y1).RGBA()

			blend := func(c00, c10, c01, c11 uint32) uint8 {
				top := float64(c00)*(1-fx) + float64(c10)*fx
				bot := float64(c01)*(1-fx) + float64(c11)*fx
				val := top*(1-fy) + bot*fy
				return uint8(val / 257.0)
			}
			// Composite semi-transparent PNG pixels over a neutral dark backdrop for JPEG output.
			a := float64(blend(a00, a10, a01, a11)) / 255.0
			r := uint8(float64(blend(r00, r10, r01, r11))*a + 18*(1-a))
			g := uint8(float64(blend(g00, g10, g01, g11))*a + 20*(1-a))
			b := uint8(float64(blend(b00, b10, b01, b11))*a + 28*(1-a))
			dst.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	return dst
}
