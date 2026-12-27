package appstore

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestFindBindMountDirs(t *testing.T) {
	compose := `services:
  npm:
    image: jc21/nginx-proxy-manager:latest
    volumes:
      - type: bind
        source: /srv/mingyue/apps/npm/data
        target: /data
      - type: bind
        source: /srv/mingyue/apps/npm/letsencrypt
        target: /etc/letsencrypt
      - type: bind
        source: /srv/mingyue/apps/npm/auto-ok
        target: /auto
        bind:
          create_host_path: true
      - type: bind
        source: ./relative-data
        target: /rel
      - type: bind
        source: /srv/mingyue/apps/npm/data
        target: /data-dup
      - type: bind
        source: /etc/localtime
        target: /etc/localtime
        read_only: true
      - type: bind
        source: /var/run/docker.sock
        target: /var/run/docker.sock
      - type: bind
        source: /srv/mingyue/apps/npm/config.yml
        target: /app/config.yml
      - /srv/mingyue/apps/npm/short:/short
      - named_vol:/var/lib/data
      - type: volume
        source: other_vol
        target: /vol
      - type: bind
        source: /srv/mingyue/apps/${UNSET}/dir
        target: /unset
`
	got := FindBindMountDirs(compose, "/srv/mingyue/apps/npm")
	want := []string{
		"/srv/mingyue/apps/npm/data",
		"/srv/mingyue/apps/npm/letsencrypt",
		"/srv/mingyue/apps/npm/relative-data",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FindBindMountDirs() = %v, want %v", got, want)
	}
}

func TestFindMissingBindDirs(t *testing.T) {
	stackDir := t.TempDir()
	existing := filepath.Join(stackDir, "data")
	missing := filepath.Join(stackDir, "letsencrypt")
	if err := os.MkdirAll(existing, 0o755); err != nil {
		t.Fatal(err)
	}

	compose := "services:\n  app:\n    image: alpine\n    volumes:\n" +
		"      - type: bind\n        source: " + existing + "\n        target: /data\n" +
		"      - type: bind\n        source: ./letsencrypt\n        target: /etc/letsencrypt\n" +
		"      - type: bind\n        source: " + filepath.Join(stackDir, "config.json") + "\n        target: /app/config.json\n"

	got := FindMissingBindDirs(compose, stackDir)
	want := []string{missing}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FindMissingBindDirs() = %v, want %v", got, want)
	}
}
