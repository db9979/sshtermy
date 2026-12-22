package view

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// afterGame: Spiel direkt nach einem gewonnenen Kampf mit viel Beute.
func afterGame(t *testing.T) *game.Game {
	t.Helper()
	g := testGame()
	h := &g.S.Hero
	inv := append([]game.Item{}, h.Inv...)
	g.S.After = &game.Aftermath{
		Won: true, Open: true, Rounds: 7, XP: 84, Salt: 23, Healed: 11, SP: 6, Level: 4, Learnt: []string{"deckung"},
		Foes:  []game.Foe{{Enemy: "wolf", N: 2, Killed: 2}, {Enemy: "raubritter", N: 1, Killed: 1}},
		Tally: game.Tally{Hits: 9, Misses: 4, Crits: 1, Dealt: 63, Best: 14, Taken: 21, Hurt: 5, Dodged: 6, StartHP: 20},
		Mats:  map[string]int{"knochen": 2},
		Last:  []game.Entry{{Kind: game.EvHit, Arg: "wolf", Arg2: "9|17/12"}, {Kind: game.EvKill, Arg: "wolf"}},
	}
	for _, it := range h.Equip {
		if it != nil {
			g.S.After.Loot = append(g.S.After.Loot, *it)
		}
	}
	g.S.After.Loot = append(g.S.After.Loot, inv...)
	g.S.UI.Screen, g.S.UI.Sel = game.ScrAfter, 0
	return g
}

// TestAfterScreen: Fenster steht still, Zahlen und alle Tasten sind in jeder
// Größe da, nichts ist abgeschnitten.
func TestAfterScreen(t *testing.T) {
	for _, lang := range []string{"de", "en"} {
		i18n.Set(lang)
		for _, sz := range [][2]int{{80, 24}, {96, 30}, {132, 40}, {200, 60}} {
			g := afterGame(t)
			var outs []string
			n := len(g.S.After.Loot)
			if n < 3 {
				t.Fatalf("nur %d Stücke Beute", n)
			}
			for range n {
				outs = append(outs, Render(g, sz[0], sz[1], pal, Options{}))
				g.Key("down")
			}
			g.Key("a")
			outs = append(outs, Render(g, sz[0], sz[1], pal, Options{}))
			steadyCheck(t, fmt.Sprintf("Kampfende %s %dx%d", lang, sz[0], sz[1]), outs)
			for i, o := range outs {
				p := ansi.Strip(o)
				if strings.Contains(p, "…") {
					t.Errorf("%s %v Bild %d abgeschnitten:\n%s", lang, sz, i, p)
				}
				for _, want := range []string{"63", "14", "7", "+84", "Enter"} {
					if !strings.Contains(p, want) {
						t.Errorf("%s %v Bild %d: %q fehlt\n%s", lang, sz, i, want, p)
					}
				}
			}
		}
	}
	i18n.Set("de")
}
