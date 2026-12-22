package scene

import (
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/figure"
)

// Sprite: Figur aus einem Pixelbild, zweimal kantengeglättet vergrößert, mit
// Umriss und etwas Licht von oben links.
type Sprite struct {
	W, H int
	px   []col
	on   []bool
}

func (s *Sprite) at(x, y int) (col, bool) {
	if x < 0 || y < 0 || x >= s.W || y >= s.H {
		return col{}, false
	}
	return s.px[y*s.W+x], s.on[y*s.W+x]
}

func fromRows(rows [][]string) *Sprite {
	s := &Sprite{W: len(rows[0]), H: len(rows)}
	s.px, s.on = make([]col, s.W*s.H), make([]bool, s.W*s.H)
	for y, r := range rows {
		for x, k := range r {
			if k != "" {
				s.px[y*s.W+x], s.on[y*s.W+x] = hx(k), true
			}
		}
	}
	return s
}

// double: Scale2x, glättet Treppen ohne Unschärfe.
func (s *Sprite) double() *Sprite {
	o := &Sprite{W: s.W * 2, H: s.H * 2, px: make([]col, s.W*s.H*4), on: make([]bool, s.W*s.H*4)}
	type cell struct {
		c  col
		on bool
	}
	g := func(x, y int) cell { c, on := s.at(x, y); return cell{c, on} }
	for y := range s.H {
		for x := range s.W {
			p, a, b, c, d := g(x, y), g(x, y-1), g(x+1, y), g(x-1, y), g(x, y+1)
			e := [4]cell{p, p, p, p}
			if c == a && c != d && a != b {
				e[0] = a
			}
			if a == b && a != c && b != d {
				e[1] = b
			}
			if d == c && d != b && c != a {
				e[2] = c
			}
			if b == d && b != a && d != c {
				e[3] = d
			}
			for i, v := range e {
				k := (y*2+i/2)*o.W + x*2 + i%2
				o.px[k], o.on[k] = v.c, v.on
			}
		}
	}
	return o
}

// finish: Umriss und Rundung.
func (s *Sprite) finish(rim col) *Sprite {
	o := &Sprite{W: s.W + 4, H: s.H + 4}
	o.px, o.on = make([]col, o.W*o.H), make([]bool, o.W*o.H)
	for y := range o.H {
		for x := range o.W {
			k := y*o.W + x
			if c, on := s.at(x-2, y-2); on {
				f := float32(1)
				if _, up := s.at(x-3, y-4); !up {
					f = 1.22 // Kante zum Licht
				} else if _, dn := s.at(x-1, y); !dn {
					f = 0.74
				}
				o.px[k], o.on[k] = c.mul(f), true
				continue
			}
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
				if _, on := s.at(x-2+d[0], y-2+d[1]); on {
					o.px[k], o.on[k] = rim, true
					break
				}
			}
		}
	}
	return o
}

var rimDark = hx("#0d0c14")

// Enemy: Gegner, Wesen oder Ding aus bilder.json.
func Enemy(id string) *Sprite {
	sp, ok := content.Get().Sprite(id)
	if !ok {
		return nil
	}
	rows := make([][]string, len(sp.Px))
	for y, r := range sp.Px {
		rows[y] = make([]string, len(r))
		for x, c := range r {
			rows[y][x] = sp.Pal[string(c)]
		}
	}
	return fromRows(rows).double().double().finish(rimDark)
}

// Hero: Heldenfigur mit Ausrüstung.
func Hero(l content.Look) *Sprite {
	return fromRows(content.Get().Figure(l)).double().double().finish(rimDark)
}

// draw: Figur mit den Füßen auf (cx, foot), Höhe h Bildpunkte; flip spiegelt.
func (c *Canvas) drawPx(s *Sprite, cx, foot, h float64, flip bool, tint col, ta float32) {
	if s == nil {
		return
	}
	f := float64(s.H) / h
	w := float64(s.W) / f
	x0, y0 := cx-w/2, foot-h
	n := max(1, int(f+0.5))
	for y := int(y0); y < int(foot)+1; y++ {
		for x := int(x0); x < int(x0+w)+1; x++ {
			var sum col
			hit, all := 0, 0
			for j := range n {
				for i := range n {
					sx := int((float64(x) + (float64(i)+0.5)/float64(n) - x0) * f)
					sy := int((float64(y) + (float64(j)+0.5)/float64(n) - y0) * f)
					if flip {
						sx = s.W - 1 - sx
					}
					all++
					if k, on := s.at(sx, sy); on {
						sum = sum.add(k)
						hit++
					}
				}
			}
			if hit > 0 {
				c.blend(x, y, sum.mul(1/float32(hit)).mix(tint, ta), float32(hit)/float32(all))
			}
		}
	}
}

// put: räumliche Figur mit den Füßen auf (x, y).
func (c *Canvas) put(p figure.Pic, x, y float64) {
	b := p.Img.Bounds()
	x0, y0 := int(x-p.X), int(y-p.Y)
	for j := range b.Dy() {
		for i := range b.Dx() {
			k := p.Img.PixOffset(i, j)
			q := p.Img.Pix[k : k+4]
			c.blend(x0+i, y0+j, col{float32(q[0]) / 255, float32(q[1]) / 255, float32(q[2]) / 255}, float32(q[3])/255)
		}
	}
}

func (c *Canvas) enemy(id string, x, y, px float64, left bool) {
	if p, ok := figure.Enemy(id, px, left, figure.Pose{}); ok {
		c.put(p, x, y)
		return
	}
	c.drawPx(Enemy(id), x, y, px*0.7, left, col{}, 0)
}
