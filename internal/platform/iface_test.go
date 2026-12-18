package platform

import "testing"

func TestIsVirtualIface(t *testing.T) {
	for name, want := range map[string]bool{
		"lo": true, "docker0": true, "veth1a2b": true, "br-abc": true, "virbr0": true,
		"eth0": false, "enp3s0": false, "wlan0": false, "ens18": false,
	} {
		if got := isVirtualIface(name); got != want {
			t.Errorf("isVirtualIface(%q)=%v want %v", name, got, want)
		}
	}
}
