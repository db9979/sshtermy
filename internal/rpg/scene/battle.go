package scene

import (
	"image"
	"math"
	"sort"

	"github.com/db9979/sshtermy/internal/rpg/figure"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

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

// Bolt: fliegender Zauber im Bild.
type Bolt struct {
	From, To game.Point
	At       float64 // 0 … 1
}

// Arena: Kampffeld mit T Bildpunkten je Feld.
func Arena(g *game.Game, T int, bolt *Bolt) *image.RGBA {
	b := g.S.Battle
	c := NewCanvas(game.ArenaW*T, game.ArenaH*T)
	s := float64(T)
	tile := func(x, y int) game.Terrain {
		return b.Cells[min(max(y, 0), game.ArenaH-1)*game.ArenaW+min(max(x, 0), game.ArenaW-1)]
	}
	c.ground(0, 0, T, func(x, y int) Mat { m := arenaMat[tile(x, y)]; m.Shade = 1; return m }, 0)
	for x := 1; x < game.ArenaW; x++ { // Raster, damit man Felder zählen kann
		for y := range c.H {
			c.blend(x*T, y, col{}, 0.13)
		}
	}
	for y := 1; y < game.ArenaH; y++ {
		for x := range c.W {
			c.blend(x, y*T, col{}, 0.13)
		}
	}
	type thing struct {
		y    float64
		draw func()
	}
	var ts []thing
	var ls []Light
	for y := range game.ArenaH {
		for x := range game.ArenaW {
			fx, fy, seed := (float64(x)+0.5)*s, (float64(y)+0.88)*s, x*31+y*997
			var f func()
			switch tile(x, y) {
			case game.TTree:
				f = func() { c.thing("laubbaum", fx, fy, s*1.15, seed) }
			case game.TRock:
				f = func() { c.thing("fels", fx, fy, s*1.15, seed) }
			case game.TFire:
				f = func() { c.flame(fx, fy, s*0.95, seed) }
				ls = append(ls, Light{fx, fy, s * 2.2, hx("#ff7a40"), 0.5})
			case game.TKeg:
				f = func() { c.thing("fass", fx, fy, s, 0) }
			case game.TSpore:
				f = func() { c.thing("pilze", fx, fy, s, seed) }
			}
			if f != nil {
				ts = append(ts, thing{fy, f})
			}
		}
	}
	for i := range b.Units {
		u := &b.Units[i]
		if i > 0 && u.HP <= 0 {
			continue
		}
		fx, fy := (float64(u.X)+0.5)*s, (float64(u.Y)+0.93)*s
		h, f, k := s*1.35, 1.0, hx("#d8303e")
		if i == 0 {
			h, k = s*1.45, hx("#4fc04a")
			f = float64(g.S.Hero.HP) / float64(max(1, g.S.Hero.MaxHP()))
		} else {
			f = float64(u.HP) / float64(max(1, game.EnemyOf(*u).HP))
			if b.Target == i {
				for a := 0.0; a < 2*math.Pi; a += 0.02 {
					if math.Mod(a, 0.8) < 0.5 {
						c.ellipse(fx+math.Cos(a)*s*0.46, fy-s*0.04+math.Sin(a)*s*0.17, s*0.03, s*0.03, hx("#ffcf5a"), 0.9, 0)
					}
				}
			}
		}
		ts = append(ts, thing{fy + 0.1, func() {
			c.shadow(fx, fy, s*0.42, s*0.15, 0.65)
			po := figure.Pose{}
			if i == 0 {
				if bolt != nil {
					po.Strike = 1
				}
				c.put(figure.Hero(heroLook(&g.S.Hero), h, false, po), fx, fy)
			} else {
				c.enemy(u.Enemy, fx, fy, h, u.X > b.Units[0].X)
			}
			c.bar(fx, fy-h*1.05-s*0.10, s*0.72, s*0.07, min(max(f, 0), 1), k)
		}})
	}
	sort.SliceStable(ts, func(i, j int) bool { return ts[i].y < ts[j].y })
	for _, t := range ts {
		t.draw()
	}
	if bolt != nil {
		p := func(t float64) (float64, float64) {
			ax, ay := (float64(bolt.From.X)+0.5)*s, (float64(bolt.From.Y)+0.4)*s
			bx, by := (float64(bolt.To.X)+0.5)*s, (float64(bolt.To.Y)+0.5)*s
			return ax + (bx-ax)*t, ay + (by-ay)*t - math.Sin(t*math.Pi)*s*0.35
		}
		x, y := p(bolt.At)
		ls = append(ls, Light{x, y, s * 3.2, hx("#ff8a4a"), 0.75})
		c.lit(col{0.72, 0.70, 0.78}, ls)
		for i := range 40 {
			t := bolt.At - float64(i)*0.012
			if t < 0 {
				break
			}
			q, r := p(t)
			f := 1 - float64(i)/40
			j := s * 0.12 * (1 - f)
			c.halo(q+(hash(i, 1, 80)-0.5)*j*2, r+(hash(i, 2, 80)-0.5)*j*2, s*(0.10+0.20*f), hx("#ff6a1c"), float32(0.55*f))
		}
		c.halo(x, y, s*0.8, hx("#ff6a20"), 0.6)
		c.ellipse(x, y, s*0.20, s*0.20, hx("#ffb040"), 1, 0)
		c.ellipse(x, y, s*0.12, s*0.12, hx("#fff4c0"), 1, 0)
	} else if len(ls) > 0 {
		c.lit(col{0.9, 0.9, 0.94}, ls)
	}
	c.vignette(0.2)
	return c.Image()
}
