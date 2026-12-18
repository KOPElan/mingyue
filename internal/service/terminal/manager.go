package terminal

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"runtime"
	"sync"
	"time"
)

const (
	MaxConcurrentSessions = 4
	DefaultIdleTimeout    = 30 * time.Minute
	TicketTTL             = 15 * time.Second
)

var (
	ErrSessionLimitReached = errors.New("已达到最大并发终端会话数上限 (4)，请先关闭不需要的终端标签")
	ErrInvalidTicket       = errors.New("终端连接凭证无效或已过期，请重新打开终端")
	ErrUnsupportedOS       = errors.New("本地 PTY 网页终端仅支持 Linux 宿主机运行")
)

// PTYHandle abstracts an OS pseudo-terminal session.
type PTYHandle interface {
	io.ReadWriteCloser
	Resize(cols, rows uint16) error
	Wait() error
	Shell() string
	WorkDir() string
}

// SessionInfo describes a live terminal session for observability (never includes keystrokes).
type SessionInfo struct {
	ID        string    `json:"id"`
	Actor     string    `json:"actor"`
	RemoteIP  string    `json:"remote_ip"`
	StartedAt time.Time `json:"started_at"`
}

type wsTicket struct {
	Token     string
	Actor     string
	RemoteIP  string
	ExpiresAt time.Time
}

// Manager governs single-use WebSocket handshake tickets and active PTY concurrency limits.
type Manager struct {
	mu          sync.Mutex
	maxSessions int
	ticketTTL   time.Duration
	tickets     map[string]wsTicket
	active      map[string]SessionInfo
}

// NewManager creates a terminal session manager with MingYue's default safety limits.
func NewManager() *Manager {
	return &Manager{
		maxSessions: MaxConcurrentSessions,
		ticketTTL:   TicketTTL,
		tickets:     make(map[string]wsTicket),
		active:      make(map[string]SessionInfo),
	}
}

// IssueTicket mints a short-lived single-use WebSocket ticket bound to actor.
func (m *Manager) IssueTicket(actor, remoteIP string) (string, time.Time, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now().UTC()
	m.purgeExpiredLocked(now)

	if len(m.active) >= m.maxSessions {
		return "", time.Time{}, ErrSessionLimitReached
	}

	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, fmt.Errorf("generate terminal ticket: %w", err)
	}
	token := hex.EncodeToString(raw)
	exp := now.Add(m.ticketTTL)
	m.tickets[token] = wsTicket{
		Token:     token,
		Actor:     actor,
		RemoteIP:  remoteIP,
		ExpiresAt: exp,
	}
	return token, exp, nil
}

// ConsumeTicket validates and atomically consumes a single-use ticket for actor.
func (m *Manager) ConsumeTicket(token, actor string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now().UTC()
	m.purgeExpiredLocked(now)

	t, ok := m.tickets[token]
	if !ok {
		return "", ErrInvalidTicket
	}
	delete(m.tickets, token)

	if now.After(t.ExpiresAt) || t.Actor != actor {
		return "", ErrInvalidTicket
	}
	return t.RemoteIP, nil
}

// AcquireSession reserves one concurrency slot and returns a release callback.
func (m *Manager) AcquireSession(actor, remoteIP string) (SessionInfo, func(), error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.active) >= m.maxSessions {
		return SessionInfo{}, nil, ErrSessionLimitReached
	}

	raw := make([]byte, 8)
	_, _ = rand.Read(raw)
	info := SessionInfo{
		ID:        hex.EncodeToString(raw),
		Actor:     actor,
		RemoteIP:  remoteIP,
		StartedAt: time.Now().UTC(),
	}
	m.active[info.ID] = info

	var once sync.Once
	release := func() {
		once.Do(func() {
			m.mu.Lock()
			delete(m.active, info.ID)
			m.mu.Unlock()
		})
	}
	return info, release, nil
}

// ActiveCount returns the current number of active terminal sessions.
func (m *Manager) ActiveCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.active)
}

// MaxSessions returns the configured concurrent session ceiling.
func (m *Manager) MaxSessions() int {
	return m.maxSessions
}

// RuntimeInfo returns current host shell and user metadata for the terminal status bar.
func RuntimeInfo() (username, shell, homeDir string, supported bool) {
	if u, err := user.Current(); err == nil && u != nil {
		username = u.Username
		homeDir = u.HomeDir
	}
	if homeDir == "" {
		homeDir, _ = os.UserHomeDir()
	}
	shell = ResolveDefaultShell()
	supported = runtime.GOOS != "windows"
	return username, shell, homeDir, supported
}

func (m *Manager) purgeExpiredLocked(now time.Time) {
	for k, t := range m.tickets {
		if now.After(t.ExpiresAt) {
			delete(m.tickets, k)
		}
	}
}
