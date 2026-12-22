package figure

import "math"

// Gegner, Personen und Helden als Baupläne. Kennungen wie in gegner.json.

func pm(v mat) *mat { return &v }

var (
	flesh  = m("#d9a884", skin)
	pale   = m("#b9b4a4", skin)
	grey   = m("#5a5a64", cloth)
	brownC = m("#5a4028", cloth)
	blackC = m("#24202c", cloth)
	bootsD = m("#3a2a20", leather)
)

type maker func(Pose) *model

func hum(b build) maker { return func(p Pose) *model { return human(b, p) } }
func qua(b beast) maker { return func(p Pose) *model { return quad(b, p) } }

var enemies = map[string]maker{
	// Tiere
	"ratte":        qua(beast{l: 0.46, h: 0.27, girth: 0.150, leg: 0.026, c: m("#6b5a4c", fur), belly: m("#a08c7c", fur), head: 0.115, snout: 0.09, tail: 0.75, bushy: 0.020, eye: "#ff4030", glowEye: true, bareTail: true}),
	"wolf":         qua(beast{l: 0.68, h: 0.62, girth: 0.185, leg: 0.046, c: m("#74777f", fur), belly: m("#bdbbb6", fur), head: 0.165, snout: 0.14, ears: 0.15, tail: 0.55, bushy: 0.075, eye: "#ffb020", glowEye: true}),
	"wildhund":     qua(beast{l: 0.60, h: 0.54, girth: 0.150, leg: 0.040, c: m("#8a6238", fur), belly: m("#c8a878", fur), head: 0.145, snout: 0.13, ears: 0.09, tail: 0.45, bushy: 0.035, eye: "#e0a030"}),
	"frostfuchs":   qua(beast{l: 0.50, h: 0.42, girth: 0.135, leg: 0.032, c: m("#dfe9f2", fur), belly: m("#ffffff", fur), head: 0.130, snout: 0.11, ears: 0.16, tail: 0.62, bushy: 0.100, eye: "#4fc0ff", glowEye: true}),
	"frostwolf":    qua(beast{l: 0.76, h: 0.70, girth: 0.215, leg: 0.052, c: m("#a9c4da", fur), belly: m("#eef6fc", fur), head: 0.185, snout: 0.15, ears: 0.17, tail: 0.6, bushy: 0.090, eye: "#40d0ff", glowEye: true, mane: pm(m("#e8f4ff", ice))}),
	"keiler":       qua(beast{l: 0.62, h: 0.52, girth: 0.235, leg: 0.044, c: m("#4e3a2c", fur), belly: m("#6b5340", fur), head: 0.200, snout: 0.17, ears: 0.10, tail: 0.20, bushy: 0.016, eye: "#d03020", tusks: true, hoof: true, mane: pm(m("#2a1e18", fur))}),
	"nachtmahr":    qua(beast{l: 0.84, h: 0.98, girth: 0.225, leg: 0.050, c: m("#262230", fur), belly: m("#1c1822", fur), head: 0.175, snout: 0.22, ears: 0.12, tail: 0.75, bushy: 0.080, eye: "#ff5a20", glowEye: true, hoof: true, neck: 1, mane: pm(flameM)}),
	"kuestenkrebs": crab, "gruftspinne": spider(1, "#3a3040", "#ff3040", false), "spinnenmutter": spider(1.7, "#4a2438", "#ffcc30", true),
	"sumpfnatter": serpent(1, m("#5f7a3a", scale), m("#c8c070", scale), false), "lindwurm": serpent(1.75, m("#7a3a2c", scale), m("#a8743c", leather), true),
	"gruftwurm": worm, "harpyie": harpy, "sturmadler": eagle, "kraehenschwarm": crows, "irrlicht": wisp, "schlund": maw,
	// Menschen
	"wegelagerer":      hum(build{skin: flesh, hair: "#3a2a1c", torso: "leder", c1: m("#6b4a2c", leather), c2: m("#55503c", cloth), legs: brownC, boots: bootsD, belt: pm(hide), hat: "kapuze", hatC: m("#4a5038", cloth), weapon: "saebel"}),
	"armbruster":       hum(build{skin: flesh, hair: "#5a3a20", beard: "#5a3a20", torso: "leder", c1: m("#4c5a38", leather), c2: m("#7a6a4a", cloth), legs: brownC, boots: bootsD, belt: pm(hide), hat: "lederkappe", hatC: hide, weapon: "armbrust"}),
	"raubritter":       hum(build{w: 1.1, limb: 1.05, skin: flesh, torso: "platte", c1: iron, c2: m("#7a2430", cloth), trim: iron, legs: iron, boots: iron, gloves: pm(iron), pauld: pm(iron), cape: pm(m("#5a1a24", cloth)), hat: "visier", hatC: iron, weapon: "schwert", off: "schwarzschild"}),
	"gildensoeldner":   hum(build{skin: flesh, hair: "#7a5a30", beard: "#7a5a30", torso: "kette", c1: m("#7d838e", mail), c2: m("#c08a2c", cloth), legs: brownC, boots: bootsD, gloves: pm(hide), belt: pm(hide), hat: "helm", hatC: steel, weapon: "hellebarde"}),
	"ordenswache":      hum(build{w: 1.05, skin: flesh, torso: "platte", c1: steel, c2: m("#d8d4c8", cloth), legs: steel, boots: steel, gloves: pm(steel), pauld: pm(steel), cape: pm(m("#8a8a98", cloth)), hat: "visier", hatC: steel, weapon: "schwert", off: "turmschild"}),
	"hainwaechter":     hum(build{skin: flesh, eye: "#3f8a4a", hair: "#a8582c", long: true, ears: 1, torso: "leder", c1: m("#4a7a3e", leather), c2: m("#2f5230", cloth), legs: m("#4a3a28", cloth), boots: hide, cape: pm(m("#2f5a34", cloth)), belt: pm(hide), hat: "kranz", hatC: hide, weapon: "langbogen"}),
	"kultist":          hum(build{skin: pale, torso: "robe", c1: blackC, c2: m("#5a1f2c", cloth), trim: m("#8a2f3c", cloth), legs: blackC, boots: bootsD, belt: pm(hide), hat: "rabe", hatC: blackC, weapon: "kurz"}),
	"kultpriester":     hum(build{h: 1.15, skin: pale, torso: "robe", c1: m("#3a1f34", cloth), c2: m("#8a2030", cloth), trim: gold, legs: blackC, boots: bootsD, cape: pm(m("#1c1822", fur)), pauld: pm(m("#26222e", fur)), belt: pm(gold), hat: "rabe", hatC: m("#26222e", fur), weapon: "runenstab"}),
	"maskierter":       hum(build{h: 1.05, skin: flesh, torso: "tunika", c1: m("#2a2a3e", cloth), c2: m("#5a2a4a", cloth), trim: gold, legs: blackC, boots: bootsD, gloves: pm(m("#1c1a22", leather)), cape: pm(m("#3a1a34", cloth)), belt: pm(gold), hat: "maske", hatC: m("#2a2030", cloth), weapon: "degen"}),
	"kriegstreiber":    hum(build{h: 1.25, w: 1.25, limb: 1.2, skin: m("#b87a5c", warty), eye: "#ff6030", eyeGlow: true, beard: "#8a2a1c", torso: "platte", c1: m("#5a3034", metal), c2: m("#8a1f1f", cloth), trim: gold, legs: iron, boots: iron, gloves: pm(iron), pauld: pm(m("#6a3438", metal)), cape: pm(m("#6a1418", cloth)), hat: "helm", hatC: m("#5a3034", metal), ears: 2, weapon: "grossaxt"}),
	"moorhexe":         hum(build{h: 0.95, hunch: 0.7, skin: m("#8fa070", warty), eye: "#d8ff50", eyeGlow: true, nose: 0.7, hair: "#a8a890", long: true, torso: "robe", c1: m("#3f4a30", cloth), c2: m("#2a3020", cloth), trim: m("#6a5a30", cloth), legs: blackC, boots: bootsD, belt: pm(hide), hat: "spitzhut", hatC: m("#2e3626", cloth), weapon: "stab"}),
	"frostkoenigin":    hum(build{h: 1.18, w: 0.95, skin: m("#c4dcf0", skin), eye: "#50d0ff", eyeGlow: true, hair: "#eef6ff", long: true, torso: "robe", c1: m("#5a9ac8", cloth), c2: m("#dff0ff", ice), trim: m("#e8f6ff", ice), legs: blackC, boots: steel, cape: pm(m("#a8d0ec", cloth)), pauld: pm(m("#cfeaff", ice)), hat: "krone", hatC: gold, weapon: "sternenstab"}),
	"eiswitwe":         hum(build{h: 1.12, w: 0.92, skin: m("#a8c0d8", skin), eye: "#80e8ff", eyeGlow: true, hair: "#dce8f4", long: true, torso: "robe", c1: m("#33476a", cloth), c2: m("#8ab4d8", ice), trim: m("#bfe4ff", ice), legs: blackC, boots: bootsD, hat: "kapuze", hatC: m("#28365a", cloth), claws: true}),
	"schwarzer_reiter": rider,
	// Riesen und Unholde
	"waldtroll":       hum(build{h: 1.32, w: 1.45, limb: 1.45, head: 0.92, hunch: 0.85, arm: 1.3, skin: m("#6a7048", warty), eye: "#ffb040", eyeGlow: true, ears: 3, nose: 0.6, hair: "#3a4a24", torso: "nackt", c1: hide, legs: m("#6a7048", warty), boots: m("#6a7048", warty), belt: pm(hide), weapon: "keule"}),
	"schneetroll":     hum(build{h: 1.40, w: 1.5, limb: 1.55, head: 0.92, hunch: 0.8, arm: 1.3, skin: m("#d4e2ec", fur), eye: "#40b0ff", eyeGlow: true, ears: 3, nose: 0.5, torso: "nackt", c1: m("#5a6a80", leather), legs: m("#d4e2ec", fur), boots: m("#b4c8d8", fur), claws: true}),
	"steinoger":       hum(build{h: 1.42, w: 1.6, limb: 1.6, head: 0.85, hunch: 0.5, arm: 1.15, skin: m("#85807c", stone), eye: "#ffd050", eyeGlow: true, ears: 3, nose: 0.4, torso: "nackt", c1: brownC, legs: m("#85807c", stone), boots: m("#6a6562", stone), weapon: "keule"}),
	"frostriese":      hum(build{h: 1.6, w: 1.35, limb: 1.35, head: 0.9, hunch: 0.2, skin: m("#86aed0", warty), eye: "#c0f0ff", eyeGlow: true, beard: "#e8f4ff", hair: "#e8f4ff", torso: "nackt", c1: m("#5a4a40", fur), legs: brownC, boots: m("#6a5a50", fur), belt: pm(gold), pauld: pm(m("#7a6a60", fur)), weapon: "hammer"}),
	"moorkoloss":      hum(build{h: 1.5, w: 1.7, limb: 1.7, head: 0.8, hunch: 0.9, arm: 1.35, skin: m("#4a4a2a", stone), eye: "#c0ff40", eyeGlow: true, nose: 0.2, torso: "nackt", c1: m("#5f7a34", fur), legs: m("#3c3a22", stone), boots: m("#33301e", stone), claws: true}),
	"salzgolem":       golem(m("#dcdce6", ice), "#60c8ff"),
	"flammenwaechter": golem(m("#3c2a28", stone), "#ff7a20"),
	"feuerschrat":     hum(build{h: 0.72, w: 1.05, head: 1.45, arm: 1.1, skin: m("#c8482a", warty), eye: "#ffe050", eyeGlow: true, ears: 2, nose: 0.4, torso: "nackt", c1: hide, legs: m("#c8482a", warty), boots: m("#a83820", warty), tail: pm(m("#c8482a", skin)), claws: true, hat: "flamme"}),
	"schleuderkobold": hum(build{h: 0.74, head: 1.35, w: 0.95, skin: m("#a87a3c", scale), eye: "#ffe050", eyeGlow: true, ears: 1, snout: 0.35, torso: "leder", c1: hide, c2: m("#6a5a34", cloth), legs: m("#a87a3c", scale), boots: m("#8a6230", skin), tail: pm(m("#a87a3c", scale)), belt: pm(hide), weapon: "schleuder"}),
	"moorschlinger":   hum(build{h: 1.02, w: 1.1, hunch: 0.9, arm: 1.35, skin: m("#4f6a4a", warty), eye: "#e0ff60", eyeGlow: true, snout: 0.15, torso: "nackt", c1: m("#5a6a30", fur), legs: m("#4f6a4a", warty), boots: m("#3f5a3c", warty), claws: true}),
	"werwolf":         hum(build{h: 1.22, w: 1.3, limb: 1.25, hunch: 0.8, arm: 1.25, skin: m("#4a3c34", fur), eye: "#ffc020", eyeGlow: true, ears: 4, snout: 0.75, torso: "nackt", c1: m("#5a3a2a", cloth), legs: m("#4a3c34", fur), boots: m("#3c302a", fur), tail: pm(m("#4a3c34", fur)), claws: true}),
	"rattenkoenig":    hum(build{h: 1.12, w: 1.25, hunch: 0.7, skin: m("#7a6656", fur), eye: "#ff3028", eyeGlow: true, ears: 4, snout: 0.8, torso: "lumpen", c1: m("#6a2438", cloth), legs: m("#7a6656", fur), boots: m("#a88478", skin), cape: pm(m("#7a2034", cloth)), tail: pm(m("#c08a84", skin)), hat: "krone", hatC: gold, weapon: "keule"}),
	// Untote
	"skelett":          hum(build{skin: boneM, eye: "#ff5030", torso: "gerippe", c1: m("#5a4638", cloth), weapon: "kurz", off: "holzschild"}),
	"knochenschuetze":  hum(build{skin: boneM, eye: "#60d0ff", torso: "gerippe", c1: m("#3f4a5a", cloth), hat: "kapuze0", weapon: "bogen"}),
	"knochenwaechter":  hum(build{h: 1.18, w: 1.15, skin: boneM, eye: "#70ff80", torso: "gerippe", c1: m("#3a4a3c", cloth), pauld: pm(iron), cape: pm(m("#2c3a30", cloth)), hat: "helm", hatC: iron, weapon: "grossaxt"}),
	"knochenfuerst":    hum(build{h: 1.32, w: 1.2, skin: ivory, eye: "#c070ff", torso: "gerippe", c1: m("#4a2a6a", cloth), pauld: pm(m("#5a4a78", metal)), cape: pm(m("#3f1f5a", cloth)), hat: "krone", hatC: gold, weapon: "gross"}),
	"ghul":             hum(build{h: 0.98, hunch: 1.0, arm: 1.3, limb: 0.85, skin: m("#8a9080", warty), eye: "#ffe860", eyeGlow: true, ears: 1, nose: 0.1, torso: "lumpen", c1: m("#4a3f34", cloth), legs: m("#8a9080", warty), boots: m("#7a8070", warty), claws: true}),
	"mumie":            hum(build{w: 1.02, skin: m("#b8a47c", wraps), eye: "#60ffb0", eyeGlow: true, torso: "binden", c1: m("#a8946c", wraps), c2: m("#cdbb94", wraps), legs: m("#b8a47c", wraps), boots: m("#a8946c", wraps), claws: true}),
	"todesritter":      hum(build{h: 1.2, w: 1.15, limb: 1.1, skin: pale, eye: "#40e0ff", eyeGlow: true, torso: "platte", c1: m("#3c4252", metal), c2: m("#24344a", cloth), trim: m("#60a0c0", metal), legs: m("#3c4252", metal), boots: m("#303644", metal), gloves: pm(m("#3c4252", metal)), pauld: pm(m("#4a5266", metal)), cape: pm(m("#1a2434", cloth)), hat: "visier", hatC: m("#3c4252", metal), weapon: "gross"}),
	"schatten":         ghost(m("#2a2438", cloth), "#c060ff", 0.80),
	"salzgeist":        ghost(m("#e6ecf4", cloth), "#50b8ff", 0.72),
	"eisgeist":         ghost(m("#9cd4f4", ice), "#e8ffff", 0.80),
	"salzloser_koenig": hum(build{h: 1.38, w: 1.15, skin: m("#a8a4b0", skin), eye: "#ff5060", eyeGlow: true, beard: "#e4e0e8", hair: "#e4e0e8", long: true, torso: "platte", c1: m("#4a4458", metal), c2: m("#5a1f4a", cloth), trim: gold, legs: m("#4a4458", metal), boots: iron, gloves: pm(iron), pauld: pm(m("#5a5470", metal)), cape: pm(m("#4a1a3c", cloth)), belt: pm(gold), hat: "krone", hatC: gold, weapon: "gross"}),
	"blut_klinge":      hum(build{h: 1.08, skin: pale, eye: "#ff4040", eyeGlow: true, hair: "#2a2028", torso: "platte", c1: m("#5a4a54", metal), c2: m("#6a1824", cloth), legs: iron, boots: iron, pauld: pm(iron), cape: pm(m("#4a1420", cloth)), weapon: "gross"}),
	"blut_bogen":       hum(build{h: 1.05, skin: pale, eye: "#ff4040", eyeGlow: true, torso: "leder", c1: m("#4a2a2c", leather), c2: m("#5a1824", cloth), legs: blackC, boots: bootsD, cape: pm(m("#4a1420", cloth)), hat: "kapuze", hatC: m("#4a1420", cloth), weapon: "langbogen"}),
	"blut_zauber":      hum(build{h: 1.05, skin: pale, eye: "#ff4040", eyeGlow: true, hair: "#c8c0cc", long: true, torso: "robe", c1: m("#4a1828", cloth), c2: m("#8a2438", cloth), trim: gold, legs: blackC, boots: bootsD, hat: "stirnreif", weapon: "runenstab"}),
	// Wild
	"hirsch": deer,
}

func ghost(c mat, eye string, a float64) maker {
	return func(p Pose) *model {
		o := human(build{h: 1.05, skin: mat{c.c.mul(0.12), cloth}, eye: eye, eyeGlow: true, torso: "robe", c1: c, c2: c, trim: c, legs: c, boots: c, hat: "kapuze", hatC: c, claws: true, arm: 1.15}, p)
		o.alpha = a
		return o
	}
}

func golem(c mat, eye string) maker {
	return func(p Pose) *model {
		o := &model{}
		sw := 0.12 * math.Sin(p.Walk*2*math.Pi)
		gl := mat{hx(eye).mul(2.6), glow}
		bx := func(a, up, s V) { o.next(); o.box(a, up, s, 0.05, c, 0) }
		for _, s := range []float64{1, -1} {
			bx(V{0.20 * s, 0.13, sw * s}, V{0.05 * s, 1, 0}, V{0.12, 0.10, 0.15})
			bx(V{0.18 * s, 0.46, sw * s * 0.5}, V{-0.08 * s, 1, 0.1}, V{0.10, 0.16, 0.11})
			bx(V{0.52 * s, 1.18, 0}, V{0.35 * s, 1, 0}, V{0.13, 0.18, 0.14})
			bx(V{0.64 * s, 0.74, 0.12}, V{-0.05 * s, 1, -0.35}, V{0.15, 0.20, 0.15})
			bx(V{0.64 * s, 0.42, 0.26}, V{0, 1, 0}, V{0.15, 0.09, 0.15})
			o.next()
			o.ball(V{0.09 * s, 1.66, 0.27}, V{0.045, 0.030, 0.03}, gl, 0)
		}
		bx(V{0, 0.80, 0}, V{0.05, 1, 0}, V{0.22, 0.12, 0.16})
		bx(V{0, 1.17, 0.03}, V{-0.04, 1, 0.1}, V{0.34, 0.24, 0.22})
		bx(V{0, 1.62, 0.09}, V{0.05, 1, 0.12}, V{0.15, 0.12, 0.14})
		o.next()
		o.ball(V{0, 1.18, 0.30}, V{0.075, 0.10, 0.05}, gl, 0)
		for i := range 5 {
			a := float64(i) * 1.4
			o.cone(V{0.26 * math.Cos(a), 1.40, 0.10 * math.Sin(a)}, V{0.36 * math.Cos(a), 1.62 + 0.05*float64(i%2), 0.16 * math.Sin(a)}, 0.07, 0.01, c, 0)
		}
		return o
	}
}

func spider(f float64, c, eye string, boss bool) maker {
	return func(p Pose) *model {
		o := &model{}
		bc := m(c, fur)
		o.next()
		o.ball(V{0, 0.42 * f, -0.30 * f}, V{0.25 * f, 0.23 * f, 0.31 * f}, bc, 0.04)
		o.ball(V{0, 0.36 * f, 0.08 * f}, V{0.15 * f, 0.12 * f, 0.17 * f}, bc, 0.05)
		o.next()
		for i := range 3 { // Zeichnung auf dem Rücken
			o.ball(V{0, 0.635*f - 0.05*f*float64(i*i)*0.5, (-0.24 - 0.12*float64(i)) * f}, V{(0.07 - 0.015*float64(i)) * f, 0.03 * f, 0.045 * f}, m("#d8402c", scale), 0)
		}
		o.next()
		for i := range 8 {
			s := 1.0
			if i%2 == 1 {
				s = -1
			}
			j := float64(i/2) - 1.5
			ph := 0.07 * math.Sin(p.Walk*2*math.Pi+float64(i)*1.6)
			if p.Walk == 0 {
				ph = 0
			}
			a := V{0.11 * s * f, 0.36 * f, (0.08 - 0.06*j) * f}
			k := V{0.42 * s * f, (0.68 - 0.05*math.Abs(j)) * f, (0.06 - 0.28*j) * f}
			e := V{0.66 * s * f, (0.03 + max(ph, 0)) * f, (0.08 - 0.42*j + ph) * f}
			o.cone(a, k, 0.034*f, 0.026*f, bc, 0.02)
			o.cone(k, e, 0.028*f, 0.010*f, bc, 0.01)
		}
		for i := range 6 {
			o.next()
			x := (float64(i%3) - 1) * 0.055
			o.ball(V{x * f, (0.40 + 0.045*float64(i/3)) * f, (0.235 - 0.02*float64(i/3)) * f}, V{0.022 * f, 0.022 * f, 0.02 * f}, mat{hx(eye).mul(2.2), glow}, 0)
		}
		o.next()
		for _, s := range []float64{1, -1} {
			o.cone(V{0.05 * s * f, 0.30 * f, 0.22 * f}, V{0.035 * s * f, 0.18 * f, 0.27 * f}, 0.030*f, 0.006*f, m("#1a1216", bone), 0)
		}
		if boss {
			o.next()
			for i := range 7 {
				a := float64(i-3) * 0.35
				o.cone(V{0.10 * f * math.Sin(a), 0.47 * f, 0.08 * f}, V{0.16 * f * math.Sin(a), 0.63 * f, 0.04 * f}, 0.022*f, 0.004*f, gold, 0.01)
			}
		}
		return o
	}
}

func crab(p Pose) *model {
	o := &model{}
	c, d := m("#c8502c", scale), m("#e8a878", scale)
	o.next()
	o.ball(V{0, 0.34, 0}, V{0.36, 0.19, 0.27}, c, 0.04)
	o.ball(V{0, 0.27, 0.05}, V{0.32, 0.13, 0.25}, d, 0.03)
	o.next()
	for i := range 6 {
		s := 1.0
		if i%2 == 1 {
			s = -1
		}
		j := float64(i/2) - 1
		ph := boolf(p.Walk > 0) * 0.05 * math.Sin(p.Walk*2*math.Pi+float64(i)*2)
		k := V{0.50 * s, 0.38, -0.12 * j}
		o.cone(V{0.26 * s, 0.28, -0.08 * j}, k, 0.045, 0.036, c, 0.02)
		o.cone(k, V{0.64 * s, 0.03 + max(ph, 0), -0.22*j + ph}, 0.036, 0.010, c, 0.01)
	}
	for _, s := range []float64{1, -1} {
		o.next()
		e := V{0.42 * s, 0.38, 0.28}
		o.cone(V{0.28 * s, 0.32, 0.14}, e, 0.055, 0.05, c, 0.02)
		q := e.add(V{0.02 * s, 0.10, 0.16})
		o.ball(q, V{0.13, 0.10, 0.14}, c, 0.03)
		o.cone(q.add(V{0.06 * s, 0.05, 0.08}), q.add(V{-0.01 * s, 0.13, 0.27}), 0.055, 0.010, c, 0.02)
		o.cone(q.add(V{-0.05 * s, 0.03, 0.09}), q.add(V{-0.05 * s, 0.07, 0.26}), 0.040, 0.008, d, 0.01)
		o.next()
		o.cone(V{0.09 * s, 0.46, 0.20}, V{0.11 * s, 0.60, 0.25}, 0.018, 0.016, c, 0)
		o.next()
		o.ball(V{0.11 * s, 0.62, 0.26}, V{0.042, 0.042, 0.042}, m("#141018", scale), 0)
	}
	return o
}

func serpent(f float64, c, belly mat, dragon bool) maker {
	return func(p Pose) *model {
		o := &model{}
		o.next()
		n := 26
		at := func(t float64) V {
			if t < 0.62 { // Windungen am Boden
				a := t/0.62*2*math.Pi*1.35 + 1.2
				r := 0.20 + 0.22*(1-t/0.62)
				return V{r * math.Cos(a) * 1.15 * f, (0.07 + 0.12*t) * f, (r*math.Sin(a) - 0.10) * f}
			}
			u := (t - 0.62) / 0.38 // aufgerichtet
			b := at0(f)
			return V{b.X * (1 - u), b.Y + 0.66*f*math.Sin(u*1.75), b.Z*(1-u) + 0.30*f*u*u}
		}
		rad := func(t float64) float64 { return (0.022 + 0.085*math.Sin(min(t*1.25, 1)*math.Pi*0.62)) * f }
		for i := range n {
			t, u := float64(i)/float64(n), float64(i+1)/float64(n)
			o.cone(at(t), at(u), rad(t), rad(u), c, 0.02*f)
		}
		h := at(1)
		o.ball(h.add(V{0, 0.02 * f, 0.06 * f}), V{0.115 * f, 0.085 * f, 0.15 * f}, c, 0.04*f)
		o.cone(h.add(V{0, 0, 0.12 * f}), h.add(V{0, -0.03 * f, 0.28 * f}), 0.080*f, 0.050*f, c, 0.03*f)
		o.next()
		for i := 17; i < n; i++ { // Bauchseite
			t := float64(i) / float64(n)
			o.ball(at(t).add(V{0, -0.01 * f, rad(t) * 0.62}), V{rad(t) * 0.66, 0.040 * f, rad(t) * 0.5}, belly, 0.012*f)
		}
		for _, s := range []float64{1, -1} {
			o.next()
			o.ball(h.add(V{0.082 * s * f, 0.055 * f, 0.13 * f}), V{0.019 * f, 0.016 * f, 0.022 * f}, mat{hx("#ffc020").mul(2.0), glow}, 0)
			o.next()
			o.cone(h.add(V{0.035 * s * f, -0.05 * f, 0.29 * f}), h.add(V{0.035 * s * f, -0.12 * f, 0.29 * f}), 0.013*f, 0.002*f, ivory, 0)
			if dragon {
				o.next()
				a := h.add(V{0.07 * s * f, 0.08 * f, -0.02 * f})
				o.cone(a, a.add(V{0.05 * s * f, 0.15 * f, -0.13 * f}), 0.032*f, 0.005*f, ivory, 0)
				o.next() // Flügel
				w := at(0.80).add(V{0.05 * s * f, 0.05 * f, -0.04 * f})
				k := w.add(V{0.32 * s * f, 0.34 * f, -0.12 * f})
				o.cone(w, k, 0.030*f, 0.020*f, c, 0.01)
				o.next()
				for i := range 4 {
					u := float64(i) / 3
					q := o.cone(k.lerp(w, u*0.75), k.add(V{(0.26 - 0.34*u) * s * f, (0.02 - 0.52*u) * f, -0.04 * f}), 0.050*f, 0.010*f, belly, 0.05*f)
					q.flat = 0.25
				}
			}
		}
		o.next()
		o.cone(h.add(V{0, -0.05 * f, 0.30 * f}), h.add(V{0, -0.09 * f, 0.44 * f}), 0.012*f, 0.004*f, m("#d02840", skin), 0)
		if dragon {
			o.next()
			for i := 6; i < n; i += 2 {
				t := float64(i) / float64(n)
				o.cone(at(t).add(V{0, rad(t) * 0.7, -rad(t) * 0.5}), at(t).add(V{0, rad(t) + 0.07*f, -rad(t) - 0.03*f}), 0.028*f, 0.003*f, m("#3a1c18", bone), 0)
			}
		}
		return o
	}
}

func at0(f float64) V {
	a := 2*math.Pi*1.35 + 1.2
	return V{0.20 * math.Cos(a) * 1.15 * f, (0.07 + 0.12*0.62) * f, (0.20*math.Sin(a) - 0.10) * f}
}

func worm(p Pose) *model {
	o := &model{}
	c, d := m("#b08a84", skin), m("#8a5f60", skin)
	o.next()
	at := func(t float64) V {
		return V{0.30 * math.Sin(t*3.6), 0.12 + 0.95*t*t*(1.6-0.6*t), -0.45 + 0.70*t}
	}
	for i := range 14 {
		t := float64(i) / 14
		k := c
		if i%2 == 1 {
			k = d
		}
		o.ball(at(t), V{0.17 + 0.04*math.Sin(t*3), 0.15, 0.17 + 0.04*math.Sin(t*3)}, k, 0.03)
	}
	h := at(1)
	o.ball(h, V{0.20, 0.19, 0.20}, c, 0.05)
	o.next()
	o.ball(h.add(V{0, 0, 0.15}), V{0.15, 0.15, 0.10}, m("#4a1018", skin), 0)
	o.next()
	for i := range 12 {
		a := float64(i) * math.Pi / 6
		q := h.add(V{0.15 * math.Cos(a), 0.15 * math.Sin(a), 0.17})
		o.cone(q, h.add(V{0.07 * math.Cos(a), 0.07 * math.Sin(a), 0.28}), 0.026, 0.003, ivory, 0)
	}
	return o
}

// bird: Vogel im Flug; y Höhe über dem Boden.
func birdOn(o *model, c V, f float64, body, wing mat, beak mat, eye string, flap float64) {
	at := func(x, y, z float64) V { return c.add(V{x * f, y * f, z * f}) }
	o.next()
	o.cone(at(0, -0.10, -0.24), at(0, 0.06, 0.06), 0.09*f, 0.15*f, body, 0.04*f)
	o.ball(at(0, 0.24, 0.18), V{0.11 * f, 0.11 * f, 0.12 * f}, body, 0.06*f)
	q := o.cone(at(0, -0.12, -0.26), at(0, -0.22, -0.56), 0.07*f, 0.13*f, wing, 0.03*f)
	q.flat, q.front = 0.3, V{0, 1, 0.3}
	o.next()
	o.cone(at(0, 0.24, 0.28), at(0, 0.17, 0.42), 0.050*f, 0.006*f, beak, 0)
	for _, s := range []float64{1, -1} {
		o.next()
		o.ball(at(0.07*s, 0.28, 0.25), V{0.024 * f, 0.024 * f, 0.024 * f}, mat{hx(eye).mul(2), glow}, 0)
		o.next()
		k := at(0.38*s, 0.22+0.20*flap, -0.04)
		o.cone(at(0.10*s, 0.08, 0), k, 0.060*f, 0.045*f, body, 0.03*f)
		for i := range 6 {
			t := float64(i) / 5
			e := k.add(V{(0.52 - 0.44*t) * s * f, (0.16 + 0.10*flap - 0.42*t) * f, -0.10 * f})
			w := o.cone(k.lerp(at(0.12*s, 0.06, 0), t*0.8), e, 0.050*f, 0.020*f, wing, 0.02*f)
			w.flat = 0.3
		}
		o.next()
		o.cone(at(0.05*s, -0.08, 0.02), at(0.06*s, -0.26, 0.08), 0.022*f, 0.014*f, beak, 0)
	}
}

func eagle(p Pose) *model {
	o := &model{}
	birdOn(o, V{0, 0.95, 0}, 1.25, m("#6a5238", fur), m("#4a6a8a", fur), gold, "#80e0ff", math.Sin(p.Walk*2*math.Pi))
	return o
}

func crows(p Pose) *model {
	o := &model{}
	for i, c := range []V{{0, 1.25, 0.1}, {-0.42, 0.85, 0.2}, {0.45, 0.80, -0.1}, {0.02, 0.45, 0.3}} {
		birdOn(o, c, 0.52, m("#1e1c26", fur), m("#2c2a38", fur), m("#5a5550", bone), "#ff4030", math.Sin(p.Walk*2*math.Pi+float64(i)*1.7))
	}
	return o
}

func harpy(p Pose) *model {
	o := human(build{skin: m("#d8a890", skin), eye: "#ffd040", eyeGlow: true, hair: "#5a2a4a", long: true, torso: "leder", c1: m("#8a5a7a", fur), c2: m("#7a4a6a", fur), legs: m("#8a5a7a", fur), boots: m("#c89a3c", skin), wings: pm(m("#7a4a6e", fur)), claws: true}, p)
	return o
}

func wisp(p Pose) *model {
	o := &model{}
	o.next()
	o.ball(V{0, 0.95, 0}, V{0.13, 0.13, 0.13}, mat{rgb{1.6, 2.2, 1.9}, glow}, 0)
	o.next()
	c := mat{rgb{0.25, 1.1, 0.85}, glow}
	for i := range 7 {
		a := float64(i)*0.9 + p.Walk*6
		o.cone(V{0.16 * math.Cos(a), 0.95 + 0.10*math.Sin(a*1.3), 0.16 * math.Sin(a)}, V{0.12 * math.Cos(a+0.8), 0.62 - 0.05*float64(i), 0.12 * math.Sin(a+0.8)}, 0.045, 0.004, c, 0.03)
	}
	o.alpha = 0.9
	return o
}

func maw(p Pose) *model {
	o := &model{}
	c := m("#5a2438", skin)
	o.next()
	o.ball(V{0, 0.62, 0}, V{0.62, 0.60, 0.52}, c, 0.08)
	for i := range 9 { // Fangarme
		a := float64(i) * 0.7
		q := V{0.55 * math.Cos(a), 0.18, 0.45 * math.Sin(a)}
		e := V{0.95 * math.Cos(a+0.2), 0.10 + 0.35*float64(i%3)*0.5, 0.80 * math.Sin(a+0.2)}
		o.cone(q, e, 0.12, 0.05, c, 0.08)
		o.cone(e, e.add(V{0.12 * math.Cos(a+1), 0.18, 0.12 * math.Sin(a+1)}), 0.05, 0.01, c, 0.04)
	}
	o.next()
	o.ball(V{0, 0.60, 0.34}, V{0.40, 0.33, 0.24}, m("#180408", skin), 0)
	o.next()
	for i := range 18 {
		a := float64(i) * math.Pi / 9
		q := V{0.40 * math.Cos(a), 0.60 + 0.33*math.Sin(a), 0.44}
		o.cone(q, V{0.24 * math.Cos(a), 0.60 + 0.18*math.Sin(a), 0.60}, 0.045, 0.004, ivory, 0)
	}
	for i, q := range []V{{0.22, 1.10, 0.28}, {-0.25, 1.08, 0.28}, {0, 1.20, 0.18}, {0.42, 0.95, 0.25}, {-0.44, 0.93, 0.25}} {
		o.next()
		z := 0.075 - 0.01*float64(i)
		o.ball(q, V{z, z, z}, mat{hx("#ffb020").mul(2), glow}, 0)
		o.next()
		o.ball(q.add(V{0, 0, z * 0.75}), V{z * 0.25, z * 0.75, z * 0.4}, m("#100408", skin), 0)
	}
	return o
}

func rider(p Pose) *model {
	o := &model{}
	sad := quadOn(o, beast{l: 0.84, h: 0.94, girth: 0.225, leg: 0.050, c: m("#201c26", fur), belly: m("#18141c", fur), head: 0.165, snout: 0.22, ears: 0.11, tail: 0.7, bushy: 0.075, eye: "#ff3020", glowEye: true, hoof: true, neck: 1, mane: pm(m("#0e0c12", fur))}, p)
	h := human(build{h: 0.95, skin: pale, eye: "#ff3020", eyeGlow: true, torso: "platte", c1: m("#2c2a34", metal), c2: m("#3a1018", cloth), trim: iron, legs: m("#2c2a34", metal), boots: iron, gloves: pm(iron), pauld: pm(m("#383642", metal)), cape: pm(m("#1a0e14", cloth)), hat: "visier", hatC: m("#2c2a34", metal), weapon: "gross"}, Pose{Strike: p.Strike})
	off := sad.add(V{0, -0.78, -0.05})
	for _, q := range h.ps {
		q.a, q.b = q.a.add(off), q.b.add(off)
		q.g += o.group + 1
		o.ps = append(o.ps, q)
	}
	return o
}

func deer(p Pose) *model {
	o := &model{}
	quadOn(o, beast{l: 0.62, h: 0.74, girth: 0.165, leg: 0.034, c: m("#9a6a40", fur), belly: m("#d8bc94", fur), head: 0.125, snout: 0.12, ears: 0.11, tail: 0.14, bushy: 0.035, eye: "#20140c", hoof: true, neck: 0.8}, p)
	o.next()
	c := m("#c8b088", bone)
	for _, s := range []float64{1, -1} {
		a := V{0.05 * s, 1.34, 0.42}
		b := a.add(V{0.16 * s, 0.22, -0.06})
		e := b.add(V{0.06 * s, 0.24, 0.02})
		o.cone(a, b, 0.022, 0.018, c, 0.01)
		o.cone(b, e, 0.018, 0.005, c, 0.01)
		o.cone(b, b.add(V{0.13 * s, 0.10, 0.08}), 0.015, 0.004, c, 0.01)
		o.cone(a.lerp(b, 0.5), a.lerp(b, 0.5).add(V{0.02 * s, 0.13, 0.10}), 0.015, 0.004, c, 0.01)
	}
	return o
}
