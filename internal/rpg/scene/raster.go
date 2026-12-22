package scene

import (
	"image"
	"math"

	"github.com/db9979/sshtermy/internal/gfx"
)

// Raster malt ein Bild der Bühne ohne Grafikkarte (Tests, Standbilder). Das
// Fenster führt dieselben Befehle mit der Grafikkarte aus (gui/scene_draw.go).
func Raster(f *gfx.Frame, w, h int) *image.NRGBA {
	r := newLayer(w, h, col{})
	for i := range f.Base {
		r.op(&f.Base[i])
	}
	const q = 4 // Licht reicht grob
	l := newLayer(w/q+1, h/q+1, col{f.Ambient[0], f.Ambient[1], f.Ambient[2]})
	small := func(o gfx.Op) *gfx.Op {
		o.X, o.Y, o.W, o.H = o.X/q, o.Y/q, o.W/q, o.H/q
		return &o
	}
	for _, o := range f.Lights {
		l.op(small(o))
	}
	mask := newLayer(w/q+1, h/q+1, col{1, 1, 1})
	if f.Mask != nil {
		mask.op(small(*f.Mask))
	}
	for y := range h {
		for x := range w {
			a := l.at((float64(x)+0.5)/q, (float64(y)+0.5)/q)
			b := mask.at((float64(x)+0.5)/q, (float64(y)+0.5)/q)
			p := &r.px[y*w+x]
			p.r, p.g, p.b = p.r*a.r*b.r, p.g*a.g*b.g, p.b*a.b*b.b
		}
	}
	for i := range f.Glow {
		r.op(&f.Glow[i])
	}
	return r.image()
}

type layer struct {
	w, h int
	px   []col
}

func newLayer(w, h int, c col) *layer {
	l := &layer{w, h, make([]col, w*h)}
	for i := range l.px {
		l.px[i] = c
	}
	return l
}

func (l *layer) at(x, y float64) col {
	x, y = x-0.5, y-0.5
	ix, iy := int(math.Floor(x)), int(math.Floor(y))
	u, v := float32(x-float64(ix)), float32(y-float64(iy))
	g := func(x, y int) col { return l.px[min(max(y, 0), l.h-1)*l.w+min(max(x, 0), l.w-1)] }
	return g(ix, iy).mix(g(ix+1, iy), u).mix(g(ix, iy+1).mix(g(ix+1, iy+1), u), v)
}

// op: ein Bild mit Drehung, Spiegelung und weicher Abtastung.
func (l *layer) op(o *gfx.Op) {
	b := o.Img.Bounds()
	bw, bh := b.Dx(), b.Dy()
	if o.W <= 0 || o.H <= 0 || bw == 0 || bh == 0 {
		return
	}
	sn, cs := math.Sincos(o.Rot)
	ex, ey := (math.Abs(cs)*o.W+math.Abs(sn)*o.H)/2, (math.Abs(sn)*o.W+math.Abs(cs)*o.H)/2
	px := func(x, y int) (float32, float32, float32, float32) { // vormultipliziert, außen durchsichtig
		if x < 0 || y < 0 || x >= bw || y >= bh {
			return 0, 0, 0, 0
		}
		p := o.Img.Pix[y*o.Img.Stride+x*4:]
		a := float32(p[3]) / 255
		return float32(p[0]) / 255 * a, float32(p[1]) / 255 * a, float32(p[2]) / 255 * a, a
	}
	for y := max(0, int(o.Y-ey)); y < min(l.h, int(o.Y+ey)+2); y++ {
		for x := max(0, int(o.X-ex)); x < min(l.w, int(o.X+ex)+2); x++ {
			dx, dy := float64(x)+0.5-o.X, float64(y)+0.5-o.Y
			u, v := (dx*cs+dy*sn)/o.W+0.5, (-dx*sn+dy*cs)/o.H+0.5
			if u < 0 || v < 0 || u >= 1 || v >= 1 {
				continue
			}
			if o.Flip {
				u = 1 - u
			}
			fx, fy := u*float64(bw)-0.5, v*float64(bh)-0.5
			ix, iy := int(math.Floor(fx)), int(math.Floor(fy))
			s, t := float32(fx-float64(ix)), float32(fy-float64(iy))
			if bw == 1 && bh == 1 {
				ix, iy, s, t = 0, 0, 0, 0
			}
			var r, g, bl, a float32
			for k, w := range [4]float32{(1 - s) * (1 - t), s * (1 - t), (1 - s) * t, s * t} {
				if w == 0 {
					continue
				}
				cr, cg, cb, ca := px(ix+k%2, iy+k/2)
				r, g, bl, a = r+cr*w, g+cg*w, bl+cb*w, a+ca*w
			}
			if a == 0 {
				continue
			}
			r, g, bl, a = r*o.Tint[0]*o.A, g*o.Tint[1]*o.A, bl*o.Tint[2]*o.A, a*o.A
			p := &l.px[y*l.w+x]
			k := 1 - a
			if o.Add {
				k = 1
			}
			p.r, p.g, p.b = p.r*k+r, p.g*k+g, p.b*k+bl
		}
	}
}

func (l *layer) image() *image.NRGBA {
	c := &Canvas{W: l.w, H: l.h, px: l.px}
	return c.NRGBA()
}
