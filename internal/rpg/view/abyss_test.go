package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
)

// abyssGame: Held nach dem Sieg vor dem Abgrund, Seil auf Ebene rope+1.
func abyssGame(rope int) *game.Game {
	g := lootGame()
	at := g.FinalTower()
	pl := g.W.Places[at]
	g.S.Pos = game.Point{X: pl.X, Y: pl.Y}
	g.S.World.Abyss = &game.Abyss{Place: at, Rope: rope, Best: rope + 1, Roll: 3}
	g.S.World.AbyssBest = rope + 4
	g.S.Hero.Level = 14
	g.S.Hero.Restore()
	g.S.UI.Screen, g.S.UI.Tour = "", 0
	return g
}

// TestAbyssView: vor dem Abgrund und darin passt alles, Ebene, Herr und
// Bestmarke sind zu sehen.
func TestAbyssView(t *testing.T) {
	for _, sz := range taleSizes {
		for _, o := range []Options{{}, {Plain: true}} {
			g := abyssGame(5)
			out := Render(g, sz[0], sz[1], pal, o)
			checkFit(t, "vor dem Abgrund", out, sz[0], sz[1], o)
			if !g.Key(">") || !g.InAbyss() {
				t.Fatal("kein Weg hinab")
			}
			checkFit(t, "Abgrund", Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
		}
	}
	g := abyssGame(5)
	g.Key(">")
	out := ansi.Strip(Render(g, 140, 44, pal, Options{}))
	for _, s := range []string{"Der Abgrund", "Ebene 6 · Gegner Stufe 14", "Ebene 10:", "Bestmarke: Ebene 9", "hinaus ins Freie"} {
		if !strings.Contains(out, s) {
			t.Errorf("%q fehlt:\n%s", s, out)
		}
	}
}

// TestGradeRow: Salzgrade erst nach einem Sieg, Klick schaltet weiter.
func TestGradeRow(t *testing.T) {
	c := NewTales(nil, game.HardHard, true)
	if out := ansi.Strip(RenderTales(*c, 132, 40, pal, Options{})); !strings.Contains(out, "Salzgrade nach einem Sieg") {
		t.Error("Hinweis auf Salzgrade fehlt")
	}
	c.PickHard(3)
	if c.Hard != game.HardHard {
		t.Error("verschlossener Salzgrad gewählt")
	}
	c.Grades = 3
	for _, want := range []int{1, 2, 3, 1} {
		c.PickHard(3)
		if game.GradeOf(c.Hard) != want {
			t.Errorf("Grad %d, erwartet %d", game.GradeOf(c.Hard), want)
		}
	}
	c.Grades, c.Hard = game.Grades, game.HardMax
	out := strings.Join(strings.Fields(ansi.Strip(RenderTales(*c, 132, 40, pal, Options{}))), " ")
	for _, s := range []string{"Salzgrad ‹10› von 10", "Endgegner", "Salz +50 %"} {
		if !strings.Contains(out, s) {
			t.Errorf("%q fehlt", s)
		}
	}
	if len(c.Hards()) != 3+game.Grades {
		t.Error("Hards", c.Hards())
	}
}
