package view

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// cookGame: gut gefüllter Vorrat, ein Gericht im Bauch, drei Geheimnisse.
func cookGame() *game.Game {
	g := taleGame(game.TaleSalt)
	h := &g.S.Hero
	h.Level = 6
	h.Food = map[string]int{"fleisch": 3, "pilz": 2, "korn": 2, "ruebe": 4, "honig": 1}
	h.Meal = &game.Meal{ID: "braten", Left: 2}
	h.Restore()
	g.S.Finds = map[string]game.Find{"gericht:hering": {}, "gericht:kuerbis": {}, "gericht:honigbrei": {}}
	h.Secrets = []game.Secret{{Kind: game.SecStash, X: g.S.Pos.X + 7, Y: g.S.Pos.Y - 4}, {Kind: game.SecGossip, Faction: "salzgilde"}}
	for i := range g.W.Places {
		if e, ok := g.BossOf(i); ok && e.Boss {
			h.Secrets = append(h.Secrets, game.Secret{Kind: game.SecWeak, Place: i})
			break
		}
	}
	g.Key("K")
	g.S.UI.Sel = 6
	return g
}

func TestCookScreens(t *testing.T) {
	g := cookGame()
	run := func(key string, n int) {
		g.S.UI.Screen = ""
		g.Key(key)
		for _, sz := range taleSizes {
			var outs []string
			for sel := range n {
				g.S.UI.Sel = sel
				for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
					checkFit(t, key, Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
				}
				outs = append(outs, outer(Render(g, sz[0], sz[1], pal, Options{})))
			}
			steadyCheck(t, fmt.Sprint(key, sz), outs)
		}
	}
	run("K", len(content.Get().Kitchen.Dishes))
	run("G", 3)
	has := func(key string, sel int, want ...string) {
		t.Helper()
		g.S.UI.Screen = ""
		if key != "" {
			g.Key(key)
		}
		g.S.UI.Sel = sel
		raw := ansi.Strip(Render(g, 132, 40, pal, Options{}))
		for _, s := range want {
			if !strings.Contains(strings.Join(strings.Fields(raw), " "), s) {
				t.Errorf("%s: %q fehlt\n%s", key, s, raw)
			}
		}
	}
	has("K", 6, "Wildschweinbraten", "+1 Schaden", "✓ 2× Wildfleisch (du hast 3)", "Vorrat:")
	has("K", 7, "? ? ?", "Leibspeise")
	has("G", 0, "Versteck: 7 Felder nach Nordosten", "Selbst graben", "Schwäche:", "Klatsch: Salzgilde")
	has("", 0, "◆ Wildschweinbraten (2)", "K Kochen", "a Ansprechen")
	g.S.Hero.Secrets = nil
	has("G", 0, "Noch weißt du nichts")
}
