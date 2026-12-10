package ui

import (
	"errors"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// nextEvent führt die Kommandos aus, die Update zurückgab, und liefert die
// erste Nachricht aus a.events (oder nil, wenn keiner mehr empfängt).
func nextEvent(t *testing.T, cmd tea.Cmd) tea.Msg {
	t.Helper()
	got := make(chan tea.Msg, 16)
	var run func(c tea.Cmd)
	run = func(c tea.Cmd) {
		if c == nil {
			return
		}
		go func() {
			m := c()
			if b, ok := m.(tea.BatchMsg); ok {
				for _, x := range b {
					run(x)
				}
				return
			}
			if e, ok := m.(eventMsg); ok {
				got <- e
			}
		}()
	}
	run(cmd)
	select {
	case m := <-got:
		return m
	case <-time.After(2 * time.Second):
		return nil
	}
}

// Ein Handler, der nichts zurückgibt (hier: Handy-Meldung ging nicht raus),
// darf den Empfang aus a.events nicht beenden. Sonst kommt die
// Host-Key-Abfrage einer neuen Verbindung nie an, und der Aufbau hängt bei
// „Verbindung aufbauen“, bis sshTermy neu startet.
func TestEventLoopSurvivesSilentHandlers(t *testing.T) {
	a := newPaletteTestApp(t)
	a.armed = false
	first := a.listen()
	silent := []tea.Msg{
		pushErrMsg{errors.New("kein Netz")},
		notifyClickMsg{sid: 99},
		shareEndedMsg{sid: 99},
		watchSizeMsg{sid: 99, cols: 80, rows: 24},
	}
	msg := tea.Msg(nil)
	cmd := first
	for _, m := range silent {
		a.events <- m
		if msg = nextEvent(t, cmd); msg == nil {
			t.Fatalf("vor %T kein Empfang mehr aus a.events", m)
		}
		_, cmd = a.Update(msg)
		if !a.armed {
			t.Fatalf("nach %T kein Empfang angestoßen", m)
		}
		if a.listen() != nil {
			t.Fatal("zweiter Empfang neben dem ersten")
		}
	}
	reply := make(chan bool, 1)
	a.events <- hostKeyAskMsg{host: "meeting.example.com:22", fp: "SHA256:x", typ: "ssh-ed25519", reply: reply}
	if msg = nextEvent(t, cmd); msg == nil {
		t.Fatal("Host-Key-Abfrage kommt nicht mehr an")
	}
	a.Update(msg)
	if a.modal == nil && len(a.asyncModals) == 0 {
		t.Fatal("Host-Key-Dialog nicht geöffnet")
	}
}
