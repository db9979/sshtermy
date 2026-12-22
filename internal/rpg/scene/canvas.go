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

// NRGBA: fertiges, deckendes Bild.
func (c *Canvas) NRGBA() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, c.W, c.H))
	b := func(f float32) uint8 { return uint8(min(max(f, 0), 1)*255 + 0.5) }
	for i, p := range c.px {
		img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = b(p.r), b(p.g), b(p.b), 255
	}
	return img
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
