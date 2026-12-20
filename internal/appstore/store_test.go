package appstore

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleCasaOSCompose = `name: jellyfin
services:
  jellyfin:
    image: jellyfin/jellyfin:latest
    ports:
      - target: 8096
        published: "8096"
        protocol: tcp
    volumes:
      - type: bind
        source: /DATA/AppData/$AppID/config
        target: /config
    environment:
      - TZ=$TZ
      - PUID=$PUID
x-casaos:
  main: jellyfin
  architectures:
    - amd64
    - arm64
  category: Media
  developer: Jellyfin
  icon: https://example.com/jellyfin.png
  title:
    en_us: Jellyfin
    zh_cn: Jellyfin 影音库
  tagline:
    en_us: Free media server
    zh_cn: 开源免费家庭媒体中心
  port_map: "8096"
  scheme: http
  index: /
`

func TestExtractStoreTarballAndRender(t *testing.T) {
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

	addFile("mingyue-store-main/Apps/Jellyfin/docker-compose.yml", sampleCasaOSCompose)
	addFile("mingyue-store-main/Apps/Jellyfin/icon.svg", "<svg/>")
	addFile("mingyue-store-main/Apps/Jellyfin/screenshot-1.png", "PNG")
	addFile("mingyue-store-main/README.md", "ignored")

	if err := tw.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := gzw.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}

	src := Source{ID: "test-store", Name: "Test Store", RepoURL: "https://github.com/KOPElan/mingyue-store", Branch: "main"}
	cacheDir := filepath.Join(t.TempDir(), "cache")
	items, err := ExtractStoreTarball(&buf, src, cacheDir)
	if err != nil {
		t.Fatalf("ExtractStoreTarball: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 app, got %d", len(items))
	}
	app := items[0]
	if app.TitleZH != "Jellyfin 影音库" || app.Category != "Media" || app.PortMap != "8096" {
		t.Fatalf("unexpected parsed app: %+v", app)
	}
	if !strings.HasPrefix(app.IconURL, "/api/v1/appstore/assets/test-store/Jellyfin/icon.svg") {
		t.Fatalf("expected local icon URL, got %q", app.IconURL)
	}
	if len(app.Screenshots) != 1 {
		t.Fatalf("expected 1 local screenshot, got %v", app.Screenshots)
	}
	if _, err := os.Stat(filepath.Join(cacheDir, "catalog.json")); err != nil {
		t.Fatalf("expected catalog.json to exist: %v", err)
	}

	rendered := RenderCompose(sampleCasaOSCompose, "my-jellyfin", "8096", "18096", "/srv/apps")
	if !strings.Contains(rendered, "/srv/apps/my-jellyfin/config") {
		t.Fatalf("expected substituted data dir, got:\n%s", rendered)
	}
	if !strings.Contains(rendered, `published: "18096"`) {
		t.Fatalf("expected overridden published port 18096, got:\n%s", rendered)
	}
}

func TestExtractNativeStoreTarball(t *testing.T) {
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

	nativeMeta := `{"id":"navidrome","name":{"en_us":"Navidrome","zh_cn":"Navidrome 音乐库"},"tagline":{"en_us":"Music server","zh_cn":"私人音乐服务"},"category":"Media","version":"latest","port":"4533","scheme":"http","index_path":"/"}`
	pureCompose := "name: navidrome\nservices:\n  navidrome:\n    image: deluan/navidrome:latest\n"
	addFile("mingyue-store-main/apps/navidrome/app.json", nativeMeta)
	addFile("mingyue-store-main/apps/navidrome/docker-compose.yml", pureCompose)
	addFile("mingyue-store-main/apps/navidrome/icon.svg", "<svg/>")
	addFile("mingyue-store-main/apps/navidrome/screenshots/01.png", "PNGDATA")

	if err := tw.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := gzw.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}

	src := Source{ID: "mingyue-official", Name: "MingYue", RepoURL: "https://github.com/KOPElan/mingyue-store", Branch: "main"}
	items, err := ExtractStoreTarball(&buf, src, filepath.Join(t.TempDir(), "cache"))
	if err != nil {
		t.Fatalf("ExtractStoreTarball native: %v", err)
	}
	if len(items) != 1 || items[0].TitleZH != "Navidrome 音乐库" || items[0].PortMap != "4533" {
		t.Fatalf("unexpected native item: %+v", items)
	}
	if len(items[0].Screenshots) != 1 {
		t.Fatalf("expected 1 nested screenshot, got %v", items[0].Screenshots)
	}
}
