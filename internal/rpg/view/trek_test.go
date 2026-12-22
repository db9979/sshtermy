package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// seasonGame: mittags mitten in Jahreszeit s, Umgebung bekannt.
func seasonGame(s int) *game.Game {
	g := roamGame(game.ZoneWild)
	g.S.Minute = int64(s*game.SeasonDays+4)*24*60 + 12*60
	return g
}

// trekGame: in einer Siedlung, Auswahl auf Zeile sel.
func trekGame(sel int) *game.Game {
	g := townGame(world.Village)
	g.S.Hero.Salt = 900
	g.S.Town = nil
	g.S.UI = game.UIState{Screen: game.ScrTrek, Sel: sel}
	return g
}

// campGame: am ausgebauten Lager.
func campGame(side, sel int) *game.Game {
	g := roamGame(game.ZoneWild)
	h := &g.S.Hero
	h.Salt = 500
	h.Mount, h.Fed = game.TrekHorse, 99
	g.S.Minute += 7 * 24 * 60
	h.Camp = &game.HeroCamp{X: g.S.Pos.X, Y: g.S.Pos.Y, Chest: true, Garden: true, Hearth: true, Reaped: 1, Stashed: h.Inv}
	g.S.UI = game.UIState{Screen: game.ScrTrek, Side: side, Sel: sel}
	return g
}

func TestTrekScreens(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(ansi.Strip(s)), " ") }
	for _, id := range game.TrekItems {
		if id == game.TrekSeason {
			id += "0"
		}
		if _, ok := content.Get().Sprite("n/t_" + id); !ok {
			t.Errorf("%s ohne Bild", id)
		}
	}
	for _, s := range taleSizes {
		for i, id := range game.TrekItems {
			for _, g := range []*game.Game{trekGame(i), campGame(0, i)} {
				img := Render(g, s[0], s[1], pal, Options{})
				checkFit(t, id, img, s[0], s[1], Options{})
				if s[0] >= 80 && s[1] >= 24 && !strings.Contains(flat(img), trekName(id)) {
					t.Errorf("%s %v fehlt", id, s)
				}
			}
		}
		for side := 1; side <= 2; side++ {
			checkFit(t, "Truhe", Render(campGame(side, 0), s[0], s[1], pal, Options{}), s[0], s[1], Options{})
		}
		for n := range game.NumSeasons {
			g := seasonGame(n)
			checkFit(t, "Karte", Render(g, s[0], s[1], pal, Options{}), s[0], s[1], Options{})
			if img := Render(g, 160, 46, pal, Options{}); !strings.Contains(flat(img), SeasonName(n)) {
				t.Errorf("%s steht nirgends", SeasonName(n))
			}
		}
	}
}
