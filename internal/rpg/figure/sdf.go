// Package figure modelliert die Figuren von Deimelis räumlich: Körper aus
// Kapseln, Ellipsoiden und Kegeln, die weich ineinander übergehen, dazu
// Stoff, Leder, Metall, Fell und Knochen. Gerechnet wird ein kleines Bild je
// Figur und Haltung, mit Licht von oben links, Schatten und Glanz. Es gibt
// keine Bilddateien; das eigene Fenster zeigt diese Bilder auf der Karte.
package figure

import (
	"image"
	"math"
	"runtime"
	"sync"
)

// V: Punkt im Raum. x nach rechts, y nach oben, z zum Betrachter.
type V struct{ X, Y, Z float64 }

func (a V) add(b V) V             { return V{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a V) sub(b V) V             { return V{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a V) mul(f float64) V       { return V{a.X * f, a.Y * f, a.Z * f} }
func (a V) dot(b V) float64       { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a V) len() float64          { return math.Sqrt(a.dot(a)) }
func (a V) lerp(b V, t float64) V { return a.add(b.sub(a).mul(t)) }
func (a V) cross(b V) V {
	return V{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}
func (a V) unit() V {
	if l := a.len(); l > 1e-9 {
		return a.mul(1 / l)
	}
	return V{0, 1, 0}
}
func (a V) rotY(r float64) V {
	s, c := math.Sincos(r)
	return V{a.X*c + a.Z*s, a.Y, -a.X*s + a.Z*c}
}
func (a V) rotX(r float64) V {
	s, c := math.Sincos(r)
	return V{a.X, a.Y*c - a.Z*s, a.Y*s + a.Z*c}
}

// rgb: Farbe 0 … 1.
type rgb struct{ r, g, b float64 }

func hx(s string) rgb {
	n := func(c byte) float64 {
		if c >= 'a' {
			return float64(c-'a') + 10
		}
		return float64(c - '0')
	}
	f := func(i int) float64 { v := (n(s[i])*16 + n(s[i+1])) / 255; return v * v } // etwa linear
	return rgb{f(1), f(3), f(5)}
}
func (a rgb) mix(b rgb, t float64) rgb {
	return rgb{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}
func (a rgb) mul(f float64) rgb { return rgb{a.r * f, a.g * f, a.b * f} }
func (a rgb) add(b rgb) rgb     { return rgb{a.r + b.r, a.g + b.g, a.b + b.b} }

// Oberflächen.
const (
	skin = iota
	cloth
	leather
	metal
	bone
	fur
	stone
	glow // leuchtet selbst
	wood
	scale
	ice
	foliage
	cliff
	snowcap
	warty // grobe Haut von Trollen, Ghulen, Riesen
	wraps // Leinenbinden
	mail  // Kettengeflecht
	gemst // geschliffener Stein, Glas: glatt, funkelt
	edge  // blanke Klinge: dünn, liegt nie im eigenen Schatten
)

// mat: Farbe und Art der Oberfläche.
type mat struct {
	c rgb
	k int
}

// m: Farbe wie angegeben, nur leicht gedämpft: satte, warme Malfarben, wie auf
// einem gemalten Heldenbild (Dominiks Vorlage vom 22.12.).
func m(c string, kind int) mat {
	k := hx(c)
	l := k.r*0.3 + k.g*0.59 + k.b*0.11
	sat, dim := 0.92, 0.66
	switch kind {
	case skin:
		sat, dim = 0.92, 0.72
	case warty:
		sat, dim = 0.70, 0.60
	case metal, mail:
		sat, dim = 0.90, 0.62
	case fur, bone, wood, leather:
		sat, dim = 0.88, 0.62
	case stone, cliff, snowcap:
		sat, dim = 0.70, 0.66
	case foliage:
		sat, dim = 0.84, 0.74
	}
	k = rgb{l, l, l}.mix(k, sat).mul(dim)
	return mat{rgb{k.r * 1.04, k.g, k.b * 0.94}, kind}
}

// rough: feine Unebenheit der Oberfläche (Fellbüschel, Falten, Kerben).
func rough(k int, q V) float64 {
	switch k {
	case fur:
		return 0.011*noise3(V{q.X * 42, q.Y * 17, q.Z * 42}) + 0.006*noise3(V{q.X * 95, q.Y * 38, q.Z * 95})
	case cloth:
		return 0.009*noise3(V{q.X * 15, q.Y * 5, q.Z * 15}) + 0.004*noise3(V{q.X * 38, q.Y * 13, q.Z * 38})
	case leather:
		return 0.004 * noise3(q.mul(24))
	case skin:
		return 0.005 * noise3(q.mul(15))
	case warty:
		w := max(noise3(q.mul(30)), 0)
		return 0.010*noise3(q.mul(11)) + 0.004*noise3(V{q.X * 14, q.Y * 46, q.Z * 14}) - 0.012*w*w
	case wraps:
		return 0.009 * math.Sin(q.Y*78+3.2*noise3(q.mul(6))+9*q.X)
	case mail:
		return 0.005 * math.Sin(q.X*150) * math.Sin(q.Y*150)
	case scale:
		return 0.004 * math.Sin(q.X*70+math.Sin(q.Y*35)) * math.Sin(q.Y*70)
	case foliage:
		return 0.036*noise3(q.mul(15)) + 0.022*noise3(q.mul(38))
	case stone:
		return 0.013*noise3(q.mul(9)) + 0.007*noise3(q.mul(27))
	case cliff, snowcap:
		return 0.075*(0.5-math.Abs(noise3(V{q.X * 4, q.Y * 2.2, q.Z * 4}))) + 0.022*(0.5-math.Abs(noise3(V{q.X * 11, q.Y * 6, q.Z * 11}))) + 0.005*noise3(q.mul(31))
	case bone:
		return 0.0025 * noise3(q.mul(40))
	case wood:
		return 0.004 * noise3(V{q.X * 46, q.Y * 8, q.Z * 46})
	}
	return 0
}

// Formen.
const (
	shCone = iota // runder Kegel von A nach B, Radien R1, R2
	shBall        // Ellipsoid um A, Halbachsen S, Achse nach B gedreht
	shBox         // Quader um A, Halbachsen S, Kanten R1 rund
	shRing        // Ring um A in der Ebene quer zu B−A, Radius R1, Dicke R2
	shCut         // Stumpf von A nach B mit geraden Enden, bei nf > 0 mit so vielen Kanten
)

// part: ein Körperteil.
type part struct {
	shape  int
	a, b   V
	r1, r2 float64
	s      V
	flat   float64 // Kegel: Tiefe gestaucht (1 = rund)
	front  V       // Kegel, Quader: wohin die gestauchte Seite zeigt
	folds  float64 // Faltenwurf (Tiefe), Zahl der Falten in nf
	nf     float64
	open   float64 // Kegel innen hohl: Wandstärke (Kapuze, Umhang)
	m      mat
	g      int     // Gruppe: weicher Übergang innerhalb
	k      float64 // Weite des Übergangs
	// gerechnet
	ex, ey, ez V
	h          float64
	bc         V
	br         float64
}

func (p *part) prep() {
	ax := p.b.sub(p.a)
	p.h = ax.len()
	p.ey = ax.unit()
	f := p.front
	if f == (V{}) {
		f = V{0, 0, 1}
	}
	p.ex = p.ey.cross(f)
	if p.ex.len() < 1e-6 {
		p.ex = p.ey.cross(V{1, 0.01, 0})
	}
	p.ex = p.ex.unit()
	p.ez = p.ex.cross(p.ey).unit()
	switch p.shape {
	case shCone:
		p.bc = p.a.lerp(p.b, 0.5)
		p.br = p.h/2 + max(p.r1, p.r2) + p.folds
	case shBall:
		p.bc, p.br = p.a, max(p.s.X, p.s.Y, p.s.Z)
	case shBox:
		p.bc, p.br = p.a, p.s.len()+p.r1
	case shRing:
		p.bc, p.br = p.a, p.r1+p.r2
	case shCut:
		p.bc, p.br = p.a.lerp(p.b, 0.5), math.Hypot(p.h/2, max(p.r1, p.r2))
	}
}

func (p *part) dist(q V) float64 {
	d := q.sub(p.a)
	l := V{d.dot(p.ex), d.dot(p.ey), d.dot(p.ez)}
	switch p.shape {
	case shCone:
		fl := 1.0
		if p.flat > 0 && p.flat != 1 {
			fl = p.flat
			l.Z /= fl
		}
		r1, r2 := p.r1, p.r2
		if p.folds > 0 {
			t := min(max(1-l.Y/max(p.h, 1e-6), 0), 1) // unten (A) am stärksten
			an := math.Atan2(l.X, l.Z)
			f := p.folds * t * (math.Sin(an*p.nf) + 0.5*math.Sin(an*p.nf*1.7+2))
			r1, r2 = r1+f, r2+f
		}
		q2 := math.Sqrt(l.X*l.X + l.Z*l.Z)
		var v float64
		if p.h < 1e-6 {
			v = math.Hypot(q2, l.Y) - r1
		} else {
			b := (r1 - r2) / p.h
			if b >= 1 || b <= -1 {
				v = min(math.Hypot(q2, l.Y)-r1, math.Hypot(q2, l.Y-p.h)-r2)
			} else {
				a := math.Sqrt(1 - b*b)
				k := l.Y*a - q2*b
				switch {
				case k < 0:
					v = math.Hypot(q2, l.Y) - r1
				case k > a*p.h:
					v = math.Hypot(q2, l.Y-p.h) - r2
				default:
					v = q2*a + l.Y*b - r1
				}
			}
		}
		if p.folds > 0 {
			v = max(v, -l.Y) // Saum gerade abgeschnitten
		}
		if p.open > 0 {
			v = math.Abs(v) - p.open
			v = max(v, -l.Y) // unten offen
		}
		return v * min(1, fl)
	case shBall:
		s := p.s
		k0 := V{l.X / s.X, l.Y / s.Y, l.Z / s.Z}.len()
		k1 := V{l.X / (s.X * s.X), l.Y / (s.Y * s.Y), l.Z / (s.Z * s.Z)}.len()
		if k1 < 1e-9 {
			return -min(s.X, s.Y, s.Z)
		}
		return k0 * (k0 - 1) / k1
	case shBox:
		e := V{math.Abs(l.X) - p.s.X, math.Abs(l.Y) - p.s.Y, math.Abs(l.Z) - p.s.Z}
		o := V{max(e.X, 0), max(e.Y, 0), max(e.Z, 0)}
		return o.len() + min(max(e.X, e.Y, e.Z), 0) - p.r1
	case shCut:
		fl := 1.0
		if p.flat > 0 && p.flat != 1 {
			fl = p.flat
			l.Z /= fl
		}
		q2 := math.Hypot(l.X, l.Z)
		if p.folds > 0 { // Stoff: Wellen am Saum statt Kanten
			t := min(max(1-l.Y/max(p.h, 1e-6), 0), 1)
			q2 -= p.folds * t * math.Sin(math.Atan2(l.X, l.Z)*p.nf)
		} else if p.nf > 0 { // Abstand zur Kante des Vielecks statt zum Kreis
			w := 2 * math.Pi / p.nf
			a := math.Mod(math.Atan2(l.X, l.Z)+2*math.Pi, w) - w/2
			q2 *= math.Cos(a)
		}
		h := p.h / 2
		y := l.Y - h
		r := p.r1
		if y > 0 {
			r = p.r2
		}
		cx, cy := q2-min(q2, r), math.Abs(y)-h
		kx, ky := p.r2-p.r1, 2*h
		t := min(max(((p.r2-q2)*kx+(h-y)*ky)/(kx*kx+ky*ky), 0), 1)
		bx, by := q2-p.r2+kx*t, y-h+ky*t
		s := 1.0
		if bx < 0 && cy < 0 {
			s = -1
		}
		return (s*math.Sqrt(min(cx*cx+cy*cy, bx*bx+by*by)) - p.open) * fl
	case shRing:
		if p.flat > 0 && p.flat != 1 { // eng anliegend: oval
			l.Z /= p.flat
			return (math.Hypot(math.Hypot(l.X, l.Z)-p.r1, l.Y) - p.r2) * p.flat
		}
		return math.Hypot(math.Hypot(l.X, l.Z)-p.r1, l.Y) - p.r2
	}
	return 1e9
}

// model: eine fertige Figur.
type model struct {
	lamp  V // Licht in der Hand (lampC schwarz: keins)
	lampC rgb
	lift  float64 // heller malen (kleine Figuren auf der Karte), 0 = 1
	ps    []part
	group int
	alpha float64 // Geister: durchscheinend
}

// next beginnt eine neue Gruppe.
func (o *model) next() { o.group++ }

func (o *model) add(p part) *part {
	p.g = o.group
	o.ps = append(o.ps, p)
	return &o.ps[len(o.ps)-1]
}

func (o *model) cone(a, b V, r1, r2 float64, mt mat, k float64) *part {
	return o.add(part{shape: shCone, a: a, b: b, r1: r1, r2: r2, m: mt, k: k})
}
func (o *model) cut(a, b V, r1, r2 float64, edges int, mt mat, k float64) *part {
	return o.add(part{shape: shCut, a: a, b: b, r1: r1, r2: r2, nf: float64(edges), m: mt, k: k})
}
func (o *model) ball(a, s V, mt mat, k float64) *part {
	return o.add(part{shape: shBall, a: a, b: a.add(V{0, 1, 0}), s: s, m: mt, k: k})
}
func (o *model) box(a, up, s V, round float64, mt mat, k float64) *part {
	return o.add(part{shape: shBox, a: a, b: a.add(up), s: s, r1: round, m: mt, k: k})
}
func (o *model) ring(a, ax V, r, d float64, mt mat, k float64) *part {
	return o.add(part{shape: shRing, a: a, b: a.add(ax), r1: r, r2: d, m: mt, k: k})
}

// eval: Abstand und Oberfläche an einem Punkt, nur über die Teile in ids.
func eval(ps []part, ids []int32, q V, want bool) (float64, mat) {
	best, bm := 1e9, mat{}
	gd, gm, g := 1e9, mat{}, -1
	flush := func() {
		if gd < best {
			best, bm = gd, gm
		}
	}
	for _, i := range ids {
		p := &ps[i]
		if p.g != g {
			if g >= 0 {
				flush()
			}
			g, gd = p.g, 1e9
		}
		// zu weit weg, um etwas zu ändern: überspringen
		far := min(best, gd) + p.br + p.k
		if dx, dy, dz := q.X-p.bc.X, q.Y-p.bc.Y, q.Z-p.bc.Z; dx*dx+dy*dy+dz*dz > far*far {
			continue
		}
		d := p.dist(q)
		if p.k <= 0 || gd > 1e8 {
			if d < gd {
				gd, gm = d, p.m
			}
			continue
		}
		h := min(max(0.5+0.5*(d-gd)/p.k, 0), 1) // 1 = altes, 0 = neues Teil
		if want {
			c := p.m.c.mix(gm.c, h)
			if h < 0.5 {
				gm = p.m
			}
			gm.c = c
		}
		gd = d + (gd-d)*h - p.k*h*(1-h)
	}
	flush()
	if best < 0.09 {
		best += rough(bm.k, q)
	}
	return best, bm
}

// Look: Blickrichtung und Größe eines Bildes.
type view struct {
	yaw, pitch float64
	px         float64 // Bildpunkte je Längeneinheit
}

func hash3(x, y, z int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(z)*2147483647 //nolint
	h = (h ^ h>>13) * 1274126177
	h ^= h >> 16
	return float64(h&0xffffff)/0x1000000*2 - 1
}

func noise3(p V) float64 {
	fx, fy, fz := math.Floor(p.X), math.Floor(p.Y), math.Floor(p.Z)
	u, v, w := p.X-fx, p.Y-fy, p.Z-fz
	u, v, w = u*u*(3-2*u), v*v*(3-2*v), w*w*(3-2*w)
	x, y, z := int(fx), int(fy), int(fz)
	l := func(a, b, t float64) float64 { return a + (b-a)*t }
	f := func(z int) float64 {
		return l(l(hash3(x, y, z), hash3(x+1, y, z), u), l(hash3(x, y+1, z), hash3(x+1, y+1, z), u), v)
	}
	return l(f(z), f(z+1), w)
}

const tile = 8 // Kacheln für die Vorauswahl der Teile

// render malt das Modell. Fußpunkt (0,0,0) liegt bei (fx, fy) im Bild.
func (o *model) render(vw view) (img *image.NRGBA, fx, fy float64) {
	const ss = 2
	px := vw.px * ss
	ps := make([]part, len(o.ps))
	x0, y0, x1, y1 := 1e9, 1e9, -1e9, -1e9
	zt := -1e9
	for i, p := range o.ps {
		tf := func(v V) V { return v.rotY(vw.yaw).rotX(vw.pitch) }
		f := p.front
		if f == (V{}) {
			f = V{0, 0, 1}
		}
		p.a, p.b, p.front = tf(p.a), tf(p.b), tf(f)
		p.prep()
		ps[i] = p
		x0, x1 = min(x0, p.bc.X-p.br), max(x1, p.bc.X+p.br)
		y0, y1 = min(y0, p.bc.Y-p.br), max(y1, p.bc.Y+p.br)
		zt = max(zt, p.bc.Z+p.br)
	}
	const mg = 0.05
	x0, y0, x1, y1 = x0-mg, y0-mg, x1+mg, y1+mg
	w, h := (int((x1-x0)*px)/ss+1)*ss, (int((y1-y0)*px)/ss+1)*ss
	type sample struct {
		c rgb
		a float64
		z float64
	}
	buf := make([]sample, w*h)
	all := make([]int32, len(ps))
	for i := range all {
		all[i] = int32(i)
	}
	light := V{-0.60, 0.72, 0.52}.unit()
	lamp := o.lamp.rotY(vw.yaw).rotX(vw.pitch)
	half := light.add(V{0, 0, 1}).unit()
	var wg sync.WaitGroup
	rows := make(chan int, h/tile+1)
	for t := 0; t < h; t += tile {
		rows <- t
	}
	close(rows)
	for range max(1, runtime.GOMAXPROCS(0)-1) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ids := make([]int32, 0, len(ps))
			for ty := range rows {
				for tx := 0; tx < w; tx += tile {
					ids = ids[:0]
					cx, cy := x0+(float64(tx)+tile/2)/px, y1-(float64(ty)+tile/2)/px
					r := tile * 0.71 / px
					near := -1e9
					for i := range ps {
						p := &ps[i]
						if math.Hypot(p.bc.X-cx, p.bc.Y-cy) < p.br+r+0.12+p.k {
							ids = append(ids, int32(i))
							near = max(near, p.bc.Z+p.br)
						}
					}
					if len(ids) == 0 {
						continue
					}
					for y := ty; y < min(ty+tile, h); y++ {
						for x := tx; x < min(tx+tile, w); x++ {
							q := V{x0 + (float64(x)+0.5)/px, y1 - (float64(y)+0.5)/px, near + 0.02}
							hit, closest := false, 1e9
							for range 80 {
								d, _ := eval(ps, ids, q, false)
								closest = min(closest, d)
								if d < 0.0025 {
									hit = true
									break
								}
								q.Z -= d * 0.72
								if q.Z < -3.5 {
									break
								}
							}
							if !hit {
								continue
							}
							_, mt := eval(ps, ids, q, true)
							const e = 0.004
							d := func(v V) float64 { f, _ := eval(ps, ids, q.add(v), false); return f }
							n := V{d(V{e, 0, 0}) - d(V{-e, 0, 0}), d(V{0, e, 0}) - d(V{0, -e, 0}), d(V{0, 0, e}) - d(V{0, 0, -e})}.unit()
							ao := 0.0
							for i, s := range []float64{0.03, 0.07, 0.12} {
								ao += (s - max(d(n.mul(s)), 0)) / s * []float64{0.4, 0.35, 0.25}[i]
							}
							sh := 1.0
							for t := 0.03; t < 0.9; {
								v, _ := eval(ps, all, q.add(n.mul(0.01)).add(light.mul(t)), false)
								sh = min(sh, 9*v/t)
								if v < 0.002 {
									sh = 0
									break
								}
								t += max(v, 0.025)
							}
							// Grat: nach innen kommt gleich wieder Luft
							const in = 0.030
							ridge := min(max((d(n.mul(-in))+in)/in, 0), 1)
							buf[y*w+x] = sample{shade(mt, q, n, light, half, max(sh, 0), min(max(1-ao, 0), 1), ridge), 1, q.Z}
							if o.lampC != (rgb{}) && mt.k != glow { // die Hand leuchtet die Figur an
								v := lamp.sub(q)
								l := v.len()
								g := max(n.dot(v.mul(1/max(l, 0.01)))+0.15, 0) / (1 + 14*l*l) * 2.6
								s := &buf[y*w+x]
								s.c = s.c.add(rgb{(mt.c.r + 0.06) * o.lampC.r, (mt.c.g + 0.06) * o.lampC.g, (mt.c.b + 0.06) * o.lampC.b}.mul(g))
							}
						}
					}
				}
			}
		}()
	}
	wg.Wait()
	// Kanten: wo die Tiefe springt, eine dunkle Linie; dann verkleinern
	at := func(x, y int) *sample {
		if x < 0 || y < 0 || x >= w || y >= h {
			return &sample{}
		}
		return &buf[y*w+x]
	}
	dark := make([]float64, w*h)
	for y := range h {
		for x := range w {
			s := at(x, y)
			if s.a == 0 {
				continue
			}
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				t := at(x+d[0], y+d[1])
				if t.a == 0 {
					dark[y*w+x] = 0.42
				} else if t.z-s.z > 0.09 {
					dark[y*w+x] = max(dark[y*w+x], 0.30)
				}
			}
		}
	}
	ow, oh := w/ss, h/ss
	img = image.NewNRGBA(image.Rect(0, 0, ow, oh))
	expo := o.lift
	if expo == 0 {
		expo = 1
	}
	al := o.alpha
	if al == 0 {
		al = 1
	}
	for y := range oh {
		for x := range ow {
			var c rgb
			a := 0.0
			for j := range ss {
				for i := range ss {
					k := (y*ss+j)*w + x*ss + i
					if s := &buf[k]; s.a > 0 {
						c = c.add(s.c.mul(1 - dark[k]))
						a++
					}
				}
			}
			if a == 0 {
				continue
			}
			c = c.mul(expo / a)
			f := func(v float64) uint8 {
				v = max(v, 0)
				v = v * (1 + v*0.12) / (1 + v*0.42)
				return uint8(min(math.Sqrt(v), 1)*255 + 0.5)
			}
			fade := al
			if o.alpha > 0 { // Geister lösen sich nach unten auf
				fade *= min(1, 0.25+float64(oh-y)/float64(oh)*1.6)
			}
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = f(c.r), f(c.g), f(c.b), uint8(a/(ss*ss)*255*fade+0.5)
		}
	}
	return img, -x0 * vw.px, y1 * vw.px
}

// shade: Licht auf einer Oberfläche.
// shade malt einen Punkt wie mit dem Pinsel: breite Flächen aus Licht und
// Schatten, kühle Schatten, warme Lichter, helle Grate und ein kalter Saum
// gegen den Hintergrund. ridge 0 … 1: Kanten und Wülste.
func shade(mt mat, q, n, light, half V, sh, ao, ridge float64) rgb {
	c := mt.c
	spec, pow, wrap, rim := 0.05, 12.0, 0.25, 0.25
	bump := func(f, a float64) {
		p := q.mul(f)
		n = n.add(V{noise3(p), noise3(p.add(V{31, 7, 3})), noise3(p.add(V{5, 51, 9}))}.mul(a)).unit()
	}
	polish := 0.02
	if mt.k == edge {
		sh, ao, mt.k = max(sh, 0.85), max(ao, 0.8), metal
		polish = 0.8
	}
	switch mt.k {
	case glow:
		return c.mul(0.75 + 0.35*max(n.Z, 0))
	case skin:
		spec, pow, wrap = 0.10, 14, 0.22
		c = c.mul(1 + 0.07*noise3(q.mul(18)) + 0.10*noise3(q.mul(5)))
		bump(12, 0.10)
	case warty:
		spec, pow, wrap = 0.16, 16, 0.12
		c = c.mul(1 + 0.24*noise3(q.mul(6)) + 0.16*noise3(q.mul(23)))
		c = c.mix(rgb{0.10, 0.065, 0.045}, 0.40*max(noise3(q.mul(3.7).add(V{9, 2, 4})), 0))
		bump(34, 0.22)
	case wraps:
		k := math.Sin(q.Y*78 + 3.2*noise3(q.mul(6)) + 9*q.X)
		c = c.mul(0.80 + 0.32*k)
	case mail:
		spec, pow, wrap = 0.7, 18, 0.02
		c = c.mul(0.62 + 0.55*max(math.Sin(q.X*150)*math.Sin(q.Y*150), 0))
	case cloth:
		spec, wrap = 0.02, 0.2
		c = c.mul(1 + 0.05*noise3(V{q.X * 110, q.Y * 110, q.Z * 110}) + 0.16*noise3(q.mul(6)))
	case leather:
		spec, pow = 0.16, 18
		c = c.mul(1 + 0.16*noise3(q.mul(22)))
		bump(30, 0.10)
	case metal:
		spec, pow, wrap, rim = 0.85, 30, polish, 0.4
		scr := noise3(V{q.X * 26, q.Y * 90, q.Z * 26}) // Kratzer
		c = c.mul(1+0.16*scr).mix(rgb{0.13, 0.070, 0.035}, 0.30*max(noise3(q.mul(9)), 0))
		// gespiegelter Himmel: hell oben, dunkler Streifen am Horizont
		r := n.Y*2*n.Z + 0.2
		if polish > 0.1 { // Klinge: heller Streif, der schräg über sie läuft
			c = c.mul(0.72 + 0.42*math.Sin(q.Y*9+q.X*14))
		} else {
			c = c.mul(0.45 + 0.9*min(max(r*1.2+0.35, 0), 1.2))
		}
		bump(40, 0.04)
	case gemst:
		spec, pow, wrap, rim = 1.5, 26, 0.7, 1.2
		c = c.mul(0.75 + 0.45*(0.5+0.5*n.Y) + 0.35*noise3(q.mul(5)))
	case bone:
		spec, pow, wrap = 0.12, 16, 0.3
		c = c.mul(1 + 0.12*noise3(q.mul(26)))
	case fur:
		spec, wrap = 0.04, 0.15
		k := noise3(V{q.X * 70, q.Y * 24, q.Z * 70})
		c = c.mul(1 + 0.42*k + 0.22*noise3(q.mul(8)))
		bump(48, 0.35)
	case stone:
		c = c.mul(1 + 0.24*noise3(q.mul(11)) + 0.14*noise3(q.mul(31)))
		bump(14, 0.40)
	case foliage:
		wrap = 0.35
		k := noise3(q.mul(24))
		c = c.mul(1 + 0.34*k + 0.18*noise3(q.mul(9)))
		c = c.mix(rgb{c.r * 1.5, c.g * 1.35, c.b * 0.9}, max(n.Y, 0)*0.5)
		bump(20, 0.75)
	case cliff, snowcap:
		wrap = 0.05
		c = c.mul(1 + 0.22*noise3(V{q.X * 6, q.Y * 14, q.Z * 6}) + 0.14*noise3(q.mul(26)))
		if mt.k == snowcap && q.Y+0.42*0.4*q.Z+0.10*noise3(q.mul(7)) > 0.66 && n.Y > -0.2 {
			c = rgb{0.86, 0.90, 0.98}
		}
		bump(11, 0.55)
	case wood:
		c = c.mul(1 + 0.2*noise3(V{q.X * 40, q.Y * 7, q.Z * 40}))
	case scale:
		spec, pow = 0.45, 22
		k := math.Sin(q.Y*85+math.Sin(q.X*85)) * 0.5
		c = c.mul(1 + 0.22*k)
		bump(24, 0.22)
	case ice:
		spec, pow, wrap, rim = 1.3, 40, 0.5, 0.9
		bump(12, 0.3)
	}
	// Schmutz und Abnutzung: große Flecken, nach unten dunkler
	if mt.k != ice && mt.k != gemst {
		g := 0.5 + 0.5*noise3(q.mul(4.3))
		g = 0.84 + 0.16*g + 0.05*noise3(q.mul(13))
		// Pinselstriche: schräg gezogene Töne, in Stufen
		b := noise3(V{q.X*16 + q.Y*9, q.Y*6 - q.X*4, q.Z * 14})
		g *= 1 + 0.10*math.Round(b*2.4)/2.4
		c = c.mul(g)
		c = c.mix(rgb{0.085, 0.066, 0.046}, 0.22*min(max(1-(q.Y+0.3*q.Z)/0.45, 0), 1)*boolf(mt.k == cloth || mt.k == leather || mt.k == metal))
	}
	c = c.mul(0.62 + 0.38*min(max((q.Y+0.3*q.Z)/1.0, 0), 1)) // nach unten ins Dunkle
	df := max((n.dot(light)+wrap)/(1+wrap), 0)
	df *= 0.10 + 0.90*sh
	t := min(max((df-0.16)/0.42, 0), 1)
	df = df*0.5 + 0.5*(0.03+0.80*t*t*(3-2*t))
	sky := 0.5 + 0.5*n.Y
	amb := rgb{0.07, 0.06, 0.13}.mix(rgb{0.20, 0.28, 0.48}, sky)
	k := rgb{2.60, 2.08, 1.48}.mul(df).add(amb.mul(0.10 + 0.90*ao*ao))
	out := rgb{c.r * k.r, c.g * k.g, c.b * k.b}
	if mt.k == skin { // Licht schimmert durch die Haut
		out = out.add(rgb{c.r * 0.30, c.g * 0.10, c.b * 0.06}.mul(max(0, 0.5-math.Abs(n.dot(light))) * (0.4 + 0.6*sh)))
	}
	// Grate fangen das Licht: helle Kante, bei Metall fast weiß
	e := max(ridge-0.25, 0) / 0.75 * (0.30 + 0.70*max(n.dot(light)+0.25, 0)) * (0.35 + 0.65*sh)
	switch mt.k {
	case metal, scale:
		e *= 1.35
	case leather, wood, bone, warty:
		e *= 0.65
	case cloth, skin:
		e *= 0.35
	default:
		e *= 0.15
	}
	out = out.add(c.mix(rgb{1, 0.90, 0.72}, 0.45).mul(e))
	s := spec * math.Pow(max(n.dot(half), 0), pow) * (0.1 + 0.9*sh)
	f := math.Pow(1-max(n.Z, 0), 3) * rim * (0.25 + 0.75*max(n.Y+0.2, 0)) * (0.2 + 0.8*ao)
	// Gegenlicht von rechts hinten
	back := math.Pow(1-max(n.Z, 0), 2.2) * max(n.X*0.9+n.Y*0.25, 0) * (0.25 + 0.75*ao)
	if mt.k == fur || mt.k == foliage {
		back *= 0.45
	}
	return out.add(rgb{1, 0.93, 0.80}.mul(s)).add(rgb{0.50, 0.58, 0.75}.mul(f * 0.22)).add(rgb{0.34, 0.50, 0.95}.mul(back * 0.62))
}
