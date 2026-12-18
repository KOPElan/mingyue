package files

import "testing"

func TestIsPathAllowedByPolicy(t *testing.T) {
	home := "/home/elan"
	anydrop := "/mnt/data/Anydrop"

	cases := []struct {
		path     string
		allowSys bool
		want     bool
	}{
		{"/home/elan", false, true},
		{"/home/elan/docs/a.txt", false, true},
		{"/mnt/disk1/movie.mkv", false, true},
		{"/media/usb", false, true},
		{"/srv/share", false, true},
		{"/mnt/data/Anydrop/2026-12/a.png", false, true},
		{"/", false, false},
		{"/etc/passwd", false, false},
		{"/var/log/syslog", false, false},
		{"/home/otheruser", false, false},
		{"/etc/passwd", true, true},
		{"/", true, true},
	}

	for _, tc := range cases {
		got := IsPathAllowedByPolicy(tc.path, home, anydrop, tc.allowSys)
		if got != tc.want {
			t.Errorf("IsPathAllowedByPolicy(%q, allowSys=%v) = %v, want %v", tc.path, tc.allowSys, got, tc.want)
		}
	}
}
