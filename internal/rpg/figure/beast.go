package figure

import "math"

// beast: Vierbeiner.
type beast struct {
	l, h     float64 // Rumpflänge, Schulterhöhe
	girth    float64
	leg      float64 // Dicke der Beine
	c, belly mat
	head     float64
	snout    float64
	ears     float64
	tail     float64 // Länge
	bushy    float64 // Dicke des Schwanzes
	mane     *mat
	tusks    bool
	hoof     bool
	eye      string
	glowEye  bool
	neck     float64 // Hals hoch (Pferd)
	bareTail bool
}

// quad baut den Vierbeiner; er schaut nach +z.
func quad(b beast, po Pose) *model {
	o := &model{}
	quadOn(o, b, po)
	return o
}

func quadOn(o *model, b beast, po Pose) (saddle V) {
	sw := math.Sin(po.Walk * 2 * math.Pi)
	g, l, y := b.girth, b.l/2, b.h
	lunge := 0.0
	if po.Strike > 0 {
		lunge = 0.10
	}
	o.next()
	hip, sh := V{0, y, -l}, V{0, y + 0.02, l*0.8 + lunge}
	o.ball(sh, V{g * 0.92, g * 1.12, g * 1.05}, b.c, 0.06)
	p := o.cone(hip, sh, g*0.70, g*0.92, b.c, 0.08)
	p.flat, p.front = 0.95, V{1, 0, 0}
	o.ball(hip.add(V{0, 0.01, 0}), V{g * 0.84, g * 1.0, g * 0.95}, b.c, 0.06)
	o.cone(hip.add(V{0, -g * 0.35, 0.1}), sh.add(V{0, -g * 0.45, 0}), g*0.5, g*0.66, b.belly, 0.06)
	for _, s := range []float64{1, -1} {
		o.ball(sh.add(V{g * 0.52 * s, -g * 0.10, 0}), V{g * 0.44, g * 0.92, g * 0.72}, b.c, 0.05)
		o.ball(hip.add(V{g * 0.46 * s, -g * 0.12, 0}), V{g * 0.46, g * 0.95, g * 0.86}, b.c, 0.05)
	}
	// Beine
	for i, f := range []V{{g * 0.62, 0, l*0.8 + lunge}, {-g * 0.62, 0, l*0.8 + lunge}, {g * 0.60, 0, -l}, {-g * 0.60, 0, -l}} {
		d := sw * 0.22 * b.h / 0.6
		if i == 1 || i == 2 {
			d = -d
		}
		if i == 0 && po.Walk == 0 {
			d = 0.03
		}
		foot := V{f.X * 1.05, 0.035, f.Z + d}
		up := V{f.X * 0.85, y - g*0.15, f.Z}
		kz := 0.05
		if i >= 2 {
			kz = -0.09
		}
		k := V{f.X, y * 0.48, f.Z + d*0.4 + kz*y/0.6}
		o.cone(up, k, b.leg*1.75, b.leg*0.95, b.c, 0.06)
		o.cone(k, foot.add(V{0, 0.03, -0.01}), b.leg*0.95, b.leg*0.75, b.c, 0.03)
		if b.hoof {
			o.next()
			o.cone(foot.add(V{0, -0.01, 0}), foot.add(V{0, 0.05, -0.01}), b.leg*1.15, b.leg*0.85, m("#241c1a", bone), 0)
			o.next()
		} else {
			o.ball(foot.add(V{0, 0, 0.03}), V{b.leg * 1.05, b.leg * 0.75, b.leg * 1.5}, b.c, 0.02)
		}
	}
	// Hals und Kopf
	h := b.head
	nk := sh.add(V{0, g*0.55 + 0.25*b.neck, g*0.75 + 0.05})
	hd := nk.add(V{0, h*0.55 + 0.30*b.neck, h*0.75 + 0.10*b.neck})
	o.next()
	o.cone(sh.add(V{0, g * 0.25, 0}), hd.add(V{0, 0, -h * 0.2}), g*0.86, h*0.80, b.c, 0.08)
	o.ball(hd, V{h * 0.82, h * 0.84, h * 0.95}, b.c, 0.05)
	sn := hd.add(V{0, -h*0.28 - 0.10*b.neck, h*0.80 + b.snout})
	o.cone(hd.add(V{0, -h * 0.12, h * 0.45}), sn, h*0.56, h*0.33, b.c, 0.06)
	o.cone(hd.add(V{0, -h * 0.42, h * 0.30}), sn.add(V{0, -h * 0.24, -h * 0.12}), h*0.38, h*0.18, b.belly, 0.03)
	for _, s := range []float64{1, -1} {
		if b.ears > 0 {
			e := hd.add(V{h * 0.50 * s, h * 0.55, -h * 0.15})
			q := o.cone(e, e.add(V{h * 0.18 * s, b.ears, -h * 0.05}), h*0.27, h*0.03, b.c, 0.02)
			q.flat, q.front = 0.5, V{0, 0, 1}
		} else {
			o.ball(hd.add(V{h * 0.66 * s, h * 0.62, -h * 0.25}), V{h * 0.36, h * 0.36, h * 0.12}, b.belly, 0.02)
		}
	}
	o.next()
	o.ball(sn.add(V{0, h * 0.10, h * 0.28}), V{h * 0.18, h * 0.14, h * 0.13}, m("#18121a", leather), 0)
	for _, s := range []float64{1, -1} {
		o.next()
		c := mat{hx(b.eye), scale}
		if b.glowEye {
			c = mat{hx(b.eye).mul(2.5), glow}
		}
		o.ball(hd.add(V{h * 0.50 * s, h * 0.22, h * 0.74}), V{h * 0.135, h * 0.105, h * 0.12}, c, 0)
		if b.tusks {
			o.next()
			t := sn.add(V{h * 0.24 * s, -h * 0.10, 0})
			o.cone(t, t.add(V{h * 0.20 * s, h * 0.18, h * 0.12}), h*0.10, h*0.08, ivory, 0.01)
			o.cone(t.add(V{h * 0.20 * s, h * 0.18, h * 0.12}), t.add(V{h * 0.16 * s, h * 0.62, h * 0.10}), h*0.08, h*0.01, ivory, 0.01)
		} else {
			o.next()
			t := sn.add(V{h * 0.17 * s, -h * 0.16, h * 0.16})
			o.cone(t, t.add(V{0, -h * 0.20, 0.0}), h*0.055, h*0.005, ivory, 0)
		}
	}
	// Schwanz
	o.next()
	tl := hip.add(V{0, g * 0.45, -g * 0.75})
	tm := tl.add(V{-b.tail * 0.30, -b.tail * 0.10, -b.tail * 0.38})
	te := tm.add(V{-b.tail * 0.34, -b.tail * 0.34, -b.tail * 0.20})
	tc := b.c
	if b.bareTail {
		tc = m("#c08a84", skin)
	}
	o.cone(tl, tm, b.bushy*0.6, b.bushy, tc, 0.03)
	o.cone(tm, te, b.bushy, b.bushy*0.25, tc, 0.03)
	if b.mane != nil {
		o.next()
		for i := range 7 {
			t := float64(i) / 6
			a := hd.add(V{0, h * 0.70, -h * 0.4}).lerp(hip.add(V{0, g * 0.9, 0.25}), t*0.8)
			o.cone(a, a.add(V{0, 0.09 * (1.3 - t), -0.09}), 0.06*(1.3-t*0.6), 0.012, *b.mane, 0.05)
		}
	}
	return hip.lerp(sh, 0.5).add(V{0, g * 0.9, 0})
}
