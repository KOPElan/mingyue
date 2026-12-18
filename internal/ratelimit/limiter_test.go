package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterLocksAndExpires(t *testing.T) {
	l := New(3, time.Minute, time.Minute)
	now := time.Now()
	l.now = func() time.Time { return now }

	for i := 0; i < 2; i++ {
		l.Fail("ip")
	}
	if locked, _ := l.Check("ip"); locked {
		t.Fatal("should not be locked after 2 failures")
	}
	l.Fail("ip")
	if locked, _ := l.Check("ip"); !locked {
		t.Fatal("should be locked after 3 failures")
	}
	now = now.Add(2 * time.Minute)
	if locked, _ := l.Check("ip"); locked {
		t.Fatal("lock should expire")
	}
}

func TestLimiterResetAndIsolation(t *testing.T) {
	l := New(2, time.Minute, time.Minute)
	l.Fail("a")
	l.Reset("a")
	l.Fail("a")
	if locked, _ := l.Check("a"); locked {
		t.Fatal("reset should clear failures")
	}
	l.Fail("b")
	l.Fail("b")
	if locked, _ := l.Check("a"); locked {
		t.Fatal("keys must be independent")
	}
	if locked, _ := l.Check("b"); !locked {
		t.Fatal("b should be locked")
	}
}
