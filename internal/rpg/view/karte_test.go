package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// TestArenaScale: das Kampffeld nutzt das Fenster, passt aber immer hinein.
func TestArenaScale(t *testing.T) {
	last := 0
	for _, c := range []struct{ w, h, want int }{{80, 23, 1}, {100, 33, 2}, {120, 30, 2}, {132, 39, 3}, {180, 49, 4}, {250, 80, 4}} {
		z := arenaScale(c.w, c.h, Options{})
		if z != c.want || z < last {
			t.Errorf("%dx%d: Stufe %d, erwartet %d", c.w, c.h, z, c.want)
		}
		last = z
	}
}

// TestArenaUnits: Name, Lebensbalken und (ganz groß) Pixelbild auf dem Feld;
// jede Zeile ist gleich breit, damit Mausklicks das richtige Feld treffen.
func TestArenaUnits(t *testing.T) {
	g := cryptGame(t)
	bumpBoss(t, g)
	b := g.S.Battle
	b.Units[1].HP = 1
	for z := 1; z <= 4; z++ {
		rows := arenaRows(g, Options{}, z)
		if len(rows) != game.ArenaH*z {
			t.Fatalf("Stufe %d: %d Zeilen", z, len(rows))
		}
		for _, r := range rows {
			if w := ansi.StringWidth(r); w != game.ArenaW*2*z {
				t.Fatalf("Stufe %d: Zeile %d breit", z, w)
			}
		}
		txt := ansi.Strip(strings.Join(rows, "\n"))
		if !strings.Contains(txt, unitLabel(b.Units[1])) {
			t.Errorf("Stufe %d: Gegner ohne Namen", z)
		}
		if z > 1 && strings.Count(txt, "▄") < 2*z {
			t.Errorf("Stufe %d: Lebensbalken fehlt", z)
		}
	}
}

// TestSmallSprites: jede Klasse und jeder Gegner hat ein erkennbares kleines Bild.
func TestSmallSprites(t *testing.T) {
	var ids []string
	for _, e := range content.Get().Enemies {
		ids = append(ids, e.ID)
	}
	for _, c := range content.Get().Classes {
		ids = append(ids, "k/"+c.ID)
	}
	for _, id := range ids {
		n := 0
		for _, r := range smallSprite(id) {
			for _, p := range r {
				if p.ok {
					n++
				}
			}
		}
		if n < 8 {
			t.Errorf("%s: nur %d Punkte", id, n)
		}
	}
}

// TestSignpost: liegt das Hauptziel außerhalb der Karte, zeigt ein Wegweiser
// am Rand hin; in Sicht steht die Marke am Ort selbst.
func TestSignpost(t *testing.T) {
	g := lootGame()
	pl := g.W.Places[g.StoryGoal()]
	draw := func(x, y int) string {
		g.S.Pos = game.Point{X: x, Y: y}
		rows, _ := mapRowsRaw(g, 60, 20, 20, rgb{})
		return ansi.Strip(strings.Join(rows, "\n"))
	}
	for _, c := range []struct {
		dx, dy int
		want   string
	}{{0, 40, "◎ ↑ "}, {0, -40, "◎ ↓ "}, {50, 0, "◎ ← "}, {-50, 0, "◎ → "}} {
		x, y := pl.X+c.dx, pl.Y+c.dy
		if x < 30 || y < 10 || x >= g.W.W-30 || y >= g.W.H-10 {
			continue // am Weltrand bleibt der Ausschnitt stehen
		}
		if out := draw(x, y); !strings.Contains(out, c.want) {
			t.Errorf("Richtung %v fehlt:\n%s", c, out)
		}
	}
	if out := draw(pl.X, pl.Y+3); strings.Count(out, "◎") != 1 || strings.Contains(out, "◎ ↑") {
		t.Errorf("Ziel in Sicht ohne Marke:\n%s", out)
	}
}

// TestOverviewKnown: die Übersicht zeigt den bekannten Teil groß, und ein
// Klick darauf trifft das gezeichnete Feld.
func TestOverviewKnown(t *testing.T) {
	g := lootGame()
	g.S.UI.Screen = game.ScrMap
	x0, y0, w, h := knownArea(g)
	if x0 < 0 || y0 < 0 || x0+w > g.W.W || y0+h > g.W.H {
		t.Fatalf("Ausschnitt %d %d %d %d ragt aus der Welt", x0, y0, w, h)
	}
	var gr Grid
	var rows []string
	Render(g, 132, 40, pal, Options{Cell: func(row string, x Grid, r int) string {
		if x.Plane == "uebersicht" {
			gr = x
			rows = append(rows, ansi.Strip(row))
		}
		return row
	}})
	for r, row := range rows {
		if c := strings.IndexRune(row, '@'); c >= 0 {
			x, y := gr.WorldAt(ansi.StringWidth(row[:c]), r)
			if d := game.Dist(g.S.Pos, game.Point{X: x, Y: y}); d > int(2*gr.Scale)+1 {
				t.Errorf("Klick auf den Helden trifft %d/%d statt %v", x, y, g.S.Pos)
			}
			return
		}
	}
	t.Error("Held fehlt in der Übersicht")
}
