package terminal

import (
	"errors"
	"testing"
	"time"
)

func TestTicketSingleUseAndActorBinding(t *testing.T) {
	mgr := NewManager()
	tok, exp, err := mgr.IssueTicket("elan", "192.168.100.10")
	if err != nil || tok == "" || !exp.After(time.Now().UTC()) {
		t.Fatalf("IssueTicket failed: tok=%q exp=%v err=%v", tok, exp, err)
	}

	// Wrong actor must fail AND burn the ticket.
	if _, err := mgr.ConsumeTicket(tok, "other"); !errors.Is(err, ErrInvalidTicket) {
		t.Fatalf("expected ErrInvalidTicket for wrong actor, got %v", err)
	}
	if _, err := mgr.ConsumeTicket(tok, "elan"); !errors.Is(err, ErrInvalidTicket) {
		t.Fatalf("expected ticket burned after failed consumption, got %v", err)
	}

	// Valid single-use flow.
	tok2, _, err := mgr.IssueTicket("elan", "192.168.100.10")
	if err != nil {
		t.Fatalf("IssueTicket 2: %v", err)
	}
	ip, err := mgr.ConsumeTicket(tok2, "elan")
	if err != nil || ip != "192.168.100.10" {
		t.Fatalf("ConsumeTicket failed: ip=%q err=%v", ip, err)
	}
	if _, err := mgr.ConsumeTicket(tok2, "elan"); !errors.Is(err, ErrInvalidTicket) {
		t.Fatalf("expected second ConsumeTicket to fail, got %v", err)
	}
}

func TestConcurrencyLimitAndRelease(t *testing.T) {
	mgr := NewManager()
	releases := make([]func(), 0, MaxConcurrentSessions)

	for i := 0; i < MaxConcurrentSessions; i++ {
		_, rel, err := mgr.AcquireSession("elan", "192.168.100.10")
		if err != nil {
			t.Fatalf("AcquireSession %d failed: %v", i, err)
		}
		releases = append(releases, rel)
	}

	if mgr.ActiveCount() != MaxConcurrentSessions {
		t.Fatalf("expected %d active sessions, got %d", MaxConcurrentSessions, mgr.ActiveCount())
	}
	if _, _, err := mgr.AcquireSession("elan", "192.168.100.10"); !errors.Is(err, ErrSessionLimitReached) {
		t.Fatalf("expected ErrSessionLimitReached, got %v", err)
	}
	if _, _, err := mgr.IssueTicket("elan", "192.168.100.10"); !errors.Is(err, ErrSessionLimitReached) {
		t.Fatalf("expected IssueTicket to reject at capacity, got %v", err)
	}

	// Releasing one slot allows acquiring again (and is idempotent).
	releases[0]()
	releases[0]()
	if mgr.ActiveCount() != MaxConcurrentSessions-1 {
		t.Fatalf("expected %d active after release, got %d", MaxConcurrentSessions-1, mgr.ActiveCount())
	}
	_, relNew, err := mgr.AcquireSession("elan", "192.168.100.10")
	if err != nil {
		t.Fatalf("expected AcquireSession to succeed after release: %v", err)
	}
	relNew()
}
