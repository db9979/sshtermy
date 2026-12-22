package figure

import "math"

// arm: Waffe in die rechte, Schild oder Fokus in die linke Hand.
func (r *rig) arm() {
	b := r.b
	h, u := r.haR.add(V{0, 0.01, 0.03}), r.gripUp
	// eigenes Metall, eigene Beschläge, eigenes Holz (worn.go)
	steelM, ironM := steel, iron
	steel, gold, oak := b.mw.or(steel, gold, oak)
	keen := mat{steel.c, edge}
	iron := iron
	if b.mw.main != nil {
		iron = *b.mw.main
	}
	side := u.cross(V{0, 0, 1}).unit() // Richtung der Schneide
	at := func(t, s float64) V { return h.add(u.mul(t)).add(side.mul(s)) }
	blade := func(from, to, w float64, mt mat) {
		p := r.cone(at(from, 0), at(to-0.08, 0), w, w*0.82, mt, 0.01)
		p.flat, p.front = 0.28, V{0, 0, 1}
		q := r.cone(at(to-0.08, 0), at(to, 0), w*0.82, 0.004, mt, 0.01)
		q.flat, q.front = 0.28, V{0, 0, 1}
	}
	mark := func(t0, t1, wide float64, round bool) { r.runed(b.mw, at, u, t0, t1, wide, round) }
	hilt := func(w float64) {
		r.next()
		r.cone(at(-0.10, 0), at(0.06, 0), 0.020, 0.020, hide, 0)
		r.ball(at(-0.12, 0), V{0.032, 0.032, 0.032}, gold, 0)
		r.next()
		r.cone(at(0.07, -w), at(0.07, w), 0.020, 0.020, gold, 0)
		r.next()
	}
	shaft := func(a, z, w float64) {
		r.next()
		r.cone(at(a, 0), at(z, 0), w, w*0.9, oak, 0)
		r.next()
	}
	axe := func(t, w float64, both bool) {
		for _, s := range []float64{1, -1} {
			if s < 0 && !both {
				r.box(at(t, -0.05), u, V{0.04, 0.035, 0.03}, 0.008, iron, 0)
				continue
			}
			r.next()
			p := r.cone(at(t, 0.01*s), at(t, w*0.80*s), 0.034, w*0.66, keen, 0)
			p.flat, p.front = 0.13, V{0, 0, 1}
			r.next() // dunkles Blatt, nur die Schneide ist blank
			p = r.cone(at(t, 0.01*s), at(t, w*0.62*s), 0.036, w*0.56, iron, 0)
			p.flat, p.front = 0.20, V{0, 0, 1}
			r.next()
			r.ball(at(t, w*0.42*s), V{0.022, 0.022, 0.045}, gold, 0)
		}
	}
	switch b.weapon {
	case "schwert":
		hilt(0.10)
		blade(0.09, 0.80, 0.040, keen)
		mark(0.14, 0.62, 0.011, false)
	case "kurz":
		hilt(0.065)
		blade(0.09, 0.46, 0.036, keen)
		mark(0.12, 0.36, 0.010, false)
	case "gross":
		hilt(0.14)
		blade(0.09, 1.10, 0.056, keen)
		mark(0.14, 0.90, 0.015, false)
	case "degen":
		hilt(0.05)
		r.ring(at(0.05, 0), u, 0.055, 0.010, gold, 0)
		r.next()
		blade(0.09, 0.88, 0.022, keen)
		mark(0.12, 0.70, 0.007, false)
	case "saebel":
		hilt(0.06)
		for i := range 5 {
			t := float64(i) / 5
			f := func(t float64) V { return at(0.09+0.66*t, 0.10*t*t) }
			p := r.cone(f(t), f(t+0.2), 0.040-0.012*t, 0.040-0.012*(t+0.2)-boolf(i == 4)*0.02, keen, 0.015)
			p.flat, p.front = 0.28, V{0, 0, 1}
		}
	case "axt":
		shaft(-0.18, 0.56, 0.022)
		axe(0.46, 0.18, false)
		mark(0.12, 0.38, 0.022, true)
	case "grossaxt":
		shaft(-0.42, 0.80, 0.026)
		axe(0.66, 0.24, true)
		mark(0.16, 0.54, 0.026, true)
	case "hammer":
		shaft(-0.28, 0.56, 0.026)
		r.box(at(0.56, 0), side, V{0.085, 0.15, 0.080}, 0.015, iron, 0)
		r.next()
		r.ring(at(0.56, 0.10), side, 0.095, 0.014, gold, 0)
		r.ring(at(0.56, -0.10), side, 0.095, 0.014, gold, 0)
		mark(0.10, 0.42, 0.026, true)
	case "keule":
		r.next()
		r.cone(at(-0.14, 0), at(0.62, 0), 0.028, 0.095, oak, 0)
		r.next()
		for i := range 5 {
			a := float64(i) * 1.26
			p := at(0.40+0.05*float64(i), 0)
			d := side.mul(math.Cos(a)).add(V{0, 0, math.Sin(a)})
			r.cone(p.add(d.mul(0.06)), p.add(d.mul(0.14)), 0.018, 0.003, iron, 0)
		}
	case "stern", "flegel":
		top := 0.48
		shaft(-0.16, top, 0.024)
		mark(0.10, 0.40, 0.024, true)
		c := at(0.60, 0)
		if b.weapon == "flegel" {
			c = at(top, 0).add(V{-0.14, -0.10, 0.06})
			r.cone(at(top, 0), c, 0.012, 0.012, iron, 0)
		}
		r.ball(c, V{0.085, 0.085, 0.085}, iron, 0)
		for i := range 10 {
			a, e := float64(i)*2.4, float64(i)/4.5-1
			q := math.Sqrt(max(0, 1-e*e))
			d := V{q * math.Cos(a), e, q * math.Sin(a)}
			r.cone(c.add(d.mul(0.07)), c.add(d.mul(0.135)), 0.020, 0.002, steel, 0)
		}
	case "speer":
		shaft(-0.62, 0.86, 0.020)
		blade(0.86, 1.12, 0.045, keen)
		mark(0.40, 0.80, 0.020, true)
	case "hellebarde":
		shaft(-0.68, 0.92, 0.023)
		blade(0.92, 1.18, 0.034, keen)
		mark(0.30, 0.70, 0.023, true)
		axe(0.80, 0.19, false)
	case "sense", "sichel":
		t, l := 0.92, 0.55
		if b.weapon == "sichel" {
			t, l = 0.12, 0.34
			shaft(-0.12, t, 0.024)
		} else {
			shaft(-0.68, t, 0.024)
		}
		for i := range 6 {
			f := func(k float64) V { a := k * 2.2; return at(t+l*0.45*math.Sin(a), l*0.62*(1-math.Cos(a))) }
			k := float64(i) / 6
			p := r.cone(f(k), f(k+0.167), 0.040*(1-k*0.8), 0.040*(1-(k+0.167)*0.85), keen, 0.01)
			p.flat, p.front = 0.3, V{0, 0, 1}
		}
	case "stab", "runenstab", "sternenstab":
		shaft(-0.66, 0.86, 0.026)
		g := map[string]string{"stab": "#8fd0ff", "runenstab": "#ff9a4a", "sternenstab": "#ffe680"}[b.weapon]
		stone := mat{hx(g).mul(1.7), glow}
		if b.mw.lvl > 0 {
			stone = b.mw.rune(0)
		}
		for i := range 4 { // Krallen um den Stein
			a := float64(i)*math.Pi/2 + 0.6
			d := side.mul(math.Cos(a)).add(V{0, 0, math.Sin(a)})
			p, q := at(0.84, 0), at(0.94, 0).add(d.mul(0.085))
			r.cone(p, q, 0.026, 0.020, oak, 0.02)
			r.cone(q, at(1.06, 0).add(d.mul(0.045)), 0.020, 0.008, oak, 0.02)
		}
		r.next()
		r.ball(at(0.97, 0), V{0.066, 0.078, 0.066}, stone, 0)
		mark(0.30, 0.76, 0.026, true)
	case "bogen", "langbogen", "komposit":
		l := map[string]float64{"bogen": 0.42, "langbogen": 0.62, "komposit": 0.50}[b.weapon]
		r.next()
		f := func(k float64) V { return at(l*k, 0.16*(1-k*k)-0.03) }
		for i := range 8 {
			k := -1 + float64(i)/4
			t := 0.024 - 0.012*math.Abs(k)
			r.cone(f(k), f(k+0.25), t, 0.024-0.012*math.Abs(k+0.25), oak, 0.01)
		}
		if b.mw.lvl > 0 {
			r.next()
			for i := range 6 {
				k := -0.75 + 0.3*float64(i)
				if b.mw.lvl > 1 || i == 2 || i == 3 {
					r.ring(f(k), f(k+0.05).sub(f(k)), 0.024, 0.008, b.mw.rune(i), 0)
				}
			}
		}
		r.next()
		sinew := m("#efe8d8", cloth)
		if b.mw.lvl > 2 {
			sinew = b.mw.rune(0)
		}
		r.cone(f(-1), f(1), 0.0055, 0.0055, sinew, 0)
	case "armbrust":
		r.next()
		d := V{-0.1, 0.12, 1}.unit()
		r.cone(h.sub(d.mul(0.10)), h.add(d.mul(0.34)), 0.036, 0.030, oak, 0)
		c := h.add(d.mul(0.30))
		r.next()
		for _, s := range []float64{1, -1} {
			r.cone(c, c.add(V{0.24 * s, 0.03, -0.09}), 0.022, 0.012, steel, 0.01)
		}
		r.next()
		r.cone(h.add(V{0, 0.045, 0}), h.add(d.mul(0.44)).add(V{0, 0.045, 0}), 0.010, 0.010, ivory, 0)
	case "schleuder":
		r.next()
		p := h.add(V{-0.06, -0.24, 0.05})
		r.cone(h, p, 0.012, 0.010, hide, 0)
		r.next()
		r.ball(p, V{0.045, 0.040, 0.045}, m("#8a8a90", stone), 0)
	case "peitsche":
		r.next()
		q := h
		for i := range 8 {
			n := q.add(V{-0.05 * math.Cos(float64(i)), -0.10 + 0.03*float64(i), 0.06 * math.Sin(float64(i)*0.8)})
			r.cone(q, n, 0.018-0.001*float64(i), 0.016-0.001*float64(i), hide, 0.01)
			q = n
		}
	}
	// linke Hand
	c := r.haL.add(V{0.04, 0.04, 0.07})
	face := V{0.35, 0.05, 1}.unit()
	disc := func(s V, mt, rim mat, round bool) {
		r.next()
		if round {
			p := r.ball(c, V{s.X, 0.045, s.X}, mt, 0)
			p.b = c.add(face)
			r.next()
			r.ring(c, face, s.X, 0.022, rim, 0)
			r.next()
			r.ball(c.add(face.mul(0.045)), V{0.062, 0.062, 0.045}, rim, 0)
			return
		}
		up := V{0, 1, 0}
		p := r.box(c, up, V{s.X + 0.018, s.Y + 0.018, 0.012}, 0.02, rim, 0)
		p.front = face
		r.next()
		p = r.box(c.add(face.mul(0.020)), up, V{s.X - 0.012, s.Y - 0.012, 0.012}, 0.02, mt, 0)
		p.front = face
		r.next()
		p = r.box(c.add(face.mul(0.040)), up, V{0.016, s.Y - 0.02, 0.008}, 0.008, rim, 0)
		p.front = face
		p = r.box(c.add(face.mul(0.040)).add(V{0, s.Y * 0.25, 0}), up, V{s.X - 0.03, 0.016, 0.008}, 0.008, rim, 0)
		p.front = face
	}
	own := func(a, t mat) (mat, mat) {
		a, t, _ = b.mo.or(a, t, t)
		return a, t
	}
	defer func() { // leuchtende Zeichen auf dem Schild
		w, h := 0.0, 0.0
		switch b.off {
		case "holzschild", "rundschild":
			w, h = 0.135, 0.135
		case "turmschild":
			w, h = 0.105, 0.21
		}
		if b.mo.lvl == 0 || w == 0 {
			return
		}
		side := V{0, 1, 0}.cross(face).unit()
		r.next()
		n := 4 + 4*boolf(b.mo.lvl > 1)
		for i := range int(n) {
			a := float64(i)/n*2*math.Pi + math.Pi/4
			p := c.add(side.mul(w * math.Cos(a))).add(V{0, h * math.Sin(a), 0}).add(face.mul(0.046))
			r.ball(p, V{0.013, 0.017, 0.013}, b.mo.rune(i), 0)
		}
	}()
	switch b.off {
	case "holzschild":
		a, t := own(m("#8d5c33", wood), ironM)
		disc(V{0.20, 0, 0}, a, t, true)
	case "rundschild":
		a, t := own(m("#a83232", metal), steelM)
		disc(V{0.21, 0, 0}, a, t, true)
	case "turmschild":
		c.Y -= 0.08
		a, t := own(m("#3b63a8", metal), steelM)
		disc(V{0.17, 0.30, 0}, a, t, false)
	case "schwarzschild":
		c.Y -= 0.05
		disc(V{0.16, 0.26, 0}, m("#2a2432", metal), iron, false)
	case "fokuskristall":
		r.next()
		p := c.add(V{0, 0.13, 0.02})
		q := mat{hx("#6fd2ff").mul(1.6), glow}
		if b.mo.lvl > 0 {
			q = b.mo.rune(0)
		}
		r.cone(p, p.add(V{0, 0.09, 0}), 0.055, 0.004, q, 0)
		r.cone(p, p.add(V{0, -0.07, 0}), 0.055, 0.004, mat{q.c.mul(0.7), glow}, 0)
	case "zauberbuch":
		r.next()
		p := r.box(c.add(V{0, 0.05, 0}), V{0, 1, -0.5}, V{0.115, 0.095, 0.028}, 0.008, m("#7a2f5a", leather), 0)
		p.front = V{0.3, 0.5, 1}
		r.next()
		p = r.box(c.add(V{0.012, 0.055, 0}), V{0, 1, -0.5}, V{0.110, 0.088, 0.018}, 0.006, ivory, 0)
		p.front = V{0.3, 0.5, 1}
	case "laterne":
		lamp := mat{rgb{2.4, 1.6, 0.6}, glow}
		if b.mo.lvl > 1 {
			lamp = b.mo.rune(0)
		}
		r.next()
		p := c.add(V{0, -0.13, 0})
		r.ring(p.add(V{0, 0.10, 0}), V{0, 0, 1}, 0.040, 0.009, iron, 0)
		r.cut(p.add(V{0, 0.05, 0}), p.add(V{0, 0.10, 0}), 0.064, 0.020, 6, iron, 0)
		r.cut(p.add(V{0, -0.085, 0}), p.add(V{0, -0.055, 0}), 0.064, 0.064, 6, iron, 0)
		for i := range 6 {
			a := float64(i) * math.Pi / 3
			d := V{0.056 * math.Cos(a), 0, 0.056 * math.Sin(a)}
			r.cone(p.add(d).add(V{0, -0.06, 0}), p.add(d).add(V{0, 0.05, 0}), 0.006, 0.006, iron, 0)
		}
		r.next()
		r.ball(p, V{0.046, 0.058, 0.046}, lamp, 0)
	}
}
