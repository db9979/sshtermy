package view

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// TestChestScreen: die Erbtruhe zeigt in jeder Größe alle Zeilen, wackelt
// beim Wählen nicht und nennt die Stufe eines Erbstücks.
func TestChestScreen(t *testing.T) {
	g := lootGame()
	g.GiveChest()
	for range game.MaxHeirs {
		g.S.World.Heirs = append(g.S.World.Heirs, game.Heir{Item: game.Item{Base: "langschwert", Rar: content.RarRare, Lvl: 9, Dur: 9, MaxDur: 60}, From: "Brun", Run: "x"})
	}
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {200, 60}} {
		var outs []string
		for side := range 2 {
			n := len(g.ChestRows())
			if side == 1 {
				n = len(g.S.Hero.Inv)
			}
			for i := range n {
				g.S.UI.Side, g.S.UI.Sel = side, i
				out := Render(g, sz[0], sz[1], pal, Options{})
				outs = append(outs, out)
				p := ansi.Strip(out)
				for y, l := range strings.Split(out, "\n") {
					if lipgloss.Width(l) > sz[0] {
						t.Fatalf("%v Zeile %d zu breit", sz, y)
					}
				}
				if !strings.Contains(p, "▶") {
					t.Fatalf("%v: Auswahl %d/%d nicht zu sehen\n%s", sz, side, i, p)
				}
				if sz[1] < 30 {
					continue
				}
				if strings.Count(p, "ab Stufe 9") < game.MaxHeirs || !strings.Contains(p, "Startstück (nimm eins)") {
					t.Fatalf("%v: Erbstücke fehlen\n%s", sz, p)
				}
			}
		}
		steadyCheck(t, "Erbtruhe", outs)
	}
}
