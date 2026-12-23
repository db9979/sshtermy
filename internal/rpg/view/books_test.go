package view

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// bookGame: Held mit bewegtem Leben und halb gefülltem Bestiarium.
func bookGame() *game.Game {
	g := taleGame(game.TaleSalt)
	h := &g.S.Hero
	g.S.Finds = map[string]game.Find{}
	for i, e := range content.Get().Enemies {
		if i%3 != 1 && e.Tale == "" {
			g.S.Finds["wesen:"+e.ID] = game.Find{Hero: "Ilsa", Day: 1 + i/5, Lvl: 2, N: i * 5 % 13}
		}
	}
	const day = 24 * 60
	h.Life = nil
	add := func(d float64, kind, a, b string) {
		h.Life = append(h.Life, game.Entry{Minute: int64(d * day), Kind: kind, Arg: a, Arg2: b})
	}
	add(0.3, game.EvHero, h.Name, "")
	add(0.4, game.EvFirst, "Silberbrück", string(world.Town))
	add(0.9, game.EvLevel, "2", "")
	add(1.6, game.EvFirst, "Möwenau", string(world.Village))
	add(2.2, game.EvLevel, "3", "")
	add(2.5, game.EvBossDown, "rattenkoenig", "Rabenloch")
	add(3.1, game.EvFind, game.Item{Base: "langschwert", Uniq: "morgenrot", Rar: content.RarMythic, Lvl: 3}.Key(), "")
	add(3.4, game.EvWake, "Möwenau", "")
	add(4.2, game.EvLevel, "4", "")
	add(5.5, game.EvLevel, "5", "")
	add(5.6, game.EvMaster, "ratte", "")
	add(6.1, game.EvAct, "siegel", "")
	h.Level = 5
	g.S.Minute = 7 * day
	h.Restore()
	return g
}

func TestBookScreens(t *testing.T) {
	g := bookGame()
	rows, _, _ := g.Beasts()
	for _, k := range []struct {
		key string
		n   int
	}{{"B", len(rows)}, {"L", len(g.S.Hero.Life)}, {"r", 8}, {"i", 6}} {
		g.S.UI.Screen = ""
		g.Key(k.key)
		for _, sz := range taleSizes {
			var outs []string
			for sel := range k.n {
				g.S.UI.Sel = sel
				for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
					checkFit(t, k.key, Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
				}
				outs = append(outs, outer(Render(g, sz[0], sz[1], pal, Options{})))
			}
			steadyCheck(t, fmt.Sprint(k.key, sz), outs)
		}
	}
	has := func(key string, sel int, want ...string) {
		t.Helper()
		g.S.UI.Screen = ""
		g.Key(key)
		g.S.UI.Sel = sel
		out := strings.Join(strings.Fields(ansi.Strip(Render(g, 132, 40, pal, Options{}))), " ")
		for _, s := range want {
			if !strings.Contains(out, s) {
				t.Errorf("%s: %q fehlt\n%s", key, s, ansi.Strip(Render(g, 132, 40, pal, Options{})))
			}
		}
	}
	has("B", 0, "Riesenratte", "? ? ?", "anfällig für", "Besiege eines", "Begegnet")
	has("L", 5, "Stufe 2 erreicht", "Zum ersten Mal in Möwenau", "Dem Tod entkommen", "Tag 3")
	has("r", 1, "▶ Grauer Orden", "Moorschwestern", "verfeindet", "Was dein Ruf bringt")
	has("i", 0, "Last", "kg")
	has("g", 0, "Siegel")
	g.S.UI.Screen = ""
	out := ansi.Strip(Render(g, 132, 40, pal, Options{}))
	if !strings.Contains(out, "◐") {
		t.Errorf("Tageslauf fehlt\n%s", out)
	}
}

func TestBeastsHaveLore(t *testing.T) {
	for _, e := range content.Get().Enemies {
		if e.Lore.De == "" || e.Lore.En == "" {
			t.Errorf("%s ohne Text", e.ID)
		}
		if spriteLines(e.ID, rgb{}) == nil && !strings.HasPrefix(e.ID, "blut_") {
			t.Errorf("%s ohne Bild", e.ID)
		}
	}
}
