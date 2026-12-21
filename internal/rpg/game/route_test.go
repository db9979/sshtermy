package game

import (
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/world"
)

// TestRoute: ein Klick plant einen Weg über bekanntes, begehbares Land,
// der Held kommt mit genau diesen Schritten an.
func TestRoute(t *testing.T) {
	g := newGame(t, s1, world.Small)
	// ein gesehenes, begehbares Feld in einigem Abstand suchen
	var to Point
	found := false
	for r := 6; r < 12 && !found; r++ {
		for _, d := range stepOrder {
			p := Point{X: g.S.Pos.X + d.X*r, Y: g.S.Pos.Y + d.Y*r}
			if g.W.In(p.X, p.Y) && g.Seen(p.X, p.Y) && world.Passable(g.W.At(p.X, p.Y).Biome) && g.W.At(p.X, p.Y).Biome != world.Mount && g.Route(p) != nil {
				to, found = p, true
				break
			}
		}
	}
	if !found {
		t.Fatal("kein Ziel in Sicht")
	}
	keys := g.Route(to)
	for _, k := range keys {
		g.Key(k)
	}
	if g.S.Pos != to {
		t.Fatalf("Weg %v endet bei %v statt %v", keys, g.S.Pos, to)
	}
	if g.Route(to) != nil {
		t.Fatal("schon da: kein Weg")
	}
	// unbekanntes Land: kein Weg
	for y := 0; y < g.W.H; y++ {
		for x := 0; x < g.W.W; x++ {
			if !g.Seen(x, y) {
				if g.Route(Point{X: x, Y: y}) != nil {
					t.Fatal("Weg ins Unbekannte")
				}
				return
			}
		}
	}
}
