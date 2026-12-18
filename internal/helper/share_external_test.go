package helper

import (
	"strings"
	"testing"
)

func TestParseAndStripExternalSamba(t *testing.T) {
	conf := `
[global]
   workgroup = WORKGROUP

[printers]
   path = /var/spool/samba

[photos]
   path = /mnt/nas/photos
   comment = Family Photos
   writable = yes
   guest ok = no
   valid users = elan

[docs]
   path = /srv/docs
   read only = yes
   guest ok = yes
`
	shares := ParseExternalSambaContent(conf, "/etc/samba/smb.conf")
	if len(shares) != 2 {
		t.Fatalf("expected 2 external shares, got %d: %+v", len(shares), shares)
	}
	if shares[0].Name != "photos" || shares[0].ReadOnly || shares[0].Managed || shares[0].SourceFile != "/etc/samba/smb.conf" {
		t.Fatalf("unexpected photos share: %+v", shares[0])
	}
	if shares[1].Name != "docs" || !shares[1].ReadOnly || !shares[1].GuestOK {
		t.Fatalf("unexpected docs share: %+v", shares[1])
	}

	stripped, ok := StripSambaSection(conf, "photos")
	if !ok {
		t.Fatalf("expected photos section to be stripped")
	}
	if strings.Contains(stripped, "[photos]") || strings.Contains(stripped, "/mnt/nas/photos") {
		t.Fatalf("photos section still present: %s", stripped)
	}
	if !strings.Contains(stripped, "[docs]") || !strings.Contains(stripped, "[global]") {
		t.Fatalf("other sections should remain intact: %s", stripped)
	}
}

func TestParseAndStripExternalNFS(t *testing.T) {
	raw := `
# System exports
/srv/media 192.168.100.0/24(rw,sync,no_root_squash) 10.0.0.0/8(ro,root_squash)
/mnt/backup *(ro,sync)
`
	exports := ParseExternalNFSContent(raw, "/etc/exports")
	if len(exports) != 3 {
		t.Fatalf("expected 3 external NFS entries, got %d: %+v", len(exports), exports)
	}
	if exports[0].Path != "/srv/media" || exports[0].Hosts != "192.168.100.0/24" || exports[0].ReadOnly || exports[0].RootSquash || exports[0].Managed {
		t.Fatalf("unexpected first export: %+v", exports[0])
	}
	if exports[1].Hosts != "10.0.0.0/8" || !exports[1].ReadOnly || !exports[1].RootSquash {
		t.Fatalf("unexpected second export: %+v", exports[1])
	}

	// Stripping one host from a multi-host line must preserve the remaining host.
	after1, ok := StripNFSExportEntry(raw, "/srv/media", "192.168.100.0/24")
	if !ok || strings.Contains(after1, "192.168.100.0/24") || !strings.Contains(after1, "10.0.0.0/8(ro,root_squash)") {
		t.Fatalf("unexpected multi-host strip result: ok=%v\n%s", ok, after1)
	}
	// Stripping the sole host removes the entire line.
	after2, ok := StripNFSExportEntry(after1, "/mnt/backup", "*")
	if !ok || strings.Contains(after2, "/mnt/backup") {
		t.Fatalf("unexpected single-host strip result: ok=%v\n%s", ok, after2)
	}
}
