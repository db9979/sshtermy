package ui

import (
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/domain"
)

// exit schließt den Tab, ein Abriss lässt ihn stehen.
func TestExitClosesTab(t *testing.T) {
	a := newPaletteTestApp(t)
	old := time.Now().Add(-time.Minute)
	mk := func(id int, p domain.Protocol) *session {
		s := &session{id: id, conn: domain.Connection{Alias: "h", Protocol: p}, chipArmed: -1, connectedAt: old}
		a.sessions = append(a.sessions, s)
		return s
	}
	a.scr = scrTerminal

	ended := mk(1, "")
	dropped := mk(2, "")
	a.onShellClosed(dropped, shellClosedMsg{sid: 2, dropped: true})
	if a.byID(2) == nil {
		t.Fatal("Abriss darf den Tab nicht schließen")
	}
	a.onShellClosed(ended, shellClosedMsg{sid: 1})
	if a.byID(1) != nil {
		t.Fatal("exit soll den Tab schließen")
	}

	// gleich nach dem Aufbau von selbst zu: Tab bleibt, Meldung lesbar
	quick := mk(3, "")
	quick.connectedAt = time.Now()
	a.onShellClosed(quick, shellClosedMsg{sid: 3})
	if a.byID(3) == nil {
		t.Fatal("sofortiges Ende ohne exit soll lesbar bleiben")
	}
	// … außer jemand hat exit getippt
	typed := mk(4, "")
	typed.connectedAt = time.Now()
	typed.noteCommand("exit")
	a.onShellClosed(typed, shellClosedMsg{sid: 4})
	if a.byID(4) != nil {
		t.Fatal("getipptes exit schließt auch gleich nach dem Aufbau")
	}

	// Zuschauen: der Gastgeber hat beendet, Tab bleibt mit Meldung
	watch := mk(5, domain.ProtoWatch)
	a.onShellClosed(watch, shellClosedMsg{sid: 5})
	if a.byID(5) == nil {
		t.Fatal("Zuschauen soll stehen bleiben")
	}

	// Schalter aus: alter Ablauf
	a.toggleCloseTabOnExit()
	if a.closeTabOnExit() || !a.st.Settings().KeepTabOnExit {
		t.Fatal("Schalter nicht gespeichert")
	}
	keep := mk(6, "")
	a.onShellClosed(keep, shellClosedMsg{sid: 6})
	if a.byID(6) == nil {
		t.Fatal("Schalter aus: Tab soll bleiben")
	}
	a.toggleCloseTabOnExit()

	// letzter Tab zu → Manager
	for _, s := range append([]*session(nil), a.sessions...) {
		a.closeTab(s)
	}
	last := mk(7, domain.ProtoLocal)
	a.cur = 0
	a.onShellClosed(last, shellClosedMsg{sid: 7})
	if len(a.sessions) != 0 || a.scr != scrManager {
		t.Fatalf("letzter Tab: zurück zum Manager, scr=%v n=%d", a.scr, len(a.sessions))
	}
}
