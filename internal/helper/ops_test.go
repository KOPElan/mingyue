package helper

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestOpsValidationGuards(t *testing.T) {
	// Protected units cannot be stopped or disabled.
	for _, unit := range []string{"mingyue.service", "mingyue-helper.service", "mingyue-helper.socket"} {
		for _, act := range []string{"stop", "disable"} {
			if _, _, err := ValidateServiceAction(unit, act); err == nil {
				t.Errorf("expected %s %s to be blocked", act, unit)
			}
		}
	}

	// Shell injection attempts must fail unit validation.
	for _, bad := range []string{"../etc/passwd", "nginx;rm -rf /", "bad unit.service"} {
		if _, err := ValidateSystemdUnit(bad); err == nil {
			t.Errorf("expected invalid unit %q to fail", bad)
		}
	}

	// Valid unit normalizes suffix.
	if got, act, err := ValidateServiceAction("nginx", "restart"); err != nil || got != "nginx.service" || act != "restart" {
		t.Errorf("ValidateServiceAction(nginx, restart) = (%q, %q, %v)", got, act, err)
	}

	// Process signal guards.
	if _, err := ValidateProcessSignal(1, "TERM"); err == nil {
		t.Errorf("expected PID 1 to be rejected")
	}
	if _, err := ValidateProcessSignal(os.Getpid(), "KILL"); err == nil {
		t.Errorf("expected self PID to be rejected")
	}
	if _, err := ValidateProcessSignal(9999, "HUP"); err == nil {
		t.Errorf("expected unsupported signal HUP to be rejected")
	}
	if sig, err := ValidateProcessSignal(9999, "sigterm"); err != nil || sig != "TERM" {
		t.Errorf("ValidateProcessSignal(9999, sigterm) = (%q, %v)", sig, err)
	}

	// Network interface guards.
	if _, _, err := ValidateNetworkInterface("lo", "down"); err == nil {
		t.Errorf("expected lo down to be rejected")
	}
	if _, _, err := ValidateNetworkInterface("eth0;reboot", "up"); err == nil {
		t.Errorf("expected invalid iface name to be rejected")
	}
}

func TestNetworkRollbackAutoRevertAndConfirm(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	mockRun := func(_ context.Context, name string, args ...string) ([]byte, error) {
		mu.Lock()
		calls = append(calls, name+" "+strings.Join(args, " "))
		mu.Unlock()
		return []byte("ok"), nil
	}

	// 1. Auto-revert fires after TTL when unconfirmed.
	mgr := newNetworkRollbackManager(60*time.Millisecond, mockRun)
	st, err := mgr.ArmLinkUp("eth0")
	if err != nil || !st.Active || st.Interface != "eth0" {
		t.Fatalf("ArmLinkUp failed: st=%+v err=%v", st, err)
	}
	if !mgr.HasActive() {
		t.Fatalf("expected HasActive() = true")
	}

	// Wait for auto-rollback timer to fire.
	time.Sleep(130 * time.Millisecond)

	if mgr.HasActive() {
		t.Fatalf("expected HasActive() = false after auto-revert")
	}
	mu.Lock()
	gotCalls := append([]string(nil), calls...)
	mu.Unlock()
	if len(gotCalls) != 1 || gotCalls[0] != "ip link set dev eth0 up" {
		t.Fatalf("expected auto-revert command, got %v", gotCalls)
	}

	// 2. Confirm cancels timer cleanly without calling ip link up.
	mgr2 := newNetworkRollbackManager(80*time.Millisecond, mockRun)
	st2, err := mgr2.ArmLinkUp("ens18")
	if err != nil {
		t.Fatalf("ArmLinkUp ens18: %v", err)
	}
	if err := mgr2.Confirm(st2.Token); err != nil {
		t.Fatalf("Confirm: %v", err)
	}
	time.Sleep(120 * time.Millisecond)
	mu.Lock()
	afterConfirmCount := len(calls)
	mu.Unlock()
	if afterConfirmCount != 1 {
		t.Fatalf("expected no revert after confirm, calls=%v", calls)
	}

	// 3. RevertNow executes immediately.
	mgr3 := newNetworkRollbackManager(5*time.Second, mockRun)
	st3, err := mgr3.ArmLinkUp("enp1s0")
	if err != nil {
		t.Fatalf("ArmLinkUp enp1s0: %v", err)
	}
	iface, err := mgr3.RevertNow(context.Background(), st3.Token)
	if err != nil || iface != "enp1s0" {
		t.Fatalf("RevertNow failed: iface=%q err=%v", iface, err)
	}
	mu.Lock()
	lastCall := calls[len(calls)-1]
	mu.Unlock()
	if lastCall != "ip link set dev enp1s0 up" {
		t.Fatalf("expected immediate revert call, got %q", lastCall)
	}
}

func TestOpsFeatureGateEnforcement(t *testing.T) {
	lockFile := filepath.Join(t.TempDir(), "features.json")
	srv := NewServer("", lockFile, nil, 0)

	cases := []struct {
		method string
		params any
	}{
		{"service.action", ServiceActionParams{Unit: "nginx.service", Action: "restart"}},
		{"ops.process.signal", ProcessSignalParams{PID: 99999, Signal: "TERM"}},
		{"network.iface.action", NetworkIfaceActionParams{Interface: "eth0", Action: "down"}},
	}

	for _, tc := range cases {
		raw, _ := json.Marshal(tc.params)
		resp := srv.dispatch(context.Background(), Request{
			ID:     "1",
			Actor:  "admin",
			Method: tc.method,
			Params: raw,
		})
		if resp.OK || resp.ErrorCode != ErrCodeFeatureLocked {
			t.Errorf("method %s expected FEATURE_LOCKED, got ok=%v code=%s err=%s", tc.method, resp.OK, resp.ErrorCode, resp.Error)
		}
	}
}
