package appstore

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestRenderComposeVars(t *testing.T) {
	fields := []ConfigField{{Key: "PORT", Default: " 8080 "}, {Key: "EMPTY"}, {Key: "MISSING"}, {Key: "TZ", Default: "bad"}}
	vars := map[string]string{"PORT": "  ", "PORT_HTTPS": " 8443 ", "TZ": "bad", "EMPTY": " ", "TEXT": "$PORT/${TZ}"}
	for _, tc := range []struct{ in, want string }{
		{"$PORT $PORT_HTTPS ${PORT} $PORT2 ${PORT2}", "8080 8443 8080 $PORT2 ${PORT2}"},
		{"$TZ $TZ_SUFFIX $PUID2 $AppID2 $APP_ID_X", "Asia/Shanghai $TZ_SUFFIX $PUID2 $AppID2 $APP_ID_X"},
		{"$$PORT $${PORT} $$$PORT $$HOSTNAME $$TZ", "$$PORT $${PORT} $$8080 $$HOSTNAME $$TZ"},
		{"$TEXT", "$$PORT/$${TZ}"},
		{"${PORT:-$${OTHER}}/${MISSING:-$${PORT}}", "8080/$${PORT}"},
		{"${MISSING:-${PORT:?required}}", "8080"},
		{"${PORT:-broken", "${PORT:-broken"},
		{"${PORT:-80} ${PORT:?required} ${TZ:-UTC}", "8080 8080 Asia/Shanghai"},
		{"${EMPTY:-80}/${EMPTY-80}/${MISSING-80}", "80//80"},
		{"${EMPTY:+yes}/${EMPTY+yes}/${MISSING+yes}", "/yes/"},
		{"${EMPTY:?required}/${EMPTY?error}/${MISSING?error}", "${EMPTY:?required}//${MISSING?error}"},
		{"${MISSING:-${EMPTY:-$PORT}} ${PORT:+$PORT_HTTPS}", "8080 8443"},
		{"${OTHER:-80} ${OTHER:?error} $9", "${OTHER:-80} ${OTHER:?error} $9"},
	} {
		t.Run(tc.in, func(t *testing.T) {
			raw := "value: '" + tc.in + "'\n"
			want := "value: '" + tc.want + "'\n"
			if got := RenderComposeVars(raw, "demo", "", "", "", fields, vars); got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestRenderComposeValuesOnly(t *testing.T) {
	raw := `# $TZ
labels:
  "$TZ": "before # $PORT" # $PORT
command: |
  echo $PORT
  # $TZ
password: $SECRET
`
	secret := "x # ': \"\nkey: $PORT"
	got := RenderComposeVars(raw, "demo", "", "", "", []ConfigField{{Key: "PORT", Default: "80"}}, map[string]string{"PORT": " 9000 ", "SECRET": secret})
	for _, part := range []string{"# $TZ", `"$TZ": "before # 9000" # $PORT`, "echo 9000\n  # Asia/Shanghai"} {
		if !strings.Contains(got, part) {
			t.Fatalf("missing %q in:\n%s", part, got)
		}
	}
	var doc struct{ Password string }
	if err := yaml.Unmarshal([]byte(got), &doc); err != nil || doc.Password != strings.ReplaceAll(secret, "$", "$$") {
		t.Fatalf("secret was not preserved as one scalar: %q, %v", doc.Password, err)
	}
}

func TestRenderComposeCasaOSPaths(t *testing.T) {
	raw := `volumes:
  - /DATA/AppData/$AppID/config
  - /DATA/AppData/${AppID}/data
  - /DATA/AppData/$AppID2
  - ./relative
env: "${PUID}:$PGID $UMASK $APP_ID ${AppID} $TZ"
ports:
  - "80:80"
`
	got := RenderCompose(raw, " My.App ", "80", "8080", "/srv/custom/")
	for _, part := range []string{"/srv/custom/my-app/config", "/srv/custom/my-app/data", "/DATA/AppData/$AppID2", "./relative", "1000:1000 022 my-app my-app Asia/Shanghai", `"8080:80"`} {
		if !strings.Contains(got, part) {
			t.Fatalf("missing %q in:\n%s", part, got)
		}
	}
	if !strings.Contains(RenderCompose(raw, "demo", "", "", ""), "/srv/mingyue/apps/demo/config") {
		t.Fatal("missing default root")
	}
}

func TestRenderComposeDocuments(t *testing.T) {
	raw := "x-default: &v $TZ\ncopy: *v\n---\nname: $AppID\n"
	want := "x-default: &v Asia/Shanghai\ncopy: *v\n---\nname: demo\n"
	if got := RenderCompose(raw, "demo", "", "", ""); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	for _, raw := range []string{"foo:  $$TZ # $TZ", "foo: [$TZ", "foo: $UNKNOWN"} {
		if got := RenderCompose(raw, "demo", "", "", ""); got != raw {
			t.Fatalf("unexpected rewrite of %q to %q", raw, got)
		}
	}
}

func TestRenderComposePublishedPorts(t *testing.T) {
	const raw = `# published: 80
services:
  other:
    image: nginx
    ports: ["80:81"]
  web:
    image: nginx
    ports:
      - target: 8080
        published: 8080
      - target: 8000
        published: 80 # keep
      - "80:9000/udp"
    labels:
      note: "published: 80"
x-casaos:
  main: web
`
	got := RenderCompose(raw, "other", "80", "18080", "")
	var parsed map[string]any
	if err := yaml.Unmarshal([]byte(got), &parsed); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`published: 8080`, `published: "18080" # keep`, `"80:9000/udp"`, `"80:81"`, `note: "published: 80"`, `# published: 80`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %s", want, got)
		}
	}
	for _, tc := range []struct{ binding, want string }{
		{"80:3000/tcp", "18080:3000/tcp"}, {"127.0.0.1:80:8000", "127.0.0.1:18080:8000"},
		{"[::1]:80:8080/udp", "[::1]:18080:8080/udp"}, {"8080:80", "8080:80"}, {"80", "80"}, {"80-82:80-82", "80-82:80-82"},
	} {
		src := "services:\n  web:\n    ports: ['" + tc.binding + "']\n"
		rendered := RenderCompose(src, "web", "80", "18080", "")
		if !strings.Contains(rendered, "'"+tc.want+"'") {
			t.Errorf("binding %q: %s", tc.binding, rendered)
		}
	}
	if got := RenderCompose(raw, "demo", "8", "1234", ""); got != raw {
		t.Fatal("unmatched prefix changed template")
	}
}

func TestRenderComposePreservesValidatedStackName(t *testing.T) {
	got := RenderCompose("volumes:\n  - /DATA/AppData/$AppID/data\n", " My-App_ ", "", "", "/srv/apps")
	if !strings.Contains(got, "/srv/apps/my-app_/data") {
		t.Fatal(got)
	}
}
