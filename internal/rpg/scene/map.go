package scene

import (
	"image"
	"sort"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/figure"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

var warm = hx("#ffb060")

// heroLook: die Figur trägt, was der Held trägt.
func heroLook(h *game.Hero) content.Look {
	l := content.Look{Race: h.Race, Class: h.Class, Muts: h.Muts}
	base := func(s int) string {
		if it := h.Equip[s]; it != nil {
			return it.Base
		}
		return ""
	}
	l.Head, l.Weapon, l.Offhand = base(game.EqHead), base(game.EqWeapon), base(game.EqOffhand)
	return l
}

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

// Map: Karte der Welt um den Helden, cols × rows Felder zu T Bildpunkten.
func Map(g *game.Game, cols, rows, T int, dark float32) *image.RGBA {
	c := NewCanvas(cols*T, rows*T)
	x0, y0 := g.S.Pos.X-cols/2, g.S.Pos.Y-rows/2
	c.ground(x0, y0, T, func(x, y int) Mat {
		cell := g.W.At(x, y)
		m := biomeMat[cell.Biome]
		m.Shade = 1 + (float32(cell.Shade)/100-1)*0.6
		return m
	}, 0)
	type thing struct {
		y    float64
		draw func()
	}
	var ts []thing
	add := func(y float64, f func()) { ts = append(ts, thing{y, f}) }
	s := float64(T)
	var lights []Light
	places := map[game.Point]int{}
	for i, p := range g.W.Places {
		places[game.Point{X: p.X, Y: p.Y}] = i
	}
	for y := y0 - 1; y <= y0+rows+1; y++ {
		for x := x0 - 1; x <= x0+cols; x++ {
			b := g.W.At(x, y).Biome
			fx, fy := (float64(x-x0)+0.5)*s, (float64(y-y0)+0.85)*s
			seed := x*7919 + y*104729
			if i, ok := places[game.Point{X: x, Y: y}]; ok {
				k := g.W.Places[i].Kind
				add(fy, func() { c.place(k, fx, fy, s*1.5, seed) })
				if k != world.Ruin {
					lights = append(lights, Light{fx, fy - s*0.3, s * 2.6, warm, 0.8})
				}
				continue
			}
			n := 0
			near := false // vor Siedlungen kein Baum
			for _, d := range [][2]int{{0, -1}, {1, 0}, {-1, 0}, {1, -1}, {-1, -1}} {
				_, ok := places[game.Point{X: x + d[0], Y: y + d[1]}]
				near = near || ok
			}
			switch b {
			case world.Forest:
				if !near {
					n = 2
				}
			case world.Plain, world.Swamp:
				if hash(x, y, 40) > 0.88 {
					n = 1
				}
			}
			for k := range n {
				tx := fx + (hash(x, y, 41+k)-0.5+float64(k)*0.5-0.25)*s*0.8
				ty := fy + (hash(x, y, 44+k)-0.7)*s*0.6
				size := s * (0.85 + 0.35*hash(x, y, 47+k))
				if g.W.At(x, y).Elev > 150 || hash(x/6, y/6, 50) > 0.6 {
					add(ty, func() { c.thing("tanne", tx, ty, size*1.05, seed+k) })
				} else {
					add(ty, func() { c.thing("laubbaum", tx, ty, size*1.05, seed+k) })
				}
			}
			switch {
			case b == world.Mount:
				if hash(x, y, 55) > 0.62 { // lückenhaft und versetzt, sonst stehen die Gipfel in Reihen
					break
				}
				inner := 0
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {2, 0}, {-2, 0}, {0, 2}, {0, -2}} {
					if q := g.W.At(x+d[0], y+d[1]).Biome; q == world.Mount || q == world.Snow {
						inner++
					}
				}
				mx, my := fx+(hash(x, y, 56)-0.5)*s*0.8, fy+(hash(x, y, 57)-0.5)*s*0.7
				size := s * (0.75 + 0.11*float64(inner) + 0.35*hash(x, y, 58))
				add(my, func() {
					c.thing(map[bool]string{true: "schneeberg", false: "berg"}[inner >= 7], mx, my, size*1.05, seed)
				})
			case b == world.Snow && hash(x, y, 52) > 0.6:
				add(fy, func() { c.thing("schneetanne", fx, fy, s, seed) })
			case b == world.Hill && hash(x, y, 53) > 0.45:
				hx0, hy0 := fx+(hash(x, y, 59)-0.5)*s*0.7, fy+(hash(x, y, 60)-0.5)*s*0.6
				size := s * (0.8 + 0.6*hash(x, y, 61))
				add(hy0, func() { c.hill(hx0, hy0, size, hx("#6f7548")) })
			case b == world.Swamp && hash(x, y, 54) > 0.5:
				add(fy, func() { c.thing("schilf", fx, fy, s, seed) })
			}
		}
	}
	for _, r := range g.S.Roam {
		fx, fy := (float64(r.X-x0)+0.5)*s, (float64(r.Y-y0)+0.9)*s
		id := r.ID
		add(fy+s*0.2, func() {
			c.shadow(fx, fy, s*0.4, s*0.14, 0.6)
			c.enemy(id, fx, fy, s*1.5, r.X > g.S.Pos.X)
		})
	}
	hxp, hyp := (float64(cols/2)+0.5)*s, (float64(rows/2)+0.95)*s
	add(hyp+s*0.2, func() {
		c.halo(hxp, hyp-s*0.5, s*1.1, hx("#ffe6a0"), 0.22)
		c.shadow(hxp, hyp, s*0.42, s*0.15, 0.65)
		c.put(figure.Hero(heroLook(&g.S.Hero), s*1.6, false, figure.Pose{}), hxp, hyp)
	})
	sort.SliceStable(ts, func(i, j int) bool { return ts[i].y < ts[j].y })
	for _, t := range ts {
		t.draw()
	}
	if dark > 0 {
		lights = append(lights, Light{hxp, hyp - s*0.4, s * 5, warm, 0.95})
		c.lit(col{1, 1, 1}.mix(hx("#3a4878"), dark), lights)
		for _, l := range lights[:len(lights)-1] {
			c.halo(l.X, l.Y, s*0.7, warm, 0.45)
		}
	}
	c.vignette(0.25)
	return c.Image()
}

func (c *Canvas) place(k world.PlaceKind, x, y, s float64, seed int) {
	house := func(dx, dy, f float64, i int) {
		c.thing("haus", x+dx*s, y+dy*s, s*f*0.8, seed+i)
	}
	switch k {
	case world.Ruin:
		c.thing("ruine", x, y, s*0.8, seed)
	case world.Tower:
		c.thing("turm", x, y, s*0.8, seed)
	case world.Shrine:
		c.thing("schrein", x, y, s*0.8, seed)
	case world.Town:
		house(-0.55, -0.35, 0.8, 0)
		house(0.6, -0.3, 0.8, 1)
		c.thing("turm", x, y-s*0.2, s*0.75, seed)
		house(-0.5, 0.15, 0.95, 2)
		house(0.45, 0.2, 0.95, 3)
	default:
		house(0.35, -0.3, 0.85, 1)
		house(-0.4, -0.05, 0.95, 0)
		house(0.4, 0.2, 0.85, 2)
	}
}
