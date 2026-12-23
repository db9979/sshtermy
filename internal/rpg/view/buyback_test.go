package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// TestShopBuyBack: beim Wechsel zwischen Ware, Gepäck und Rückkauf bleiben die
// Spalten stehen, und der gezahlte Preis ist zu sehen.
func TestShopBuyBack(t *testing.T) {
	g := lootGame()
	for _, pl := range g.W.Places {
		if pl.Kind == world.Town || pl.Kind == world.Village {
			g.S.Pos = game.Point{X: pl.X, Y: pl.Y}
			break
		}
	}
	g.S.UI.Screen, g.S.Town = "", nil
	g.Key("e")
	if g.S.UI.Screen != game.ScrShop {
		t.Fatal("kein Händler")
	}
	col := func() int {
		for _, l := range strings.Split(Render(g, 110, 40, Palette{}, Options{}), "\n") {
			l = ansi.Strip(l)
			if i := strings.Index(l, "Dein Gepäck"); i >= 0 {
				return ansi.StringWidth(l[:i])
			}
		}
		t.Fatal("Gepäck fehlt")
		return 0
	}
	want := col()
	g.Key("z")
	if c := col(); c != want {
		t.Errorf("leerer Rückkauf: Spalte %d statt %d", c, want)
	}
	g.S.UI.Side, g.S.UI.Sel = 1, 0
	g.Key("enter")
	g.Key("z")
	if c := col(); c != want {
		t.Errorf("Rückkauf: Spalte %d statt %d", c, want)
	}
	if out := ansi.Strip(Render(g, 110, 40, Palette{}, Options{})); !strings.Contains(out, "Verkauft für") {
		t.Error("gezahlter Preis fehlt:\n" + out)
	}
}
