package helper

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFstabManagedBlockUpsertAndRemove(t *testing.T) {
	fstab := filepath.Join(t.TempDir(), "fstab")
	orig := "UUID=root-uuid / ext4 errors=remount-ro 0 1\n"
	if err := os.WriteFile(fstab, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	line1 := "/dev/sdb1 /mnt/data ext4 defaults,nofail 0 0"
	if err := UpsertFstabManagedEntry(fstab, "/mnt/data", line1); err != nil {
		t.Fatalf("UpsertFstabManagedEntry 1 failed: %v", err)
	}
	// Replace same mountpoint idempotently.
	line2 := "/dev/sdb1 /mnt/data ext4 ro,nofail 0 0"
	if err := UpsertFstabManagedEntry(fstab, "/mnt/data", line2); err != nil {
		t.Fatalf("UpsertFstabManagedEntry 2 failed: %v", err)
	}
	raw, _ := os.ReadFile(fstab)
	content := string(raw)
	if !strings.Contains(content, "UUID=root-uuid") || !strings.Contains(content, line2) || strings.Contains(content, line1) {
		t.Fatalf("unexpected fstab content:\n%s", content)
	}

	if err := RemoveFstabManagedEntry(fstab, "/mnt/data"); err != nil {
		t.Fatalf("RemoveFstabManagedEntry failed: %v", err)
	}
	afterDel, _ := os.ReadFile(fstab)
	if strings.Contains(string(afterDel), "/mnt/data") || !strings.Contains(string(afterDel), "UUID=root-uuid") {
		t.Fatalf("unexpected fstab after remove:\n%s", string(afterDel))
	}
}

func TestParseSmartctlJSONAndShareSnippetRendering(t *testing.T) {
	ataJSON := []byte(`{
		"model_name": "WDC WD40EFAX",
		"serial_number": "WD-123456",
		"smart_status": {"passed": true},
		"temperature": {"current": 34},
		"power_on_time": {"hours": 4200},
		"power_cycle_count": 88,
		"ata_smart_attributes": {
			"table": [{"id": 5, "name": "Reallocated_Sector_Ct", "value": 200, "worst": 200, "raw": {"string": "0"}}]
		}
	}`)
	info, err := ParseSmartctlJSON("/dev/sda", ataJSON)
	if err != nil || !info.HealthOK || info.TemperatureC != 34 || len(info.Attributes) != 1 {
		t.Fatalf("ParseSmartctlJSON failed: %+v err=%v", info, err)
	}

	smb := RenderSambaSnippet([]SambaShare{
		{Name: "media", Path: "/mnt/data/media", Browseable: true, ReadOnly: false, GuestOK: false, ValidUsers: "elan", Enabled: true},
		{Name: "disabled_one", Path: "/mnt/tmp", Enabled: false},
	})
	if !strings.Contains(smb, "[media]") || strings.Contains(smb, "[disabled_one]") {
		t.Fatalf("unexpected Samba snippet:\n%s", smb)
	}

	nfs := RenderNFSSnippet([]NFSExport{
		{Name: "movies", Path: "/mnt/data/movies", Hosts: "192.168.100.0/24", ReadOnly: true, RootSquash: true, Enabled: true},
	})
	if !strings.Contains(nfs, "/mnt/data/movies 192.168.100.0/24(ro,sync,no_subtree_check,root_squash)") {
		t.Fatalf("unexpected NFS snippet:\n%s", nfs)
	}
}

func TestValidateMountSecurityGuards(t *testing.T) {
	if err := validateMountParams(DiskMountParams{Kind: "local", Source: "/dev/sdb1", MountPoint: "/etc/evil"}); err == nil {
		t.Fatal("expected /etc mountpoint to be rejected")
	}
	if err := validateMountParams(DiskMountParams{Kind: "cifs", Source: "//192.168.1.10/share", MountPoint: "/mnt/nas", Options: "vers=3.0"}); err != nil {
		t.Fatalf("expected valid CIFS params, got %v", err)
	}
}
