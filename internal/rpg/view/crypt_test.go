package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// cryptGame: Held in der ersten Ebene einer Ruine, ein Herr steht im Licht.
func cryptGame(t *testing.T) *game.Game {
	t.Helper()
	g := lootGame()
	for _, pl := range g.W.Places {
		if pl.Kind == world.Ruin {
			g.S.Pos = world.Point{X: pl.X, Y: pl.Y}
			break
		}
	}
	g.S.UI.Screen = ""
	g.Key(">")
	c := g.S.Crypt
	if c == nil {
		t.Fatal("Gruft nicht betreten")
	}
	c.Mobs = nil
	for dy := -2; dy <= 2 && c.Mobs == nil; dy++ {
		for dx := -2; dx <= 2; dx++ {
			x, y := c.Pos.X+dx, c.Pos.Y+dy
			if max(dx*dx, dy*dy) == 4 && g.CryptAt(x, y) == game.CFloor && g.CryptVisible(x, y) {
				c.Mobs = []game.Mob{{Enemy: "rattenkoenig", X: x, Y: y, N: 1, Boss: true}}
				break
			}
		}
	}
	if c.Mobs == nil {
		t.Fatal("kein Platz für den Herrn")
	}
	return g
}

func TestCryptScreen(t *testing.T) {
	g := cryptGame(t)
	for _, sz := range [][2]int{{80, 22}, {80, 24}, {120, 40}, {200, 60}, {44, 12}, {19, 5}} {
		for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
			checkFit(t, "gruft", Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
		}
	}
	out := ansi.Strip(Render(g, 132, 40, pal, Options{}))
	for _, want := range []string{"Gruft", "Ebene 1/", "Rattenkönig", "< hinaus ins Freie"} {
		if !strings.Contains(out, want) {
			t.Errorf("Gruft: %q fehlt\n%s", want, out)
		}
	}
	// Kampf mit dem Herrn zeigt sein Bild
	bumpBoss(t, g)
	if !g.InBattle() {
		t.Fatal("kein Kampf mit dem Herrn")
	}
	for _, sz := range [][2]int{{80, 24}, {132, 40}, {44, 12}} {
		checkFit(t, "gruftkampf", Render(g, sz[0], sz[1], pal, Options{}), sz[0], sz[1], Options{})
	}
	if out := Render(g, 132, 40, pal, Options{}); !strings.Contains(out, "▀") {
		t.Error("Kampf ohne Gegnerbild")
	}
	for _, e := range g.S.Log {
		if entryText(e) == "…" {
			t.Errorf("kein Text für %q", e.Kind)
		}
	}
}

func TestVictoryScreen(t *testing.T) {
	g := testGame()
	r := testReport(game.EndVictory, game.Normal)
	r.Cause, r.CauseArg = "salzloser_koenig", ""
	g.S.Death, g.S.UI.Screen = &r, game.ScrDeath
	for _, sz := range [][2]int{{80, 24}, {132, 40}, {44, 12}} {
		checkFit(t, "sieg", Render(g, sz[0], sz[1], pal, Options{}), sz[0], sz[1], Options{})
	}
	out := ansi.Strip(Render(g, 132, 40, pal, Options{}))
	if !strings.Contains(out, "Sieg") {
		t.Errorf("Sieg fehlt\n%s", out)
	}
}

// bumpBoss: Herr neben den Helden stellen und hineinlaufen.
func bumpBoss(t *testing.T, g *game.Game) {
	t.Helper()
	c := g.S.Crypt
	for _, d := range []struct {
		k      string
		dx, dy int
	}{{"l", 1, 0}, {"h", -1, 0}, {"j", 0, 1}, {"k", 0, -1}} {
		if g.CryptAt(c.Pos.X+d.dx, c.Pos.Y+d.dy) == game.CFloor {
			c.Mobs[0].X, c.Mobs[0].Y = c.Pos.X+d.dx, c.Pos.Y+d.dy
			g.Key(d.k)
			return
		}
	}
	t.Fatal("kein Feld neben dem Helden")
}
