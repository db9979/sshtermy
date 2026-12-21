package store

import (
	"testing"

	"github.com/db9979/sshtermy/internal/domain"
)

// Shell je Betriebssystem: geht in die Verbindung (Sync), gilt nur auf
// Rechnern mit diesem System; „alle Rechner“ entfernt sie wieder.
func TestConnScopeOS(t *testing.T) {
	old := domain.ThisOS
	defer func() { domain.ThisOS = old }()
	domain.ThisOS = func() string { return "darwin" }

	s := openTest(t)
	c, err := s.UpsertConnection(domain.Connection{Alias: "l", Protocol: domain.ProtoLocal, LocalShell: "bash"})
	if err != nil {
		t.Fatal(err)
	}
	c.LocalShell = "zsh"
	got, err := s.UpsertConnectionScope(c, domain.ScopeOS)
	if err != nil || got.LocalShell != "zsh" {
		t.Fatalf("%v %q", err, got.LocalShell)
	}
	if s.ConnScope(c.ID) != domain.ScopeOS {
		t.Fatal("Ebene nicht je System")
	}
	d, _, _ := s.Snapshot()
	if d.Connections[0].LocalShell != "bash" || d.Connections[0].ByOS["darwin"].LocalShell != "zsh" {
		t.Fatalf("Sync-Stand: %+v", d.Connections[0])
	}

	// Windows sieht weiter bash
	domain.ThisOS = func() string { return "windows" }
	if c2, _ := s.Connection(c.ID); c2.LocalShell != "bash" {
		t.Fatalf("windows: %q", c2.LocalShell)
	}
	// nur dieser Rechner geht vor dem System-Wert
	domain.ThisOS = func() string { return "darwin" }
	c.LocalShell = "fish"
	if _, err := s.UpsertConnectionScope(c, domain.ScopeHere); err != nil {
		t.Fatal(err)
	}
	if c2, _ := s.Connection(c.ID); c2.LocalShell != "fish" || s.ConnScope(c.ID) != domain.ScopeHere {
		t.Fatalf("hier: %q", c2.LocalShell)
	}
	if d, _, _ = s.Snapshot(); d.Connections[0].ByOS["darwin"].LocalShell != "zsh" {
		t.Fatal("System-Wert verloren")
	}
	// alle Rechner: System- und Rechner-Wert für dieses System entfallen
	c.LocalShell = "sh"
	if _, err := s.UpsertConnectionScope(c, domain.ScopeAll); err != nil {
		t.Fatal(err)
	}
	if d, _, _ = s.Snapshot(); d.Connections[0].ByOS != nil || d.Connections[0].LocalShell != "sh" {
		t.Fatalf("%+v", d.Connections[0])
	}
	if _, ok := s.ConnHere(c.ID); ok {
		t.Fatal("Rechner-Wert nicht entfernt")
	}
}
