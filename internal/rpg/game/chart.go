package game

import (
	"hash/fnv"

	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Chart: ein Stück Landkarte für den Maler (rpg/scene). Die Ansicht füllt es
// mit dem, was der Held kennt; Feld 0, 0 liegt in der Welt bei X0, Y0.
type Chart struct {
	W, H   int
	Cells  []ChartCell
	OX, OY float64 // so viele Felder vor Feld 0, 0 beginnt das Bild
	Wide   float64 // so viele Felder passen quer hinein
	High   float64
	Route  [][2]float64 // Weg in Feldern
	Marks  []ChartMark
	Season int
}

// ChartCell: Farbe und Art eines Feldes, Seen: der Held kennt es.
type ChartCell struct {
	C    [3]uint8
	Kind world.Biome
	Seen bool
}

// ChartMark: kleines Bild auf der Karte.
type ChartMark struct {
	X, Y float64
	Kind world.PlaceKind
}

// Sum: gleiche Karten haben dieselbe Summe.
func (c *Chart) Sum() uint64 {
	h := fnv.New64a()
	b := make([]byte, 0, 5*len(c.Cells))
	for _, x := range c.Cells {
		s := byte(0)
		if x.Seen {
			s = 1
		}
		b = append(b, x.C[0], x.C[1], x.C[2], byte(x.Kind), s)
	}
	_, _ = h.Write(b)
	num := func(f float64) {
		v := int64(f * 64)
		_, _ = h.Write([]byte{byte(v), byte(v >> 8), byte(v >> 16), byte(v >> 24)})
	}
	for _, f := range []float64{float64(c.W), float64(c.Season), c.OX, c.OY, c.Wide, c.High} {
		num(f)
	}
	for _, p := range c.Route {
		num(p[0])
		num(p[1])
	}
	for _, m := range c.Marks {
		num(m.X)
		num(m.Y)
		_, _ = h.Write([]byte(m.Kind))
	}
	return h.Sum64()
}
