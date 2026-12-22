package scene

import (
	"image"
	"math"
	"sync"
)

// Stempel: kleine weiße Grundbilder, die beim Zeichnen gefärbt, gedreht und
// gestreckt werden. Licht, Funken und Zauber bestehen daraus.
type stampSet struct {
	soft, disc, ring, halo      *image.NRGBA
	white, streak, shard, leaf  *image.NRGBA
	thorn, rune, arrow, knife   *image.NRGBA
	smoke, star, bubble, drop   *image.NRGBA
	lamp, target, track, vortex *image.NRGBA
	flame                       [flameN]*image.NRGBA
}

const flameN = 14

var stamps = sync.OnceValue(func() *stampSet {
	s := &stampSet{}
	hyp := math.Hypot
	cl := func(x float64) float64 { return min(max(x, 0), 1) }
	s.white = stamp(1, 1, func(u, v float64) (float64, float64) { return 1, 1 })
	s.soft = stamp(64, 64, func(u, v float64) (float64, float64) { d := cl(1 - hyp(u, v)); return 1, d * d * (3 - 2*d) })
	s.halo = stamp(96, 96, func(u, v float64) (float64, float64) { d := cl(1 - hyp(u, v)*hyp(u, v)); return 1, d * d })
	s.lamp = stamp(96, 96, func(u, v float64) (float64, float64) {
		d := min(hyp(u, v), 1)
		return 1, (1 - d) * (1 - d) * (1 + 2*d)
	})
	s.disc = stamp(48, 48, func(u, v float64) (float64, float64) { return 1, cl((1 - hyp(u, v)) * 24) })
	s.ring = stamp(128, 128, func(u, v float64) (float64, float64) {
		d := hyp(u, v)
		return 1, cl(1-math.Abs(d-0.90)*16) + 0.30*cl(1-math.Abs(d-0.84)*7)
	})
	s.bubble = stamp(96, 96, func(u, v float64) (float64, float64) {
		d := hyp(u, v)
		if d > 1 {
			return 0, 0
		}
		return 1, cl(0.10+0.75*math.Pow(d, 5)+0.5*cl(1-hyp(u+0.38, v+0.42)*5)) * cl((1-d)*20)
	})
	s.streak = stamp(96, 12, func(u, v float64) (float64, float64) {
		w := 1 - math.Abs(u)
		return 1, cl(w*1.6) * cl(1-math.Abs(v)/max(0.05, math.Sqrt(w)))
	})
	s.shard = stamp(96, 32, func(u, v float64) (float64, float64) {
		e := 1 - math.Abs(v)
		w := (1 - u) / 1.5 // Spitze rechts
		if u < -0.5 {
			w = (u + 1) * 2
		}
		if math.Abs(v) > w {
			return 0, 0
		}
		k := 0.62
		if v < 0 {
			k = 1
		}
		if math.Abs(v) < 0.08 {
			k = 1.2
		}
		return k * (0.8 + 0.2*e), cl((w - math.Abs(v)) * 14)
	})
	s.leaf = stamp(48, 24, func(u, v float64) (float64, float64) {
		w := 0.9 * (1 - u*u)
		k := 0.85
		if math.Abs(v) < 0.10 {
			k = 0.5
		} else if v < 0 {
			k = 1.1
		}
		return k, cl((w - math.Abs(v)) * 10)
	})
	s.thorn = stamp(40, 96, func(u, v float64) (float64, float64) { // Ranke von unten
		t := (1 - v) / 2 // 0 unten, 1 Spitze
		x := 0.35 * math.Sin(t*6)
		w := 0.30 * (1 - t)
		a := cl((w - math.Abs(u-x)) * 12)
		for i := range 5 {
			q := 0.15 + 0.17*float64(i)
			sg := 1.0
			if i%2 == 1 {
				sg = -1
			}
			dx := (u - 0.35*math.Sin(q*6)) * sg
			if dx > 0 && dx < 0.55 && math.Abs(t-q-dx*0.10) < 0.05*(1-dx/0.55) {
				a = 1
			}
		}
		return 0.7 + 0.5*cl(0.5-(u-x)*3), a
	})
	s.drop = stamp(24, 40, func(u, v float64) (float64, float64) {
		w := 0.95 * math.Sqrt(max(0, 1-v*v))
		if v < 0 {
			w = 0.95 * (1 + v)
		}
		return 0.8 + 0.4*cl(-u), cl((w - math.Abs(u)) * 8)
	})
	s.star = stamp(64, 64, func(u, v float64) (float64, float64) {
		a := math.Max(cl(1-math.Abs(u)*14-math.Abs(v)), cl(1-math.Abs(v)*14-math.Abs(u)))
		d := cl(1 - hyp(u, v)*2.6)
		return 1, cl(a + d*d)
	})
	s.smoke = stamp(64, 64, func(u, v float64) (float64, float64) {
		d := cl(1 - hyp(u, v))
		n := 0.55 + 0.45*noise(u*2.6+9, v*2.6+9, 85) + 0.25*noise(u*6+9, v*6+9, 86)
		return 0.8 + 0.3*n, cl(d * 1.6 * n)
	})
	s.vortex = stamp(96, 96, func(u, v float64) (float64, float64) {
		d := hyp(u, v)
		a := math.Atan2(v, u)
		w := 0.5 + 0.5*math.Sin(a*3+d*9)
		return 1, cl(w*w*cl((1-d)*2)) * cl(d*3)
	})
	s.rune = stamp(192, 192, func(u, v float64) (float64, float64) {
		d, a := hyp(u, v), math.Atan2(v, u)+math.Pi
		on := func(x, w float64) float64 { return cl(1 - math.Abs(d-x)/w) }
		r := max(on(0.95, 0.025), on(0.74, 0.02), 0.8*on(0.36, 0.02))
		if d > 0.78 && d < 0.91 { // Zeichen im Band
			q := a / (2 * math.Pi) * 16
			i, f := int(q), q-math.Floor(q)
			y := (d - 0.78) / 0.13
			h := func(n int) float64 { return hash(i, n, 87) }
			line := func(x0, y0, x1, y1 float64) float64 {
				dx, dy := x1-x0, y1-y0
				t := cl(((f-x0)*dx + (y-y0)*dy) / max(dx*dx+dy*dy, 1e-6))
				return cl(1 - hyp(f-x0-dx*t, (y-y0-dy*t))*9)
			}
			r = max(r, line(0.3, 0.05, 0.3, 0.95), line(0.3, h(1), 0.7, h(2)), line(0.3, h(3), 0.7, h(4)))
		}
		for i := range 3 { // Dreieck im Kreis
			b, e := float64(i)*2*math.Pi/3, float64(i+1)*2*math.Pi/3
			x0, y0, x1, y1 := 0.74*math.Sin(b), -0.74*math.Cos(b), 0.74*math.Sin(e), -0.74*math.Cos(e)
			dx, dy := x1-x0, y1-y0
			t := cl(((u-x0)*dx + (v-y0)*dy) / (dx*dx + dy*dy))
			r = max(r, 0.8*cl(1-hyp(u-x0-dx*t, v-y0-dy*t)/0.02))
		}
		return 1, r
	})
	s.arrow = stamp(96, 24, func(u, v float64) (float64, float64) {
		switch {
		case u > 0.72: // Spitze
			return 0.9, cl((0.62*(1-u)/0.28 - math.Abs(v)) * 8)
		case u < -0.70: // Federn
			return 0.95, cl((0.60-math.Abs(v)-0.6*math.Abs(u+0.85))*8) * 0.95
		}
		return 0.45, cl((0.11 - math.Abs(v)) * 16)
	})
	s.knife = stamp(72, 24, func(u, v float64) (float64, float64) {
		if u > -0.35 {
			k := 1.0
			if v > 0 {
				k = 0.65
			}
			return k, cl((0.36*math.Sqrt(cl((1-u)/1.2)) - math.Abs(v)) * 10)
		}
		if u > -0.45 {
			return 0.55, cl((0.75 - math.Abs(v)) * 8)
		}
		return 0.35, cl((0.24 - math.Abs(v)) * 10)
	})
	s.target = stamp(128, 128, func(u, v float64) (float64, float64) {
		d, a := hyp(u, v), math.Atan2(v, u)
		gap := cl((math.Abs(math.Sin(a*2)) - 0.30) * 12)
		return 1, cl(1-math.Abs(d-0.88)*14) * gap
	})
	s.track = stamp(48, 48, func(u, v float64) (float64, float64) {
		a := 0.0
		for i := range 4 { // Pfotenabdrücke
			x, y := -0.35+0.7*float64(i%2), 0.65-0.45*float64(i)
			a = max(a, cl((0.20-hyp(u-x, (v-y)*1.3))*10))
		}
		return 1, a
	})
	for i := range s.flame {
		s.flame[i] = flameFrame(float64(i) / flameN)
	}
	return s
})

// stamp: Bild w × h aus fn(u, v) → Helligkeit und Deckkraft, u und v laufen
// von −1 bis 1.
func stamp(w, h int, fn func(u, v float64) (float64, float64)) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	b := func(f float64) uint8 { return uint8(min(max(f, 0), 1)*255 + 0.5) }
	const n = 2
	for y := range h {
		for x := range w {
			var k, a float64
			for q := range n * n {
				u := (float64(x)+(float64(q%n)+0.5)/n)/float64(w)*2 - 1
				v := (float64(y)+(float64(q/n)+0.5)/n)/float64(h)*2 - 1
				ks, as := fn(u, v)
				k, a = k+ks*as, a+as
			}
			if a > 0 {
				k /= a
			}
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = b(k), b(k), b(k), b(a/(n*n))
		}
	}
	return img
}

// loopNoise: Rauschen, das sich in y nach p Schritten wiederholt.
func loopNoise(x, y float64, p, n int) float64 {
	fx, fy := math.Floor(x), math.Floor(y)
	u, v := x-fx, y-fy
	u, v = u*u*(3-2*u), v*v*(3-2*v)
	ix, iy := int(fx), ((int(fy)%p)+p)%p
	jy := (iy + 1) % p
	a := hash(ix, iy, n)*(1-u) + hash(ix+1, iy, n)*u
	b := hash(ix, jy, n)*(1-u) + hash(ix+1, jy, n)*u
	return (a*(1-v)+b*v)*2 - 1
}

// flameFrame: Bild t (0 … 1) einer endlos lodernden Flamme.
func flameFrame(t float64) *image.NRGBA {
	const w, h = 56, 80
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			u, v := (float64(x)+0.5)/w*2-1, 1-(float64(y)+0.5)/h // v: 0 unten
			n := loopNoise(u*2.0+5, -v*3+t*6+60, 6, 88) + 0.5*loopNoise(u*4.5+5, -v*6+t*12+120, 12, 89)
			x0 := u + 0.28*v*n
			body := (1 - v*1.05) * (0.55 + 0.35*math.Min(v*5, 1)) // schmal werdend
			d := body - math.Abs(x0)*0.95 + 0.20*n*v
			d -= 0.55 * math.Pow(max(0, 1-v*7), 2) * (0.35 + x0*x0*2) // unten rund statt gerade
			f := min(max(d*2.6, 0), 1)
			if f <= 0 {
				continue
			}
			c := hx("#b02808").mix(hx("#ff7a18"), float32(min(f*2, 1))).mix(hx("#ffd870"), float32(min(max(f*2-0.9, 0), 1)))
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2] = uint8(min(c.r, 1)*255), uint8(min(c.g, 1)*255), uint8(min(c.b, 1)*255)
			img.Pix[i+3] = uint8(min(f*1.9, 1) * min(v*14, 1) * 240)
		}
	}
	return img
}
