package figure

// Häuser im Ortsplan: ein Feld ist eine Einheit breit, von vorn und steiler
// von oben gesehen als die Figuren, damit der Grundriss auf die Felder passt.

const (
	townPitch = 0.62
	houseDeep = 0.98 // halbe Tiefe
	wallH     = 0.66 // halbe Wandhöhe
)

// Building malt ein Haus der Breite w (Felder). door ist die Tür, gemessen
// von der Mitte; front: Tür zum Betrachter, sonst liegt sie hinten.
func Building(kind string, w int, door float64, front bool, v int, px float64) Pic {
	o := building(kind, float64(w)/2-0.10, door, front, v)
	o.lift = mapLift
	img, x, y := o.render(view{yaw: 0, pitch: townPitch, px: px})
	return Pic{Img: img, X: x, Y: y}
}

func building(kind string, w, door float64, front bool, v int) *model {
	o := &model{}
	d, h := houseDeep, wallH
	wall, beam := m("#e0cfa8", stone), m("#4e3526", wood)
	tiles := m([]string{"#5e2f22", "#553824", "#4a3e32", "#5a2f28", "#434230"}[((v%5)+5)%5], scale)
	timber := true
	switch kind {
	case "tempel":
		wall, tiles, timber = m("#c8c4bc", stone), m("#3a4656", scale), false
	case "schmiede":
		wall, tiles, timber = m("#7c746e", stone), m("#33302f", scale), false
	case "gildenhaus":
		wall, tiles, timber = m("#a8988a", stone), m("#36422f", scale), false
	case "turm":
		wall, tiles, timber = m("#8a8494", stone), m("#33294e", scale), false
	case "taverne":
		tiles = m("#6a3520", scale)
	case "laden":
		tiles = m("#33463f", scale)
	}
	lamp := mat{rgb{1.25, 0.82, 0.32}, glow}
	o.next()
	o.box(V{0, h, 0}, V{0, 1, 0}, V{w, h, d}, 0.02, wall, 0)
	// Sockel aus Stein
	o.next()
	o.box(V{0, 0.07, 0}, V{0, 1, 0}, V{w + 0.03, 0.08, d + 0.03}, 0.02, m("#77716c", stone), 0)
	if timber {
		o.next()
		n := int(w*2/0.9) + 1
		for i := range n + 1 {
			x := -w + 2*w*float64(i)/float64(n)
			o.cone(V{x, 0.1, d + 0.01}, V{x, 2 * h, d + 0.01}, 0.045, 0.045, beam, 0)
		}
		for _, y := range []float64{h, 2*h - 0.04} {
			o.cone(V{-w, y, d + 0.01}, V{w, y, d + 0.01}, 0.040, 0.040, beam, 0)
		}
		o.cone(V{-w, 0.12, d + 0.005}, V{-w + 2*w/float64(n), h, d + 0.005}, 0.032, 0.032, beam, 0)
		o.cone(V{w, 0.12, d + 0.005}, V{w - 2*w/float64(n), h, d + 0.005}, 0.032, 0.032, beam, 0)
	}
	// Tür und Fenster
	if front {
		o.next()
		o.box(V{door, 0.36, d}, V{0, 1, 0}, V{0.24, 0.36, 0.05}, 0.02, m("#4a2f1f", wood), 0)
		o.next()
		o.ball(V{door + 0.14, 0.36, d + 0.06}, V{0.03, 0.03, 0.03}, gold, 0)
		o.next()
		o.box(V{door, 0.03, d + 0.16}, V{0, 1, 0}, V{0.32, 0.04, 0.14}, 0.02, m("#8a847c", stone), 0)
	}
	for x := -w + 0.5; x < w-0.3; x += 0.95 {
		if front && x > door-0.5 && x < door+0.5 {
			continue
		}
		o.next()
		o.box(V{x, h * 1.25, d}, V{0, 1, 0}, V{0.17, 0.17, 0.03}, 0.01, lamp, 0)
		o.next()
		o.cone(V{x, h*1.25 - 0.17, d + 0.04}, V{x, h*1.25 + 0.17, d + 0.04}, 0.018, 0.018, beam, 0)
		o.cone(V{x - 0.17, h * 1.25, d + 0.04}, V{x + 0.17, h * 1.25, d + 0.04}, 0.018, 0.018, beam, 0)
	}
	rh := 0.80
	if kind == "tempel" {
		rh = 0.95
	}
	roof(o, 2*h-0.02, w+0.12, d+0.09, rh, tiles)
	o.next()
	o.cone(V{-w - 0.14, 2*h - 0.06 + rh, 0}, V{w + 0.14, 2*h - 0.06 + rh, 0}, 0.05, 0.05, mat{tiles.c.mul(0.75), wood}, 0)
	// Zwerchgiebel zur Straße: bricht die lange Dachfläche
	gable := func(x, g float64) {
		y, z := 2*h-0.10, d+0.02
		o.next()
		for i := range 6 {
			t := float64(i) / 6
			o.box(V{x, y + g*0.95*(t+0.08), z - 0.45}, V{0, 1, 0}, V{g * (1 - t), g * 0.09, 0.45}, 0.005, wall, 0)
		}
		for _, s := range []float64{1, -1} {
			o.next()
			q := o.box(V{x + s*g*0.56, y + g*0.50, z - 0.42}, V{-s, 1, 0}, V{g * 0.80, g * 0.80, 0.03}, 0.01, tiles, 0)
			q.front = V{s, 1, 0}
			q.s = V{0.52, g * 0.80, 0.03}
		}
		o.next()
		o.box(V{x, y + g*0.30, z + 0.01}, V{0, 1, 0}, V{0.13, 0.15, 0.02}, 0.01, lamp, 0)
		o.next()
		o.cone(V{x, y + g*0.30 - 0.15, z + 0.04}, V{x, y + g*0.30 + 0.15, z + 0.04}, 0.016, 0.016, beam, 0)
	}
	if kind != "tempel" && kind != "turm" {
		if front {
			gable(door, 0.55)
		} else {
			gable(-w*0.45, 0.50)
		}
	}
	top := 2*h + rh
	chimney := func(x float64, hot bool) {
		o.next()
		o.box(V{x, top - 0.1, -0.35}, V{0, 1, 0}, V{0.17, 0.42, 0.17}, 0.02, m("#6f686a", stone), 0)
		c := m("#1c1818", stone)
		if hot {
			c = mat{rgb{2.0, 0.6, 0.12}, glow}
		}
		o.next()
		o.box(V{x, top + 0.32, -0.35}, V{0, 1, 0}, V{0.11, 0.02, 0.11}, 0.01, c, 0)
	}
	side := door + 0.62
	if side > w-0.2 {
		side = door - 0.62
	}
	switch kind {
	case "taverne":
		chimney(w*0.55, false)
		o.next()
		o.cone(V{side, 0.92, d}, V{side, 0.92, d + 0.42}, 0.03, 0.03, iron, 0)
		o.next()
		o.box(V{side, 0.70, d + 0.30}, V{0, 1, 0}, V{0.16, 0.15, 0.03}, 0.02, m("#a8783c", wood), 0)
		o.next()
		o.cone(V{-w + 0.3, 0, d + 0.3}, V{-w + 0.3, 0.42, d + 0.3}, 0.17, 0.17, oak, 0)
		o.ring(V{-w + 0.3, 0.12, d + 0.3}, V{0, 1, 0}, 0.175, 0.018, iron, 0)
		o.ring(V{-w + 0.3, 0.32, d + 0.3}, V{0, 1, 0}, 0.175, 0.018, iron, 0)
	case "schmiede":
		chimney(-w*0.5, true)
		o.next()
		o.box(V{side, 0.16, d + 0.35}, V{0, 1, 0}, V{0.12, 0.16, 0.12}, 0.02, oak, 0)
		o.next()
		o.box(V{side, 0.38, d + 0.35}, V{0, 1, 0}, V{0.24, 0.07, 0.10}, 0.02, iron, 0)
	case "laden":
		o.next() // Markise
		for i := range 7 {
			c := m("#a83c34", cloth)
			if i%2 == 1 {
				c = m("#d8d0bc", cloth)
			}
			o.box(V{door - 0.75 + 0.25*float64(i), 0.95, d + 0.26}, V{0, 0.75, 0.66}, V{0.125, 0.03, 0.28}, 0.01, c, 0).front = V{0, -0.66, 0.75}
		}
		o.next()
		o.box(V{side, 0.14, d + 0.28}, V{0, 1, 0}, V{0.20, 0.14, 0.16}, 0.02, oak, 0)
		o.next()
		for i := range 4 {
			o.ball(V{side - 0.11 + 0.075*float64(i), 0.30, d + 0.28}, V{0.05, 0.05, 0.05}, m("#b84a30", skin), 0)
		}
	case "tempel":
		o.next()
		o.box(V{0, top + 0.05, 0.1}, V{0, 1, 0}, V{0.26, 0.42, 0.26}, 0.02, wall, 0)
		o.next()
		o.cone(V{0, top + 0.45, 0.1}, V{0, top + 1.75, 0.1}, 0.34, 0.02, tiles, 0)
		o.next()
		o.ball(V{0, top + 1.78, 0.1}, V{0.07, 0.07, 0.07}, gold, 0)
		o.next()
		o.ball(V{0, top + 0.12, 0.37}, V{0.11, 0.15, 0.03}, lamp, 0)
	case "turm":
		o.next()
		o.cone(V{0, 1, -0.1}, V{0, top + 1.0, -0.1}, 0.62, 0.55, wall, 0)
		o.next()
		o.cone(V{0, top + 1.0, -0.1}, V{0, top + 2.9, -0.1}, 0.72, 0.02, tiles, 0)
		o.next()
		o.ball(V{0, top + 0.72, 0.44}, V{0.10, 0.16, 0.05}, mat{rgb{0.7, 0.55, 1.6}, glow}, 0)
	case "gildenhaus":
		o.next()
		for _, s := range []float64{-1, 1} {
			o.box(V{s * (w - 0.35), 0.66, d + 0.06}, V{0, 1, 0}, V{0.15, 0.34, 0.015}, 0.01, m("#2f4f7a", cloth), 0)
		}
		o.next()
		o.cone(V{0, top, 0}, V{0, top + 0.9, 0}, 0.03, 0.02, oak, 0)
		o.next()
		o.box(V{0.27, top + 0.72, 0}, V{0, 1, 0}, V{0.25, 0.15, 0.015}, 0.01, m("#b08a30", cloth), 0)
	default:
		chimney(w*0.5, false)
	}
	return o
}
