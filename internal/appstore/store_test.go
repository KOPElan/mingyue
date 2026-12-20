package appstore

import (
	"archive/tar"
	"archive/zip"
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

func buildTarGz(t *testing.T, files map[string]string) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	gzw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gzw)
	for name, content := range files {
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
	if err := tw.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := gzw.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}
	return &buf
}

func TestListAdapters(t *testing.T) {
	list := ListAdapters()
	if len(list) < 3 {
		t.Fatalf("expected at least 3 adapters, got %+v", list)
	}
	if list[0].ID != "native" || list[1].ID != "casaos" || list[2].ID != "local" {
		t.Fatalf("unexpected adapter order: %+v", list)
	}
}

func TestCasaOSAdapterAndRender(t *testing.T) {
	adapter, ok := GetAdapter("casaos")
	if !ok {
		t.Fatal("expected casaos adapter to be registered")
	}
	buf := buildTarGz(t, map[string]string{
		"casaos-store-main/Apps/Jellyfin/docker-compose.yml": sampleCasaOSCompose,
		"casaos-store-main/Apps/Jellyfin/icon.svg":           "<svg/>",
		"casaos-store-main/Apps/Jellyfin/screenshot-1.png":   "PNG",
		"casaos-store-main/README.md":                        "ignored",
	})
	src := Source{ID: "casaos-test", Name: "CasaOS Test", Adapter: "casaos", RepoURL: "https://github.com/IceWhaleTech/CasaOS-AppStore", Branch: "main"}
	cacheDir := filepath.Join(t.TempDir(), "cache")
	items, err := adapter.ExtractTarball(buf, src, cacheDir)
	if err != nil {
		t.Fatalf("casaos ExtractTarball: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 app, got %d", len(items))
	}
	app := items[0]
	if app.SourceAdapter != "casaos" || app.TitleZH != "Jellyfin 影音库" || app.Category != "Media" || app.PortMap != "8096" {
		t.Fatalf("unexpected parsed app: %+v", app)
	}
	if !strings.HasPrefix(app.IconURL, "/api/v1/appstore/assets/casaos-test/Jellyfin/icon.svg") {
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

func TestNativeAdapterTarball(t *testing.T) {
	adapter, ok := GetAdapter("native")
	if !ok {
		t.Fatal("expected native adapter to be registered")
	}
	nativeMeta := `{"id":"navidrome","name":{"en_us":"Navidrome","zh_cn":"Navidrome 音乐库"},"tagline":{"en_us":"Music server","zh_cn":"私人音乐服务"},"category":"Media","version":"latest","port":"4533","scheme":"http","index_path":"/"}`
	pureCompose := "name: navidrome\nservices:\n  navidrome:\n    image: deluan/navidrome:latest\n"
	buf := buildTarGz(t, map[string]string{
		"mingyue-store-main/apps/navidrome/app.json":           nativeMeta,
		"mingyue-store-main/apps/navidrome/docker-compose.yml": pureCompose,
		"mingyue-store-main/apps/navidrome/icon.svg":           "<svg/>",
		"mingyue-store-main/apps/navidrome/screenshots/01.png": "PNGDATA",
	})
	src := Source{ID: "mingyue-official", Name: "MingYue", Adapter: "native", RepoURL: "https://github.com/KOPElan/mingyue-store", Branch: "main"}
	items, err := adapter.ExtractTarball(buf, src, filepath.Join(t.TempDir(), "cache"))
	if err != nil {
		t.Fatalf("native ExtractTarball: %v", err)
	}
	if len(items) != 1 || items[0].SourceAdapter != "native" || items[0].TitleZH != "Navidrome 音乐库" || items[0].PortMap != "4533" {
		t.Fatalf("unexpected native item: %+v", items)
	}
	if len(items[0].Screenshots) != 1 {
		t.Fatalf("expected 1 nested screenshot, got %v", items[0].Screenshots)
	}
}

func TestLocalPrivateStoreCRUDAndZip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "local-home")
	if err := InitLocalStore(dir, "My Lab Store"); err != nil {
		t.Fatalf("InitLocalStore: %v", err)
	}
	slug, err := SaveLocalApp(dir, "My Lab Store", LocalAppInput{
		Slug:        "My App",
		Title:       "My App",
		TitleZH:     "我的应用",
		TaglineZH:   "私有部署模板",
		Category:    "Utilities",
		Port:        "8088",
		ComposeYAML: "name: my-app\nservices:\n  app:\n    image: nginx:alpine\n",
	})
	if err != nil {
		t.Fatalf("SaveLocalApp: %v", err)
	}
	if slug != "my-app" {
		t.Fatalf("expected sanitized slug my-app, got %q", slug)
	}

	src := Source{ID: "local-1", Name: "My Lab Store", Adapter: "local", Enabled: true}
	items, err := LoadLocalApps(src, dir)
	if err != nil {
		t.Fatalf("LoadLocalApps: %v", err)
	}
	if len(items) != 1 || items[0].SourceAdapter != "local" || items[0].TitleZH != "我的应用" || items[0].PortMap != "8088" {
		t.Fatalf("unexpected local apps: %+v", items)
	}

	var zipBuf bytes.Buffer
	if err := ExportLocalStoreZip(dir, &zipBuf); err != nil {
		t.Fatalf("ExportLocalStoreZip: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(zipBuf.Bytes()), int64(zipBuf.Len()))
	if err != nil {
		t.Fatalf("open exported zip: %v", err)
	}
	found := map[string]bool{}
	for _, f := range zr.File {
		found[f.Name] = true
	}
	for _, want := range []string{"index.json", "README.md", "apps/my-app/app.json", "apps/my-app/docker-compose.yml"} {
		if !found[want] {
			t.Fatalf("expected %s in exported zip, got %v", want, found)
		}
	}

	if err := DeleteLocalApp(dir, "My Lab Store", "my-app"); err != nil {
		t.Fatalf("DeleteLocalApp: %v", err)
	}
	items, err = LoadLocalApps(src, dir)
	if err != nil {
		t.Fatalf("LoadLocalApps after delete: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected 0 apps after delete, got %d", len(items))
	}
}

func TestValidateLocalStoreDirStrict(t *testing.T) {
	emptyDir := t.TempDir()
	if _, err := ValidateLocalStoreDir(emptyDir); err == nil {
		t.Fatal("expected empty directory to fail strict MingYue Store validation")
	}

	validDir := filepath.Join(t.TempDir(), "my-store")
	if err := InitLocalStore(validDir, "Strict Store"); err != nil {
		t.Fatalf("InitLocalStore: %v", err)
	}
	idx, err := ValidateLocalStoreDir(validDir)
	if err != nil {
		t.Fatalf("expected initialized store to pass validation: %v", err)
	}
	if idx.FormatVersion != 1 || idx.StoreName != "Strict Store" {
		t.Fatalf("unexpected validated index: %+v", idx)
	}
}
