package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func shopGame() *game.Game {
	g := taleGame(game.TaleSalt)
	for i, pl := range g.W.Places {
		if pl.Kind == world.Town {
			goTo(g, i)
			break
		}
	}
	g.S.Hero.Level, g.S.Hero.Salt = 7, 900
	g.S.Hero.Restore()
	g.Key("e")
	return g
}

func wordGame() *game.Game {
	g := shopGame()
	g.S.UI.Screen = ""
	g.S.Finds = map[string]game.Find{"wort:glutzahn": {}, "wort:riesentod": {}, "wort:bollwerk": {}}
	g.Key("w")
	g.Key("shift+tab")
	return g
}

func TestWordScreens(t *testing.T) {
	g := wordGame()
	for sel := range content.Get().Craft.Words {
		g.S.UI.Sel = sel
		for _, sz := range taleSizes {
			for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
				checkFit(t, "worte", Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
			}
		}
	}
	g.S.UI.Sel = 0
	out := strings.Join(strings.Fields(ansi.Strip(Render(g, 132, 40, pal, Options{}))), " ")
	for _, s := range []string{"[Runenworte]", "Glutzahn", "Güte 3", "unbekannt, 2 Steine", "Waffen mit 2 Sockeln"} {
		if !strings.Contains(out, s) {
			t.Errorf("%q fehlt\n%s", s, out)
		}
	}
	g = shopGame()
	g.Key("G")
	var outs []string
	for i := range 4 {
		for _, sz := range taleSizes {
			for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
				checkFit(t, "spiel", Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
			}
		}
		outs = append(outs, outer(Render(g, 132, 40, pal, Options{})))
		out := ansi.Strip(Render(g, 80, 24, pal, Options{}))
		if !strings.Contains(out, "setzen") || !strings.Contains(out, "Waffe") || i > 0 && !strings.Contains(out, "Wert") {
			t.Errorf("Glücksspiel %d:\n%s", i, out)
		}
		g.Key("enter")
	}
	steadyCheck(t, "Glücksspiel", outs)
}
