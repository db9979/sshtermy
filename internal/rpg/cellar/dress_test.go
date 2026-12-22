package cellar

import (
	"math/rand/v2"
	"testing"
)

// TestDress: jede Bauart lässt alle Räume frei und alles erreichbar, und sie
// sieht anders aus als die schlichte.
func TestDress(t *testing.T) {
	for s := Plain; s <= Niche; s++ {
		diff := 0
		for seed := range uint64(300) {
			cells, rooms := Layout(rand.NewPCG(seed, 7))
			before := append([]Tile(nil), cells...)
			Dress(rand.NewPCG(seed, 9), s, cells, rooms)
			l := Level{Rows: make([]string, H)}
			for y := range H {
				b := make([]byte, W)
				for x := range W {
					b[x] = Sign(cells[y*W+x])
					if cells[y*W+x] != before[y*W+x] {
						diff++
					}
				}
				l.Rows[y] = string(b)
			}
			a := rooms[0].Center()
			l.Set(a.X, a.Y, Up)
			if !l.Valid() {
				t.Fatalf("Bauart %d, %d: ungültig", s, seed)
			}
			r := l.Reach()
			for y := range H {
				for x := range W {
					if l.At(x, y) != Wall && !r[y*W+x] {
						t.Fatalf("Bauart %d, %d: %d,%d nicht erreichbar", s, seed, x, y)
					}
				}
			}
			for _, q := range rooms {
				c := q.Center()
				for _, p := range []Point{c, {X: q.X, Y: q.Y}, {X: q.X + q.W - 1, Y: q.Y}, {X: q.X + q.W - 1, Y: q.Y + q.H - 1}} {
					if l.At(p.X, p.Y) == Wall {
						t.Fatalf("Bauart %d, %d: Platz %v zugebaut", s, seed, p)
					}
				}
			}
		}
		if s != Plain && diff < 300*12 {
			t.Errorf("Bauart %d ändert nur %d Felder", s, diff)
		}
	}
}
