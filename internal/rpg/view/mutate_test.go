package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// mutGame: ein Herr ist gefallen, drei Mutationen stehen zur Wahl.
func mutGame() *game.Game {
	g := taleGame(game.TaleSalt)
	h := &g.S.Hero
	h.Level = 7
	h.Restore()
	h.MutOffer = []string{"hoerner", "kristall", "zweitherz"}
	g.Key("M")
	return g
}

// mutGallery: jede Mutation an einer Figur.
func mutGallery(pal Palette) string {
	races, classes := content.Get().Races, content.Get().Classes
	var out []string
	var row []string
	ms := content.Get().Mutations
	for i, m := range ms {
		l := kitLook(races[i%len(races)].ID, classes[i%len(classes)])
		l.Muts = []string{m.ID}
		cell := append([]string{ansi.Truncate(m.Name.S(), content.FigureW, "…")}, figureLines(l, hexc("#1a1b26"))...)
		if row == nil {
			row = steady(cell, nil, len(cell))
		} else {
			row = joinH(row, cell, 3)
		}
		if i%5 == 4 || i == len(ms)-1 {
			out, row = append(append(out, row...), ""), nil
		}
	}
	return strings.Join(out, "\n")
}

// hazardGame: Kampf zwischen Öl, Fässern und Pilzen.
func hazardGame() *game.Game {
	g := taleGame(game.TaleSalt)
	g.S.Hero.Level = 6
	g.S.Hero.Restore()
	g.Fight()
	b := g.S.Battle
	set := func(x, y int, t game.Terrain) { b.Cells[y*game.ArenaW+x] = t }
	for _, p := range [][2]int{{6, 3}, {7, 3}, {6, 4}, {7, 4}, {8, 4}} {
		set(p[0], p[1], game.TOil)
	}
	set(8, 3, game.TKeg)
	set(5, 6, game.TKeg)
	set(9, 6, game.TSpore)
	set(10, 6, game.TSpore)
	return g
}

func TestMutScreen(t *testing.T) {
	for _, pre := range [][]string{nil, {"glut", "federn"}} {
		g := mutGame()
		g.S.Hero.Muts = pre
		for _, sz := range taleSizes {
			if sz[0] < 60 {
				checkFit(t, "mutation", Render(g, sz[0], sz[1], pal, Options{}), sz[0], sz[1], Options{})
				continue
			}
			var outs []string
			for sel := range 4 {
				for _, c := range []string{"", "mutate"} {
					g.S.UI.Sel, g.S.UI.Confirm = sel, c
					for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
						checkFit(t, "mutation", Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
					}
					out := Render(g, sz[0], sz[1], pal, Options{})
					if s := ansi.Strip(out); !strings.Contains(s, "Ablehnen") || c == "" && !strings.Contains(s, "später") {
						t.Fatalf("%v: Wahl unvollständig\n%s", sz, s)
					}
					outs = append(outs, outer(out))
				}
			}
			steadyCheck(t, "mutation", outs)
		}
	}
	// aufgeschoben: Hinweis links, Taste bei den Aktionen; Bogen nennt sie
	g := mutGame()
	g.Key("esc")
	if s := ansi.Strip(Render(g, 132, 40, pal, Options{})); !strings.Contains(s, "Mutation wartet") {
		t.Errorf("Hinweis fehlt\n%s", s)
	}
	g.S.Hero.Muts, g.S.Hero.MutOffer = []string{"kristall"}, nil
	g.Key("c")
	if s := ansi.Strip(Render(g, 132, 40, pal, Options{})); !strings.Contains(s, "Dornen") {
		t.Errorf("Heldenbogen nennt die Mutation nicht\n%s", s)
	}
}
