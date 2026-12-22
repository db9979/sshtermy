package figure

import (
	"math"
	"sort"
)

// Dinge der Landschaft, der Orte und der Grüfte im selben Stil. Eine Einheit
// ist ein Feld der Karte. Var gibt Spielarten (Bäume, Felsen, Häuser).

type thing func(v int) *model

func rnd(v, i int) float64 { return hash3(v*13+7, i*29+3, 91) } // −1 … 1

var things = map[string]thing{
	"laubbaum":      func(v int) *model { return tree(v, [3]string{"#3f7a2c", "#5a9234", "#78a83e"}[v%3], "") },
	"herbstbaum":    func(v int) *model { return tree(v, [3]string{"#b5642a", "#c8902c", "#a8442a"}[v%3], "") },
	"schneebaum":    func(v int) *model { return tree(v, "#6a7a68", "#eef4fa") },
	"totbaum":       deadTree,
	"tanne":         func(v int) *model { return fir(v, [3]string{"#24583a", "#2c6640", "#1f4c38"}[v%3], "") },
	"schneetanne":   func(v int) *model { return fir(v, "#2c5a48", "#eef4fa") },
	"fels":          rock,
	"berg":          func(v int) *model { return mountain(v, false) },
	"schneeberg":    func(v int) *model { return mountain(v, true) },
	"huegel":        func(v int) *model { return hill(v) },
	"schilf":        reeds,
	"busch":         bush,
	"haus":          house,
	"turm":          tower,
	"ruine":         ruin,
	"schrein":       shrine,
	"truhe":         chest,
	"fass":          keg,
	"feuerstelle":   campfire,
	"amboss":        anvil,
	"kessel":        kettle,
	"altar":         altar,
	"knochen":       bones,
	"treppe_hinab":  func(int) *model { return stairs(false) },
	"treppe_hinauf": func(int) *model { return stairs(true) },
	"raetsel":       riddle,
	"schmiede":      forge,
	"brunnen":       well,
	"tafel":         board,
	"grab":          grave,
	"zelt":          tent,
	"fackel":        torch,
	"stein":         menhir,
	"pilze":         shrooms,
	"wegweiser":     signpost,
}

// Things: alle Kennungen, sortiert.
func Things() []string {
	var out []string
	for id := range things {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// Thing malt ein Ding; px sind Bildpunkte je Feld.
func Thing(id string, v int, px float64) (Pic, bool) {
	mk := things[id]
	if mk == nil {
		return Pic{}, false
	}
	img, x, y := mk(v).render(view{yaw: 0.45, pitch: 0.42, px: px})
	return Pic{img, x, y}, true
}

func tree(v int, leaf, snow string) *model {
	o := &model{}
	h := 0.62 + 0.10*rnd(v, 1)
	o.next()
	o.cone(V{0, 0, 0}, V{0.03 * rnd(v, 2), h, 0}, 0.065, 0.040, m("#5a4030", wood), 0.03)
	for i := range 3 {
		a := float64(i)*2.1 + rnd(v, 3)
		o.cone(V{0, 0.03, 0}, V{0.12 * math.Cos(a), 0, 0.12 * math.Sin(a)}, 0.035, 0.012, m("#5a4030", wood), 0.03)
		o.cone(V{0, h * 0.7, 0}, V{0.20 * math.Cos(a), h + 0.12, 0.20 * math.Sin(a)}, 0.028, 0.016, m("#5a4030", wood), 0.02)
	}
	o.next()
	lf := m(leaf, foliage)
	for i := range 8 {
		a := float64(i) * 2.4
		q := 0.24
		if i == 0 {
			q = 0
		}
		c := V{q * math.Cos(a), h + 0.17 + 0.14*rnd(v, 10+i) + 0.10*boolf(i == 0), q * math.Sin(a)}
		s := 0.185 + 0.035*rnd(v, 20+i)
		p := o.ball(c, V{s, s * 0.88, s}, lf, 0.05)
		if snow != "" {
			p = o.ball(c.add(V{0, s * 0.35, 0}), V{s * 0.92, s * 0.62, s * 0.92}, m(snow, stone), 0.03)
		}
		_ = p
	}
	return o
}

func deadTree(v int) *model {
	o := &model{}
	c := m("#6a5a4c", wood)
	o.next()
	o.cone(V{}, V{0.05, 0.55, 0}, 0.075, 0.045, c, 0.03)
	for i := range 6 {
		a := float64(i)*1.9 + rnd(v, 1)
		b := V{0.05, 0.35 + 0.05*float64(i), 0}
		e := b.add(V{0.24 * math.Cos(a), 0.22, 0.24 * math.Sin(a)})
		o.cone(b, e, 0.030, 0.014, c, 0.02)
		o.cone(e, e.add(V{0.10 * math.Cos(a+0.8), 0.14, 0.10 * math.Sin(a+0.8)}), 0.014, 0.004, c, 0.01)
	}
	return o
}

func fir(v int, leaf, snow string) *model {
	o := &model{}
	o.next()
	o.cone(V{}, V{0, 0.4, 0}, 0.050, 0.035, m("#4a3424", wood), 0)
	h := 1.12 + 0.14*rnd(v, 1)
	for i := range 5 {
		t := float64(i) / 5
		y := 0.14 + t*h*0.80
		w := 0.30 * (1 - t*0.80)
		o.next()
		p := o.cone(V{0, y, 0}, V{0, y + h*0.30, 0}, w, 0.012, m(leaf, foliage), 0)
		p.folds, p.nf = 0.026, 9+float64(i)
		if p.r1 > h*0.30 {
			p.r1 = h*0.30 - 0.002
		}
		if snow != "" {
			o.next()
			q := o.cone(V{0, y + h*0.075, 0}, V{0, y + h*0.315, 0}, w*0.76, 0.014, m(snow, stone), 0)
			q.folds, q.nf = 0.022, 7
			q.r1 = min(q.r1, h*0.235)
		}
	}
	return o
}

func rock(v int) *model {
	o := &model{}
	c := m("#807c84", stone)
	o.next()
	for i := range 4 {
		a := float64(i)*1.7 + rnd(v, 1)
		q := 0.13 * boolf(i > 0)
		s := 0.24 - 0.035*float64(i)
		p := o.box(V{q * math.Cos(a) * 1.6, s * 0.75, q * math.Sin(a)}, V{rnd(v, i+3) * 0.6, 1, rnd(v, i+9) * 0.5}, V{s * 0.75, s * (0.95 + 0.3*rnd(v, i+15)), s * 0.65}, 0.035, c, 0.03)
		p.front = V{rnd(v, i+20), 0, 1}
	}
	return o
}

func mountain(v int, snow bool) *model {
	o := &model{}
	c := mat{hx("#7d7884"), cliff}
	if snow {
		c.k = snowcap
	}
	o.next()
	for i := range 6 {
		a := float64(i)*1.05 + 0.4*rnd(v, i)
		q := 0.36 * boolf(i > 0)
		h := (1.25 + 0.2*rnd(v, 30)) * (1 - 0.42*boolf(i > 0) + 0.12*rnd(v, i+5))
		b := V{q * math.Cos(a) * 1.25, 0, q * math.Sin(a) * 0.8}
		p := o.cone(b, b.add(V{0.05 * rnd(v, i+12), h, 0}), h*0.46, 0.03, c, 0.03)
		p.folds, p.nf = 0.055, 4+float64(i%3)
	}
	return o
}

func hill(v int) *model {
	o := &model{}
	o.next()
	c := m("#7f8f48", foliage)
	o.ball(V{0, -0.10, 0}, V{0.62, 0.40, 0.42}, c, 0.1)
	o.ball(V{0.30 * rnd(v, 1), -0.08, 0.10}, V{0.42, 0.26, 0.34}, c, 0.1)
	for i := range len(o.ps) { // nichts unter dem Boden
		_ = i
	}
	return o
}

func reeds(v int) *model {
	o := &model{}
	for i := range 11 {
		o.next()
		b := V{0.26 * rnd(v, i), 0, 0.20 * rnd(v, i+20)}
		e := b.add(V{0.08 * rnd(v, i+40), 0.34 + 0.12*rnd(v, i+60), 0})
		o.cone(b, e, 0.013, 0.005, m("#8a9a4a", wood), 0)
		if i%3 == 0 {
			o.next()
			o.cone(e.add(V{0, -0.06, 0}), e.add(V{0, 0.02, 0}), 0.024, 0.024, m("#6b4326", fur), 0)
		}
	}
	return o
}

func bush(v int) *model {
	o := &model{}
	o.next()
	for i := range 5 {
		a := float64(i) * 1.4
		s := 0.13 + 0.03*rnd(v, i)
		o.ball(V{0.14 * math.Cos(a), 0.11, 0.11 * math.Sin(a)}, V{s, s * 0.9, s}, m("#4f8a36", foliage), 0.04)
	}
	return o
}

func roof(o *model, y, hx0, hz, h float64, c mat) {
	for _, s := range []float64{1, -1} {
		o.next()
		p := o.box(V{0, y + h/2, s * hz / 2}, V{0, h, -s * hz}, V{hx0, math.Hypot(h, hz) / 2, 0.022}, 0.008, c, 0)
		p.front = V{0, hz, s * h}
		for i := range 4 { // Ziegelreihen
			t := (float64(i) + 0.6) / 4.4
			o.next()
			o.cone(V{-hx0, y + h*(1-t) + 0.026, s*hz*t + s*0.018}, V{hx0, y + h*(1-t) + 0.026, s*hz*t + s*0.018}, 0.015, 0.015, mat{c.c.mul(0.72), c.k}, 0)
		}
	}
	o.next()
	o.cone(V{-hx0, y + h + 0.02, 0}, V{hx0, y + h + 0.02, 0}, 0.026, 0.026, mat{c.c.mul(0.8), c.k}, 0)
}

func house(v int) *model {
	o := &model{}
	w, d, h := 0.32+0.04*rnd(v, 1), 0.24, 0.17
	wall, beam := m("#d6c6a2", stone), m("#54382a", wood)
	o.next()
	o.box(V{0, h, 0}, V{0, 1, 0}, V{w, h, d}, 0.005, wall, 0)
	o.next()
	for _, x := range []float64{-w, 0, w} { // Fachwerk
		o.cone(V{x, 0, d + 0.006}, V{x, 2 * h, d + 0.006}, 0.020, 0.020, beam, 0)
	}
	for _, y := range []float64{h, 2 * h} {
		o.cone(V{-w, y, d + 0.006}, V{w, y, d + 0.006}, 0.018, 0.018, beam, 0)
		o.cone(V{w + 0.004, y, -d}, V{w + 0.004, y, d}, 0.018, 0.018, beam, 0)
		o.cone(V{-w - 0.004, y, -d}, V{-w - 0.004, y, d}, 0.018, 0.018, beam, 0)
	}
	o.cone(V{-w, 0, d + 0.004}, V{0, h, d + 0.004}, 0.014, 0.014, beam, 0)
	// Giebel
	o.next()
	for i := range 5 {
		t := float64(i) / 5
		o.box(V{0, 2*h + 0.045*float64(i) + 0.02, 0}, V{0, 1, 0}, V{w - 0.012, 0.024, d * (1 - t)}, 0.003, wall, 0)
	}
	o.next()
	o.box(V{w * 0.5, 0.115, d}, V{0, 1, 0}, V{0.060, 0.115, 0.016}, 0.006, m("#4a2f1f", wood), 0)
	for _, x := range []float64{-w * 0.5, w * 0.5} {
		if x > 0 && v%2 == 0 {
			continue
		}
		o.next()
		y := h * 1.45
		if x < 0 {
			y = h * 1.25
		}
		o.box(V{x, y, d}, V{0, 1, 0}, V{0.050, 0.046, 0.012}, 0.004, mat{rgb{1.25, 0.82, 0.32}, glow}, 0)
		o.next()
		o.cone(V{x, y - 0.045, d + 0.014}, V{x, y + 0.045, d + 0.014}, 0.007, 0.007, beam, 0)
		o.cone(V{x - 0.05, y, d + 0.014}, V{x + 0.05, y, d + 0.014}, 0.007, 0.007, beam, 0)
	}
	roof(o, 2*h-0.03, w+0.05, d+0.075, 0.30, m([]string{"#a8482e", "#8a5a34", "#586684", "#94403a", "#6a6a48"}[((v%5)+5)%5], scale))
	o.next()
	o.box(V{-w * 0.5, 2*h + 0.27, -0.07}, V{0, 1, 0}, V{0.045, 0.12, 0.045}, 0.006, m("#7a727a", stone), 0)
	return o
}

func tower(v int) *model {
	o := &model{}
	c := m("#9a94a4", stone)
	o.next()
	o.cone(V{0, 0, 0}, V{0, 1.0, 0}, 0.25, 0.20, c, 0)
	o.next()
	for i := range 6 {
		o.ring(V{0, 0.12 + 0.15*float64(i), 0}, V{0, 1, 0}, 0.243-0.0075*float64(i), 0.011, mat{c.c.mul(0.6), stone}, 0)
	}
	o.next()
	o.cone(V{0, 1.08, 0}, V{0, 1.16, 0}, 0.255, 0.255, c, 0)
	for i := range 8 {
		a := float64(i) * math.Pi / 4
		o.box(V{0.235 * math.Cos(a), 1.42, 0.235 * math.Sin(a)}, V{0, 1, 0}, V{0.045, 0.070, 0.045}, 0.008, c, 0)
	}
	o.next()
	o.box(V{0.02, 0.13, 0.235}, V{0, 1, 0}, V{0.062, 0.12, 0.03}, 0.012, m("#4a2f1f", wood), 0)
	o.next()
	o.box(V{-0.02, 0.72, 0.21}, V{0, 1, 0}, V{0.030, 0.060, 0.02}, 0.006, mat{rgb{1.5, 0.95, 0.35}, glow}, 0)
	o.next()
	o.cone(V{0, 1.3, 0}, V{0, 1.95, 0}, 0.012, 0.010, oak, 0)
	o.next()
	p := o.cone(V{0.02, 1.84, 0}, V{0.30, 1.78, 0.03}, 0.095, 0.045, m("#a83232", cloth), 0)
	p.flat = 0.12
	return o
}

func ruin(v int) *model {
	o := &model{}
	c := m("#8a8690", stone)
	bl := func(x, y, z, a, b, d, tilt float64) {
		o.next()
		o.box(V{x, y, z}, V{tilt, 1, 0}, V{a, b, d}, 0.018, c, 0)
	}
	bl(-0.30, 0.34, 0, 0.085, 0.34, 0.10, 0.02)
	bl(0.30, 0.42, 0, 0.085, 0.42, 0.10, -0.03)
	bl(0.02, 0.78, 0, 0.36, 0.075, 0.10, -0.10)
	bl(-0.58, 0.16, -0.03, 0.17, 0.16, 0.08, 0.10)
	bl(0.62, 0.10, 0.05, 0.19, 0.10, 0.09, -0.15)
	bl(0.48, 0.07, 0.30, 0.09, 0.07, 0.08, 0.5)
	bl(-0.45, 0.05, 0.32, 0.07, 0.05, 0.07, 0.3)
	o.next()
	o.box(V{0, 0.35, -0.02}, V{0, 1, 0}, V{0.21, 0.35, 0.03}, 0.01, m("#0c0a12", cloth), 0)
	o.next()
	for i := range 6 { // Efeu
		o.ball(V{-0.34 + 0.05*rnd(v, i), 0.62 - 0.09*float64(i), 0.10}, V{0.055, 0.05, 0.03}, m("#4f7a36", foliage), 0.02)
	}
	return o
}

func shrine(v int) *model {
	o := &model{}
	c := m("#b8b4c0", stone)
	o.next()
	o.box(V{0, 0.04, 0}, V{0, 1, 0}, V{0.30, 0.04, 0.22}, 0.01, c, 0)
	o.next()
	o.box(V{0, 0.40, -0.05}, V{0, 1, 0}, V{0.13, 0.34, 0.06}, 0.02, c, 0)
	o.cone(V{0, 0.70, -0.05}, V{0, 0.78, -0.05}, 0.14, 0.10, c, 0.02)
	o.next()
	o.ball(V{0, 0.56, 0.02}, V{0.065, 0.080, 0.03}, mat{hx("#5cc8ff").mul(1.7), glow}, 0)
	for _, x := range []float64{-0.22, 0.22} {
		candle(o, V{x, 0.08, 0.08}, 0.09)
	}
	return o
}

func candle(o *model, p V, h float64) {
	o.next()
	o.cone(p, p.add(V{0, h, 0}), 0.024, 0.020, m("#efe6d0", bone), 0)
	o.next()
	o.cone(p.add(V{0, h + 0.035, 0}), p.add(V{0, h + 0.09, 0}), 0.018, 0.002, mat{rgb{2.4, 1.4, 0.3}, glow}, 0)
}

func chest(int) *model {
	o := &model{}
	w := m("#8a5630", wood)
	o.next()
	o.box(V{0, 0.12, 0}, V{0, 1, 0}, V{0.25, 0.115, 0.16}, 0.012, w, 0)
	o.next()
	p := o.cone(V{-0.245, 0.24, 0}, V{0.245, 0.24, 0}, 0.165, 0.165, m("#9a6434", wood), 0)
	p.shape = shBox
	*p = part{shape: shBox, a: V{0, 0.275, 0}, b: V{0, 1.275, 0}, s: V{0.225, 0.02, 0.125}, r1: 0.045, m: m("#9a6434", wood), g: p.g}
	for _, x := range []float64{-0.19, 0.19} {
		o.next()
		o.box(V{x, 0.17, 0}, V{0, 1, 0}, V{0.020, 0.165, 0.168}, 0.012, gold, 0)
	}
	o.next()
	o.box(V{0, 0.225, 0}, V{0, 1, 0}, V{0.262, 0.012, 0.172}, 0.006, gold, 0)
	o.next()
	o.box(V{0, 0.20, 0.175}, V{0, 1, 0}, V{0.035, 0.045, 0.012}, 0.008, gold, 0)
	return o
}

func keg(int) *model {
	o := &model{}
	o.next()
	o.ball(V{0, 0.24, 0}, V{0.20, 0.36, 0.20}, m("#8a5630", wood), 0)
	o.next()
	for _, y := range []float64{0.08, 0.24, 0.40} {
		r := 0.20*math.Sqrt(1-math.Pow((y-0.24)/0.36, 2)) + 0.002
		o.ring(V{0, y, 0}, V{0, 1, 0}, r, 0.015, iron, 0)
	}
	return o
}

func fire(o *model, c V, s float64) {
	for i := range 6 {
		a := float64(i) * 1.05
		o.next()
		b := c.add(V{0.07 * s * math.Cos(a), 0, 0.07 * s * math.Sin(a)})
		h := (0.26 + 0.09*math.Sin(a*3)) * s
		o.cone(b, b.add(V{0.02 * s, h, 0}), 0.055*s, 0.004, mat{rgb{2.2, 0.55 + 0.25*math.Cos(a*2), 0.08}, glow}, 0)
	}
	o.next()
	o.cone(c.add(V{0, 0.03, 0.05 * s}), c.add(V{0, 0.24 * s, 0.05 * s}), 0.050*s, 0.004, mat{rgb{2.6, 1.9, 0.6}, glow}, 0)
}

func campfire(int) *model {
	o := &model{}
	for i := range 9 {
		a := float64(i) * 2 * math.Pi / 9
		o.next()
		o.ball(V{0.24 * math.Cos(a), 0.04, 0.24 * math.Sin(a)}, V{0.055, 0.05, 0.05}, m("#7d7880", stone), 0)
	}
	for i := range 4 {
		a := float64(i) * 0.8
		o.next()
		d := V{0.17 * math.Cos(a), 0, 0.17 * math.Sin(a)}
		o.cone(V{0, 0.05, 0}.sub(d), V{0, 0.09, 0}.add(d), 0.030, 0.030, m("#4a3020", wood), 0)
	}
	fire(o, V{0, 0.08, 0}, 1.1)
	return o
}

func anvil(int) *model {
	o := &model{}
	o.next()
	o.cone(V{0, 0.02, 0}, V{0, 0.20, 0}, 0.17, 0.15, m("#6a4a30", wood), 0)
	o.next()
	c := m("#5a606c", metal)
	o.box(V{0, 0.38, 0}, V{0, 1, 0}, V{0.10, 0.03, 0.08}, 0.01, c, 0.03)
	o.box(V{0, 0.45, 0}, V{0, 1, 0}, V{0.06, 0.05, 0.05}, 0.01, c, 0.03)
	o.box(V{0, 0.53, 0}, V{0, 1, 0}, V{0.17, 0.040, 0.085}, 0.01, c, 0.02)
	o.cone(V{-0.15, 0.53, 0}, V{-0.34, 0.55, 0}, 0.055, 0.008, c, 0.02)
	o.next()
	o.cone(V{0.02, 0.60, 0.05}, V{0.20, 0.72, 0.10}, 0.016, 0.016, oak, 0)
	o.next()
	o.box(V{0.0, 0.60, 0.05}, V{0, 1, 0}, V{0.030, 0.028, 0.055}, 0.006, iron, 0)
	return o
}

func kettle(int) *model {
	o := &model{}
	o.next()
	for i := range 3 {
		a := float64(i)*2.09 + 0.5
		o.cone(V{0.30 * math.Cos(a), 0, 0.30 * math.Sin(a)}, V{0, 0.80, 0}, 0.018, 0.016, oak, 0)
	}
	fire(o, V{0, 0.02, 0}, 0.8)
	o.next()
	o.ball(V{0, 0.34, 0}, V{0.20, 0.17, 0.20}, m("#3a3a44", metal), 0)
	o.next()
	o.ring(V{0, 0.44, 0}, V{0, 1, 0}, 0.165, 0.024, iron, 0)
	o.next()
	o.ball(V{0, 0.455, 0}, V{0.150, 0.030, 0.150}, mat{hx("#6fd048").mul(1.2), glow}, 0)
	o.next()
	o.cone(V{0, 0.46, 0}, V{0, 0.80, 0}, 0.006, 0.006, iron, 0)
	return o
}

func altar(int) *model {
	o := &model{}
	c := m("#6e6678", stone)
	o.next()
	o.box(V{0, 0.17, 0}, V{0, 1, 0}, V{0.24, 0.17, 0.15}, 0.015, c, 0)
	o.next()
	o.box(V{0, 0.37, 0}, V{0, 1, 0}, V{0.31, 0.035, 0.20}, 0.012, m("#8a8296", stone), 0)
	o.next()
	o.box(V{0, 0.30, 0.205}, V{0, 1, 0}, V{0.10, 0.12, 0.008}, 0.006, m("#8a2030", cloth), 0)
	for _, x := range []float64{-0.24, 0.24} {
		candle(o, V{x, 0.41, 0.02}, 0.10)
	}
	o.next()
	o.ball(V{0, 0.47, 0.02}, V{0.055, 0.060, 0.060}, ivory, 0)
	return o
}

func bones(v int) *model {
	o := &model{}
	o.next()
	for i := range 5 {
		a := rnd(v, i) * math.Pi
		c := V{0.24 * rnd(v, i+9), 0.03, 0.18 * rnd(v, i+19)}
		d := V{0.11 * math.Cos(a), 0, 0.11 * math.Sin(a)}
		o.cone(c.sub(d), c.add(d), 0.017, 0.017, ivory, 0.01)
		o.ball(c.sub(d), V{0.028, 0.026, 0.028}, ivory, 0.01)
		o.ball(c.add(d), V{0.028, 0.026, 0.028}, ivory, 0.01)
	}
	o.next()
	o.ball(V{0.03, 0.095, 0.05}, V{0.080, 0.080, 0.085}, ivory, 0)
	o.next()
	for _, s := range []float64{1, -1} {
		o.ball(V{0.03 + 0.032*s, 0.10, 0.125}, V{0.022, 0.024, 0.02}, m("#140e14", cloth), 0)
	}
	return o
}

func stairs(up bool) *model {
	o := &model{}
	for i := range 5 {
		o.next()
		z := 0.30 - 0.15*float64(i)
		if up {
			h := 0.05 + 0.055*float64(i)
			o.box(V{0, h, z}, V{0, 1, 0}, V{0.36, h, 0.070}, 0.008, m("#9a92a2", stone), 0)
			continue
		}
		f := 1 - 0.19*float64(i)
		o.box(V{0, 0.012, 0.30 - z}, V{0, 1, 0}, V{0.36 - 0.02*float64(i), 0.012, 0.070}, 0.004, mat{hx("#9a92a2").mul(f * f), stone}, 0)
	}
	if !up { // Einfassung
		o.next()
		for _, s := range []float64{1, -1} {
			o.box(V{0.40 * s, 0.05, 0.30}, V{0, 1, 0}, V{0.04, 0.05, 0.42}, 0.01, m("#7a7284", stone), 0)
		}
	}
	return o
}

func riddle(int) *model {
	o := &model{}
	o.next()
	c := m("#7a7490", stone)
	for _, s := range []float64{1, -1} {
		o.box(V{0.27 * s, 0.38, 0}, V{0, 1, 0}, V{0.070, 0.38, 0.09}, 0.012, c, 0)
	}
	o.box(V{0, 0.80, 0}, V{0, 1, 0}, V{0.36, 0.07, 0.10}, 0.012, c, 0)
	o.next()
	o.box(V{0, 0.36, 0}, V{0, 1, 0}, V{0.20, 0.36, 0.035}, 0.01, m("#4a4664", stone), 0)
	o.next()
	o.ring(V{0, 0.42, 0.045}, V{0, 0, 1}, 0.105, 0.014, mat{hx("#ffb347").mul(1.8), glow}, 0)
	for i := range 3 {
		a := float64(i)*2.09 + 1.57
		o.cone(V{0, 0.42, 0.045}, V{0.10 * math.Cos(a), 0.42 + 0.10*math.Sin(a), 0.045}, 0.010, 0.010, mat{hx("#ffb347").mul(1.8), glow}, 0)
	}
	return o
}

func forge(int) *model {
	o := &model{}
	c := m("#6a6068", stone)
	o.next()
	o.box(V{0, 0.20, -0.05}, V{0, 1, 0}, V{0.32, 0.20, 0.20}, 0.02, c, 0)
	o.box(V{0, 0.66, -0.12}, V{0, 1, 0}, V{0.17, 0.30, 0.12}, 0.02, c, 0.06)
	o.next()
	o.box(V{0, 0.42, 0.04}, V{0, 1, 0}, V{0.22, 0.025, 0.11}, 0.01, mat{rgb{1.7, 0.5, 0.1}, glow}, 0)
	fire(o, V{0, 0.44, 0.03}, 0.7)
	return o
}

func well(int) *model {
	o := &model{}
	c := m("#928c98", stone)
	o.next()
	o.ring(V{0, 0.12, 0}, V{0, 1, 0}, 0.23, 0.065, c, 0)
	o.ring(V{0, 0.22, 0}, V{0, 1, 0}, 0.23, 0.060, c, 0.02)
	o.next()
	o.ball(V{0, 0.15, 0}, V{0.20, 0.03, 0.20}, m("#2f74a8", ice), 0)
	o.next()
	for _, s := range []float64{1, -1} {
		o.cone(V{0.25 * s, 0.15, 0}, V{0.25 * s, 0.68, 0}, 0.024, 0.022, oak, 0)
	}
	roof(o, 0.64, 0.33, 0.20, 0.17, m("#8a5a34", scale))
	return o
}

func board(int) *model {
	o := &model{}
	o.next()
	for _, s := range []float64{1, -1} {
		o.cone(V{0.24 * s, 0, 0}, V{0.24 * s, 0.70, 0}, 0.026, 0.024, oak, 0)
	}
	o.next()
	o.box(V{0, 0.46, 0}, V{0, 1, 0}, V{0.28, 0.17, 0.018}, 0.008, m("#8d6238", wood), 0)
	for i, p := range []V{{-0.14, 0.50, 0.03}, {0.04, 0.43, 0.03}, {0.16, 0.53, 0.03}} {
		o.next()
		o.box(p, V{0.12 * float64(i-1), 1, 0}, V{0.055, 0.070, 0.003}, 0.003, m("#efe6d0", cloth), 0)
	}
	return o
}

func grave(int) *model {
	o := &model{}
	o.next()
	o.ball(V{0, 0, 0.12}, V{0.20, 0.09, 0.26}, m("#5a4632", stone), 0)
	o.next()
	c := m("#94909c", stone)
	o.box(V{0, 0.24, -0.12}, V{0.05, 1, 0}, V{0.15, 0.24, 0.035}, 0.02, c, 0.02)
	o.ball(V{0.02, 0.46, -0.12}, V{0.165, 0.13, 0.055}, c, 0.02)
	o.next()
	o.box(V{0.01, 0.34, -0.065}, V{0.05, 1, 0}, V{0.012, 0.10, 0.006}, 0.004, m("#4a4654", stone), 0)
	o.box(V{0.015, 0.38, -0.065}, V{0.05, 1, 0}, V{0.055, 0.012, 0.006}, 0.004, m("#4a4654", stone), 0)
	return o
}

func tent(int) *model {
	o := &model{}
	c := m("#b0894e", cloth)
	for _, s := range []float64{1, -1} {
		o.next()
		p := o.box(V{0.19 * s, 0.26, 0}, V{-0.38 * s, 0.56, 0}, V{0.34, 0.33, 0.012}, 0.008, c, 0)
		p.front = V{0.56 * s, 0.38, 0}
	}
	o.next()
	o.box(V{0, 0.20, -0.20}, V{0, 1, 0}, V{0.10, 0.20, 0.01}, 0.005, m("#1a1418", cloth), 0)
	o.next()
	o.cone(V{0, 0, 0.35}, V{0, 0.60, 0.34}, 0.018, 0.016, oak, 0)
	o.cone(V{0, 0.555, -0.36}, V{0, 0.555, 0.38}, 0.016, 0.016, oak, 0)
	return o
}

func torch(int) *model {
	o := &model{}
	o.next()
	o.cone(V{0, 0, 0}, V{0, 0.26, 0.05}, 0.026, 0.034, oak, 0)
	o.next()
	o.ring(V{0, 0.24, 0.05}, V{0, 1, 0.2}, 0.040, 0.014, iron, 0)
	fire(o, V{0, 0.27, 0.05}, 0.75)
	return o
}

func menhir(v int) *model {
	o := &model{}
	o.next()
	c := m("#86828e", stone)
	o.cone(V{}, V{0.03, 0.55, 0}, 0.17, 0.11, c, 0).flat = 0.7
	o.next()
	g := mat{hx("#7fe0d0").mul(1.5), glow}
	o.ring(V{0.02, 0.42, 0.105}, V{0, 0.1, 1}, 0.050, 0.009, g, 0)
	o.cone(V{0.02, 0.16, 0.125}, V{0.02, 0.33, 0.115}, 0.009, 0.009, g, 0)
	return o
}

func shrooms(v int) *model {
	o := &model{}
	for i := range 4 {
		x, z, h := 0.22*rnd(v, i), 0.16*rnd(v, i+9), 0.13+0.05*rnd(v, i+19)
		o.next()
		o.cone(V{x, 0, z}, V{x, h, z}, 0.026, 0.020, m("#e4dcc8", skin), 0)
		o.next()
		o.ball(V{x, h + 0.01, z}, V{0.085, 0.055, 0.085}, m("#a03a90", skin), 0)
		o.next()
		o.ball(V{x + 0.03, h + 0.05, z + 0.04}, V{0.014, 0.012, 0.014}, mat{hx("#ffc0f0").mul(1.4), glow}, 0)
	}
	return o
}

func signpost(int) *model {
	o := &model{}
	o.next()
	o.cone(V{}, V{0, 0.75, 0}, 0.030, 0.026, oak, 0)
	o.next()
	o.box(V{0.13, 0.60, 0.03}, V{0, 1, 0}, V{0.17, 0.055, 0.014}, 0.008, m("#9a6a3c", wood), 0)
	o.box(V{-0.10, 0.46, 0.03}, V{0.05, 1, 0}, V{0.15, 0.050, 0.014}, 0.008, m("#9a6a3c", wood), 0)
	return o
}
