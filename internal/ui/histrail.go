package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Verlaufsleiste (Idee aus Netrix): Solange man im Verlauf zurückblättert,
// zeigt die rechte Spalte des Terminals, wo man steht (┃ = sichtbarer
// Ausschnitt) und wo Befehle liegen (• grün, × rot bei Fehler). Ein Klick
// springt dorthin; auf einer Befehlsmarke genau an den Befehl (mit Name als
// Einblendung). Die Spalte liegt über dem Terminal, dessen Größe bleibt.

// railRow: Zeile der Leiste für Verlaufszeile ln (0 = älteste).
func railRow(ln, total, h int) int {
	if total <= 0 || h <= 0 {
		return 0
	}
	return clamp(ln*h/total, 0, h-1)
}

// historyRail ersetzt die letzte Spalte von body durch die Leiste.
func (a *App) historyRail(s *session, body string) string {
	if s.term == nil {
		return body
	}
	w, h := s.term.Size()
	sb := s.term.ScrollbackLen()
	total := sb + h
	if w < 20 || h < 3 || sb == 0 {
		return body
	}
	st := a.s
	top := sb - s.scroll // erste sichtbare Zeile
	t0 := railRow(top, total, h)
	t1 := max(t0, railRow(top+h-1, total, h))
	// Befehlsmarken: neuester Befehl gewinnt die Zeile
	blockAt := make([]int, h)
	for i := range blockAt {
		blockAt[i] = -1
	}
	for i, b := range s.blocks {
		if b.line < 0 || b.line >= total {
			continue
		}
		blockAt[railRow(b.line, total, h)] = i
	}
	lines := strings.Split(body, "\n")
	for len(lines) < h {
		lines = append(lines, "")
	}
	for r := 0; r < h; r++ {
		var cell string
		inThumb := r >= t0 && r <= t1
		switch bi := blockAt[r]; {
		case bi >= 0 && s.blocks[bi].failed:
			cell = st.Danger.Render("×")
		case bi >= 0:
			cell = lipgloss.NewStyle().Foreground(st.T.OK).Render("•")
		case inThumb:
			cell = lipgloss.NewStyle().Foreground(st.T.Accent).Render("┃")
		default:
			cell = st.Muted.Render("│")
		}
		if inThumb && blockAt[r] >= 0 {
			cell = lipgloss.NewStyle().Background(st.T.Accent).Render(ansi.Strip(cell))
		}
		row := r
		cell = a.z.Click(cell, func(tea.Mouse, bool) tea.Cmd {
			a.railJump(s, row)
			return nil
		})
		l := ansi.Truncate(lines[r], w-1, "")
		lines[r] = l + strings.Repeat(" ", max(0, w-1-lipgloss.Width(l))) + cell
	}
	return strings.Join(lines[:h], "\n")
}

// railJump: Klick auf Zeile row der Leiste.
func (a *App) railJump(s *session, row int) {
	if s.term == nil {
		return
	}
	_, h := s.term.Size()
	sb := s.term.ScrollbackLen()
	total := sb + h
	best := -1
	for i, b := range s.blocks {
		if b.line >= 0 && b.line < total && railRow(b.line, total, h) == row {
			best = i
		}
	}
	if best >= 0 {
		a.revealBlock(s, best)
		return
	}
	ln := row * total / h
	// Zeile ln soll mittig stehen
	first := clamp(ln-h/2, 0, sb)
	s.scroll, s.sbSeen = sb-first, sb
}
