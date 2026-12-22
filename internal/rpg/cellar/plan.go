package cellar

import (
	"math/rand/v2"
	"slices"
	"strings"
)

// signs: Zeichen je Feld in einer Datei. Der Platz des Herrn ist die Treppe
// weiter auf der untersten Ebene, ihn gibt es darum nicht eigens.
var signs = map[byte]Tile{'#': Wall, '.': Floor, '<': Up, '>': Down, '$': Chest, ',': Bones, '+': Shrine, '?': Riddle, '&': Forge}

// Sign: Zeichen eines Feldes.
func Sign(t Tile) byte {
	for b, x := range signs {
		if x == t {
			return b
		}
	}
	return '#'
}

// Single: Felder, die es auf jeder Ebene höchstens einmal gibt.
func (t Tile) Single() bool {
	switch t {
	case Up, Down, Chest, Shrine, Riddle, Forge:
		return true
	}
	return false
}

// Level: eine von Hand gebaute Ebene als H Zeilen zu W Zeichen.
type Level struct {
	Rows []string `json:"rows"`
	Foes []Foe    `json:"foes,omitempty"`
}

// Foe: ein Gegner an seinem Platz. Kind ist eine eigene Figur oder ein Wesen
// des Spiels, leer: das Spiel wählt, was zum Helden passt.
type Foe struct {
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Kind string `json:"kind,omitempty"`
	N    int    `json:"n,omitempty"` // so viele auf einmal (0 = einer)
}

// Clone: unabhängige Kopie.
func (l Level) Clone() Level {
	l.Rows, l.Foes = slices.Clone(l.Rows), slices.Clone(l.Foes)
	return l
}

// At: Feld, außerhalb Wand.
func (l Level) At(x, y int) Tile {
	if y < 0 || y >= len(l.Rows) || x < 0 || x >= len(l.Rows[y]) {
		return Wall
	}
	return signs[l.Rows[y][x]]
}

// Set malt ein Feld. Der Rand bleibt Wand, Einmaliges zieht um, und auf Wand
// oder Treppen steht niemand.
func (l *Level) Set(x, y int, t Tile) {
	if x < 1 || y < 1 || x >= W-1 || y >= H-1 || len(l.Rows) != H {
		return
	}
	if t.Single() {
		if p, ok := l.Find(t); ok {
			l.put(p.X, p.Y, Floor)
		}
	}
	l.put(x, y, t)
	if t != Floor && t != Bones {
		l.Foes = slices.DeleteFunc(l.Foes, func(f Foe) bool { return f.X == x && f.Y == y })
	}
}

func (l *Level) put(x, y int, t Tile) {
	b := []byte(l.Rows[y])
	b[x] = Sign(t)
	l.Rows[y] = string(b)
}

// Find: erstes Feld dieser Art.
func (l Level) Find(t Tile) (Point, bool) {
	for y, r := range l.Rows {
		if x := strings.IndexByte(r, Sign(t)); x >= 0 {
			return Point{X: x, Y: y}, true
		}
	}
	return Point{}, false
}

// FoeAt: Gegner auf einem Feld (−1: keiner).
func (l Level) FoeAt(x, y int) int {
	return slices.IndexFunc(l.Foes, func(f Foe) bool { return f.X == x && f.Y == y })
}

// Cells: alle Felder.
func (l Level) Cells() []Tile {
	out := make([]Tile, W*H)
	for y := range H {
		for x := range W {
			out[y*W+x] = l.At(x, y)
		}
	}
	return out
}

// Valid: richtige Größe, nur bekannte Zeichen, ein Rand aus Wand, Einmaliges
// höchstens einmal.
func (l Level) Valid() bool {
	if len(l.Rows) != H {
		return false
	}
	n := map[Tile]int{}
	for y, r := range l.Rows {
		if len(r) != W {
			return false
		}
		for x := range W {
			t, ok := signs[r[x]]
			if !ok || t != Wall && (x == 0 || y == 0 || x == W-1 || y == H-1) {
				return false
			}
			if n[t]++; t.Single() && n[t] > 1 {
				return false
			}
		}
	}
	return true
}

// Reach: Felder, die man von der Treppe hinauf aus erreicht (nil ohne Treppe).
func (l Level) Reach() []bool {
	at, ok := l.Find(Up)
	if !ok {
		return nil
	}
	seen := make([]bool, W*H)
	seen[at.Y*W+at.X] = true
	for queue := []Point{at}; len(queue) > 0; {
		p := queue[0]
		queue = queue[1:]
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				x, y := p.X+dx, p.Y+dy
				if l.At(x, y) != Wall && !seen[y*W+x] {
					seen[y*W+x] = true
					queue = append(queue, Point{X: x, Y: y})
				}
			}
		}
	}
	return seen
}

// Roll würfelt eine fertige Ebene als Anfang: Treppen, Truhe, einige Gegner
// nach Wahl des Spiels, manchmal ein Schrein, eine Pforte oder eine Schmiede.
func Roll(r *rand.PCG, floor int) Level {
	cells, rooms := Layout(r)
	l := Level{Rows: make([]string, H)}
	for y := range H {
		b := make([]byte, W)
		for x := range W {
			b[x] = Sign(cells[y*W+x])
		}
		l.Rows[y] = string(b)
	}
	a, z := rooms[0].Center(), rooms[len(rooms)-1].Center()
	l.Set(a.X, a.Y, Up)
	l.Set(z.X, z.Y, Down)
	if len(rooms) < 3 {
		return l
	}
	mid := func() Room { return rooms[1+pick(r, len(rooms)-2)] }
	rm := mid()
	l.Set(rm.X, rm.Y, Chest)
	for _, t := range []Tile{Shrine, Riddle, Forge} {
		if rm = mid(); pick(r, 3) == 0 {
			l.Set(rm.X+rm.W-1, rm.Y+rm.H-1, t)
		}
	}
	for range 2 + floor + pick(r, 2) {
		rm = mid()
		x, y := rm.X+pick(r, rm.W), rm.Y+pick(r, rm.H)
		if t := l.At(x, y); (t == Floor || t == Bones) && l.FoeAt(x, y) < 0 {
			l.Foes = append(l.Foes, Foe{X: x, Y: y})
		}
	}
	return l
}
