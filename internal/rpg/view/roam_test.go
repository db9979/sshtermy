package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// roamGame: Held in Zone z, um ihn ein Jäger, ein Fliehender und ein Reh.
func roamGame(z int) *game.Game {
	g := testGame()
	g.S.Hero.Level = 6
	g.S.UI.Tour = 0
	g.S.Minute = 11 * 60
	for y := 12; y < g.W.H-12; y++ {
		for x := 30; x < g.W.W-30; x++ {
			ok := true
			for dx := -5; dx <= 5; dx++ {
				for dy := -2; dy <= 2; dy++ {
					b := g.W.At(x+dx, y+dy).Biome
					ok = ok && g.Zone(x+dx, y+dy) == z && world.Passable(b) && b != world.Mount && g.W.PlaceAt(x+dx, y+dy) < 0
				}
			}
			if !ok {
				continue
			}
			g.S.Pos = game.Point{X: x, Y: y}
			for ax := -30; ax <= 30; ax++ {
				for ay := -12; ay <= 12; ay++ {
					if i := (y+ay)*g.W.W + x + ax; g.W.In(x+ax, y+ay) {
						g.S.World.Seen[i/8] |= 1 << (i % 8)
					}
				}
			}
			g.S.Roam = []game.Roamer{
				{ID: "waldtroll", X: x + 3, Y: y - 1, Mood: game.MoodHunt, Left: 5},
				{ID: "wegelagerer", X: x - 4, Y: y, Mood: game.MoodFlee},
				{ID: game.Deer, X: x - 1, Y: y + 2},
			}
			return g
		}
	}
	panic("Zone fehlt")
}

// TestRoamShown: Zone, Jäger und Bild stehen im Kasten, das Fenster bleibt
// in jeder Größe ganz.
func TestRoamShown(t *testing.T) {
	for _, z := range []int{game.ZoneBad, game.ZoneDead} {
		g := roamGame(z)
		for _, s := range taleSizes {
			img := Render(g, s[0], s[1], pal, Options{})
			checkFit(t, ZoneName(z), img, s[0], s[1], Options{})
		}
		img := ansi.Strip(Render(g, 160, 60, pal, Options{}))
		for _, want := range []string{ZoneName(z), "jagt dich"} {
			if !strings.Contains(img, want) {
				t.Errorf("%q fehlt", want)
			}
		}
	}
}
