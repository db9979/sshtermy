package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/domain"
)

// Netrix-Idee 1: Verlaufsleiste beim Zurückblättern, Befehlsmarken,
// Klick springt, „↓ N neue Zeilen“ zählt Ausgabe während des Blätterns.
func TestHistoryRail(t *testing.T) {
	a := dangerApp(t)
	s, _ := typedSession(domain.Connection{ID: "c1", Alias: "lab"}, "$ ", "")
	a.sessions = []*session{s}
	a.scr = scrTerminal
	for i := 0; i < 300; i++ {
		_, _ = s.term.Write([]byte(fmt.Sprintf("zeile %d\r\n", i)))
	}
	s.blocks = []cmdBlock{{cmd: "uptime", line: 10}, {cmd: "false", line: 150, failed: true}}
	w, h := s.term.Size()
	a.paneBody(s, true)
	a.updateTerminal(tea.KeyPressMsg{Code: tea.KeyHome, Mod: tea.ModShift})
	body, _ := a.paneBody(s, true)
	lines := strings.Split(ansi.Strip(body), "\n")
	col := func(l string) string { r := []rune(l); return string(r[len(r)-1]) }
	var rail strings.Builder
	for _, l := range lines[:h] {
		if len([]rune(l)) < w {
			continue
		}
		rail.WriteString(col(l))
	}
	r := rail.String()
	if !strings.Contains(r, "┃") || !strings.Contains(r, "•") || !strings.Contains(r, "×") || !strings.Contains(r, "│") {
		t.Fatalf("Leiste: %q", r)
	}
	// Neue Ausgabe beim Zurückblättern wird gezählt
	for i := 0; i < 5; i++ {
		_, _ = s.term.Write([]byte("neu\r\n"))
	}
	a.paneBody(s, true)
	if s.sbNew != 5 {
		t.Fatalf("sbNew=%d", s.sbNew)
	}
	if v := ansi.Strip(a.termHeader(s)); !strings.Contains(v, "5 neue Zeilen") {
		t.Fatalf("Kopfzeile: %s", v)
	}
	// Klick auf die Zeile ganz unten springt ans Ende des Verlaufs
	a.railJump(s, h-1)
	if s.scroll > h {
		t.Fatalf("Sprung nach unten: scroll=%d", s.scroll)
	}
	s.scroll = 0
	a.paneBody(s, true)
	if s.sbNew != 0 {
		t.Fatal("sbNew nicht zurückgesetzt")
	}
}
