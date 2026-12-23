package scene

import (
	"math"
	"sync"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/paint"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Gemalte Böden (paint boden/…): nahtlose Kacheln. Übernommen wird nur ihre
// Zeichnung, die Farbe bleibt die der Bodenart, damit Jahreszeit, Nacht und
// Übergänge weiter stimmen. Ohne Kachel bleibt der berechnete Boden.

// floorN: so viele Felder deckt eine Kachel ab.
const floorN = 5

// biomeFloor, arenaFloor: Kachel je Gelände.
var biomeFloor = [world.NumBiomes]string{world.Deep: "wasser", world.Water: "wasser", world.Sand: "sand", world.Plain: "wiese", world.Steppe: "heide", world.Forest: "waldboden",
	world.Swamp: "moor", world.Hill: "huegel", world.Mount: "fels", world.Snow: "schnee"}

var arenaFloor = [game.NumTerrain]string{game.TFloor: "huegel", game.TGrass: "wiese", game.TTree: "waldboden", game.TRock: "fels",
	game.TMud: "moor", game.TIce: "eis", game.TSand: "sand", game.TAsh: "asche", game.TWater: "wasser", game.TKeg: "weg", game.TSpore: "moor"}

func init() {
	for b, n := range biomeFloor {
		biomeMat[b].Tex = n
	}
	for t, n := range arenaFloor {
		arenaMat[t].Tex = n
	}
}

type floorKey struct {
	name string
	t    int
}

// floor: Zeichnung einer Kachel, je Punkt das Verhältnis zur Mitte.
type floor struct {
	n  int
	px []col
}

var (
	floorMu sync.Mutex
	floors  = map[floorKey]*floor{}
	floorAt uint64
)

// floorTex: Kachel name bei T Punkten je Feld, nil wenn es keine gibt.
func floorTex(name string, T int) *floor {
	if name == "" || !paint.Has("boden/"+name) {
		return nil
	}
	floorMu.Lock()
	defer floorMu.Unlock()
	if r := paint.Rev(); r != floorAt { // ein Boden wurde ausgetauscht
		clear(floors)
		floorAt = r
	}
	k := floorKey{name, T}
	if f, ok := floors[k]; ok {
		return f
	}
	n := floorN * T
	img := paint.Cover("boden/"+name, n, n, 0.5)
	if img == nil {
		floors[k] = nil
		return nil
	}
	f := &floor{n: n, px: make([]col, n*n)}
	var mean col
	for y := range n {
		for x := range n {
			p := img.NRGBAAt(x, y)
			c := col{float32(p.R) / 255, float32(p.G) / 255, float32(p.B) / 255}
			f.px[y*n+x] = c
			mean = mean.add(c)
		}
	}
	mean = mean.mul(1 / float32(n*n))
	for i, c := range f.px {
		q := func(v, m float32) float32 { return min(max(v/max(m, 0.01), 0.25), 2.2) }
		f.px[i] = col{q(c.r, mean.r), q(c.g, mean.g), q(c.b, mean.b)}
	}
	if len(floors) > 60 { // viele Zoomstufen: nicht alles behalten
		clear(floors)
	}
	floors[k] = f
	return f
}

// at: Zeichnung am Weltpunkt. Zwei gegeneinander gedrehte Lagen gehen
// großflächig ineinander über, sonst sähe man die Wiederholung.
func (f *floor) at(wx, wy float64) col {
	a := f.pick(wx, wy)
	m := min(max(noise(wx*0.37, wy*0.37, 41)*1.6+0.5, 0), 1)
	if m == 0 {
		return a
	}
	return a.mix(f.pick(wy+2.37, wx+1.71), float32(m*m*(3-2*m)))
}

// sea: wie at für Wasser, die Wellen laufen überall in dieselbe Richtung.
func (f *floor) sea(wx, wy float64) col {
	m := min(max(noise(wx*0.37, wy*0.37, 41)*1.6+0.5, 0), 1)
	return f.pick(wx, wy).mix(f.pick(wx+2.37, wy+1.71), float32(m*m*(3-2*m)))
}

// over: Farbe k mit dieser Zeichnung.
func (a col) over(k col) col { return col{a.r * k.r, a.g * k.g, a.b * k.b} }

func (f *floor) pick(wx, wy float64) col {
	t := float64(f.n) / floorN
	x, y := int(math.Floor(wx*t))%f.n, int(math.Floor(wy*t))%f.n
	if x < 0 {
		x += f.n
	}
	if y < 0 {
		y += f.n
	}
	return f.px[y*f.n+x]
}
