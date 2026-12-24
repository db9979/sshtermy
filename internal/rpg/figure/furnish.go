package figure

import "math"

// Möbel und Dinge im Ort. Gemalte Bilder (frei/land/…) gehen vor.

func init() {
	for id, f := range map[string]thing{
		"tisch": table, "bank": bench, "stuhl": chair, "bett": bed, "theke": counter, "kamin": hearth, "regal": shelf, "buecher": books,
		"kiste": crate, "webstuhl": loom, "saecke": sacks, "waffen": rack, "kerzen": candles, "banner": standard, "zaun": fence, "beet": garden,
		"heu": hay, "marktstand": stall, "karren": cart, "laterne": lantern, "holz": logs, "pfosten": post,
		"sockel_waffe": plinth("waffe"), "sockel_ruestung": plinth("ruestung"), "sockel_schmuck": plinth("schmuck"), "sockel_buch": plinth("buch"), "sockel_zu": plinth("zu"), "sockel_leer": plinth("leer"),
	} {
		things[id] = f
	}
}

var (
	plankM = m("#94683c", wood)
	darkM  = m("#5a3c26", wood)
	wickM  = mat{rgb{2.4, 1.5, 0.5}, glow}
)

// slab: Quader von der Mitte c mit halben Maßen s.
func (o *model) slab(c, s V, k mat) { o.next(); o.box(c, V{0, 1, 0}, s, 0.008, k, 0) }

func (o *model) legs(w, d, h, r float64, k mat) {
	for _, x := range []float64{-w, w} {
		for _, z := range []float64{-d, d} {
			o.next()
			o.cone(V{x, 0, z}, V{x, h, z}, r, r, k, 0)
		}
	}
}

func table(v int) *model {
	o := &model{}
	o.legs(0.38, 0.20, 0.36, 0.035, darkM)
	o.slab(V{0, 0.39, 0}, V{0.48, 0.035, 0.29}, plankM)
	o.next()
	o.cone(V{-0.2, 0.42, 0.05}, V{-0.2, 0.55, 0.05}, 0.05, 0.055, oak, 0)
	if v%2 == 0 {
		o.next()
		o.ball(V{0.16, 0.44, 0.02}, V{0.13, 0.02, 0.11}, m("#c8b890", stone), 0)
		o.next()
		o.ball(V{0.16, 0.48, 0.02}, V{0.07, 0.05, 0.06}, m("#b07838", skin), 0)
	} else {
		o.next()
		o.cone(V{0.18, 0.42, 0}, V{0.18, 0.56, 0}, 0.025, 0.022, ivory, 0)
		o.next()
		o.ball(V{0.18, 0.60, 0}, V{0.022, 0.045, 0.022}, wickM, 0)
	}
	return o
}

func bench(int) *model {
	o := &model{}
	o.legs(0.36, 0.09, 0.2, 0.035, darkM)
	o.slab(V{0, 0.23, 0}, V{0.45, 0.03, 0.14}, plankM)
	return o
}

func chair(int) *model {
	o := &model{}
	o.legs(0.14, 0.13, 0.24, 0.025, darkM)
	o.slab(V{0, 0.26, 0}, V{0.19, 0.025, 0.17}, plankM)
	o.slab(V{0, 0.48, -0.15}, V{0.18, 0.20, 0.02}, plankM)
	return o
}

func bed(v int) *model {
	o := &model{}
	quilt := m([]string{"#9a3a34", "#3a5a88", "#4a7448", "#8a6a34"}[((v%4)+4)%4], cloth)
	o.slab(V{0, 0.14, 0}, V{0.80, 0.12, 0.44}, darkM)
	o.slab(V{-0.80, 0.34, 0}, V{0.04, 0.34, 0.46}, oak)
	o.slab(V{0.80, 0.24, 0}, V{0.04, 0.24, 0.46}, oak)
	o.next()
	o.box(V{0, 0.29, 0}, V{0, 1, 0}, V{0.74, 0.04, 0.39}, 0.03, m("#e4dcc8", cloth), 0)
	o.next()
	o.box(V{0.18, 0.33, 0}, V{0, 1, 0}, V{0.54, 0.05, 0.42}, 0.03, quilt, 0)
	o.next()
	o.ball(V{-0.56, 0.38, 0}, V{0.15, 0.08, 0.27}, m("#f4eee0", cloth), 0)
	return o
}

func counter(int) *model {
	o := &model{}
	o.slab(V{0, 0.24, 0}, V{0.49, 0.24, 0.20}, oak)
	o.slab(V{0, 0.50, 0.02}, V{0.52, 0.03, 0.26}, plankM)
	for _, x := range []float64{-0.25, 0.25} {
		o.slab(V{x, 0.24, 0.20}, V{0.19, 0.17, 0.015}, darkM)
	}
	return o
}

// plinth: Podest einer Schatzkammer mit dem, was darauf liegt.
func plinth(what string) thing {
	return func(int) *model {
		o := &model{}
		s, gold := m("#7c746e", stone), m("#d8a838", metal)
		o.slab(V{0, 0.05, 0}, V{0.30, 0.05, 0.22}, s)
		o.slab(V{0, 0.32, 0}, V{0.20, 0.24, 0.15}, s)
		o.slab(V{0, 0.60, 0}, V{0.28, 0.05, 0.21}, s)
		switch what {
		case "waffe":
			o.slab(V{0, 0.95, 0}, V{0.035, 0.30, 0.012}, m("#c8d0d8", metal))
			o.slab(V{0, 1.24, 0}, V{0.13, 0.022, 0.022}, gold)
			o.slab(V{0, 1.34, 0}, V{0.022, 0.09, 0.022}, darkM)
		case "ruestung":
			o.next()
			o.ball(V{0, 0.88, 0}, V{0.20, 0.23, 0.13}, m("#a8b0b8", metal), 0)
			o.next()
			o.ball(V{0, 1.20, 0}, V{0.10, 0.12, 0.10}, m("#a8b0b8", metal), 0)
		case "schmuck":
			o.next()
			o.ball(V{0, 0.68, 0}, V{0.20, 0.06, 0.15}, m("#8a2030", cloth), 0)
			o.next()
			o.ring(V{0, 0.86, 0.02}, V{0, 0, 1}, 0.10, 0.018, gold, 0)
		case "buch":
			o.slab(V{0, 0.70, 0}, V{0.19, 0.045, 0.14}, m("#34508a", cloth))
			o.slab(V{0, 0.75, 0}, V{0.17, 0.015, 0.12}, m("#f0e8d0", cloth))
		case "zu":
			iron := m("#34343a", metal)
			for _, x := range []float64{-0.20, -0.07, 0.07, 0.20} {
				for _, z := range []float64{-0.14, 0.14} {
					o.slab(V{x, 0.92, z}, V{0.012, 0.27, 0.012}, iron)
				}
			}
			o.slab(V{0, 1.19, 0}, V{0.23, 0.02, 0.17}, iron)
		}
		return o
	}
}

func hearth(int) *model {
	o := &model{}
	s := m("#7c746e", stone)
	o.slab(V{-0.48, 0.45, 0}, V{0.14, 0.45, 0.24}, s)
	o.slab(V{0.48, 0.45, 0}, V{0.14, 0.45, 0.24}, s)
	o.slab(V{0, 0.45, -0.18}, V{0.36, 0.45, 0.05}, m("#1a1412", stone))
	o.slab(V{0, 0.94, 0.02}, V{0.66, 0.06, 0.29}, darkM)
	o.slab(V{0, 1.30, -0.08}, V{0.38, 0.32, 0.17}, s)
	fire(o, V{0, 0.04, 0}, 1.4)
	return o
}

func shelving(fill func(o *model, x, y float64, n int)) *model {
	o := &model{}
	o.slab(V{0, 0.70, -0.08}, V{0.46, 0.70, 0.02}, darkM)
	for _, x := range []float64{-0.46, 0.46} {
		o.slab(V{x, 0.70, 0.02}, V{0.03, 0.72, 0.13}, oak)
	}
	n := 0
	for _, y := range []float64{0.06, 0.42, 0.78, 1.14, 1.41} {
		o.slab(V{0, y, 0.02}, V{0.46, 0.022, 0.13}, oak)
		if y < 1.4 {
			for x := -0.36; x < 0.4; x += 0.12 {
				fill(o, x, y+0.02, n)
				n++
			}
		}
	}
	return o
}

func shelf(v int) *model {
	return shelving(func(o *model, x, y float64, n int) {
		c := []string{"#a8763c", "#5c7c8c", "#b8a888", "#8a4a34", "#6c8a54"}[(n*3+v)%5]
		if (n+v)%4 == 3 {
			return
		}
		o.next()
		o.cone(V{x, y, 0.05}, V{x, y + 0.13 + 0.03*float64(n%3), 0.05}, 0.05, 0.03, m(c, stone), 0)
	})
}

func books(v int) *model {
	return shelving(func(o *model, x, y float64, n int) {
		for k := range 2 {
			c := []string{"#8a3434", "#34508a", "#3c7048", "#8a6a2c", "#5c3c70", "#7a5a40"}[(n*5+k*2+v)%6]
			h := 0.11 + 0.02*float64((n+k)%3)
			o.slab(V{x + 0.055*float64(k), y + h, 0.05}, V{0.023, h, 0.08}, m(c, cloth))
		}
	})
}

func crate(int) *model {
	o := &model{}
	o.slab(V{0, 0.19, 0}, V{0.34, 0.19, 0.21}, plankM)
	o.slab(V{0, 0.41, 0}, V{0.36, 0.045, 0.23}, oak)
	for _, x := range []float64{-0.24, 0.24} {
		o.slab(V{x, 0.24, 0.005}, V{0.03, 0.22, 0.235}, iron)
	}
	o.slab(V{0, 0.33, 0.235}, V{0.045, 0.06, 0.015}, gold)
	return o
}

func loom(int) *model {
	o := &model{}
	o.legs(0.45, 0.16, 1.05, 0.035, oak)
	o.slab(V{0, 1.05, 0}, V{0.50, 0.04, 0.05}, darkM)
	o.slab(V{0, 0.40, 0.14}, V{0.50, 0.04, 0.05}, darkM)
	o.slab(V{0, 0.72, 0.08}, V{0.38, 0.32, 0.01}, m("#e0d8c4", cloth))
	o.slab(V{0, 0.52, 0.10}, V{0.38, 0.12, 0.015}, m("#a8443c", cloth))
	o.slab(V{0, 0.58, 0.115}, V{0.38, 0.02, 0.012}, gold)
	return o
}

func sacks(v int) *model {
	o := &model{}
	c := m("#b09468", cloth)
	for i, p := range []V{{-0.22, 0, 0}, {0.20, 0, -0.04}, {0.02, 0, 0.14}} {
		h := 0.24 + 0.03*rnd(v, i)
		o.next()
		o.ball(V{p.X, h * 0.8, p.Z}, V{0.18, h, 0.15}, c, 0.04)
		o.cone(V{p.X, h * 1.6, p.Z}, V{p.X, h*1.6 + 0.10, p.Z}, 0.05, 0.08, c, 0.04)
		o.next()
		o.ring(V{p.X, h*1.6 + 0.03, p.Z}, V{0, 1, 0}, 0.06, 0.014, darkM, 0)
	}
	return o
}

func rack(int) *model {
	o := &model{}
	o.legs(0.42, 0.08, 0.95, 0.035, oak)
	o.slab(V{0, 0.82, 0.05}, V{0.48, 0.035, 0.04}, darkM)
	o.slab(V{0, 0.22, 0.08}, V{0.48, 0.035, 0.05}, darkM)
	for i, x := range []float64{-0.28, 0, 0.28} {
		o.next()
		if i == 1 { // Axt
			o.cone(V{x, 0.16, 0.12}, V{x, 1.12, 0.10}, 0.024, 0.024, oak, 0)
			o.slab(V{x + 0.08, 0.98, 0.11}, V{0.10, 0.12, 0.02}, iron)
			continue
		}
		o.slab(V{x, 0.62, 0.12}, V{0.035, 0.42, 0.012}, m("#b0b8c4", metal))
		o.slab(V{x, 1.02, 0.12}, V{0.11, 0.022, 0.025}, gold)
		o.next()
		o.cone(V{x, 1.03, 0.12}, V{x, 1.20, 0.12}, 0.022, 0.022, darkM, 0)
	}
	return o
}

func candles(int) *model {
	o := &model{}
	o.next()
	o.cone(V{0, 0, 0}, V{0, 0.05, 0}, 0.15, 0.10, gold, 0)
	o.cone(V{0, 0.04, 0}, V{0, 0.80, 0}, 0.025, 0.025, gold, 0)
	o.cone(V{-0.18, 0.80, 0}, V{0.18, 0.80, 0}, 0.02, 0.02, gold, 0)
	for _, x := range []float64{-0.18, 0, 0.18} {
		o.next()
		o.cone(V{x, 0.80, 0}, V{x, 0.98, 0}, 0.03, 0.028, ivory, 0)
		o.next()
		o.ball(V{x, 1.04, 0}, V{0.026, 0.06, 0.026}, wickM, 0)
	}
	return o
}

func standard(v int) *model {
	o := &model{}
	c := m([]string{"#2f5f9a", "#9a3030", "#3c7a4c"}[((v%3)+3)%3], cloth)
	o.next()
	o.cone(V{0, 0, 0}, V{0, 0.05, 0}, 0.16, 0.12, darkM, 0)
	o.cone(V{0, 0, 0}, V{0, 1.45, 0}, 0.028, 0.024, oak, 0)
	o.cone(V{-0.27, 1.36, 0.02}, V{0.27, 1.36, 0.02}, 0.022, 0.022, oak, 0)
	o.slab(V{0, 0.95, 0.04}, V{0.23, 0.40, 0.012}, c)
	o.next()
	o.ball(V{0, 1.0, 0.055}, V{0.11, 0.13, 0.015}, gold, 0)
	return o
}

func fence(int) *model {
	o := &model{}
	for i := range 5 {
		x := -0.44 + 0.22*float64(i)
		o.next()
		o.cone(V{x, 0, 0}, V{x, 0.46 + 0.03*float64(i%2), 0}, 0.045, 0.032, plankM, 0)
	}
	for _, y := range []float64{0.17, 0.34} {
		o.slab(V{0, y, -0.03}, V{0.54, 0.028, 0.018}, oak)
	}
	return o
}

func garden(v int) *model {
	o := &model{}
	o.next()
	for _, z := range []float64{-0.22, 0.02, 0.26} {
		o.ball(V{0, 0.01, z}, V{0.48, 0.06, 0.09}, m("#4a3424", fur), 0.03)
	}
	leaf := m([]string{"#5c9a3c", "#7aa83c", "#4a8a50"}[((v%3)+3)%3], foliage)
	fruit := m([]string{"#e0803a", "#b83a4a", "#d8c84a"}[((v%3)+3)%3], skin)
	for i := range 9 {
		x, z := -0.32+0.32*float64(i%3), -0.22+0.24*float64(i/3)
		o.next()
		o.ball(V{x, 0.12, z}, V{0.10, 0.09, 0.08}, leaf, 0.02)
		o.next()
		o.ball(V{x + 0.04, 0.11, z + 0.06}, V{0.038, 0.038, 0.034}, fruit, 0)
	}
	return o
}

func hay(int) *model {
	o := &model{}
	c := m("#d0aa50", foliage)
	o.next()
	o.ball(V{0, 0.12, 0}, V{0.46, 0.34, 0.30}, c, 0.06)
	o.ball(V{0.06, 0.36, 0}, V{0.28, 0.26, 0.22}, c, 0.06)
	o.next()
	o.cone(V{0.40, 0, 0.20}, V{0.16, 0.78, 0.18}, 0.018, 0.018, darkM, 0)
	return o
}

func stall(v int) *model {
	o := &model{}
	o.legs(0.70, 0.26, 1.15, 0.035, oak)
	o.slab(V{0, 0.36, 0.10}, V{0.72, 0.05, 0.26}, plankM)
	o.slab(V{0, 0.18, 0.30}, V{0.70, 0.17, 0.02}, darkM)
	a := m([]string{"#b83a30", "#2f6a9a", "#4a8a44"}[((v%3)+3)%3], cloth)
	for i := range 6 {
		c := a
		if i%2 == 1 {
			c = m("#ece4d0", cloth)
		}
		o.next()
		o.box(V{-0.67 + 0.268*float64(i), 1.22, 0.06}, V{0, 0.85, 0.52}, V{0.134, 0.03, 0.42}, 0.01, c, 0).front = V{0, -0.52, 0.85}
	}
	for i := range 10 {
		c := []string{"#c84a34", "#d8a83c", "#6a9a3c"}[i/4%3]
		o.next()
		o.ball(V{-0.55 + 0.12*float64(i), 0.46, 0.14 + 0.05*float64(i%2)}, V{0.06, 0.055, 0.06}, m(c, skin), 0)
	}
	return o
}

func cart(int) *model {
	o := &model{}
	o.slab(V{0, 0.38, 0}, V{0.46, 0.04, 0.26}, plankM)
	o.slab(V{0, 0.50, 0.25}, V{0.46, 0.09, 0.02}, oak)
	o.slab(V{0, 0.50, -0.25}, V{0.46, 0.09, 0.02}, oak)
	o.next()
	o.cone(V{0.42, 0.38, 0.14}, V{0.80, 0.16, 0.14}, 0.028, 0.024, oak, 0)
	o.next()
	o.ring(V{-0.08, 0.24, 0.31}, V{0, 0, 1}, 0.21, 0.030, darkM, 0)
	for i := range 3 {
		a := float64(i) * math.Pi / 3
		o.cone(V{-0.08 - 0.2*math.Cos(a), 0.24 - 0.2*math.Sin(a), 0.31}, V{-0.08 + 0.2*math.Cos(a), 0.24 + 0.2*math.Sin(a), 0.31}, 0.016, 0.016, darkM, 0)
	}
	o.next()
	o.ball(V{-0.12, 0.50, 0}, V{0.30, 0.17, 0.20}, m("#d0aa50", foliage), 0)
	return o
}

func lantern(int) *model {
	o := &model{}
	o.next()
	o.cone(V{0, 0, 0}, V{0, 1.30, 0}, 0.05, 0.035, darkM, 0)
	o.cone(V{0, 1.26, 0}, V{0.22, 1.34, 0}, 0.024, 0.02, darkM, 0)
	o.next()
	o.box(V{0.22, 1.12, 0}, V{0, 1, 0}, V{0.065, 0.09, 0.065}, 0.01, wickM, 0)
	o.next()
	o.cone(V{0.22, 1.21, 0}, V{0.22, 1.32, 0}, 0.11, 0.015, iron, 0)
	o.slab(V{0.22, 1.02, 0}, V{0.08, 0.018, 0.08}, iron)
	return o
}

func logs(int) *model {
	o := &model{}
	for row, n := range []int{4, 3, 2} {
		for i := range n {
			x := (float64(i) - float64(n-1)/2) * 0.22
			y := 0.11 + 0.19*float64(row)
			o.next()
			o.cone(V{x, y, -0.22}, V{x, y, 0.24}, 0.105, 0.105, m("#6a4a30", wood), 0)
			o.next()
			o.ball(V{x, y, 0.33}, V{0.082, 0.082, 0.02}, m("#d0a870", wood), 0)
		}
	}
	return o
}

func post(int) *model {
	o := &model{}
	o.next()
	o.cone(V{0, 0, 0}, V{0, 0.68, 0}, 0.07, 0.055, plankM, 0)
	o.next()
	o.ring(V{0, 0.56, 0}, V{0, 1, 0}, 0.068, 0.018, iron, 0)
	return o
}
