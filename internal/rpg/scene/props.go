package scene

import (
	"fmt"
	"math"

	"github.com/db9979/sshtermy/internal/rpg/figure"
)

// Dinge in der Landschaft. (x, y) ist der Fußpunkt, s die Größe eines Feldes.

func (c *Canvas) hill(x, y, s float64, k col) {
	r := s * 0.62
	for yy := int(y - r*0.75); yy <= int(y+r*0.2); yy++ {
		for xx := int(x - r); xx <= int(x+r); xx++ {
			d := (float64(xx) - x) / r
			top := y - r*0.62*math.Sqrt(max(0, 1-d*d)) // Kuppe
			if d*d >= 1 || float64(yy) < top {
				continue
			}
			f := (float64(yy) - top) / (r * 0.8) // 0 oben, 1 unten: läuft aus
			n := noise(float64(xx)/s*8, float64(yy)/s*8, 31)
			a := (1 - f) * (1 - d*d*d*d)
			c.blend(xx, yy, k.mul(float32(1.22-0.35*d-0.55*f+0.1*n)), float32(min(a*1.6, 1)))
		}
	}
}

// flame: Feuerzunge mit hellem Kern.
func (c *Canvas) flame(x, y, s float64, seed int) {
	for i := range 5 {
		dx := (hash(seed, i, 8) - 0.5) * s * 0.5
		h := s * (0.35 + 0.4*hash(seed, i, 9)) * (1 - math.Abs(dx)/s)
		w := s * 0.13
		for k, q := range []struct {
			c string
			f float64
		}{{"#e2491c", 1}, {"#ff9a2e", 0.72}, {"#ffe48a", 0.42}} {
			_ = k
			c.poly([]pt{{x + dx - w*q.f, y}, {x + dx - w*q.f*0.8, y - h*q.f*0.45}, {x + dx + w*0.2, y - h*q.f}, {x + dx + w*q.f*0.8, y - h*q.f*0.4}, {x + dx + w*q.f, y}}, hx(q.c), 0.92)
		}
	}
}

// bar: Lebensbalken.
func (c *Canvas) bar(x, y, w, h float64, f float64, k col) {
	box := func(x0, x1, y0, y1 float64) []pt { return []pt{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}} }
	c.poly(box(x-w/2-1.5, x+w/2+1.5, y-1.5, y+h+1.5), rimDark, 0.9)
	c.poly(box(x-w/2, x+w/2, y, y+h), hx("#3a2028"), 1)
	c.polyFn(box(x-w/2, x-w/2+w*f, y, y+h), 1, func(_, py int) col { return k.mul(1.25 - 0.5*float32((float64(py)-y)/h)) })
}

// picCache: gemalte Dinge je Art, Spielart und Größe.
var picCache = map[string]figure.Pic{}

// thing: Ding mit weichem Schatten, Fuß auf (x, y).
func (c *Canvas) thing(id string, x, y, px float64, v int) {
	v = ((v % 6) + 6) % 6
	q := float64(int(px/6+0.5) * 6)
	k := fmt.Sprint(id, v, q)
	p, ok := picCache[k]
	if !ok {
		if p, ok = figure.Thing(id, v, q); !ok {
			return
		}
		picCache[k] = p
	}
	w := float64(p.Img.Bounds().Dx())
	c.shadow(x+px*0.05, y, w*0.52, w*0.20, 0.55)
	c.put(p, x, y)
}
