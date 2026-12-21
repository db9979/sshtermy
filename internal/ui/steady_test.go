package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/db9979/sshtermy/internal/i18n"
)

// Fenster mit Reitern springen beim Wechsel nicht (Dominik, 2026-12-21):
// Lage und Größe des Rahmens bleiben gleich, nur der Inhalt wechselt.
func TestSteadyTabsPalette(t *testing.T) {
	for _, size := range [][2]int{{150, 44}, {90, 30}} {
		g := newGold(t, i18n.DE, size[0], size[1], true)
		g.session("web-01", termOut)
		a := g.a
		a.openPalette()
		a.palEnter("settings")
		a.View()
		first := a.gfxPop
		for i := 0; i < len(palTabGroups)*2; i++ {
			a.paletteKey(tea.KeyPressMsg{Code: tea.KeyTab})
			a.View()
			if a.gfxPop != first {
				t.Fatalf("%dx%d: Reiter %v springt: %+v statt %+v", size[0], size[1], a.pal.tab, a.gfxPop, first)
			}
		}
		// Suchtext tippen: Oberkante bleibt stehen.
		a.pal.in.SetValue("sperren")
		a.View()
		if a.gfxPop.Y != first.Y {
			t.Errorf("%dx%d: Suche verschiebt die Oberkante: %d statt %d", size[0], size[1], a.gfxPop.Y, first.Y)
		}
	}
}

func TestSteadyTabsHelp(t *testing.T) {
	g := newGold(t, i18n.DE, 150, 50, true)
	g.session("web-01", termOut)
	a := g.a
	a.modal = &modal{kind: mHelp, ctx: hcTerminal}
	a.View()
	first := a.gfxPop
	for i := range helpTabs {
		a.modal.helpTab = i + 1
		a.View()
		if a.gfxPop != first {
			t.Fatalf("Hilfe-Reiter %d springt: %+v statt %+v", i+1, a.gfxPop, first)
		}
	}
}

// Ein neues Popup fängt wieder mittig an.
func TestSteadyResetsOnNewPopup(t *testing.T) {
	g := newGold(t, i18n.DE, 150, 44, true)
	a := g.a
	a.steady = steadyBox{seq: a.popSeq, w: a.w, h: a.h, y: 1, minH: 99, used: true}
	a.popSeq++
	if h := a.steadyMinH("x"); h != 0 || a.steady.y != -1 {
		t.Fatalf("altes Popup gemerkt: minH %d y %d", h, a.steady.y)
	}
}
