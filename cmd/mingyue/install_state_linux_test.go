//go:build linux

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/KOPElan/mingyue/internal/cli"
	"github.com/KOPElan/mingyue/internal/config"
	"github.com/KOPElan/mingyue/internal/store"
)

func fakeInstallAccounts() installAccounts {
	users := map[string]*user.User{
		"elan":       {Username: "elan", Uid: "1001", Gid: "2001"},
		"admin":      {Username: "admin", Uid: "1002", Gid: "2002"},
		"root":       {Username: "root", Uid: "0", Gid: "0"},
		"root-alias": {Username: "root-alias", Uid: "0", Gid: "0"},
	}
	groups := map[string]*user.Group{
		"elan-group":  {Name: "elan-group", Gid: "2001"},
		"admin-group": {Name: "admin-group", Gid: "2002"},
		"shared":      {Name: "shared", Gid: "2003"},
		"root":        {Name: "root", Gid: "0"},
	}
	return installAccounts{
		user: func(name string) (*user.User, error) {
			if v := users[name]; v != nil {
				return v, nil
			}
			return nil, fmt.Errorf("unknown user %s", name)
		},
		userID: func(id string) (*user.User, error) {
			for _, v := range users {
				if v.Uid == id && v.Username != "root-alias" {
					return v, nil
				}
			}
			return nil, fmt.Errorf("unknown uid %s", id)
		},
		groupID: func(id string) (*user.Group, error) {
			for _, v := range groups {
				if v.Gid == id {
					return v, nil
				}
			}
			return nil, fmt.Errorf("unknown gid %s", id)
		},
		group: func(name string) (*user.Group, error) {
			if v := groups[name]; v != nil {
				return v, nil
			}
			return nil, fmt.Errorf("unknown group %s", name)
		},
	}
}

func TestInstallSettingsResolution(t *testing.T) {
	accounts := fakeInstallAccounts()
	saved := installSettings{"elan", "elan-group", 1001, 2001, "127.0.0.1:8080"}
	legacy := legacyInstallUnit{"elan", "elan-group", "127.0.0.1:8080"}
	owner := installOwner{1001, 2001}
	other := installOwner{1002, 2002}
	badUID := saved
	badUID.UID = 9999
	badGID := saved
	badGID.GID = 9999
	missingUser := saved
	missingUser.User = "removed"
	missingGroup := saved
	missingGroup.Group = "removed"
	conflict := legacyInstallUnit{"admin", "admin-group", ":7070"}
	changedListen := legacyInstallUnit{"elan", "elan-group", ":9090"}
	customGroup := legacyInstallUnit{"elan", "shared", "[::1]:8080"}
	defaultElan := installSettings{"elan", "elan-group", 1001, 2001, ":7070"}
	changed := saved
	changed.Listen = ":9090"
	shared := installSettings{"elan", "shared", 1001, 2003, "[::1]:8080"}
	for _, tc := range []struct {
		name                    string
		saved                   *installSettings
		unit                    *legacyInstallUnit
		data                    *installOwner
		requested, listen, sudo string
		want                    installSettings
		wantErr                 bool
	}{
		{name: "first sudo", sudo: "elan", want: defaultElan},
		{name: "first root explicit user listen", requested: "elan", listen: saved.Listen, want: saved},
		{name: "first root implicit", wantErr: true},
		{name: "root UID alias", requested: "root-alias", wantErr: true},
		{name: "root explicit", requested: "root", wantErr: true},
		{name: "legacy same admin", unit: &legacy, data: &owner, sudo: "elan", want: saved},
		{name: "legacy different admin", unit: &legacy, data: &owner, sudo: "admin", want: saved},
		{name: "legacy direct root", unit: &legacy, data: &owner, want: saved},
		{name: "legacy explicit same user", unit: &legacy, data: &owner, requested: "elan", sudo: "admin", want: saved},
		{name: "legacy explicit different user", unit: &legacy, data: &owner, requested: "admin", wantErr: true},
		{name: "legacy mismatched owner", unit: &legacy, data: &other, wantErr: true},
		{name: "legacy custom group", unit: &customGroup, data: &owner, sudo: "admin", want: shared},
		{name: "saved upgrade different admin", saved: &saved, unit: &legacy, data: &owner, sudo: "admin", want: saved},
		{name: "saved upgrade direct root", saved: &saved, unit: &legacy, data: &owner, want: saved},
		{name: "saved explicit new address", saved: &saved, unit: &legacy, data: &owner, listen: ":9090", want: changed},
		{name: "saved current unit address", saved: &saved, unit: &changedListen, data: &owner, want: changed},
		{name: "saved refused user switch", saved: &saved, unit: &legacy, data: &owner, requested: "admin", wantErr: true},
		{name: "saved unit identity conflict", saved: &saved, unit: &conflict, data: &owner, wantErr: true},
		{name: "saved account UID changed", saved: &badUID, data: &owner, wantErr: true},
		{name: "saved group GID changed", saved: &badGID, data: &owner, wantErr: true},
		{name: "saved user removed", saved: &missingUser, data: &owner, wantErr: true},
		{name: "saved group removed", saved: &missingGroup, data: &owner, wantErr: true},
		{name: "reinstall after new uninstall", saved: &saved, data: &owner, sudo: "admin", want: saved},
		{name: "reinstall after legacy uninstall", data: &owner, sudo: "admin", want: defaultElan},
		{name: "reinstall legacy explicit listen", data: &owner, listen: saved.Listen, sudo: "admin", want: saved},
		{name: "reinstall legacy refused user switch", data: &owner, requested: "admin", wantErr: true},
		{name: "invalid listen before mutation", saved: &saved, listen: ":8080\nUser=root", wantErr: true},
		{name: "saved retained directory not present", saved: &saved, sudo: "admin", want: saved},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolveInstallSettings(accounts, tc.saved, tc.unit, tc.data, tc.requested, tc.listen, tc.sudo)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected failure, got %+v", got)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("got %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}

func TestInstallRenderAndLegacyRoundTrip(t *testing.T) {
	settings := installSettings{"elan", "shared", 1001, 2003, "[::1]:8080"}
	units := renderInstallUnits(settings, "/usr/local/bin/mingyue")
	web := units[installWebUnitPath]
	if !strings.Contains(web, "NoNewPrivileges=true") {
		t.Fatal(web)
	}
	legacy, err := parseLegacyInstallUnit(web)
	if err != nil || *legacy != (legacyInstallUnit{settings.User, settings.Group, settings.Listen}) {
		t.Fatalf("legacy: %+v, %v", legacy, err)
	}
	socket := units["/etc/systemd/system/mingyue-helper.socket"]
	for _, expected := range []string{"SocketUser=root", "SocketGroup=shared", "SocketMode=0660", "ListenStream=/run/mingyue/helper.sock"} {
		if !strings.Contains(socket, expected+"\n") {
			t.Fatalf("socket missing %s: %s", expected, socket)
		}
	}
	helper := units["/etc/systemd/system/mingyue-helper.service"]
	if !strings.Contains(helper, "User=root\nGroup=root\n") || !strings.Contains(helper, "NoNewPrivileges=true") {
		t.Fatal(helper)
	}
	for _, invalid := range []string{
		strings.Replace(web, "User=elan", "User=elan\nUser=admin", 1),
		strings.Replace(web, "Group=shared\n", "", 1),
		strings.Replace(web, "server --listen", "server --dev --listen", 1),
		strings.Replace(web, "[::1]:8080", ":8080\nExecStart=/bin/sh", 1),
	} {
		if _, err := parseLegacyInstallUnit(invalid); err == nil {
			t.Fatalf("accepted ambiguous unit: %s", invalid)
		}
	}
}

func TestInstallSettingsPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "install.json")
	settings := installSettings{"elan", "elan-group", 1001, 2001, ":8080"}
	if got, err := readInstallSettings(path); err != nil || got != nil {
		t.Fatalf("missing: %+v %v", got, err)
	}
	if err := writeInstallSettings(path, settings); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("settings mode: %v %v", info, err)
	}
	if got, err := readInstallSettings(path); err != nil || *got != settings {
		t.Fatalf("read: %+v %v", got, err)
	}
	settings.Listen = ":9090"
	if err := writeInstallSettings(path, settings); err != nil {
		t.Fatal(err)
	}
	if got, err := readInstallSettings(path); err != nil || *got != settings {
		t.Fatalf("updated: %+v %v", got, err)
	}
	if err := os.Chmod(path, 0o666); err != nil {
		t.Fatal(err)
	}
	if _, err := readInstallSettings(path); err == nil {
		t.Fatal("accepted writable settings")
	}
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{invalid"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readInstallSettings(path); err == nil {
		t.Fatal("accepted corrupt settings")
	}
	link := filepath.Join(filepath.Dir(path), "link.json")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if _, err := readInstallSettings(link); err == nil {
		t.Fatal("accepted symlink")
	}
}

func TestInstallDataPermissionPreflight(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	uid, gid := os.Geteuid(), os.Getegid()
	settings := installSettings{"test", "test", uid, gid, ":7070"}
	if owner, err := inspectInstallDataDir(dir); owner != nil || err != nil {
		t.Fatalf("missing: %+v %v", owner, err)
	}
	if err := ensureInstallDataDir(dir, nil, settings); err != nil {
		t.Fatal(err)
	}
	owner, err := inspectInstallDataDir(dir)
	if err != nil || *owner != (installOwner{uid, gid}) {
		t.Fatalf("owner %+v %v", owner, err)
	}

	// Use the actual application's SQLite implementation and WAL mode.
	dbPath := filepath.Join(dir, "mingyue.db")
	db, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.InitializeSetup(context.Background(), store.SetupParams{Username: "owner", Password: "test-password", PortalTitle: "Retained"}); err != nil {
		t.Fatal(err)
	}
	if err := validateInstallDatabase(dir, uid); err != nil {
		t.Fatal(err)
	}
	// No directory, DB or arbitrary file permissions change during upgrade.
	payload := filepath.Join(dir, "attachment")
	if err := os.WriteFile(payload, []byte("retained"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o770); err != nil {
		t.Fatal(err)
	}
	if err := ensureInstallDataDir(dir, owner, settings); err != nil {
		t.Fatal(err)
	}
	for path, mode := range map[string]os.FileMode{dir: 0o770, payload: 0o640} {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != mode {
			t.Fatalf("%s mode changed: %v %v", path, info, err)
		}
	}
	if err := validateInstallDatabase(dir, uid+1); err == nil {
		t.Fatal("accepted another UID's SQLite database")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.Authenticate(context.Background(), "owner", "test-password"); err != nil {
		_ = reopened.Close()
		t.Fatalf("existing DB account was not retained: %v", err)
	}
	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dbPath, 0o400); err != nil {
		t.Fatal(err)
	}
	if err := validateInstallDatabase(dir, uid); err == nil {
		t.Fatal("accepted read-only database")
	}
	if err := os.Chmod(dbPath, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, sidecar := range []string{"mingyue.db-wal", "mingyue.db-shm", "mingyue.db-journal"} {
		p := filepath.Join(dir, sidecar)
		if err := os.Symlink(payload, p); err != nil {
			t.Fatal(err)
		}
		if err := validateInstallDatabase(dir, uid); err == nil {
			t.Fatalf("accepted symlink %s", sidecar)
		}
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	if _, err := inspectInstallDataDir(dir); err == nil {
		t.Fatal("accepted non-writable directory")
	}
	if err := os.Chmod(dir, 0o750); err != nil {
		t.Fatal(err)
	}
}

func TestInstallAuditPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "audit")
	if err := ensureInstallAudit(dir, os.Geteuid(), os.Getegid()); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dir)
	if err != nil || info.Mode().Perm() != 0o770 || info.Mode()&os.ModeSetgid == 0 {
		t.Fatalf("audit dir mode %v %v", info, err)
	}
	path := filepath.Join(dir, "privileged-audit.log")
	info, err = os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o660 {
		t.Fatalf("audit log mode %v %v", info, err)
	}
	if err := os.WriteFile(path, []byte("existing audit"), 0o660); err != nil {
		t.Fatal(err)
	}
	if err := ensureInstallAudit(dir, os.Geteuid(), os.Getegid()); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "existing audit" {
		t.Fatalf("audit modified: %q %v", got, err)
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, path); err != nil {
		t.Fatal(err)
	}
	if err := ensureInstallAudit(dir, os.Geteuid(), os.Getegid()); err == nil {
		t.Fatal("accepted symlink")
	}
	info, err = os.Stat(outside)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("external file permission changed: %v %v", info, err)
	}
}

func TestInstallSocketRebindOrder(t *testing.T) {
	want := [][]string{
		{"daemon-reload"},
		{"stop", "mingyue.service", "mingyue-helper.socket", "mingyue-helper.service"},
		{"enable", "--now", "mingyue-helper.socket"},
		{"enable", "mingyue.service"},
		{"restart", "mingyue.service"},
	}
	if got := installSystemctlCommands(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestInstallSuccessShowsBuildVersion(t *testing.T) {
	oldLang, oldVersion := cli.Output, config.Version
	t.Cleanup(func() { cli.Output, config.Version = oldLang, oldVersion })
	t.Setenv("MINGYUE_VERSION", "latest")
	config.Version = "1.3.1-dev.2"
	for lang, want := range map[cli.Language]string{
		cli.Simplified:  "安装成功",
		cli.Traditional: "安裝成功",
		cli.English:     "installed",
	} {
		cli.Output = lang
		var out strings.Builder
		printInstallSuccess(&out)
		if !strings.HasPrefix(out.String(), "✔ MingYue v1.3.1-dev.2 "+want) || strings.Contains(out.String(), "latest") {
			t.Errorf("%s: unexpected install output %q", lang, out.String())
		}
	}
}

func TestInstallScriptForwardsExplicitFlagsOnly(t *testing.T) {
	bin := t.TempDir()
	// Simulate a downloaded installer without networking or system changes.
	curl := `#!/bin/bash
set -e
while [[ $# -gt 0 ]]; do
  case "$1" in
    -o) out="$2"; shift 2;;
    *SHA256SUMS.txt) exit 1;;
    *) shift;;
  esac
done
cat > "$out" <<'SH'
#!/bin/bash
echo "LANGUAGE:$MINGYUE_LANG"
printf 'ARG:%s\n' "$@"
echo 'ACTUAL_LISTEN:127.0.0.1:8080'
SH
`
	for filename, content := range map[string]string{"curl": curl, "sudo": "#!/bin/bash\nexec \"$@\"\n"} {
		if err := os.WriteFile(filepath.Join(bin, filename), []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		args      []string
		lang      string
		forwarded []string
	}{
		{nil, "zh-TW", nil},
		{[]string{"--user", "elan", "--listen", ":9090"}, "zh-TW", []string{"--user", "elan", "--listen", ":9090"}},
		{[]string{"--version", "v1.2.1", "--lang=en_US.UTF-8", "--user", "alex"}, "en-US", []string{"--user", "alex"}},
		{[]string{"--lang", "zh-CN", "--allow-terminal-sudo"}, "zh-CN", []string{"--allow-terminal-sudo"}},
	} {
		args := tc.args
		cmd := exec.Command("bash", append([]string{"../../install.sh"}, args...)...)
		cmd.Env = append(os.Environ(), "MINGYUE_LANG=zh-Hant", "PATH="+bin+":"+os.Getenv("PATH"))
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("script: %s %v", out, err)
		}
		got := string(out)
		if !strings.Contains(got, "ARG:install\n") || !strings.Contains(got, "ACTUAL_LISTEN:127.0.0.1:8080") || strings.Contains(got, ":7070") {
			t.Fatal(got)
		}
		if !strings.Contains(got, "LANGUAGE:"+tc.lang+"\n") || strings.Contains(got, "ARG:--lang") {
			t.Fatal(got)
		}
		for _, arg := range tc.forwarded {
			if !strings.Contains(got, "ARG:"+arg+"\n") {
				t.Fatalf("missing %s in %s", arg, got)
			}
		}
		if len(args) == 0 && strings.Contains(got, "ARG:--listen") {
			t.Fatal("script injected a default listen flag")
		}
	}
}

func TestInstallScriptReleaseAssets(t *testing.T) {
	for _, tc := range []struct {
		arch, asset, mode, lang, message string
	}{
		{"aarch64", "arm64", "good", "zh-CN", "正在校验 SHA256"},
		{"x86_64", "amd64", "good", "en-US", "Verifying SHA256"},
		{"arm64", "arm64", "mismatch", "en-US", "Checksum verification failed"},
		{"amd64", "amd64", "missing", "zh-TW", "無法下載 SHA256SUMS.txt"},
		{"aarch64", "arm64", "no-tool", "en-US", "sha256sum was not found"},
	} {
		t.Run(tc.arch+"-"+tc.mode, func(t *testing.T) {
			bin := t.TempDir()
			// Private PATH: the script can only download and install a local fixture.
			for _, name := range []string{"mktemp", "rm", "chmod", "env", "sha256sum"} {
				if name == "sha256sum" && tc.mode == "no-tool" {
					continue
				}
				path, err := exec.LookPath(name)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(path, filepath.Join(bin, name)); err != nil {
					t.Fatal(err)
				}
			}
			for name, src := range map[string]string{
				"sudo":  `exec "$@"`,
				"uname": `if [[ $1 == -s ]]; then echo Linux; else echo "$TEST_ARCH"; fi`,
				"curl": `set -eu
while [[ $# -gt 0 ]]; do
  case "$1" in
    -o) out="$2"; shift 2;;
    https://*) url="$1"; shift;;
    *) shift;;
  esac
done
[[ $url == "https://github.com/KOPElan/mingyue/releases/latest/download/${out##*/}" ]] || exit 1
if [[ "$url" == */SHA256SUMS.txt ]]; then
  [[ $TEST_MODE != missing ]] || exit 1
  cd "${out%/*}"
  sha256sum mingyue-linux-* > "$out"
  if [[ "$TEST_MODE" == mismatch ]]; then echo '# changed' >> mingyue-linux-"$TEST_ASSET"; fi
else
  printf '#!/bin/bash\necho "INSTALLED:%s"\n' "${url##*/}" > "$out"
fi`,
			} {
				if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/bash\n"+src+"\n"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("bash", "../../install.sh", "--lang", tc.lang)
			cmd.Env = []string{"PATH=" + bin, "TEST_ARCH=" + tc.arch, "TEST_MODE=" + tc.mode, "TEST_ASSET=" + tc.asset}
			out, err := cmd.CombinedOutput()
			success := tc.mode != "mismatch"
			got := string(out)
			if (err == nil) != success || !strings.Contains(got, tc.message) || strings.Contains(got, "INSTALLED:mingyue-linux-"+tc.asset) != success || (!success && strings.Contains(got, "INSTALLED:")) {
				t.Fatalf("install result: %v\n%s", err, got)
			}
		})
	}
}
