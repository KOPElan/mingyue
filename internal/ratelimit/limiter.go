// Package ratelimit provides a tiny in-memory failed-attempt limiter used to slow down
// password brute-forcing on the login and WebDAV endpoints.
package ratelimit

import (
	"net"
	"net/http"
	"sync"
	"time"
)

type entry struct {
	fails       int
	windowStart time.Time
	lockedUntil time.Time
}

// Limiter locks a key (usually a client IP) for `Lockout` after `MaxFails` failures within `Window`.
type Limiter struct {
	MaxFails int
	Window   time.Duration
	Lockout  time.Duration

	mu      sync.Mutex
	entries map[string]*entry
	now     func() time.Time
}

// New creates a limiter with the given thresholds.
func New(maxFails int, window, lockout time.Duration) *Limiter {
	return &Limiter{MaxFails: maxFails, Window: window, Lockout: lockout, entries: make(map[string]*entry), now: time.Now}
}

// NewLogin returns the default limiter: 5 failures / 15 min => 15 min lockout.
func NewLogin() *Limiter { return New(5, 15*time.Minute, 15*time.Minute) }

// Check reports whether key is currently locked and, if so, the remaining lock time.
func (l *Limiter) Check(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.gcLocked()
	e := l.entries[key]
	if e == nil {
		return false, 0
	}
	if now := l.now(); now.Before(e.lockedUntil) {
		return true, e.lockedUntil.Sub(now)
	}
	return false, 0
}

// Fail records a failed attempt for key.
func (l *Limiter) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	e := l.entries[key]
	if e == nil || now.Sub(e.windowStart) > l.Window {
		e = &entry{windowStart: now}
		l.entries[key] = e
	}
	e.fails++
	if e.fails >= l.MaxFails {
		e.lockedUntil = now.Add(l.Lockout)
		e.fails = 0
		e.windowStart = now
	}
}

// Reset clears failures for key (call after a successful login).
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

// gcLocked drops expired entries; callers must hold l.mu.
func (l *Limiter) gcLocked() {
	if len(l.entries) < 256 {
		return
	}
	now := l.now()
	for k, e := range l.entries {
		if now.After(e.lockedUntil) && now.Sub(e.windowStart) > l.Window {
			delete(l.entries, k)
		}
	}
}

// ClientIP returns the peer IP of the TCP connection. X-Forwarded-For is deliberately ignored
// because it is client-controlled when no trusted reverse proxy is configured.
func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
