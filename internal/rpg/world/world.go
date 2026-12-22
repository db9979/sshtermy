// Package world: die Welt von Deimelis aus einem Seed. Gelände entsteht
// Feld für Feld aus Rauschen (Festkomma, auf jedem Rechner gleich) und wird
// in Sektoren zwischengespeichert; nur Orte und Startpunkt werden beim
// Anlegen einmal berechnet und im Spielstand gemerkt.
//
// Jede Fassung des Generators bleibt im Code: eine Welt merkt sich ihre
// Fassung (Gen) und sieht nach einem Update genauso aus wie vorher.
package world

import (
	"context"
	"errors"
)

// Gen: aktuelle Fassung des Generators.
const Gen = 1

// Biome: Geländeart eines Feldes.
type Biome uint8

const (
	Deep Biome = iota
	Water
	Sand
	Plain
	Steppe
	Forest
	Swamp
	Hill
	Mount
	Snow
	NumBiomes
)

// Size: Weltgröße, beim Anlegen gewählt.
type Size string

const (
	Small  Size = "klein"
	Medium Size = "mittel"
	Large  Size = "gross"
	Epic   Size = "episch"
	Huge   Size = "riesig" // doppelte Fläche von Groß
)

// Sizes: alle Größen in Reihenfolge.
var Sizes = []Size{Small, Medium, Large, Epic, Huge}

// Dims: Breite und Höhe in Feldern.
func Dims(s Size) (w, h int) {
	switch s {
	case Small:
		return 192, 120
	case Large:
		return 384, 240
	case Epic:
		return 480, 300
	case Huge:
		return 544, 340
	}
	return 288, 180
}

// ValidSize: bekannte Größe?
func ValidSize(s Size) bool {
	for _, v := range Sizes {
		if v == s {
			return true
		}
	}
	return false
}

// Point: Feld der Welt.
type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Cell: ein Feld. Shade ist Licht und Schatten der Hänge in Prozent
// (70 … 125), Var eine feste Abwandlung für Farbe und Zeichen.
type Cell struct {
	Biome Biome
	Elev  uint8 // Höhe 0 … 255
	Shade uint8
	Var   uint8
}

const secSize = 32

type sector [secSize * secSize]Cell

// World: eine Welt. Nicht für mehrere Goroutinen gleichzeitig.
type World struct {
	Seed   uint64
	Gen    int
	Size   Size
	W, H   int
	Places []Place
	Start  Point

	cache map[int]*sector
	patch map[int]Biome // übermalte Felder (patch.go)
}

// ErrGen: Fassung unbekannt (Spielstand aus einer neueren Version).
var ErrGen = errors.New("world: unbekannte Generator-Fassung")

func newWorld(seed uint64, gen int, size Size) (*World, error) {
	if gen != 1 {
		return nil, ErrGen
	}
	if !ValidSize(size) {
		size = Medium
	}
	w, h := Dims(size)
	return &World{Seed: seed, Gen: gen, Size: size, W: w, H: h, cache: map[int]*sector{}}, nil
}

// Restore: Welt aus dem Spielstand (ohne die Berechnung beim Anlegen).
func Restore(seed uint64, gen int, size Size, places []Place, start Point) (*World, error) {
	w, err := newWorld(seed, gen, size)
	if err != nil {
		return nil, err
	}
	w.Places = places
	w.Start = w.clamp(start)
	return w, nil
}

// Generate legt eine neue Welt an: Gelände, größte Landmasse, Orte, Start.
// Große Welten brauchen einen Moment; ctx bricht ab.
func Generate(ctx context.Context, seed uint64, size Size) (*World, error) {
	w, err := newWorld(seed, Gen, size)
	if err != nil {
		return nil, err
	}
	comp, err := w.mainland(ctx)
	if err != nil {
		return nil, err
	}
	w.placeAll(comp)
	return w, nil
}

func (w *World) clamp(p Point) Point {
	return Point{min(max(p.X, 0), w.W-1), min(max(p.Y, 0), w.H-1)}
}

// In: liegt das Feld in der Welt?
func (w *World) In(x, y int) bool { return x >= 0 && y >= 0 && x < w.W && y < w.H }

// At: Feld (x, y). Außerhalb der Welt: tiefes Wasser.
func (w *World) At(x, y int) Cell {
	if !w.In(x, y) {
		return Cell{Biome: Deep, Shade: 100}
	}
	key := (y/secSize)*1024 + x/secSize
	s := w.cache[key]
	if s == nil {
		s = new(sector)
		x0, y0 := x/secSize*secSize, y/secSize*secSize
		// Höhen samt einem Feld Rand nur einmal rechnen: jeder Hang braucht
		// die seiner vier Nachbarn.
		const n = secSize + 2
		var es, ms [n * n]int64
		for i := range es {
			es[i], ms[i] = w.raw(x0+i%n-1, y0+i/n-1)
		}
		for i := range s {
			j := (i/secSize+1)*n + i%secSize + 1
			s[i] = w.cell(x0+i%secSize, y0+i/secSize, es[j], ms[j], func() (ex, wx, sy, ny int64) {
				return es[j+1], es[j-1], es[j+n], es[j-n]
			})
		}
		w.cache[key] = s
	}
	return s[(y%secSize)*secSize+x%secSize]
}

// Fassung 1 des Geländes. Maßstab: ein Hügelzug ist etwa 38 Felder breit.
const scale = one / 38

func (w *World) raw(x, y int) (e, m int64) {
	fx, fy := int64(x)*scale, int64(y)*scale
	e = fbm(w.Seed^0x51ed, fx, fy)
	m = fbm(w.Seed^0xa77e, fx*52429>>16+50*one, fy*52429>>16)
	// e·1,25 − 0,12, am Rand ins Meer abfallen
	e = e*5/4 - 7864
	margin := int64(min(w.W, w.H)) * 12 / 100
	d := int64(min(x, w.W-1-x, y, w.H-1-y))
	if d < margin {
		e -= (margin - d) * 36045 / margin // bis −0,55
	}
	return e, m
}

func biomeOf(e, m int64) Biome {
	switch {
	case e < 23593: // 0,36
		return Deep
	case e < 28180: // 0,43
		return Water
	case e < 29819: // 0,455
		return Sand
	case e > 52428: // 0,80
		return Snow
	case e > 45875: // 0,70
		return Mount
	case e > 40632: // 0,62
		return Hill
	case m > 40632 && e < 34078: // feucht und tief
		return Swamp
	case m > 32768:
		return Forest
	case m < 23593:
		return Steppe
	}
	return Plain
}

func (w *World) compute(x, y int) Cell {
	e, m := w.raw(x, y)
	return w.cell(x, y, e, m, func() (ex, wx, sy, ny int64) {
		ex, _ = w.raw(x+1, y)
		wx, _ = w.raw(x-1, y)
		sy, _ = w.raw(x, y+1)
		ny, _ = w.raw(x, y-1)
		return ex, wx, sy, ny
	})
}

// cell: Feld aus Höhe e, Feuchte m und den Höhen ringsum (Ost, West, Süd, Nord).
func (w *World) cell(x, y int, e, m int64, around func() (ex, wx, sy, ny int64)) Cell {
	b := biomeOf(e, m)
	elev := uint8(min(max(e>>8, 0), 255))
	if p, ok := w.patch[y*w.W+x]; ok {
		b, elev = p, midElev[p]
	}
	shade := int64(100)
	if b != Deep && b != Water {
		ex, wx, sy, ny := around()
		shade = 100 - ((ex-wx)+(sy-ny))*900/one
		shade = min(max(shade, 70), 125)
	}
	return Cell{
		Biome: b,
		Elev:  elev,
		Shade: uint8(shade),
		Var:   uint8(hash01(w.Seed^0x7a5, int64(x), int64(y)) >> 8),
	}
}

// Passable: kann der Held das Feld betreten?
func Passable(b Biome) bool { return b != Deep && b != Water && b != Snow }

// Cost: Minuten für einen Schritt auf das Gelände.
func Cost(b Biome) int {
	switch b {
	case Forest, Sand:
		return 15
	case Hill:
		return 20
	case Swamp:
		return 25
	case Mount:
		return 40
	}
	return 10
}

// Sight: Sichtweite auf dem Gelände (Felder) am Tag.
func Sight(b Biome) int {
	switch b {
	case Forest:
		return 5
	case Swamp:
		return 6
	case Hill:
		return 11
	case Mount:
		return 14
	}
	return 8
}

// mainland: größte zusammenhängende begehbare Fläche als Bitfeld.
func (w *World) mainland(ctx context.Context) ([]bool, error) {
	n := w.W * w.H
	label := make([]int32, n)
	best, bestSize := int32(0), 0
	next := int32(0)
	queue := make([]int, 0, 1024)
	for i := range n {
		if i%4096 == 0 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if label[i] != 0 || !Passable(w.At(i%w.W, i/w.W).Biome) {
			continue
		}
		next++
		label[i] = next
		queue = append(queue[:0], i)
		size := 0
		for len(queue) > 0 {
			c := queue[len(queue)-1]
			queue = queue[:len(queue)-1]
			size++
			x, y := c%w.W, c/w.W
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, ny := x+d[0], y+d[1]
				if !w.In(nx, ny) {
					continue
				}
				j := ny*w.W + nx
				if label[j] == 0 && Passable(w.At(nx, ny).Biome) {
					label[j] = next
					queue = append(queue, j)
				}
			}
		}
		if size > bestSize {
			best, bestSize = next, size
		}
	}
	comp := make([]bool, n)
	for i, l := range label {
		comp[i] = l == best && best != 0
	}
	return comp, nil
}
