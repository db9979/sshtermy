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
	matOpen = iota
	matSlab // Steinplatten der Gruft
	matRock // Mauer oder Fels in der Gruft
	matFace // Mauer, deren Vorderseite man sieht
	matPool // Wasser, Eis oder Lava unter den Kammern
	matRoad // festgetretener Weg
	matRoof // Dach im Ortsplan (nur Zeichenansicht)
	matTall // untere Hälfte einer zwei Felder hohen Wand, darüber matFace mit Tall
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
	game.TFloor: {C: hx("#74834a"), Rough: 0.9},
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
				c.slab(x*T, y*T, T, m, wx, wy)
				solid := func(dx, dy int) bool { return at(wx+dx, wy+dy).solid() }
				if solid(0, -1) {
					c.contact(x*T, y*T, T)
				}
				c.corner(x*T, y*T, T, solid(-1, 0), solid(1, 0), solid(0, 1))
			case matPool:
				c.pool(x*T, y*T, T, m, wx, wy, func(dx, dy int) bool { return at(wx+dx, wy+dy).Kind == matPool })
			case matRock, matFace, matTall:
				c.wall(x*T, y*T, T, m, wx, wy)
				if m.Kind == matRock {
					c.crown(x*T, y*T, T, m, func(dx, dy int) bool { return at(wx+dx, wy+dy).Kind == matSlab })
				}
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

// corner: weicher Schatten entlang der übrigen Mauern.
func (c *Canvas) corner(px, py, T int, w, e, s bool) {
	r := T / 4
	for j := range T {
		for i := range T {
			d := r
			if w {
				d = min(d, i)
			}
			if e {
				d = min(d, T-1-i)
			}
			if s {
				d = min(d, T-1-j)
			}
			if d < r {
				q := 1 - float32(d)/float32(r)
				c.blend(px+i, py+j, col{}, 0.42*q*q)
			}
		}
	}
}

// crown: helle Kante der Mauerkrone zum Raum hin.
func (c *Canvas) crown(px, py, T int, m Mat, floor func(dx, dy int) bool) {
	r := max(T/9, 2)
	w, e, n, s := floor(-1, 0), floor(1, 0), floor(0, -1), floor(0, 1)
	for j := range T {
		for i := range T {
			d := r
			if w {
				d = min(d, i)
			}
			if e {
				d = min(d, T-1-i)
			}
			if n {
				d = min(d, j)
			}
			if s {
				d = min(d, T-1-j)
			}
			switch {
			case d < r-max(r/5, 1):
				c.blend(px+i, py+j, m.Top.mul(1.35), 0.85)
			case d < r:
				c.blend(px+i, py+j, m.Top.mul(0.35), 0.85)
			}
		}
	}
}

// slab: gebauter Boden. Muster in Weltmaßen, damit Kacheln nahtlos
// aneinanderpassen.
func (c *Canvas) slab(px, py, T int, m Mat, x, y int) {
	s := float64(T)
	tile := m.tile(T)
	for j := range T {
		for i := range T {
			u, v := float64(i)/s, float64(j)/s
			wx, wy := float64(x)+u, float64(y)+v
			switch {
			case tile != nil: // Fugen müssen passen, deshalb nur eine Lage
				c.blend(px+i, py+j, tile.pick(wx, wy).over(m.C), 1)
				continue
			case m.Pat != patSlab:
				c.blend(px+i, py+j, pattern(m.Pat, m.C, m.Blades, wx, wy), 1)
				continue
			}
			half := (y + x) % 2
			a, b := u, v
			if half == 0 {
				a = math.Mod(u*2, 1)
			} else {
				b = math.Mod(v*2, 1)
			}
			id := x*4 + int(u*2)*(1-half) + (y*4+int(v*2)*half)*977
			k := m.C.mix(m.Blades, float32(hash(id, 3, 60)))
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

// wall: Mauer von oben, bei matFace darunter ihre Vorderseite.
func (c *Canvas) wall(px, py, T int, m Mat, x, y int) {
	s := float64(T)
	face := m.Kind == matFace
	if m.Tall {
		c.tall(px, py, T, m, x, y)
		return
	}
	tile := m.tile(T)
	for j := range T {
		for i := range T {
			wx, wy := float64(x)+float64(i)/s, float64(y)+float64(j)/s
			k := m.Top.mul(float32(0.62 + 0.12*noise(wx*5, wy*5, 64) + 0.08*noise(wx*14, wy*14, 64)))
			switch {
			case face && j > T*30/100:
				v := float64(j-T*30/100) / (s * 0.70)
				if tile != nil {
					k = tile.pick(wx, float64(y)+v).over(m.C).mul(float32(1.02 - 0.24*v))
				} else {
					k = facade(m.Pat, m.C, m.Blades, wx, v, y)
				}
			case face && j > T*24/100:
				k = m.Top.mul(1.25)
			}
			c.blend(px+i, py+j, k, 1)
		}
	}
}

// tall: Rückwand einer Stube über zwei Felder: Krone, Wandfläche, Sockel.
func (c *Canvas) tall(px, py, T int, m Mat, x, y int) {
	const crown, high = 0.22, 1.78 // Krone und Wandfläche in Feldern
	s := float64(T)
	tile := m.tile(T)
	for j := range T {
		q := float64(j)/s - crown // Tiefe unter der Krone
		if m.Kind == matTall {
			q++
		}
		for i := range T {
			wx := float64(x) + float64(i)/s
			v := q / high
			var k col
			switch {
			case q < 0:
				k = m.Top.mul(float32(0.70 + 0.12*noise(wx*5, q*5, 64)))
				if q > -0.05 {
					k = m.Top.mul(1.35)
				}
			case v > 0.93: // Sockelleiste
				k = m.Top.mul(float32(1.05 + 0.10*noise(wx*9, q*30, 64)))
				if v < 0.942 {
					k = m.Top.mul(1.6)
				}
			case tile != nil:
				k = tile.pick(wx, q).over(m.C)
			case m.Pat == patTimber || m.Pat == patPanel:
				k = facade(m.Pat, m.C, m.Blades, wx, v, 0)
			default: // Steinlagen: zwei Bänder übereinander
				b := math.Floor(v * 2)
				k = facade(m.Pat, m.C, m.Blades, wx, v*2-b, int(b)).mul(float32(1 / (1.02 - 0.24*(v*2-b))))
			}
			if q >= 0 {
				k = k.mul(float32(1.0 - 0.16*v))
				if q < 0.14 { // Schatten unter der Krone
					k = k.mul(float32(0.55 + 0.45*q/0.14))
				}
			}
			c.blend(px+i, py+j, k, 1)
		}
	}
}

// pool: Tiefe neben den Kammern, voll Wasser, Eis oder Lava. deep sagt, ob
// das Nachbarfeld dazugehört; sonst liegt dort ein Ufer.
func (c *Canvas) pool(px, py, T int, m Mat, x, y int, deep func(dx, dy int) bool) {
	s := float64(T)
	art := map[uint8]*floor{poolWater: floorTex("wasser", T), poolIce: floorTex("eis", T)}[m.Pat]
	n, so, w, e := deep(0, -1), deep(0, 1), deep(-1, 0), deep(1, 0)
	for j := range T {
		for i := range T {
			u, v := float64(i)/s, float64(j)/s
			wx, wy := float64(x)+u, float64(y)+v
			rim := 1.0 // Abstand zum Ufer
			if !w {
				rim = min(rim, u)
			}
			if !e {
				rim = min(rim, 1-u)
			}
			if !so {
				rim = min(rim, 1-v)
			}
			if !n { // oben fällt die Kante des Bodens ab
				rim = min(rim, v-0.16)
			}
			rim += 0.09*noise(wx*2.3, wy*2.3, 112) + 0.07*noise(wx*5, wy*5, 112)
			var k col
			switch {
			case art != nil:
				k = art.sea(wx, wy).over(m.C.mul(0.8))
			case m.Pat == poolLava:
				id, d := stones(wx*1.7+0.3*noise(wx*2, wy*2, 113), wy*2.1, 114)
				heat := 1.35 - 1.5*d + 0.25*noise(wx*2, wy*2, 115)
				if heat > 0.80 || hash(id, 1, 116) > 0.72 {
					h := min(max(heat, 0.75), 1.5)
					k = m.C.mix(hx("#ffd45a"), float32(max(0, h-0.9))).mul(float32(h * 1.15))
				} else {
					k = hx("#5c2014").mul(float32(0.5 + heat*0.7))
				}
			case m.Pat == poolIce:
				f := 0.75 + 0.3*noise(wx*1.3, wy*1.3, 117)
				if a := math.Abs(noise(wx*1.6, wy*1.6, 118)); a < 0.035 {
					f = 1.8
				}
				k = m.C.mul(float32(f))
			default:
				a := noise(wx*2.2+0.7*noise(wx*3, wy*3, 119), wy*5, 120)
				f := 0.62 + 0.22*a
				if a > 0.42 {
					f += 0.5
				}
				k = m.C.mul(float32(f))
			}
			if rim < 0.07 {
				k = k.mul(0.25)
			} else if rim < 0.16 && m.Pat != poolLava {
				k = k.mul(1.35)
			}
			c.blend(px+i, py+j, k, 1)
		}
	}
}
