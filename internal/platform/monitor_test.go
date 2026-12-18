package platform

import (
	"context"
	"testing"
	"time"
)

func TestMonitorCollectSnapshot(t *testing.T) {
	mon := NewMonitor()
	s1 := mon.Collect(context.Background())
	if s1.CPUCores <= 0 || s1.MemTotal == 0 {
		t.Fatalf("expected positive CPU cores and MemTotal, got %+v", s1)
	}
	time.Sleep(250 * time.Millisecond)
	s2 := mon.Collect(context.Background())
	if s2.Timestamp == "" || s2.NetRxBytesPerSec < 0 || s2.NetTxBytesPerSec < 0 {
		t.Fatalf("unexpected second snapshot: %+v", s2)
	}
}
