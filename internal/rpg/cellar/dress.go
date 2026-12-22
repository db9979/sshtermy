package cellar

import "math/rand/v2"

// Shape: Bauart einer gewürfelten Ebene. Sie ändert Wände um die Räume und
// Gänge von Layout; alle Räume, ihre Mitten und Ecken bleiben, und alles
// bleibt erreichbar.
type Shape uint8

const (
	Plain Shape = iota // Kammern und Gänge
	Cave               // ausgewaschene Höhlen
	Mine               // Stollen mit blinden Enden
	Canal              // breite Gänge
	Hall               // Säulenhallen
	Niche              // Kammern voller Nischen
)

// Dress gibt den Feldern einer Ebene ihre Bauart.
func Dress(r *rand.PCG, s Shape, cells []Tile, rooms []Room) {
	in := func(x, y int) bool { return x > 0 && y > 0 && x < W-1 && y < H-1 }
	at := func(x, y int) Tile {
		if !in(x, y) {
			return Wall
		}
		return cells[y*W+x]
	}
	dig := func(x, y int) {
		if in(x, y) && cells[y*W+x] == Wall {
			cells[y*W+x] = Floor
		}
	}
	room := func(x, y int) bool {
		for _, q := range rooms {
			if x >= q.X && x < q.X+q.W && y >= q.Y && y < q.Y+q.H {
				return true
			}
		}
		return false
	}
	switch s {
	case Cave:
		for _, odds := range []int{44, 26} {
			var open []Point
			for y := 1; y < H-1; y++ {
				for x := 1; x < W-1; x++ {
					next := at(x-1, y) != Wall || at(x+1, y) != Wall || at(x, y-1) != Wall || at(x, y+1) != Wall
					if at(x, y) == Wall && next && pick(r, 100) < odds {
						open = append(open, Point{X: x, Y: y})
					}
				}
			}
			for _, p := range open {
				dig(p.X, p.Y)
			}
		}
	case Mine:
		for range 500 {
			x, y, n := 1+pick(r, W-2), 1+pick(r, H-2), 3+pick(r, 5)
			d := [4]Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}}[pick(r, 4)]
			// nur von einem Gang aus und durch festen Fels
			if at(x, y) == Wall || room(x, y) {
				continue
			}
			for k := 1; k <= n; k++ {
				px, py := x+d.X*k, y+d.Y*k
				if at(px, py) != Wall || at(px+d.Y, py+d.X) != Wall || at(px-d.Y, py-d.X) != Wall {
					break
				}
				dig(px, py)
			}
		}
	case Canal:
		var open []Point
		for y := 1; y < H-1; y++ {
			for x := 1; x < W-1; x++ {
				if at(x, y) != Wall && !room(x, y) {
					open = append(open, Point{X: x + 1, Y: y}, Point{X: x, Y: y + 1}, Point{X: x + 1, Y: y + 1})
				}
			}
		}
		for _, p := range open {
			dig(p.X, p.Y)
		}
	case Hall:
		for _, q := range rooms {
			for y := q.Y - 1; y <= q.Y+q.H; y++ {
				for x := q.X - 1; x <= q.X+q.W; x++ {
					dig(x, y)
				}
			}
		}
		for _, q := range rooms {
			c := q.Center()
			for _, y := range []int{q.Y, q.Y + q.H - 1} {
				for x := q.X + 1; x < q.X+q.W-1; x += 2 {
					if x != c.X && y != c.Y && lone(at, x, y) {
						cells[y*W+x] = Wall
					}
				}
			}
		}
	case Niche:
		for _, q := range rooms {
			for x := q.X; x < q.X+q.W; x += 2 {
				for _, y := range []int{q.Y - 1, q.Y + q.H} {
					if in(x, y) && at(x, y) == Wall {
						dig(x, y)
						if pick(r, 3) == 0 {
							cells[y*W+x] = Bones
						}
					}
				}
			}
		}
	}
}

// lone: ringsum ist alles frei, eine Säule versperrt hier nichts.
func lone(at func(x, y int) Tile, x, y int) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if at(x+dx, y+dy) == Wall {
				return false
			}
		}
	}
	return true
}
