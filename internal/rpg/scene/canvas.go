// Package scene malt Deimelis als echte Grafik: Karte, Gruft und Kampf mit
// gezeichnetem Gelände, Figuren, Licht und Schatten. Ergebnis ist ein
// gewöhnliches Bild; das eigene Fenster zeigt es anstelle der Zeichenkarte.
// Alles wird gerechnet, es gibt keine Bilddateien.
package scene

import (
	"image"
	"math"
)

// col: Farbe mit Kommazahlen 0 … 1.
type col struct{ r, g, b float32 }

func hx(s string) col {
	v := func(i int) float32 {
		n := func(c byte) int {
			switch {
			case c >= 'a':
				return int(c-'a') + 10
			case c >= 'A':
				return int(c-'A') + 10
			}
			return int(c - '0')
		}
		return float32(n(s[i])<<4|n(s[i+1])) / 255
	}
	return col{v(1), v(3), v(5)}
}

func (a col) mix(b col, t float32) col {
	return col{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}
func (a col) mul(f float32) col { return col{a.r * f, a.g * f, a.b * f} }
func (a col) times(b col) col   { return col{a.r * b.r, a.g * b.g, a.b * b.b} }
func (a col) add(b col) col     { return col{a.r + b.r, a.g + b.g, a.b + b.b} }

func (a col) grey(t float32) col {
	l := a.r*0.3 + a.g*0.59 + a.b*0.11
	return a.mix(col{l, l, l}, t)
}

// Canvas: Bildfläche.
type Canvas struct {
	W, H int
	px   []col
}

// NewCanvas: leere Fläche.
func NewCanvas(w, h int) *Canvas { return &Canvas{W: w, H: h, px: make([]col, w*h)} }

func (c *Canvas) blend(x, y int, k col, a float32) {
	if a <= 0 || x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	p := &c.px[y*c.W+x]
	*p = p.mix(k, min(a, 1))
}

func (c *Canvas) glow(x, y int, k col, a float32) {
	if a <= 0 || x < 0 || y < 0 || x >= c.W || y >= c.H {
		return
	}
	p := &c.px[y*c.W+x]
	*p = p.add(k.mul(a))
}

// Image: fertiges Bild.
func (c *Canvas) Image() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, c.W, c.H))
	b := func(f float32) uint8 { return uint8(min(max(f, 0), 1)*255 + 0.5) }
	for i, p := range c.px {
		img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = b(p.r), b(p.g), b(p.b), 255
	}
	return img
}

// ellipse mit weichem Rand; shade hellt oben links auf und dunkelt unten
// rechts ab (Licht von links oben).
func (c *Canvas) ellipse(cx, cy, rx, ry float64, k col, a, shade float32) {
	for y := int(cy - ry - 1); y <= int(cy+ry+1); y++ {
		for x := int(cx - rx - 1); x <= int(cx+rx+1); x++ {
			dx, dy := (float64(x)+0.5-cx)/rx, (float64(y)+0.5-cy)/ry
			d := math.Sqrt(dx*dx + dy*dy)
			cov := float32(min(max((1-d)*min(rx, ry)+0.5, 0), 1))
			if cov > 0 {
				c.blend(x, y, k.mul(1-shade*float32(dx*0.5+dy*0.7)), cov*a)
			}
		}
	}
}

// shadow: weicher Schatten am Boden.
func (c *Canvas) shadow(cx, cy, rx, ry float64, a float32) {
	for y := int(cy - ry); y <= int(cy+ry); y++ {
		for x := int(cx - rx); x <= int(cx+rx); x++ {
			dx, dy := (float64(x)+0.5-cx)/rx, (float64(y)+0.5-cy)/ry
			if d := dx*dx + dy*dy; d < 1 {
				c.blend(x, y, col{0.02, 0.02, 0.05}, a*float32(1-d))
			}
		}
	}
}

// halo: additiver Lichtschein.
func (c *Canvas) halo(cx, cy, r float64, k col, a float32) {
	for y := int(cy - r); y <= int(cy+r); y++ {
		for x := int(cx - r); x <= int(cx+r); x++ {
			dx, dy := (float64(x)+0.5-cx)/r, (float64(y)+0.5-cy)/r
			if d := dx*dx + dy*dy; d < 1 {
				f := float32(1 - d)
				c.glow(x, y, k, a*f*f)
			}
		}
	}
}

type pt struct{ x, y float64 }

// poly: gefülltes Vieleck, vierfach geglättet je Zeile.
func (c *Canvas) poly(ps []pt, k col, a float32) { c.polyFn(ps, a, func(x, y int) col { return k }) }

func (c *Canvas) polyFn(ps []pt, a float32, k func(x, y int) col) {
	x0, y0, x1, y1 := ps[0].x, ps[0].y, ps[0].x, ps[0].y
	for _, p := range ps {
		x0, y0, x1, y1 = min(x0, p.x), min(y0, p.y), max(x1, p.x), max(y1, p.y)
	}
	const sub = 4
	for y := int(math.Floor(y0)); y <= int(y1); y++ {
		if y < 0 || y >= c.H {
			continue
		}
		cov := make([]float32, max(0, int(x1)-int(math.Floor(x0))+2))
		base := int(math.Floor(x0))
		for s := range sub {
			fy := float64(y) + (float64(s)+0.5)/sub
			var xs []float64
			for i, p := range ps {
				q := ps[(i+1)%len(ps)]
				if (p.y <= fy) != (q.y <= fy) {
					xs = append(xs, p.x+(fy-p.y)/(q.y-p.y)*(q.x-p.x))
				}
			}
			for i := range xs {
				for j := i + 1; j < len(xs); j++ {
					if xs[j] < xs[i] {
						xs[i], xs[j] = xs[j], xs[i]
					}
				}
			}
			for i := 0; i+1 < len(xs); i += 2 {
				for x := int(math.Floor(xs[i])); x <= int(xs[i+1]); x++ {
					l, r := max(xs[i], float64(x)), min(xs[i+1], float64(x+1))
					if r > l && x-base >= 0 && x-base < len(cov) {
						cov[x-base] += float32(r-l) / sub
					}
				}
			}
		}
		for i, v := range cov {
			if v > 0 {
				c.blend(base+i, y, k(base+i, y), v*a)
			}
		}
	}
}

// line: Strich der Breite w.
func (c *Canvas) line(a, b pt, w float64, k col, al float32) {
	dx, dy := b.x-a.x, b.y-a.y
	l := math.Hypot(dx, dy)
	if l == 0 {
		return
	}
	nx, ny := -dy/l*w/2, dx/l*w/2
	c.poly([]pt{{a.x + nx, a.y + ny}, {b.x + nx, b.y + ny}, {b.x - nx, b.y - ny}, {a.x - nx, a.y - ny}}, k, al)
}

// hash: feste Streuung 0 … 1 je Feld und Nummer.
func hash(x, y, n int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(n)*2246822519
	h = (h ^ h>>13) * 1274126177
	h ^= h >> 16
	return float64(h&0xffffff) / 0x1000000
}

// noise: weiches Rauschen −1 … 1.
func noise(x, y float64, n int) float64 {
	fx, fy := math.Floor(x), math.Floor(y)
	u, v := x-fx, y-fy
	u, v = u*u*(3-2*u), v*v*(3-2*v)
	ix, iy := int(fx), int(fy)
	a := hash(ix, iy, n)*(1-u) + hash(ix+1, iy, n)*u
	b := hash(ix, iy+1, n)*(1-u) + hash(ix+1, iy+1, n)*u
	return (a*(1-v)+b*v)*2 - 1
}

// Light: Lichtquelle in Bildpunkten.
type Light struct {
	X, Y, R float64
	C       col
	A       float32
}

// lit legt Licht und Dunkelheit über das Bild: Grundhelligkeit ambient, jede
// Lichtquelle hellt weich auf.
func (c *Canvas) lit(ambient col, ls []Light) {
	const q = 4
	gw, gh := c.W/q+2, c.H/q+2
	m := make([]col, gw*gh)
	for i := range m {
		m[i] = ambient
	}
	for _, l := range ls {
		for y := max(0, int((l.Y-l.R)/q)); y < min(gh, int((l.Y+l.R)/q)+1); y++ {
			for x := max(0, int((l.X-l.R)/q)); x < min(gw, int((l.X+l.R)/q)+1); x++ {
				dx, dy := (float64(x*q)-l.X)/l.R, (float64(y*q)-l.Y)/l.R
				if d := math.Sqrt(dx*dx + dy*dy); d < 1 {
					f := float32((1 - d) * (1 - d) * (1 + 2*d))
					m[y*gw+x] = m[y*gw+x].add(l.C.mul(f * l.A))
				}
			}
		}
	}
	for y := range c.H {
		for x := range c.W {
			i, j := x/q, y/q
			u, v := float32(x%q)/q, float32(y%q)/q
			a := m[j*gw+i].mix(m[j*gw+i+1], u)
			b := m[(j+1)*gw+i].mix(m[(j+1)*gw+i+1], u)
			p := &c.px[y*c.W+x]
			*p = p.times(a.mix(b, v))
		}
	}
}

// vignette: Ränder etwas dunkler.
func (c *Canvas) vignette(a float32) {
	for y := range c.H {
		for x := range c.W {
			dx, dy := float32(x)/float32(c.W)*2-1, float32(y)/float32(c.H)*2-1
			p := &c.px[y*c.W+x]
			*p = p.mul(1 - a*(dx*dx+dy*dy)/2)
		}
	}
}
