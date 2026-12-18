package bootstrap

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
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
