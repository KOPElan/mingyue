package bootstrap

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLockFileLifecycle(t *testing.T) {
	lockPath := filepath.Join(t.TempDir(), "etc", "mingyue", "features.json")

	if IsFeatureEnabled(lockPath, "samba") {
		t.Fatalf("expected samba disabled when lockfile absent")
	}

	if err := SetFeatureEnabled(lockPath, "samba", true, "sudo:elan"); err != nil {
		t.Fatalf("SetFeatureEnabled true failed: %v", err)
	}
	if !IsFeatureEnabled(lockPath, "samba") {
		t.Fatalf("expected samba enabled")
	}

	if err := SetFeatureEnabled(lockPath, "samba", false, "sudo:elan"); err != nil {
		t.Fatalf("SetFeatureEnabled false failed: %v", err)
	}
	if IsFeatureEnabled(lockPath, "samba") {
		t.Fatalf("expected samba disabled")
	}
}

func TestParseOSReleaseAndPackageManager(t *testing.T) {
	ubuntuRelease := `
NAME="Ubuntu"
VERSION_ID="24.04"
ID=ubuntu
ID_LIKE=debian
PRETTY_NAME="Ubuntu 24.04.1 LTS"
`
	parsed := ParseOSRelease(ubuntuRelease)
	if parsed["ID"] != "ubuntu" || parsed["PRETTY_NAME"] != "Ubuntu 24.04.1 LTS" {
		t.Fatalf("unexpected os-release parse: %+v", parsed)
	}
	pm := ResolvePackageManager(parsed["ID"], parsed["ID_LIKE"], func(cmd string) bool {
		return cmd == "apt-get"
	})
	if pm != PkgMgrApt {
		t.Fatalf("expected apt, got %s", pm)
	}

	bin, args, err := BuildInstallArgs(pm, []string{"samba", "cifs-utils"})
	if err != nil || bin != "apt-get" || len(args) != 6 {
		t.Fatalf("unexpected BuildInstallArgs: bin=%s args=%v err=%v", bin, args, err)
	}
}

func TestPatchSambaIncludeAndFstabBlockIdempotent(t *testing.T) {
	dir := t.TempDir()
	smbConf := filepath.Join(dir, "smb.conf")
	snippet := filepath.Join(dir, "smb.conf.d", "mingyue.conf")

	initialSmb := "[global]\n   workgroup = WORKGROUP\n\n[homes]\n   read only = no\n"
	if err := os.WriteFile(smbConf, []byte(initialSmb), 0o644); err != nil {
		t.Fatal(err)
	}

	changed, err := PatchSambaInclude(smbConf, snippet)
	if err != nil || !changed {
		t.Fatalf("expected first PatchSambaInclude to change file, changed=%v err=%v", changed, err)
	}
	changed2, err := PatchSambaInclude(smbConf, snippet)
	if err != nil || changed2 {
		t.Fatalf("expected second PatchSambaInclude to be idempotent no-op, changed=%v err=%v", changed2, err)
	}

	fstab := filepath.Join(dir, "fstab")
	if err := os.WriteFile(fstab, []byte("UUID=1234 / ext4 defaults 0 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	fc1, err := EnsureFstabManagedBlock(fstab)
	if err != nil || !fc1 {
		t.Fatalf("expected EnsureFstabManagedBlock changed=true, err=%v", err)
	}
	fc2, err := EnsureFstabManagedBlock(fstab)
	if err != nil || fc2 {
		t.Fatalf("expected second EnsureFstabManagedBlock idempotent, err=%v", err)
	}
	after, _ := os.ReadFile(fstab)
	if !strings.Contains(string(after), FstabBeginMarker) {
		t.Fatalf("missing fstab managed marker: %s", string(after))
	}
}

func TestEnableAndDisableFeatureSimulated(t *testing.T) {
	lockPath := filepath.Join(t.TempDir(), "features.json")
	var out bytes.Buffer

	err := EnableFeature(context.Background(), "docker", EnableOptions{
		LockFilePath: lockPath,
		AssumeYes:    true,
		DevSimulate:  true,
		Out:          &out,
	})
	if err != nil {
		t.Fatalf("EnableFeature failed: %v", err)
	}
	if !IsFeatureEnabled(lockPath, "docker") {
		t.Fatalf("expected docker enabled")
	}

	if err := DisableFeature("docker", lockPath, true, &out); err != nil {
		t.Fatalf("DisableFeature failed: %v", err)
	}
	if IsFeatureEnabled(lockPath, "docker") {
		t.Fatalf("expected docker disabled")
	}
}

func TestTerminalSudoDropInAndProcNoNewPrivs(t *testing.T) {
	dropIn := filepath.Join(t.TempDir(), "mingyue.service.d", "10-terminal-sudo.conf")

	changed, err := SetTerminalSudoDropIn(dropIn, false)
	if err != nil || changed {
		t.Fatalf("expected no-op removing missing drop-in, changed=%v err=%v", changed, err)
	}

	changed, err = SetTerminalSudoDropIn(dropIn, true)
	if err != nil || !changed {
		t.Fatalf("expected creating drop-in changed=true, changed=%v err=%v", changed, err)
	}
	changed2, err := SetTerminalSudoDropIn(dropIn, true)
	if err != nil || changed2 {
		t.Fatalf("expected idempotent drop-in write, changed=%v err=%v", changed2, err)
	}
	raw, err := os.ReadFile(dropIn)
	if err != nil || !strings.Contains(string(raw), "NoNewPrivileges=false") {
		t.Fatalf("unexpected drop-in content: %q err=%v", string(raw), err)
	}

	changed, err = SetTerminalSudoDropIn(dropIn, false)
	if err != nil || !changed {
		t.Fatalf("expected removing drop-in changed=true, changed=%v err=%v", changed, err)
	}
	if _, err := os.Stat(dropIn); !os.IsNotExist(err) {
		t.Fatalf("drop-in should be removed, err=%v", err)
	}

	if nnp, ok := ParseProcNoNewPrivs("Name:\tmingyue\nNoNewPrivs:\t1\n"); !ok || !nnp {
		t.Fatalf("expected NoNewPrivs=1 -> true, got nnp=%v ok=%v", nnp, ok)
	}
	if nnp, ok := ParseProcNoNewPrivs("Name:\tmingyue\nNoNewPrivs:\t0\n"); !ok || nnp {
		t.Fatalf("expected NoNewPrivs=0 -> false, got nnp=%v ok=%v", nnp, ok)
	}
}

func TestResolveDockerInstallPackages(t *testing.T) {
	cases := []struct {
		name      string
		pm        PackageManager
		missing   []string
		available map[string]bool
		want      []string
	}{
		{
			name:      "ubuntu fresh prefers v2 when plugin absent",
			pm:        PkgMgrApt,
			missing:   []string{"docker", "docker-compose"},
			available: map[string]bool{"docker-compose-v2": true, "docker-compose": true},
			want:      []string{"docker.io", "docker-compose-v2"},
		},
		{
			name:      "docker official repo prefers compose plugin",
			pm:        PkgMgrApt,
			missing:   []string{"docker", "docker-compose"},
			available: map[string]bool{"docker-compose-plugin": true, "docker-compose-v2": true},
			want:      []string{"docker.io", "docker-compose-plugin"},
		},
		{
			name:      "debian fallback to docker-compose",
			pm:        PkgMgrApt,
			missing:   []string{"docker", "docker-compose"},
			available: map[string]bool{"docker-compose": true},
			want:      []string{"docker.io", "docker-compose"},
		},
		{
			name:      "only compose missing does not reinstall docker.io",
			pm:        PkgMgrApt,
			missing:   []string{"docker-compose"},
			available: map[string]bool{"docker-compose-v2": true},
			want:      []string{"docker-compose-v2"},
		},
		{
			name:      "dnf prefers compose plugin",
			pm:        PkgMgrDnf,
			missing:   []string{"docker", "docker-compose"},
			available: map[string]bool{"docker-compose-plugin": true, "docker-compose": true},
			want:      []string{"docker", "docker-compose-plugin"},
		},
		{
			name:      "dnf fallback to docker-compose",
			pm:        PkgMgrDnf,
			missing:   []string{"docker-compose"},
			available: map[string]bool{"docker-compose": true},
			want:      []string{"docker-compose"},
		},
		{
			name:      "pacman installs both docker and docker-compose",
			pm:        PkgMgrPacman,
			missing:   []string{"docker", "docker-compose"},
			available: map[string]bool{},
			want:      []string{"docker", "docker-compose"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := resolveDockerInstallPackages(tc.pm, tc.missing, func(pkg string) bool {
				return tc.available[pkg]
			})
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("resolveDockerInstallPackages = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestParseAptPolicyHasCandidate(t *testing.T) {
	valid := `docker-compose-v2:
  Installed: (none)
  Candidate: 2.27.1+ds1-0ubuntu1~24.04.1
  Version table:
`
	if !parseAptPolicyHasCandidate(valid) {
		t.Fatalf("expected valid candidate to return true")
	}

	none := `docker-compose-plugin:
  Installed: (none)
  Candidate: (none)
  Version table:
`
	if parseAptPolicyHasCandidate(none) {
		t.Fatalf("expected (none) candidate to return false")
	}

	if parseAptPolicyHasCandidate("") {
		t.Fatalf("expected empty output to return false")
	}
}
