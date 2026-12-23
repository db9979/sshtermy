package sshx

import (
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/domain"
)

// Ein Desktop-Tunnel, den nie jemand benutzt, schließt sich nach first.
func TestStopWhenIdleUnused(t *testing.T) {
	old := idleTick
	idleTick = 5 * time.Millisecond
	defer func() { idleTick = old }()
	m := NewTunnelManager(nil)
	if _, err := m.Start(domain.Tunnel{ID: "d", Kind: domain.TunnelLocal, TargetHost: "localhost", TargetPort: 3389}); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	m.StopWhenIdle("d", 30*time.Millisecond, time.Second, func() { close(done) })
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Tunnel blieb offen")
	}
	if m.Get("d") != nil {
		t.Fatal("noch aktiv")
	}
}

// Benutzt und wieder still: nach grace zu.
func TestStopWhenIdleAfterUse(t *testing.T) {
	old := idleTick
	idleTick = 5 * time.Millisecond
	defer func() { idleTick = old }()
	m := NewTunnelManager(nil)
	// Ohne SSH-Client: die Verbindung wird über die Zähler vorgetäuscht.
	a, err := m.Start(domain.Tunnel{ID: "e", Kind: domain.TunnelLocal, TargetHost: "localhost", TargetPort: 1})
	if err != nil {
		t.Fatal(err)
	}
	a.Total.Add(1)
	a.Conns.Add(1)
	done := make(chan struct{})
	m.StopWhenIdle("e", time.Millisecond, 30*time.Millisecond, func() { close(done) })
	time.Sleep(80 * time.Millisecond)
	if m.Get("e") == nil {
		t.Fatal("offene Verbindung abgeschnitten")
	}
	a.Conns.Add(-1)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Tunnel blieb offen")
	}
}
