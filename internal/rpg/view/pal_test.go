package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// TestPalView: Taverne, Gefährte und Kampf passen in jedes Fenster.
func TestPalView(t *testing.T) {
	for _, sz := range taleSizes {
		for _, o := range []Options{{}, {Plain: true}} {
			g := townGame(world.Village)
			g.S.Hero.Salt = 500
			g.S.UI.Screen = game.ScrPal
			var outs []string
			for range 3 {
				out := Render(g, sz[0], sz[1], pal, o)
				checkFit(t, "Taverne", out, sz[0], sz[1], o)
				outs = append(outs, out)
				g.Key("down")
			}
			if !g.Key("enter") || g.S.Hero.Pal == nil {
				t.Fatal("nicht angeworben")
			}
			for range 3 {
				out := Render(g, sz[0], sz[1], pal, o)
				checkFit(t, "Gefährte", out, sz[0], sz[1], o)
				outs = append(outs, out)
				g.Key("down")
			}
			if !o.Plain {
				steadyCheck(t, "Gefährte", outs)
			}
			g.S.Town, g.S.UI.Screen = nil, ""
			checkFit(t, "Gegend", Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
			g.Fight()
			checkFit(t, "Kampf", Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
		}
	}
	g := lootGame()
	g.S.UI.Screen = game.ScrPal
	if out := ansi.Strip(Render(g, 120, 40, pal, Options{})); !strings.Contains(out, "In jeder Taverne") {
		t.Error("allein ohne Hinweis")
	}
}
