package view

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
)

// TestRiseScreen: das Aufstiegsfenster passt in jede Größe, steht beim Wählen
// still und nennt alles, was es zu vergeben gibt.
func TestRiseScreen(t *testing.T) {
	g := lootGame()
	h := &g.S.Hero
	h.AttrPts, h.TalentPts = 1, 1
	g.S.Rise = &game.Rise{From: h.Level - 1, To: h.Level, HP: [2]int{20, 27}, MP: [2]int{8, 10}, SP: [2]int{10, 11}, Prof: [2]int{2, 3}, Learnt: []string{h.Spells[0]}}
	g.S.UI.Screen = game.ScrRise
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {200, 60}} {
		var outs []string
		for i := range 6 {
			g.S.UI.Sel = i
			out := Render(g, sz[0], sz[1], pal, Options{})
			outs = append(outs, out)
			for y, l := range strings.Split(out, "\n") {
				if lipgloss.Width(l) > sz[0] {
					t.Fatalf("%v Zeile %d zu breit", sz, y)
				}
			}
			p := ansi.Strip(out)
			for _, want := range []string{"▲ +7", "▶", "Attributpunkt", "Talente", "Neu gelernt", "Als Nächstes", "Charisma"} {
				if !strings.Contains(p, want) {
					t.Fatalf("%v: „%s“ fehlt\n%s", sz, want, p)
				}
			}
		}
		steadyCheck(t, "Aufstieg", outs)
	}
}
