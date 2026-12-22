package figure

import "math"

// Dinge, die eine Art Gewölbe ausmachen (game/vaults.go).

func init() {
	for id, f := range map[string]thing{
		"tropfstein": dripstone, "eiskristall": func(v int) *model { return spikes(v, mat{hx("#a8dcff").mul(1.15), glow}, m("#8cc0ec", stone)) },
		"glutstein":   func(v int) *model { return spikes(v, mat{rgb{2.0, 0.55, 0.10}, glow}, m("#3a302e", stone)) },
		"leuchtpilze": glowcaps, "stuetze": strut, "lore": minecart, "saeule": pillar, "feuerschale": brazier,
		"schaedelberg": skulls, "wurzeln": roots, "sarg": coffin,
	} {
		things[id] = f
	}
}

// dripstone: Tropfsteine, vom Boden aufgewachsen.
func dripstone(v int) *model {
	o := &model{}
	c := m("#9a8c7c", stone)
	o.next()
	for i := range 5 {
		x, z := 0.30*rnd(v, i), 0.16*rnd(v, i+9)
		h := 0.30 + 0.16*rnd(v, i+19)
		if i == 0 {
			x, z, h = 0, 0, 0.78+0.14*rnd(v, 30)
		}
		o.cone(V{x, 0, z}, V{x + 0.03*rnd(v, i+40), h, z}, 0.06+h*0.13, 0.012, c, 0.04)
	}
	return o
}

// spikes: Kristalle, die aus dem Boden brechen.
func spikes(v int, bright, dark mat) *model {
	o := &model{}
	for i := range 6 {
		a := float64(i)*1.05 + 0.4*rnd(v, i)
		q := 0.13 * boolf(i > 0)
		h := 0.62 - 0.07*float64(i) + 0.08*rnd(v, i+9)
		b := V{q * math.Cos(a) * 1.5, 0, q * math.Sin(a)}
		k := dark
		if i%2 == 0 {
			k = bright
		}
		o.next()
		o.cut(b, b.add(V{math.Cos(a) * 0.22 * boolf(i > 0), h, math.Sin(a) * 0.10 * boolf(i > 0)}), 0.085, 0.008, 5, k, 0)
	}
	return o
}

func glowcaps(v int) *model {
	o := &model{}
	for i := range 5 {
		x, z, h := 0.26*rnd(v, i), 0.16*rnd(v, i+9), 0.17+0.09*rnd(v, i+19)
		o.next()
		o.cone(V{x, 0, z}, V{x, h, z}, 0.022, 0.016, m("#c4dcd8", skin), 0)
		o.next()
		o.ball(V{x, h, z}, V{0.085, 0.045, 0.085}, mat{rgb{0.25, 1.25, 1.10}, glow}, 0)
	}
	return o
}

// strut: Türstock im Stollen.
func strut(int) *model {
	o := &model{}
	for _, s := range []float64{-1, 1} {
		o.next()
		o.box(V{0.40 * s, 0.50, 0}, V{0, 1, 0}, V{0.055, 0.50, 0.055}, 0.01, oak, 0)
		o.next()
		o.cone(V{0.38 * s, 0.70, 0}, V{0.18 * s, 0.94, 0}, 0.032, 0.032, oak, 0)
	}
	o.next()
	o.box(V{0, 1.00, 0}, V{0, 1, 0}, V{0.50, 0.065, 0.07}, 0.01, m("#8a6038", wood), 0)
	return o
}

func minecart(v int) *model {
	o := &model{}
	o.next()
	o.box(V{0, 0.30, 0}, V{0, 1, 0}, V{0.30, 0.16, 0.19}, 0.02, m("#6a4a30", wood), 0)
	o.next()
	for _, y := range []float64{0.18, 0.44} {
		o.box(V{0, y, 0}, V{0, 1, 0}, V{0.315, 0.022, 0.205}, 0.01, iron, 0)
	}
	for _, x := range []float64{-0.19, 0.19} {
		o.next()
		o.ring(V{x, 0.09, 0.20}, V{0, 0, 1}, 0.07, 0.025, iron, 0)
	}
	ore := []mat{gold, m("#6fb0c8", stone), m("#8c8490", stone)}[v%3]
	for i := range 6 {
		o.next()
		o.ball(V{0.22 * rnd(v, i), 0.47, 0.10 * rnd(v, i+9)}, V{0.08, 0.07, 0.07}, ore, 0)
	}
	return o
}

// pillar: Säule der Zwergenhalle mit Messingringen.
func pillar(int) *model {
	o := &model{}
	c := m("#6f8a80", stone)
	o.next()
	o.box(V{0, 0.08, 0}, V{0, 1, 0}, V{0.32, 0.08, 0.30}, 0.02, c, 0)
	o.next()
	o.cut(V{0, 0.14, 0}, V{0, 1.55, 0}, 0.23, 0.21, 8, c, 0)
	o.next()
	o.box(V{0, 1.62, 0}, V{0, 1, 0}, V{0.32, 0.10, 0.30}, 0.02, c, 0)
	for _, y := range []float64{0.24, 0.85, 1.46} {
		o.next()
		o.ring(V{0, y, 0}, V{0, 1, 0}, 0.225, 0.028, gold, 0)
	}
	return o
}

func brazier(int) *model {
	o := &model{}
	for i := range 3 {
		a := float64(i)*2*math.Pi/3 + 0.5
		o.next()
		o.cone(V{0.17 * math.Cos(a), 0, 0.17 * math.Sin(a)}, V{0.05 * math.Cos(a), 0.40, 0.05 * math.Sin(a)}, 0.022, 0.022, iron, 0)
	}
	o.next()
	o.cone(V{0, 0.36, 0}, V{0, 0.48, 0}, 0.10, 0.20, gold, 0)
	fire(o, V{0, 0.48, 0}, 0.9)
	return o
}

func skulls(v int) *model {
	o := &model{}
	n := 0
	for row, k := range []int{4, 3, 2, 1} {
		for i := range k {
			x := (float64(i)-float64(k-1)/2)*0.17 + 0.02*rnd(v, n)
			y, z := 0.08+0.13*float64(row), 0.08-0.05*float64(row)
			o.next()
			o.ball(V{x, y, z}, V{0.082, 0.080, 0.085}, ivory, 0)
			o.next()
			for _, s := range []float64{1, -1} {
				o.ball(V{x + 0.032*s, y + 0.005, z + 0.075}, V{0.022, 0.024, 0.02}, m("#140e14", cloth), 0)
			}
			n++
		}
	}
	return o
}

func roots(v int) *model {
	o := &model{}
	c := m("#5a4630", wood)
	for i := range 7 {
		o.next()
		a := V{0.34 * rnd(v, i), 1.05 + 0.1*rnd(v, i+5), -0.05}
		b := a.add(V{0.14 * rnd(v, i+9), -0.45, 0.06})
		e := b.add(V{0.18 * rnd(v, i+19), -0.35 - 0.2*rnd(v, i+29), 0.10})
		o.cone(a, b, 0.040, 0.028, c, 0.02)
		o.cone(b, e, 0.028, 0.008, c, 0.02)
	}
	return o
}

func coffin(v int) *model {
	o := &model{}
	c := m([]string{"#8a8694", "#78828c", "#94887c"}[v%3], stone)
	o.next()
	o.box(V{0, 0.16, 0}, V{0, 1, 0}, V{0.42, 0.16, 0.20}, 0.02, c, 0)
	o.next()
	o.box(V{0.03, 0.36, 0.01}, V{0.05, 1, 0}, V{0.45, 0.05, 0.23}, 0.02, c, 0)
	o.next()
	o.box(V{0.02, 0.42, 0.01}, V{0.05, 1, 0}, V{0.26, 0.015, 0.035}, 0.005, gold, 0)
	o.box(V{0.12, 0.43, 0.01}, V{0.05, 1, 0}, V{0.035, 0.015, 0.11}, 0.005, gold, 0)
	return o
}
