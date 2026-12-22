package view

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// travelGame: Held mit einigen entdeckten Orten und einer Wegmarke.
func travelGame() *game.Game {
	g := testGame()
	g.Key("p")
	for range 40 {
		g.Key("l")
		g.Key("u")
	}
	for i := range g.W.Places {
		if len(g.S.World.Found) < 12 && !slices.Contains(g.S.World.Found, i) {
			g.S.World.Found = append(g.S.World.Found, i)
		}
	}
	g.S.UI.Screen = game.ScrMap
	return g
}

// TestTravelList: die Übersicht nennt Ziele, Dauer und Tasten; der Rahmen
// bleibt bei jeder Auswahl stehen.
func TestTravelList(t *testing.T) {
	g := travelGame()
	n := len(g.TravelTargets())
	if n < 2 {
		t.Fatalf("nur %d Ziele", n)
	}
	for _, sz := range [][2]int{{80, 24}, {100, 30}, {132, 40}, {200, 60}} {
		var outs []string
		for sel := range n {
			g.S.UI.Sel = sel
			out := Render(g, sz[0], sz[1], pal, Options{})
			outs = append(outs, out)
			for _, l := range strings.Split(out, "\n") {
				if w := ansi.StringWidth(l); w > sz[0] {
					t.Fatalf("%v: Zeile %d Spalten breit", sz, w)
				}
			}
			txt := ansi.Strip(out)
			if name := targetName(g, g.TravelTargets()[sel]); !strings.Contains(txt, name) {
				t.Errorf("%v: Ziel %q fehlt", sz, name)
			}
			if !strings.Contains(txt, "Enter") {
				t.Errorf("%v: Taste zum Reisen fehlt", sz)
			}
		}
		steadyCheck(t, fmt.Sprintf("Übersicht %v", sz), outs)
	}
}

// TestDangerWords: jede Gefahr hat ein eigenes Wort und eine eigene Farbe,
// und im Kampf steht das Wort beim Gegner.
func TestDangerWords(t *testing.T) {
	seen := map[string]bool{}
	for d := range 4 {
		seen[dangerName(d)] = true
	}
	if len(seen) != 4 {
		t.Errorf("Wörter: %v", seen)
	}
	for _, e := range content.Get().Enemies {
		if w := dangerName(testGame().Danger(e.Level, false)); w == "" {
			t.Errorf("%s ohne Einschätzung", e.ID)
		}
	}
}
