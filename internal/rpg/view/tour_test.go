package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
)

// TestTourCards: jede Karte hat Titel, Text und ein Bild, das es gibt, und
// passt ungekürzt auf die Weltkarte.
func TestTourCards(t *testing.T) {
	g := testGame()
	for n := 1; n <= game.TourCards; n++ {
		title, text, pic := tourCard(g, n)
		if title == "" || strings.Contains(text, "%!") || strings.Contains(text, "—") {
			t.Errorf("Karte %d: %q %q", n, title, text)
		}
		if pic != heroPic && spriteLines(pic, styles(Palette{}).base) == nil {
			t.Errorf("Karte %d: Bild %s fehlt", n, pic)
		}
		g.S.UI.Tour = n
		for _, s := range [][2]int{{132, 40}, {100, 30}, {240, 67}} {
			out := ansi.Strip(Render(g, s[0], s[1], Palette{}, Options{}))
			if !strings.Contains(out, title) {
				t.Errorf("Karte %d fehlt bei %v", n, s)
			}
		}
	}
}

// TestTourStrip: im Kampf steht oben der nächste kluge Zug; der Streifen ist
// immer gleich hoch, das Bild bleibt genau so groß wie das Fenster.
func TestTourStrip(t *testing.T) {
	g := testGame()
	g.S.UI.Tour = game.TourFight
	g.Fight()
	if g.S.Battle == nil {
		t.Fatal("kein Kampf")
	}
	st := styles(Palette{})
	u := &g.S.Battle.Units[0]
	hp := g.S.Hero.HP
	show := func(want string) {
		t.Helper()
		if h := tourStrip(g, 132, 40, st, Options{}); len(h) != 4 {
			t.Errorf("Streifen %d Zeilen hoch", len(h))
		}
		out := ansi.Strip(Render(g, 132, 40, Palette{}, Options{}))
		if !strings.Contains(out, want) || strings.Count(out, "\n") != 39 {
			t.Errorf("%q fehlt oder Höhe falsch (%d)", want, strings.Count(out, "\n")+1)
		}
	}
	show("Geh auf den Gegner zu")
	g.S.Hero.HP = 1
	show("Dein Leben ist knapp")
	g.S.Hero.HP = hp
	e := &g.S.Battle.Units[1]
	e.Enemy, e.X, e.Y = "keiler", u.X+1, u.Y
	show("Er steht neben dir")
	e.Wind, e.Area = true, []game.Point{{X: u.X, Y: u.Y}}
	show("Du stehst auf !!")
	g.S.UI.Tour = 0
	if tourStrip(g, 132, 40, st, Options{}) != nil {
		t.Error("ohne Rundgang kein Streifen")
	}
}
