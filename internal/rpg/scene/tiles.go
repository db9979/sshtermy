package scene

import (
	"image"
	"math"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

var warm = hx("#ffb060")

// Arten der Bodenfelder jenseits des offenen Geländes.
const (
	matOpen  = iota
	matSlab  // Steinplatten der Gruft
	matRock  // Mauer oder Fels in der Gruft
	matFace  // Mauer, deren Vorderseite man sieht
	matPlank // Dielen im Haus
	matBeam  // Hauswand von oben
	matRoad  // festgetretener Weg
)

var biomeMat = [world.NumBiomes]Mat{
	world.Deep:   {C: hx("#1d4a7a"), Water: true},
	world.Water:  {C: hx("#2f74a8"), Water: true},
	world.Sand:   {C: hx("#d3bd86"), Rough: 0.6},
	world.Plain:  {C: hx("#6f9f45"), Rough: 0.8, Grass: true, Blades: hx("#a5c963")},
	world.Steppe: {C: hx("#b0a152"), Rough: 0.8, Grass: true, Blades: hx("#d8c878")},
	world.Forest: {C: hx("#4b7a38"), Rough: 1, Grass: true, Blades: hx("#74a052")},
	world.Swamp:  {C: hx("#57683f"), Rough: 1.3, Grass: true, Blades: hx("#8a9a4a")},
	world.Hill:   {C: hx("#8e9450"), Rough: 1, Grass: true, Blades: hx("#b9b56c")},
	world.Mount:  {C: hx("#7d7a80"), Rough: 1.3},
	world.Snow:   {C: hx("#e6edf5"), Rough: 0.3},
}

var arenaMat = [game.NumTerrain]Mat{
	game.TFloor: {C: hx("#7a6c56"), Rough: 0.9},
	game.TGrass: {C: hx("#638f40"), Rough: 0.9, Grass: true, Blades: hx("#98c05c")},
	game.TTree:  {C: hx("#4b7a38"), Rough: 1, Grass: true, Blades: hx("#74a052")},
	game.TRock:  {C: hx("#6d6b70"), Rough: 1.2},
	game.TWater: {C: hx("#2f74a8"), Water: true},
	game.TMud:   {C: hx("#5b4830"), Rough: 1.4},
	game.TFire:  {C: hx("#4a2a1c"), Rough: 1.2},
	game.TIce:   {C: hx("#b8dcf0"), Rough: 0.25},
	game.TSand:  {C: hx("#ccb57e"), Rough: 0.6},
	game.TAsh:   {C: hx("#4a4644"), Rough: 1.2},
	game.TOil:   {C: hx("#2a2436"), Rough: 0.4},
	game.TKeg:   {C: hx("#7a6c56"), Rough: 0.9},
	game.TSpore: {C: hx("#4d6a3c"), Rough: 1.2, Grass: true, Blades: hx("#8a9a4a")},
}

// chunkN: Felder je Bodenkachel.
const chunkN = 6

// chunkKey: eine Bodenkachel samt der Nachbarfelder, die in sie hineinragen.
type chunkKey struct {
	x, y, t int
	m       [(chunkN + 2) * (chunkN + 2)]Mat
}

type chunkAt struct {
	key  string
	x, y int
}

// paint malt die Kachel.
func (k *chunkKey) paint() (*image.NRGBA, float64, float64) {
	T := k.t
	c := NewCanvas(chunkN*T, chunkN*T)
	at := func(x, y int) Mat {
		x, y = min(max(x-k.x+1, 0), chunkN+1), min(max(y-k.y+1, 0), chunkN+1)
		return k.m[y*(chunkN+2)+x]
	}
	open := false
	for _, m := range k.m {
		open = open || m.Kind == matOpen || m.Kind == matRoad
	}
	if open {
		c.ground(k.x, k.y, T, at, 0)
	}
	for y := range chunkN {
		for x := range chunkN {
			wx, wy := k.x+x, k.y+y
			switch m := at(wx, wy); m.Kind {
			case matSlab:
				c.slab(x*T, y*T, T, wx, wy)
				if q := at(wx, wy-1).Kind; q == matRock || q == matFace {
					c.contact(x*T, y*T, T)
				}
			case matRock, matFace:
				c.wall(x*T, y*T, T, m.Kind == matFace, wx, wy)
			case matPlank:
				c.plank(x*T, y*T, T, wx, wy)
			case matBeam:
				c.beam(x*T, y*T, T, wx, wy)
			}
		}
	}
	return c.NRGBA(), 0, 0
}

// contact: Schatten am Fuß einer Mauer.
func (c *Canvas) contact(px, py, T int) {
	for j := range T / 3 {
		for i := range T {
			c.blend(px+i, py+j, col{}, 0.55*(1-float32(j)/float32(T/3)))
		}
	}
}

// slab: Steinplatten des Gruftbodens. Muster in Weltmaßen, damit Kacheln
// nahtlos aneinanderpassen.
func (c *Canvas) slab(px, py, T, x, y int) {
	s := float64(T)
	if f := floorTex("gruftboden", T); f != nil {
		c.tex(f, px, py, T, x, y, hx("#6c6678"))
		return
	}
	for j := range T {
		for i := range T {
			u, v := float64(i)/s, float64(j)/s
			wx, wy := float64(x)+u, float64(y)+v
			half := (y + x) % 2
			a, b := u, v
			if half == 0 {
				a = math.Mod(u*2, 1)
			} else {
				b = math.Mod(v*2, 1)
			}
			id := x*4 + int(u*2)*(1-half) + (y*4+int(v*2)*half)*977
			k := hx("#6c6678").mix(hx("#7c7064"), float32(hash(id, 3, 60)))
			f := 0.82 + 0.25*hash(id, 1, 61) + 0.10*noise(wx*7, wy*7, 62) + 0.05*noise(wx*20, wy*20, 63)
			e := min(a, b, 1-a, 1-b)
			if e < 0.045 {
				f *= 0.45
			} else if min(a, b) < 0.10 {
				f *= 1.18
			}
			if hash(id, 5, 67) > 0.8 { // Riss
				if r := math.Abs(a - 0.5 - 0.18*noise(wx*5, wy*5, 68) - (b-0.5)*0.6); r < 0.018 {
					f *= 0.6
				}
			}
			c.blend(px+i, py+j, k.mul(float32(f)), 1)
		}
	}
}

func (c *Canvas) wall(px, py, T int, face bool, x, y int) {
	s := float64(T)
	for j := range T {
		for i := range T {
			wx, wy := float64(x)+float64(i)/s, float64(y)+float64(j)/s
			f, k := 0.34+0.05*noise(wx*5, wy*5, 64)+0.03*noise(wx*14, wy*14, 64), hx("#6a6278")
			if face && j > T*30/100 { // sichtbare Mauer
				v := float64(j-T*30/100) / (s * 0.70)
				row := int(v * 3)
				q := (wx + float64(row%2)*0.25) * 2
				u := q - math.Floor(q)
				vv := math.Mod(v*3, 1)
				f = 0.95 - 0.25*v + 0.16*(hash(int(math.Floor(q)), row+y, 65)-0.5) + 0.10*noise(wx*12, wy*12, 66)
				if u < 0.05 || vv < 0.10 {
					f *= 0.5
				} else if vv < 0.25 {
					f *= 1.15
				}
				k = hx("#8a7f94").mix(hx("#7c8468"), float32(max(0, noise(wx*2, wy*2, 69)-0.35))) // Moos
			} else if face && j > T*24/100 {
				f = 0.95
			}
			c.blend(px+i, py+j, k.mul(float32(f)), 1)
		}
	}
}

// tex: ein Feld mit gemalter Zeichnung in der Farbe k. Fugen müssen passen,
// deshalb liegt hier nur eine Lage.
func (c *Canvas) tex(f *floor, px, py, T, x, y int, k col) {
	for j := range T {
		for i := range T {
			c.blend(px+i, py+j, f.pick(float64(x)+float64(i)/float64(T), float64(y)+float64(j)/float64(T)).over(k), 1)
		}
	}
}

func (c *Canvas) plank(px, py, T, x, y int) {
	s := float64(T)
	if f := floorTex("dielen", T); f != nil {
		c.tex(f, px, py, T, x, y, hx("#6a5034"))
		return
	}
	for j := range T {
		for i := range T {
			wx, wy := float64(x)+float64(i)/s, float64(y)+float64(j)/s
			q := wy * 4
			row := int(math.Floor(q))
			v := q - math.Floor(q)
			f := 0.62 + 0.18*hash(row, int(math.Floor(wx/1.7+float64(row)*0.37)), 71) + 0.10*noise(wx*3, wy*30, 72)
			if v < 0.09 {
				f *= 0.45
			}
			c.blend(px+i, py+j, hx("#8a6844").mul(float32(f)), 1)
		}
	}
}

func (c *Canvas) beam(px, py, T, x, y int) {
	s := float64(T)
	for j := range T {
		for i := range T {
			wx, wy := float64(x)+float64(i)/s, float64(y)+float64(j)/s
			c.blend(px+i, py+j, hx("#5a4634").mul(float32(0.75+0.15*noise(wx*8, wy*24, 73))), 1)
		}
	}
}
