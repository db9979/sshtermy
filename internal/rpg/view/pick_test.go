package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// TestPickedRow: die gewählte Zeile liegt beim Händler von vorn bis zum Preis
// auf einem Balken, genau eine Zeile, und keine Farbe reißt ein Loch hinein.
func TestPickedRow(t *testing.T) {
	st := styles(pal)
	line := st.pick(true, st.accent.Render("▶ ")+st.text.Render("Säbel")+"   "+st.gold.Render("46"), 30, NoTab, 0)
	if lipgloss.Width(line) != 30 {
		t.Fatalf("Breite %d", lipgloss.Width(line))
	}
	bg, _, _ := strings.Cut(st.row.Render("x"), "x")
	for _, part := range strings.SplitAfter(line, "\x1b[m")[1:] {
		if part != "" && !strings.HasPrefix(part, bg) {
			t.Errorf("Loch im Balken vor %q", ansi.Strip(part))
		}
	}
	g := lootGame()
	for _, pl := range g.W.Places {
		if pl.Kind == world.Village {
			g.S.Pos = world.Point{X: pl.X, Y: pl.Y}
			break
		}
	}
	g.Key("e")
	if g.S.UI.Screen != game.ScrShop {
		t.Fatal("kein Händler")
	}
	g.S.UI.Sel = 2
	n := 0
	for _, l := range strings.Split(Render(g, 132, 40, pal, Options{}), "\n") {
		if strings.Contains(l, bg) {
			n++
			if !strings.Contains(ansi.Strip(l), "▶") {
				t.Errorf("Balken ohne Auswahl: %q", ansi.Strip(l))
			}
		}
	}
	if n != 1 {
		t.Errorf("%d Balken, erwartet 1", n)
	}
}
