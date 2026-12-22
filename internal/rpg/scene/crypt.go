package scene

import (
	"image"
	"math"

	"github.com/db9979/sshtermy/internal/rpg/figure"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// slab: Steinplatten des Gruftbodens.
func (c *Canvas) slab(px, py, T, x, y int) {
	s := float64(T)
	for j := range T {
		for i := range T {
			u, v := float64(i)/s, float64(j)/s
			half := (y + x) % 2
			a, b := u, v
			if half == 0 {
				a = math.Mod(u*2, 1)
			} else {
				b = math.Mod(v*2, 1)
			}
			id := x*4 + int(u*2)*(1-half) + (y*4+int(v*2)*half)*977
			k := hx("#6c6678").mix(hx("#7c7064"), float32(hash(id, 3, 60)))
			f := 0.82 + 0.25*hash(id, 1, 61) + 0.10*noise(float64(px+i)/s*7, float64(py+j)/s*7, 62) + 0.05*noise(float64(px+i)/s*20, float64(py+j)/s*20, 63)
			e := min(a, b, 1-a, 1-b)
			if e < 0.045 {
				f *= 0.45
			} else if min(a, b) < 0.10 {
				f *= 1.18
			}
			c.blend(px+i, py+j, k.mul(float32(f)), 1)
		}
	}
}

func (c *Canvas) wall(px, py, T int, face bool, seed int) {
	s := float64(T)
	for j := range T {
		for i := range T {
			f, k := 0.34+0.05*noise(float64(px+i)/s*5, float64(py+j)/s*5, 64), hx("#6a6278")
			if face && j > T*30/100 { // sichtbare Mauer
				v := float64(j-T*30/100) / (s * 0.70)
				row := int(v * 3)
				u := math.Mod((float64(px+i)/s+float64(row%2)*0.25)*2, 1)
				vv := math.Mod(v*3, 1)
				f = 0.95 - 0.25*v + 0.16*(hash(int((float64(px+i)/s+float64(row%2)*0.25)*2), row+seed, 65)-0.5) + 0.08*noise(float64(px+i)/s*12, float64(py+j)/s*12, 66)
				if u < 0.05 || vv < 0.10 {
					f *= 0.5
				} else if vv < 0.25 {
					f *= 1.15
				}
				k = hx("#8a7f94")
			} else if face && j > T*24/100 {
				f = 0.95
			}
			c.blend(px+i, py+j, k.mul(float32(f)), 1)
		}
	}
}

// Crypt: Ausschnitt der Gruft um den Helden.
func Crypt(g *game.Game, cols, rows, T int) *image.RGBA {
	c := NewCanvas(cols*T, rows*T)
	cr := g.S.Crypt
	x0, y0 := cr.Pos.X-cols/2, cr.Pos.Y-rows/2
	s := float64(T)
	var ls []Light
	seen := func(x, y int) bool { return g.CryptSeen(x, y) }
	for y := range rows {
		for x := range cols {
			wx, wy := x0+x, y0+y
			if !seen(wx, wy) {
				continue
			}
			if g.CryptAt(wx, wy) == game.CWall {
				c.wall(x*T, y*T, T, g.CryptAt(wx, wy+1) != game.CWall, wy)
				continue
			}
			c.slab(x*T, y*T, T, wx, wy)
			if g.CryptAt(wx, wy-1) == game.CWall { // Schatten unter der Mauer
				for j := range T / 3 {
					for i := range T {
						c.blend(x*T+i, y*T+j, col{}, 0.55*(1-float32(j)/float32(T/3)))
					}
				}
			}
		}
	}
	for y := range rows {
		for x := range cols {
			wx, wy := x0+x, y0+y
			if !seen(wx, wy) {
				continue
			}
			fx, fy := (float64(x)+0.5)*s, (float64(y)+0.85)*s
			switch g.CryptAt(wx, wy) {
			case game.CWall:
				if g.CryptAt(wx, wy+1) == game.CFloor && hash(wx, wy, 75) > 0.80 {
					c.thing("fackel", fx, fy-s*0.05, s, 0)
					ls = append(ls, Light{fx, fy, s * 3.6, warm, 0.95})
				}
			case game.CUp:
				c.thing("treppe_hinauf", fx, fy, s, 0)
				ls = append(ls, Light{fx, fy, s * 2, hx("#a8c0ff"), 0.5})
			case game.CDown:
				c.thing("treppe_hinab", fx, fy, s, 0)
			case game.CChest:
				c.thing("truhe", fx, fy, s*1.2, 0)
			case game.CAltar:
				c.thing("altar", fx, fy, s*1.2, 0)
				ls = append(ls, Light{fx, fy - s*0.5, s * 2.5, hx("#ff7a50"), 0.8})
			case game.CBones:
				c.thing("knochen", fx, fy, s, wx*13+wy)
			case game.CShrine:
				c.thing("schrein", fx, fy, s, 0)
				ls = append(ls, Light{fx, fy - s*0.5, s * 2.5, hx("#70d0ff"), 0.9})
			case game.CForge:
				c.thing("schmiede", fx, fy, s, 0)
				ls = append(ls, Light{fx, fy, s * 3, hx("#ff8040"), 1})
			}
		}
	}
	for _, m := range cr.Mobs {
		if !g.CryptVisible(m.X, m.Y) {
			continue
		}
		fx, fy, h := (float64(m.X-x0)+0.5)*s, (float64(m.Y-y0)+0.92)*s, s*1.45
		c.shadow(fx, fy, s*0.42, s*0.15, 0.7)
		c.enemy(m.Enemy, fx, fy, h, m.X > cr.Pos.X)
	}
	fx, fy := (float64(cols/2)+0.5)*s, (float64(rows/2)+0.92)*s
	c.shadow(fx, fy, s*0.42, s*0.15, 0.7)
	c.put(figure.Hero(heroLook(&g.S.Hero), s*1.5, false, figure.Pose{}), fx, fy)
	ls = append(ls, Light{fx, fy - s*0.5, s * float64(g.CryptLight()) * 1.05, warm.mix(col{1, 1, 1}, 0.25), 1.15})
	c.lit(hx("#1c1c30"), ls)
	c.vignette(0.3)
	return c.Image()
}
