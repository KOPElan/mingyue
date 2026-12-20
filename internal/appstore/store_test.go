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
