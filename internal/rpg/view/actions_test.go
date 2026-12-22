package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// Die Seitenleiste zeigt in jeder Größe alle Aktionen der Gegend als Knöpfe,
// ab 120×40 auch mit Namen.
func TestActionsShown(t *testing.T) {
	g := testGame()
	for range 10 {
		g.Key("l")
	}
	actionsShown(t, g)
	actionsShown(t, cryptGame(t))
}

func actionsShown(t *testing.T, g *game.Game) {
	t.Helper()
	for _, sz := range [][2]int{{96, 24}, {100, 30}, {110, 64}, {120, 40}, {132, 40}, {150, 56}, {200, 60}} {
		w, h := sz[0], sz[1]
		out := Render(g, w, h, pal, Options{})
		seen := map[string]bool{}
		MarkChips(out, pal, func(s, label string) string { seen[label] = true; return s })
		for _, a := range worldActions(g) {
			if !seen[a[0]] {
				t.Errorf("%d×%d: Aktion %q fehlt", w, h, a[0])
			}
		}
		if h >= 56 || w >= 120 && h >= 40 {
			plain := ansi.Strip(out)
			for _, a := range worldActions(g) {
				if !strings.Contains(plain, a[1]) {
					t.Errorf("%d×%d: Name %q fehlt", w, h, a[1])
				}
			}
		}
	}
}
