package figure

import "math"

func (r *rig) headParts() {
	b, c, h := r.b, r.skul, r.hr
	at := func(x, y, z float64) V { return c.add(V{x * h, y * h, z * h}) }
	if b.torso == "gerippe" || b.hat == "schaedel" {
		r.next()
		r.ball(at(0, 0.12, -0.05), V{0.86 * h, 0.90 * h, 0.95 * h}, b.skin, 0.03)
		r.ball(at(0, -0.55, 0.38), V{0.50 * h, 0.38 * h, 0.46 * h}, b.skin, 0.03)
		hole := m("#140e14", cloth)
		r.next()
		for _, s := range []float64{1, -1} {
			r.ball(at(0.34*s, -0.02, 0.74), V{0.25 * h, 0.25 * h, 0.22 * h}, hole, 0)
			if b.eye != "" {
				r.next()
				g := hx(b.eye)
				r.ball(at(0.34*s, -0.02, 0.93), V{0.09 * h, 0.09 * h, 0.06 * h}, mat{g.mul(2.6), glow}, 0)
				r.next()
			}
		}
		r.next()
		r.ball(at(0, -0.36, 0.80), V{0.09 * h, 0.13 * h, 0.10 * h}, hole, 0)
		r.next()
		for i := range 5 { // Zähne
			r.box(at((float64(i)-2)*0.15, -0.74, 0.78-0.05*math.Abs(float64(i)-2)), V{0, 1, 0}, V{0.05 * h, 0.10 * h, 0.04 * h}, 0.01*h, ivory, 0)
		}
		return
	}
	sk := b.skin
	r.next()
	r.ball(at(0, 0.12, 0), V{0.78 * h, 0.96 * h, 0.92 * h}, sk, 0.03)
	jaw := 1.0
	if b.ears == 3 {
		jaw = 1.22
	}
	r.ball(at(0, -0.46, 0.24), V{0.58 * h * jaw, 0.46 * h, 0.58 * h}, sk, 0.045) // Kiefer
	for _, s := range []float64{1, -1} {
		r.ball(at(0.44*s, -0.14, 0.52), V{0.26 * h, 0.22 * h, 0.24 * h}, sk, 0.03)         // Wangen
		r.cone(at(0.10*s, 0.27, 0.86), at(0.52*s, 0.24, 0.66), 0.105*h, 0.085*h, sk, 0.02) // Brauen
	}
	if b.snout > 0 {
		r.cone(at(0, -0.20, 0.55), at(0, -0.28, 0.75+b.snout), 0.44*h, 0.28*h, sk, 0.05)
		r.next()
		r.ball(at(0, -0.14, 0.98+b.snout), V{0.14 * h, 0.10 * h, 0.09 * h}, m("#1c1418", leather), 0)
	} else {
		n := 0.10
		if b.nose > 0 {
			n = b.nose
		}
		r.cone(at(0, 0.14, 0.86), at(0, -0.17, 0.95+n), 0.075*h, 0.105*h*(0.7+n), sk, 0.03)
	}
	r.next() // Augenhöhlen
	for _, s := range []float64{1, -1} {
		r.ball(at(0.33*s, 0.07, 0.745), V{0.215 * h, 0.130 * h, 0.13 * h}, mat{sk.c.mul(0.40), sk.k}, 0)
	}
	// Augen
	for _, s := range []float64{1, -1} {
		r.next()
		if b.eyeGlow {
			z := 0.80
			if sk.k == fur || sk.k == warty {
				z = 0.90 // sonst verschwinden sie im Fell
			}
			r.ball(at(0.33*s, 0.08, z), V{0.110 * h, 0.070 * h, 0.09 * h}, mat{hx(b.eye).mul(2.2), glow}, 0)
			continue
		}
		r.ball(at(0.33*s, 0.06, 0.78), V{0.135 * h, 0.075 * h, 0.12 * h}, eyeW, 0)
		r.next()
		e := b.eye
		if e == "" {
			e = "#3a2a20"
		}
		r.ball(at(0.32*s, 0.06, 0.865), V{0.062 * h, 0.072 * h, 0.06 * h}, m(e, skin), 0)
	}
	// Mund
	if b.snout == 0 && b.beard == "" {
		r.next()
		r.cone(at(-0.20, -0.52, 0.76), at(0.20, -0.52, 0.76), 0.035*h, 0.035*h, mat{sk.c.mul(0.35).add(rgb{0.05, 0, 0}), skin}, 0)
	}
	r.next()
	for _, s := range []float64{1, -1} {
		switch b.ears {
		case 1:
			p := r.cone(at(0.78*s, 0.02, 0), at(1.45*s, 0.52, -0.28), 0.17*h, 0.03*h, sk, 0)
			p.flat, p.front = 0.5, V{0, 0, 1}
		case 2:
			r.next()
			hn := m("#4a3a34", bone)
			r.cone(at(0.45*s, 0.72, 0.35), at(0.82*s, 1.25, 0.15), 0.17*h, 0.12*h, hn, 0.03)
			r.cone(at(0.82*s, 1.25, 0.15), at(0.70*s, 1.75, -0.05), 0.12*h, 0.02*h, hn, 0.03)
		case 3:
			r.ball(at(0.86*s, 0.02, 0), V{0.12 * h, 0.24 * h, 0.16 * h}, sk, 0)
			r.next()
			r.cone(at(0.30*s, -0.60, 0.74), at(0.36*s, -0.24, 0.90), 0.075*h, 0.02*h, ivory, 0)
			r.next()
		case 4:
			p := r.cone(at(0.50*s, 0.70, 0), at(0.78*s, 1.45, -0.05), 0.25*h, 0.04*h, sk, 0)
			p.flat, p.front = 0.5, V{0, 0, 1}
		default:
			r.ball(at(0.84*s, 0.0, 0), V{0.10 * h, 0.20 * h, 0.15 * h}, sk, 0)
		}
	}
	covered := b.hat == "kapuze" || b.hat == "helm" || b.hat == "visier"
	if b.hair != "" {
		hr := m(b.hair, fur)
		r.next()
		if !covered && b.hat != "spitzhut" {
			r.ball(at(0, 0.34, -0.12), V{0.95 * h, 0.82 * h, 0.96 * h}, hr, 0.03)
			r.ball(at(0.28, 0.74, 0.52), V{0.46 * h, 0.24 * h, 0.34 * h}, hr, 0.04)
			r.ball(at(-0.38, 0.68, 0.48), V{0.34 * h, 0.26 * h, 0.32 * h}, hr, 0.04)
		}
		if b.long && !(b.hat == "visier") {
			for _, s := range []float64{1, -1} {
				z := -0.05
				if covered {
					z = 0.35
				}
				r.cone(at(0.76*s, 0.30, z), at(0.86*s, -1.10, z+0.10), 0.27*h, 0.18*h, hr, 0.05)
			}
			if !covered {
				p := r.cone(at(0, 0.10, -0.45), at(0, -1.40, -0.55), 0.72*h, 0.50*h, hr, 0.05)
				p.flat, p.front = 0.6, V{0, 0, 1}
			}
		} else if !covered {
			r.ball(at(0, -0.10, -0.42), V{0.82 * h, 0.62 * h, 0.62 * h}, hr, 0.05)
		}
		r.next()
		for _, s := range []float64{1, -1} { // Augenbrauen
			r.cone(at(0.14*s, 0.27, 0.99), at(0.52*s, 0.31, 0.78), 0.050*h, 0.035*h, hr, 0)
		}
	}
	if b.beard != "" {
		br := m(b.beard, fur)
		r.next()
		r.ball(at(0, -0.60, 0.46), V{0.66 * h, 0.44 * h, 0.52 * h}, br, 0.05)
		r.cone(at(0, -0.72, 0.60), at(0, -1.75, 0.62), 0.48*h, 0.14*h, br, 0.06)
		for _, s := range []float64{1, -1} {
			r.cone(at(0.06*s, -0.34, 1.02), at(0.42*s, -0.50, 0.84), 0.115*h, 0.06*h, br, 0.03)
		}
	}
}

func (r *rig) hat() {
	b, c, h, k := r.b, r.skul, r.hr, r.b.hatC
	at := func(x, y, z float64) V { return c.add(V{x * h, y * h, z * h}) }
	tr := b.trimOr(gold)
	if tr.k == glow {
		tr = gold
	}
	if b.mh.trim != nil {
		tr = *b.mh.trim
	}
	if b.mh.lvl > 1 {
		tr = b.mh.rune(0)
	}
	r.next()
	switch b.hat {
	case "spitzhut":
		p := r.cone(at(0, 0.50, 0.02), at(0, 0.56, 0.02), 1.75*h, 1.70*h, k, 0)
		*p = part{shape: shBall, a: at(0, 0.52, 0.04), b: at(0, 0.52, 0.04).add(V{0.06, 1, -0.12}), s: V{1.72 * h, 0.13 * h, 1.62 * h}, m: k, g: p.g, k: 0.05}
		r.cone(at(0, 0.55, 0), at(0.06, 1.45, -0.10), 0.92*h, 0.52*h, k, 0.05)
		r.cone(at(0.06, 1.45, -0.10), at(0.34, 2.15, -0.25), 0.50*h, 0.24*h, k, 0.05)
		r.cone(at(0.34, 2.15, -0.25), at(0.85, 2.45, -0.25), 0.23*h, 0.05*h, k, 0.05)
		r.next()
		r.ring(at(0, 0.72, 0), V{0.05, 1, -0.05}, 0.90*h, 0.10*h, tr, 0)
		r.next()
		r.box(at(0, 0.76, 0.98), V{0, 1, -0.2}, V{0.16 * h, 0.15 * h, 0.05 * h}, 0.02*h, gold, 0)
	case "kapuze":
		p := r.ball(at(0, 0.18, -0.30), V{1.08 * h, 1.14 * h, 0.98 * h}, k, 0.05)
		_ = p
		r.cone(at(0, 0.90, -0.35), at(0, 1.05, -0.95), 0.50*h, 0.12*h, k, 0.10)
		q := r.ring(at(0, 0.10, 0.52), V{0, 0.25, 1}, 0.90*h, 0.20*h, k, 0.05)
		_ = q
		s := r.cut(at(0, -1.70, 0.02), at(0, -0.62, -0.06), 1.45*h, 0.78*h, 0, k, 0.05) // Gugel
		s.flat, s.front, s.folds, s.nf = 0.72, V{0, 0, 1}, 0.10*h, 7
		r.next()
		s = r.ring(at(0, -1.70, 0.02), V{0, 1, 0}, 1.44*h, 0.060*h, tr, 0)
		s.flat, s.front = 0.72, V{0, 0, 1}
	case "helm", "lederkappe":
		r.ball(at(0, 0.32, -0.04), V{1.00 * h, 0.92 * h, 1.02 * h}, k, 0.02)
		r.next()
		r.ring(at(0, 0.36, 0), V{0, 1, -0.08}, 0.97*h, 0.095*h, tr, 0)
		if b.hat == "helm" {
			r.next()
			r.cone(at(0, 0.45, 1.00), at(0, -0.18, 1.12), 0.10*h, 0.08*h, k, 0) // Nasal
			r.cone(at(0, 1.05, 0.55), at(0, 1.05, -0.60), 0.09*h, 0.09*h, k, 0.03)
			for _, s := range []float64{1, -1} {
				r.next()
				p := r.cone(at(0.88*s, 0.15, 0.05), at(0.76*s, -0.55, 0.30), 0.24*h, 0.16*h, k, 0.02)
				p.flat, p.front = 0.5, V{1, 0, 0}
			}
		}
	case "visier":
		r.ball(at(0, 0.08, 0), V{1.04 * h, 1.16 * h, 1.10 * h}, k, 0.03)
		r.cone(at(0, -0.45, 0.2), at(0, -0.85, 0.25), 0.80*h, 0.62*h, k, 0.05)
		r.cone(at(0, -0.10, 0.75), at(0, -0.42, 1.16), 0.45*h, 0.20*h, k, 0.10)
		r.next()
		sl := black
		if b.eyeGlow {
			sl = mat{hx(b.eye).mul(2.4), glow}
		}
		for _, s := range []float64{1, -1} {
			r.cone(at(0.12*s, 0.22, 1.17), at(0.66*s, 0.24, 0.98), 0.085*h, 0.075*h, sl, 0)
		}
		r.next()
		if b.c2.c != (rgb{}) { // Helmbusch
			for i := range 6 {
				t := float64(i) / 5
				a := at(0, 1.20-0.2*t*t, 0.45-1.35*t)
				r.cone(a, a.add(V{0, 0.48 * h * (1 - 0.4*t), -0.22 * h}), 0.15*h, 0.13*h, mat{b.c2.c, fur}, 0.05)
			}
		}
	case "flamme":
		for i := range 7 {
			a := float64(i) * 0.9
			q := at(0.5*math.Sin(a), 0.80, 0.5*math.Cos(a)-0.1)
			r.cone(q, q.add(V{0.10 * h * math.Sin(a*2), (0.7 + 0.3*math.Sin(a*3)) * h, -0.1 * h}), 0.24*h, 0.02*h, flameM, 0.05)
		}
	case "stirnreif":
		reif, _, _ := b.mh.or(gold, gold, gold)
		gem := mat{hx("#5cc8ff").mul(1.8), glow}
		if b.mh.lvl > 0 {
			gem = b.mh.rune(0)
		}
		if b.mh.lvl > 2 { // Zacken wie eine Krone
			for i := range 7 {
				a := (float64(i) - 3) * 0.42
				p := at(0.95*math.Sin(a), 0.50, 0.95*math.Cos(a))
				r.cone(p, p.add(V{0, (0.50 - 0.07*math.Abs(float64(i)-3)) * h, 0}), 0.085*h, 0.012*h, reif, 0.01)
			}
		}
		r.ring(at(0, 0.45, 0), V{0, 1, -0.1}, 0.95*h, 0.075*h, reif, 0)
		r.next()
		r.ball(at(0, 0.52, 0.98), V{0.12 * h, 0.15 * h, 0.09 * h}, gem, 0)
	case "krone":
		r.ring(at(0, 0.62, 0), V{0, 1, -0.05}, 0.92*h, 0.12*h, gold, 0)
		for i := range 8 {
			a := float64(i) * math.Pi / 4
			p := at(0.92*math.Sin(a), 0.70, 0.92*math.Cos(a))
			r.cone(p, p.add(V{0.05 * h * math.Sin(a), 0.52 * h, 0.05 * h * math.Cos(a)}), 0.12*h, 0.02*h, gold, 0.02)
		}
	case "federhut":
		p := r.ball(at(0, 0.55, 0), V{1.45 * h, 0.12 * h, 1.35 * h}, k, 0.05)
		p.b = p.a.add(V{0.18, 1, 0})
		r.ball(at(0, 0.80, 0), V{0.88 * h, 0.52 * h, 0.88 * h}, k, 0.05)
		r.next()
		q := r.cone(at(0.70, 0.85, 0.30), at(1.45, 1.75, -0.75), 0.17*h, 0.09*h, m("#f0e0a0", fur), 0)
		q.flat = 0.4
	case "kranz":
		for i := range 14 {
			a := float64(i) * math.Pi / 7
			p := at(0.93*math.Sin(a), 0.50+0.06*float64(i%2), 0.93*math.Cos(a))
			q := r.ball(p, V{0.15 * h, 0.26 * h, 0.08 * h}, m([]string{"#7fae45", "#547f35"}[i%2], leather), 0.01)
			q.b = p.add(V{math.Cos(a), 0.7, -math.Sin(a)})
		}
	case "rabe": // Rabenmaske
		r.ball(at(0, 0.16, -0.10), V{1.06 * h, 1.12 * h, 1.02 * h}, k, 0.05)
		r.cone(at(0, 0.02, 0.70), at(0, -0.42, 2.05), 0.42*h, 0.05*h, m("#2c2a30", leather), 0.02)
		r.next()
		for _, s := range []float64{1, -1} {
			r.ball(at(0.36*s, 0.16, 0.92), V{0.15 * h, 0.15 * h, 0.10 * h}, mat{hx("#ff5040").mul(2.2), glow}, 0)
		}
	case "maske":
		r.ball(at(0, 0.02, 0.20), V{0.84 * h, 1.02 * h, 0.86 * h}, m("#ece6da", metal), 0)
		r.next()
		for _, s := range []float64{1, -1} {
			r.ball(at(0.34*s, 0.10, 0.93), V{0.19 * h, 0.09 * h, 0.12 * h}, black, 0)
		}
		r.next()
		r.ball(at(0, 0.25, -0.30), V{1.08 * h, 1.16 * h, 0.95 * h}, k, 0.03)
	}
}
