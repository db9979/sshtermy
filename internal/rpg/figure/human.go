package figure

import "math"

// Pose: Haltung einer Figur.
type Pose struct {
	Walk   float64 // Schritt 0 … 1 (0 = steht)
	Strike float64 // Schlag 0 … 1 (0 = keiner, 0.5 = ausgeholt, 1 = getroffen)
	Hero   int     // Haltung für große Bilder: poseCast, poseFight, poseAim
	Magic  string  // Farbe des Zaubers in der Hand (poseCast)
}

const (
	poseCast  = 1 + iota // beide Hände erhoben, Zauber in der Hand
	poseFight            // Waffe ausgeholt, Schild vorn
	poseAim              // Bogen gespannt, Blick zum Ziel
	poseAuto             // passend zu Kleidung und Waffe
)

// build: Bauplan eines zweibeinigen Wesens.
type build struct {
	h, w    float64 // Größe und Breite (1 = Mensch)
	head    float64 // Kopfgröße
	hunch   float64 // Buckel, nach vorn gebeugt
	arm     float64 // Armlänge
	limb    float64 // Dicke der Glieder
	short   float64 // Beine kürzer (Zwerge): Anteil weg
	skin    mat
	eye     string // Augenfarbe
	eyeGlow bool
	hair    string // Haarfarbe, leer = kahl
	long    bool   // lange Haare
	beard   string
	ears    int // 1 Spitzohren, 2 Hörner, 3 Hauer, 4 Tierohren
	snout   float64
	nose    float64
	// Kleidung
	torso  string // nackt, robe, tunika, leder, kette, platte, lumpen, gerippe, binden
	c1, c2 mat    // Haupt- und Zweitfarbe
	trim   mat
	legs   mat
	boots  mat
	gloves *mat
	cape   *mat
	pauld  *mat // Schulterplatten
	belt   *mat
	hat    string
	hatC   mat
	weapon string
	off    string
	claws  bool
	wings  *mat
	tail   *mat

	gem        *mat // leuchtender Stein auf der Brust
	gemBig     bool
	low        bool   // Halbschuhe statt Stiefel
	bootTrim   *mat   // Saum der Stiefel
	mw, mo, mh finish // Waffe, Nebenhand, Kopf
}

var (
	steel  = m("#aab4c2", metal)
	iron   = m("#6c727e", metal)
	gold   = m("#d9a441", metal)
	oak    = m("#7a5030", wood)
	hide   = m("#6b4527", leather)
	dark   = m("#2a2230", leather)
	boneM  = m("#d9cfb4", bone)
	ivory  = m("#efe6d0", bone)
	black  = m("#121018", cloth)
	eyeW   = m("#f4f0ea", skin)
	flameM = mat{rgb{2.2, 0.8, 0.12}, glow}
)

type rig struct {
	*model
	b                 build
	s                 float64
	hipL, hipR        V
	kneeL, kneeR      V
	footL, footR      V
	pelvis, waist     V
	chest, neck, skul V
	shL, shR          V
	elL, elR          V
	haL, haR          V
	hr                float64 // Kopfradius
	gripUp            V       // Richtung der Waffe
}

func newRig(b build, po Pose) *rig {
	d := func(p *float64, v float64) {
		if *p == 0 {
			*p = v
		}
	}
	d(&b.h, 1)
	d(&b.w, 1)
	d(&b.head, 1)
	d(&b.arm, 1)
	d(&b.limb, 1)
	b.limb *= 1.10
	b.w *= 1.12
	b.head *= 1.04
	r := &rig{model: &model{}, b: b, s: b.h}
	w, h := b.w, b.hunch
	leg := 1 - b.short
	r.hr = 0.142 * b.head
	sw := math.Sin(po.Walk * 2 * math.Pi)
	bob := 0.0
	if po.Walk > 0 {
		bob = 0.02 * math.Abs(math.Cos(po.Walk*2*math.Pi))
	}
	low := -0.36*b.short*2 + bob
	r.hipL, r.hipR = V{0.10 * w, 0.80 + low, 0}, V{-0.10 * w, 0.80 + low, 0}
	st := 0.20 * sw
	lift := func(v float64) float64 { return 0.09 * max(v, 0) }
	r.footL = V{0.18 * w, 0.06 + lift(math.Cos(po.Walk*2*math.Pi)*boolf(po.Walk > 0)), 0.05 + st}
	r.footR = V{-0.18 * w, 0.06 + lift(-math.Cos(po.Walk*2*math.Pi)*boolf(po.Walk > 0)), -0.03 - st}
	knee := func(hip, foot V) V {
		k := hip.lerp(foot, 0.5)
		k.Z += 0.07 + 0.05*h
		k.X *= 1.08
		return k
	}
	r.kneeL, r.kneeR = knee(r.hipL, r.footL), knee(r.hipR, r.footR)
	_ = leg
	r.pelvis = V{0, 0.86 + low, 0}
	r.waist = V{0, 1.00 + low - 0.02*h, 0.03 * h}
	r.chest = V{0, 1.24 + low - 0.07*h, 0.13 * h}
	r.neck = V{0, 1.42 + low - 0.14*h, 0.24 * h}
	r.skul = V{0, 1.43 + low + r.hr*1.05 - 0.19*h, 0.02 + 0.36*h}
	r.shL = V{0.235 * w, 1.36 + low - 0.10*h, 0.15 * h}
	r.shR = V{-0.235 * w, 1.36 + low - 0.10*h, 0.15 * h}
	a := b.arm
	r.elL = r.shL.add(V{0.10 * w, -0.26 * a, 0.03 + 0.10*sw})
	r.haL = r.elL.add(V{-0.05, -0.15 * a, 0.21 * a})
	r.elR = r.shR.add(V{-0.10 * w, -0.25 * a, 0.03 - 0.10*sw})
	r.haR = r.elR.add(V{-0.03, -0.09 * a, 0.23 * a})
	r.gripUp = V{-0.22, 0.90, 0.28}.unit()
	switch t := po.Strike; {
	case t > 0 && t < 0.75: // ausholen
		r.elR = r.shR.add(V{-0.18, 0.06, -0.06})
		r.haR = r.elR.add(V{-0.02, 0.24 * a, 0.02})
		r.gripUp = V{0.1, 0.6, -0.8}.unit()
	case t >= 0.75:
		r.elR = r.shR.add(V{-0.02, -0.08, 0.22 * a})
		r.haR = r.elR.add(V{0.06, -0.02, 0.24 * a})
		r.gripUp = V{0.15, 0.05, 1}.unit()
	}
	r.heroic(po)
	if b.claws { // Pranken hängen vorn
		r.haL = r.elL.add(V{0.02, -0.24 * a, 0.14 * a})
		r.haR = r.elR.add(V{-0.02, -0.24 * a, 0.14 * a})
		if po.Strike >= 0.75 {
			r.haR = r.shR.add(V{0.05, 0.02, 0.5 * a})
		}
	}
	return r
}

// heroic: große Bilder zeigen die Figur mitten in der Bewegung, breitbeinig,
// mit Vorlage.
func (r *rig) heroic(po Pose) {
	if po.Hero == 0 {
		return
	}
	w, a := r.b.w, r.b.arm
	down := V{0, -0.05, 0}
	for _, p := range []*V{&r.hipL, &r.hipR, &r.pelvis, &r.waist, &r.chest, &r.neck, &r.skul, &r.shL, &r.shR} {
		*p = p.add(down)
	}
	r.footL, r.footR = V{0.31 * w, 0.06, 0.16}, V{-0.27 * w, 0.06, -0.16}
	r.kneeL = r.hipL.lerp(r.footL, 0.5).add(V{0.045, 0.02, 0.14})
	r.kneeR = r.hipR.lerp(r.footR, 0.5).add(V{-0.05, 0.02, 0.09})
	lean := V{0.02, -0.015, 0.05}
	for i, p := range []*V{&r.chest, &r.neck, &r.skul, &r.shL, &r.shR} {
		*p = p.add(lean.mul([]float64{0.7, 1, 1.25, 1, 1}[i]))
	}
	switch po.Hero {
	case poseCast:
		r.elL = r.shL.add(V{0.20 * a, 0.03, 0.12})
		r.haL = r.elL.add(V{0.04, 0.27 * a, 0.10})
		r.elR = r.shR.add(V{-0.20 * a, -0.15, 0.08})
		r.haR = r.elR.add(V{-0.10, 0.10 * a, 0.20 * a})
		r.gripUp = V{-0.10, 0.98, 0.12}.unit()
	case poseFight:
		r.elR = r.shR.add(V{-0.25 * a, 0.05, -0.04})
		r.haR = r.elR.add(V{-0.02, 0.25 * a, 0.06})
		r.gripUp = V{0.42, 0.86, -0.22}.unit()
		r.elL = r.shL.add(V{0.13, -0.19 * a, 0.12})
		r.haL = r.elL.add(V{-0.03, 0.04, 0.23 * a})
	case poseAim:
		r.elR = r.shR.add(V{-0.24 * a, 0.0, 0.10})
		r.haR = r.elR.add(V{-0.21 * a, 0.02, 0.13})
		r.gripUp = V{0.16, 0.98, 0.08}.unit()
		r.elL = r.shL.add(V{0.17, -0.02, 0.05})
		r.haL = r.elL.add(V{-0.23 * a, 0.0, 0.14})
	}
}

func boolf(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// human baut die Figur zusammen.
func human(b build, po Pose) *model {
	if po.Hero == poseAuto {
		switch {
		case b.weapon == "bogen" || b.weapon == "langbogen" || b.weapon == "komposit" || b.weapon == "armbrust":
			po.Hero = poseAim
		case b.torso == "robe" && !b.claws:
			po.Hero = poseCast
			if po.Magic == "" && b.eyeGlow {
				po.Magic = b.eye
			}
		default:
			po.Hero = poseFight
		}
	}
	r := newRig(b, po)
	b = r.b
	if b.cape != nil {
		r.cape(*b.cape, po.Hero != 0)
	}
	if b.wings != nil {
		r.wings(*b.wings)
	}
	if b.tail != nil {
		r.next()
		p := r.pelvis.add(V{0, -0.02, -0.08})
		q := p.add(V{0.12, -0.30, -0.28})
		r.cone(p, q, 0.05, 0.035, *b.tail, 0.03)
		r.cone(q, q.add(V{0.24, 0.05, -0.02}), 0.035, 0.012, *b.tail, 0.03)
	}
	r.legsArms()
	r.torso()
	r.headParts()
	r.hat()
	r.arm()
	r.magic(po)
	for i := range r.ps { // Größe
		p := &r.ps[i]
		f := r.s
		p.a, p.b, p.s = p.a.mul(f), p.b.mul(f), p.s.mul(f)
		p.r1, p.r2, p.k, p.folds, p.open = p.r1*f, p.r2*f, p.k*f, p.folds*f, p.open*f
	}
	r.lamp = r.lamp.mul(r.s)
	return r.model
}

func (r *rig) legsArms() {
	b, l := r.b, r.b.limb
	if b.torso == "gerippe" {
		r.boneLimbs()
		return
	}
	// Beine
	r.next()
	for _, j := range [2][3]V{{r.hipL, r.kneeL, r.footL}, {r.hipR, r.kneeR, r.footR}} {
		if b.torso == "robe" {
			break // unter der Robe sieht man nur die Schuhe
		}
		r.cone(j[0], j[1], 0.092*l, 0.056*l, b.legs, 0.03)
		r.ball(j[0].lerp(j[1], 0.38).add(V{0, 0, 0.018}), V{0.080 * l, 0.150, 0.080 * l}, b.legs, 0.05)
		r.ball(j[1].add(V{0, 0.005, 0.018}), V{0.050 * l, 0.055, 0.048 * l}, b.legs, 0.03)
		r.cone(j[1], j[2].add(V{0, 0.05, -0.02}), 0.054*l, 0.036*l, b.legs, 0.03)
		r.ball(j[1].lerp(j[2], 0.32).add(V{0, 0, -0.030}), V{0.054 * l, 0.105, 0.052 * l}, b.legs, 0.04)
	}
	r.next()
	for _, j := range [2][2]V{{r.kneeL, r.footL}, {r.kneeR, r.footR}} {
		up := j[1].lerp(j[0], 0.62)
		if b.low {
			up = j[1].lerp(j[0], 0.20)
		}
		if b.torso == "robe" {
			r.cone(j[1].add(V{0, -0.005, -0.02}), j[1].add(V{j[1].X * 0.1, -0.018, 0.11}), 0.052*l, 0.036*l, b.boots, 0.04)
			continue
		}
		r.cone(up, j[1].add(V{0, 0.03, -0.02}), 0.082*l, 0.060*l, b.boots, 0.02)
		tip := j[1].add(V{j[1].X * 0.12, -0.014, 0.125})
		r.cone(j[1].add(V{0, -0.002, -0.02}), tip, 0.056*l, 0.044*l, b.boots, 0.05)
		if b.boots.k != skin && b.boots.k != fur && b.boots.k != warty {
			r.next()
			r.ring(j[1].add(V{0, 0.045, 0}), V{0, 1, 0.35}, 0.060*l, 0.010, hide, 0) // Riemen
			r.next()
		}
		if b.boots.k == skin || b.boots.k == fur || b.boots.k == warty { // bloße Füße: Zehen
			for t := range 3 {
				r.ball(j[1].add(V{float64(t-1)*0.035*l + j[1].X*0.25, -0.035, 0.16}), V{0.022 * l, 0.022 * l, 0.03 * l}, b.boots, 0.015)
			}
		} else {
			r.next()
			r.ring(up, j[0].sub(j[1]), 0.080*l, b.seamW(), b.bootSeam(), 0)
			if b.boots.k == metal { // Kniebuckel mit Grat
				r.next()
				fr := j[0].sub(up).cross(V{1, 0, 0}).unit()
				if fr.Z < 0 {
					fr = fr.mul(-1)
				}
				k := j[0].add(fr.mul(0.040))
				r.ball(k, V{0.072 * l, 0.080 * l, 0.045 * l}, b.boots, 0)
				r.next()
				r.cone(k.add(V{0, 0.075 * l, 0.006}), k.add(V{0, -0.095 * l, 0.012}), 0.012, 0.007, b.trimOr(gold), 0)
			}
			r.next()
		}
	}
	// Arme
	sl := b.c1
	switch b.torso {
	case "nackt", "lumpen":
		sl = b.skin
	case "leder", "platte", "kette", "schuppen", "beschlagen":
		sl = b.c2
	}
	r.next()
	for _, j := range [2][3]V{{r.shL, r.elL, r.haL}, {r.shR, r.elR, r.haR}} {
		u, f := 0.066*l, 0.050*l
		if b.torso == "robe" { // weite Ärmel
			r.cone(j[0], j[1], u*1.05, 0.066*l, sl, 0.03)
			p := r.cone(j[2].lerp(j[1], 0.22), j[1], 0.092*l, 0.062*l, sl, 0.03)
			p.folds, p.nf = 0.008, 5
			continue
		}
		r.cone(j[0], j[1], u*0.88, f*0.88, sl, 0.03)
		r.ball(j[0].add(V{0, -0.015, 0}), V{u * 1.15, u * 1.22, u * 1.12}, sl, 0.04)              // Schulter
		r.ball(j[0].lerp(j[1], 0.55).add(V{0, 0, 0.016}), V{u * 0.80, 0.085, u * 0.86}, sl, 0.04) // Oberarm
		r.cone(j[1], j[2], f*0.92, f*0.66, sl, 0.03)
		r.ball(j[1].lerp(j[2], 0.30), V{f * 1.02, f * 1.10, f * 1.05}, sl, 0.04)
	}
	hand := b.skin
	r.next()
	for _, j := range [2][2]V{{r.elL, r.haL}, {r.elR, r.haR}} {
		d := j[1].sub(j[0]).unit()
		if b.gloves != nil {
			hand = *b.gloves
			r.cuff(j[0], j[1], hand)
		}
		r.hand(j[1], d, hand)
		if b.claws {
			for t := range 4 {
				o := V{(float64(t) - 1.5) * 0.034 * l, 0, 0.02}
				p := j[1].add(d.mul(0.06)).add(o)
				q := p.add(d.mul(0.07 * l)).add(V{0, -0.02, 0.01})
				r.cone(p, q, 0.021*l, 0.017*l, hand, 0.015)
				r.cone(q, q.add(d.mul(0.05*l)).add(V{0, -0.02, 0.0}), 0.013*l, 0.002, m("#2c2620", bone), 0.004)
			}
		}
	}
}

func (b build) seamW() float64 {
	if b.bootTrim != nil {
		return 0.007
	}
	return 0.014
}

func (b build) bootSeam() mat {
	if b.bootTrim != nil {
		return *b.bootTrim
	}
	if b.low || b.trim.k == glow {
		return b.boots
	}
	return b.trimOr(b.boots)
}

func (b build) trimOr(o mat) mat {
	if b.trim.c == (rgb{}) {
		return o
	}
	return b.trim
}

func (r *rig) boneLimbs() {
	bn := r.b.skin
	r.next()
	for _, j := range [4][3]V{{r.hipL, r.kneeL, r.footL}, {r.hipR, r.kneeR, r.footR}, {r.shL, r.elL, r.haL}, {r.shR, r.elR, r.haR}} {
		r.cone(j[0], j[1], 0.030, 0.026, bn, 0.02)
		r.ball(j[1], V{0.042, 0.042, 0.042}, bn, 0.02)
		r.cone(j[1], j[2], 0.028, 0.022, bn, 0.02)
		r.ball(j[2], V{0.036, 0.034, 0.040}, bn, 0.02)
	}
	r.next()
	for _, f := range []V{r.footL, r.footR} {
		for t := range 3 {
			r.cone(f.add(V{0, -0.02, 0}), f.add(V{float64(t-1) * 0.035, -0.035, 0.14}), 0.022, 0.014, bn, 0.012)
		}
	}
	for _, h := range [2][2]V{{r.elL, r.haL}, {r.elR, r.haR}} {
		d := h[1].sub(h[0]).unit()
		for t := range 3 {
			r.cone(h[1], h[1].add(d.mul(0.08)).add(V{float64(t-1) * 0.025, -0.01, 0}), 0.014, 0.010, bn, 0.01)
		}
	}
}

func (r *rig) torso() {
	b, w := r.b, r.b.w
	fr := V{0, 0, 1}
	r.next()
	trunk := func(mt mat, grow float64) {
		p := r.cone(r.pelvis, r.waist, 0.135*w+grow, 0.118*w+grow, mt, 0.05)
		p.flat, p.front = 0.78, fr
		p = r.cone(r.waist, r.chest, 0.118*w+grow, 0.165*w+grow, mt, 0.05)
		p.flat, p.front = 0.76, fr
		p = r.cone(r.chest, r.neck.add(V{0, -0.05, 0}), 0.165*w+grow, 0.080*w+grow, mt, 0.06)
		p.flat, p.front = 0.72, fr
		r.cone(r.shL.add(V{-0.05, 0, 0}), r.shR.add(V{0.05, 0, 0}), 0.070*w+grow, 0.070*w+grow, mt, 0.05)
	}
	skirt := func(mt mat, len, wide, folds float64) {
		y := r.pelvis.Y - len
		p := r.cone(V{0, y + wide*0.2, 0.01}, r.waist.add(V{0, -0.02, 0}), wide*w, 0.125*w, mt, 0.03)
		p.folds, p.nf, p.flat, p.front = folds, 7, 0.86, fr
		if p.r1 > p.b.sub(p.a).len()+p.r2 { // sonst wird der Kegel zur Kugel
			p.r1 = p.b.sub(p.a).len() + p.r2 - 0.01
		}
	}
	// Hals
	r.cone(r.chest.lerp(r.neck, 0.6), r.skul, 0.058*b.limb, 0.056*b.limb, b.skin, 0.03)
	switch b.torso {
	case "gerippe":
		bn := b.skin
		r.next()
		for i := range 7 { // Wirbel
			r.ball(r.pelvis.lerp(r.neck, float64(i)/6).add(V{0, 0, -0.03}), V{0.034, 0.036, 0.034}, bn, 0.015)
		}
		r.ball(r.pelvis, V{0.125, 0.050, 0.070}, bn, 0.03)
		for i := range 5 {
			p := r.waist.lerp(r.neck, 0.28+0.15*float64(i))
			rr := 0.108 + 0.034*math.Sin(float64(i+1)*0.65)
			q := r.ring(p.add(V{0, 0, 0.02}), V{0, 1, 0.22}, rr, 0.0145, bn, 0.008)
			_ = q
		}
		r.cone(r.waist.add(V{0, 0.12, 0.13}), r.chest.add(V{0, 0.10, 0.13}), 0.018, 0.022, bn, 0.01)
		r.cone(r.shL, r.shR, 0.024, 0.024, bn, 0.02)
		if b.c1.c != (rgb{}) { // zerfetztes Tuch
			skirt(b.c1, 0.30, 0.17, 0.02)
		}
	case "robe":
		r.next()
		trunk(b.c1, 0.012)
		skirt(b.c1, r.pelvis.Y+0.02, 0.29, 0.030)
		r.next() // Streifen vorn und Saum
		y := 0.07
		p := r.cone(V{0, y - 0.04, 0.225 * w}, r.waist.add(V{0, 0, 0.090 * w}), 0.062, 0.040, b.c2, 0.02)
		p.flat, p.front = 0.6, fr
		p.folds, p.nf = 0.001, 3
		r.cone(r.waist.add(V{0, 0, 0.090 * w}), r.chest.add(V{0, 0.05, 0.088 * w}), 0.040, 0.036, b.c2, 0.02).flat = 0.8
		r.next()
		r.mantle(b.c2)
		r.next()
		for _, s := range []float64{1, -1} { // Borte beiderseits des Streifens
			r.cone(V{0.066 * s, y, 0.262 * w}, r.waist.add(V{0.046 * s, 0, 0.112 * w}), 0.0085, 0.0075, b.trim, 0)
		}
	case "tunika":
		r.next()
		trunk(b.c1, 0.010)
		skirt(b.c1, 0.26, 0.21, 0.016)
		r.next()
		r.ring(r.neck.add(V{0, -0.05, 0.01}), V{0, 1, 0.2}, 0.088*w, 0.020, b.trim, 0)
	case "gambeson": // gesteppt: Wülste rundum
		r.next()
		trunk(b.c1, 0.010)
		skirt(b.c1, 0.24, 0.20, 0.012)
		for i := range 6 {
			t := float64(i) / 5
			p := r.ring(r.waist.add(V{0, -0.04, 0}).lerp(r.chest.add(V{0, 0.06, 0}), t), V{0, 1, 0}, (0.112+0.040*t)*w, 0.020, b.c1, 0.012)
			p.flat, p.front = 0.80, fr
		}
		r.next()
		r.ring(r.neck.add(V{0, -0.05, 0.01}), V{0, 1, 0.2}, 0.088*w, 0.022, b.trim, 0)
	case "schuppen":
		r.next()
		trunk(b.c1, 0.018)
		skirt(b.c1, 0.27, 0.205, 0.008)
		r.next()
		r.ring(r.neck.add(V{0, -0.05, 0.01}), V{0, 1, 0.2}, 0.090*w, 0.022, b.trim, 0)
	case "beschlagen":
		r.next()
		trunk(b.c1, 0.014)
		r.next()
		skirt(b.c2, 0.24, 0.20, 0.014)
		r.next() // Nieten in Reihen
		for i := range 4 {
			for j := range 5 {
				t, a := float64(i)/3, (float64(j)-2)*0.42
				q := r.waist.add(V{0, 0.02, 0}).lerp(r.chest.add(V{0, 0.05, 0}), t)
				rr := (0.135 + 0.047*t) * w
				r.ball(q.add(V{rr * math.Sin(a), 0, rr*0.76*math.Cos(a) + 0.004}), V{0.012, 0.012, 0.010}, b.trimOr(iron), 0)
			}
		}
	case "leder":
		r.next()
		trunk(b.c1, 0.012)
		r.next()
		skirt(b.c2, 0.24, 0.20, 0.014)
		r.next() // Lederschichten über dem Bauch
		for i := range 3 {
			p := r.ring(r.waist.add(V{0, 0.005 + 0.055*float64(i), 0}), V{0, 1, 0.06}, (0.118+0.011*float64(i))*w, 0.024, mat{b.c1.c.mul(0.72), leather}, 0)
			p.flat, p.front = 0.80, fr
		}
		r.strap(1)
		r.collar(b.c2)
	case "kette":
		r.next()
		trunk(b.c1, 0.014)
		skirt(b.c1, 0.28, 0.20, 0.010)
		r.next()
		skirt(b.c2, 0.24, 0.215, 0.012) // Wappenrock
		p := r.cone(r.waist.add(V{0, -0.02, 0.03}), r.chest.add(V{0, 0.05, 0.045}), 0.105*w, 0.118*w, b.c2, 0.02)
		p.flat, p.front = 0.9, fr
	case "platte":
		r.next()
		trunk(b.c1, 0.016)
		r.next() // Bauchreifen, darüber der Harnisch mit Grat und Saum
		for i := range 3 {
			p := r.ring(r.waist.add(V{0, -0.010 + 0.050*float64(i), 0}), V{0, 1, 0.05}, (0.120+0.010*float64(i))*w, 0.027, b.c1, 0)
			p.flat, p.front = 0.80, fr
			r.next()
		}
		r.ball(r.chest.add(V{0.060 * w, 0.020, 0.062}), V{0.112 * w, 0.110, 0.092}, b.c1, 0.03)
		r.ball(r.chest.add(V{-0.060 * w, 0.020, 0.062}), V{0.112 * w, 0.110, 0.092}, b.c1, 0.03)
		r.next()
		tr := b.trimOr(gold)
		r.cone(r.chest.add(V{0, 0.105, 0.140 * w}), r.chest.add(V{0, -0.080, 0.150 * w}), 0.011, 0.014, tr, 0)
		for _, s := range []float64{1, -1} {
			r.cone(r.chest.add(V{0, -0.080, 0.148 * w}), r.chest.add(V{0.142 * w * s, -0.045, 0.108 * w}), 0.012, 0.010, tr, 0)
			r.cone(r.chest.add(V{0, 0.060, 0.152 * w}), r.chest.add(V{0.128 * w * s, 0.105, 0.108 * w}), 0.009, 0.008, tr, 0)
		}
		r.collar(b.c2)
		r.next()
		skirt(b.c2, 0.25, 0.20, 0.010)
		r.next()
		for i := range 2 { // Schoßplatten
			r.ring(r.pelvis.add(V{0, 0.05 - 0.07*float64(i), 0}), V{0, 1, 0}, 0.125*w+0.02*float64(i), 0.026, b.c1, 0)
		}
	case "nackt", "lumpen":
		r.next()
		trunk(b.skin, 0)
		if b.w > 1.15 { // Bauch und Brust
			r.ball(r.waist.add(V{0, 0.03, 0.05}), V{0.155 * w, 0.150, 0.130 * w}, b.skin, 0.06)
		}
		r.ball(r.chest.add(V{0.075 * w, 0.03, 0.070 * w}), V{0.088 * w, 0.070, 0.050 * w}, b.skin, 0.04)
		r.ball(r.chest.add(V{-0.075 * w, 0.03, 0.070 * w}), V{0.088 * w, 0.070, 0.050 * w}, b.skin, 0.04)
		for i := range 3 { // Bauchmuskeln
			for _, s := range []float64{1, -1} {
				if b.w <= 1.25 {
					r.ball(r.waist.add(V{0.036 * s, 0.10 - 0.062*float64(i), 0.080 * w}), V{0.036, 0.030, 0.026}, b.skin, 0.018)
				}
			}
		}
		r.next()
		skirt(b.c1, 0.22, 0.19, 0.020)
		if b.torso == "lumpen" {
			r.next()
			p := r.cone(r.shL.add(V{-0.03, 0.04, 0.03}), r.waist.add(V{-0.05, 0, 0.05}), 0.075*w, 0.10*w, b.c1, 0.02)
			p.flat, p.front = 0.8, fr
		}
	case "binden":
		r.next()
		trunk(b.c1, 0.006)
		r.next()
		for i := range 7 {
			t := float64(i) / 6
			p := r.pelvis.lerp(r.chest.add(V{0, 0.08, 0}), t)
			r.ring(p, V{0.25 * math.Sin(float64(i)*2.1), 1, 0.2}, 0.118*w+0.030*t, 0.020, b.c2, 0)
		}
	}
	if b.gem != nil { // Stein, bei großen Stücken mit leuchtender Fassung
		c := r.chest.add(V{0, 0.035, 0.135*w + 0.012})
		if b.torso == "platte" {
			c.Z += 0.016
		}
		r.next()
		r.ring(c, V{0, 0, 1}, 0.030, 0.009, b.trimOr(gold), 0)
		r.next()
		r.ball(c, V{0.022, 0.026, 0.018}, *b.gem, 0)
		if b.gemBig {
			for _, s := range []float64{1, -1} {
				r.cone(c.add(V{0.045 * s, 0.018, -0.004}), r.shL.lerp(r.shR, 0.5-0.42*s).add(V{0, 0.030, 0.062}), 0.0065, 0.004, *b.gem, 0)
			}
		}
	}
	if b.belt != nil {
		r.next()
		p := r.ring(r.waist.add(V{0, -0.05, 0}), V{0, 1, 0}, 0.122*w, 0.026, *b.belt, 0)
		_ = p
		r.next()
		q := r.waist.add(V{0, -0.055, 0.128 * w})
		r.box(q, V{0, 1, 0}, V{0.052, 0.046, 0.014}, 0.014, b.trimOr(gold), 0)
		r.next()
		r.box(q.add(V{0, 0, 0.010}), V{0, 1, 0}, V{0.030, 0.026, 0.012}, 0.008, dark, 0)
		r.next()
		gm := mat{b.c2.c.mul(1.9), gemst}
		if b.gem != nil {
			gm = *b.gem
		}
		r.ball(q.add(V{0, 0, 0.020}), V{0.016, 0.020, 0.012}, gm, 0)
		r.next()
		r.ring(r.waist.add(V{0, -0.095, 0}), V{0.10, 1, 0}, 0.128*w, 0.012, *b.belt, 0) // zweiter Riemen
		if b.torso != "robe" && b.torso != "nackt" && b.torso != "lumpen" {
			r.tabard()
		}
	}
	if b.pauld != nil {
		r.next()
		for _, s := range []V{r.shL, r.shR} {
			x := 0.035 * math.Copysign(1, s.X)
			sg := math.Copysign(1, s.X)
			ax := V{0.62 * sg, 1, 0}.unit()
			plate := func(c V, rx, ry float64) { // Schale, nach außen gekippt, mit Saum
				p := r.ball(c, V{rx, ry, rx * 1.02}, *b.pauld, 0)
				p.b = c.add(ax)
				if b.pauld.k != fur {
					r.next()
					r.ring(c.add(ax.mul(-ry*0.30)), ax, rx*0.965, 0.015, b.trimOr(gold), 0)
				}
				r.next()
			}
			plate(s.add(V{x * 2.0, -0.055, 0}), 0.108, 0.070)
			plate(s.add(V{x * 1.2, 0.020, 0}), 0.128, 0.092)
			if b.pauld.k == metal { // Grat und Niete
				r.cone(s.add(V{x*0.2 - 0.01*sg, 0.112, 0.02}), s.add(V{x*3.2 + 0.02*sg, 0.045, 0.05}), 0.016, 0.009, b.trimOr(gold), 0)
				r.next()
				r.ball(s.add(V{x * 1.6, 0.045, 0.118}), V{0.022, 0.022, 0.014}, b.trimOr(gold), 0)
			}
		}
	}
}

// mantle: kurzer Schulterkragen über Robe oder Wams, mit Borte und Spange.
func (r *rig) mantle(k mat) {
	b, w := r.b, r.b.w
	n := r.neck.add(V{0, -0.035, 0})
	r.next()
	p := r.cut(n.add(V{0, -0.200, 0.018}), n, 0.228*w, 0.085*w, 0, k, 0)
	p.flat, p.front, p.folds, p.nf = 0.66, V{0, 0, 1}, 0.010, 9
	r.next()
	p = r.ring(n.add(V{0, -0.200, 0.018}), V{0, 1, 0}, 0.226*w, 0.010, b.trimOr(gold), 0)
	p.flat, p.front = 0.66, V{0, 0, 1}
	r.collar(b.c1)
	r.next()
	c := n.add(V{0, -0.075, 0.125 * w})
	r.ball(c, V{0.034, 0.040, 0.018}, b.trimOr(gold), 0)
	r.next()
	r.ball(c.add(V{0, 0, 0.014}), V{0.018, 0.022, 0.012}, mat{b.c1.c.mul(2.2), gemst}, 0)
}

// collar: gewickeltes Halstuch.
func (r *rig) collar(k mat) {
	r.next()
	for i := range 3 {
		f := float64(i)
		r.ring(r.neck.add(V{0, -0.045 + 0.026*f, 0.012}), V{0.10 * (f - 1), 1, 0.22}, (0.094-0.012*f)*r.b.w, 0.026, k, 0.006)
	}
}

// strap: Riemen quer über die Brust, mit Schnalle und Tasche am Gürtel.
func (r *rig) strap(s float64) {
	a := r.shL.add(V{-0.06, 0.035, 0.070})
	m := r.chest.add(V{0.012, -0.010, 0.150 * r.b.w})
	z := r.waist.add(V{-0.095, -0.03, 0.088})
	r.next()
	for _, q := range [][2]V{{a, m}, {m, z}} {
		p := r.cone(q[0], q[1], 0.026, 0.026, hide, 0.01)
		p.flat, p.front = 0.45, V{0, 0.1, 1}
	}
	r.next()
	r.box(m, z.sub(a), V{0.028, 0.030, 0.016}, 0.006, r.b.trimOr(gold), 0)
	r.next()
	r.box(r.waist.add(V{0.115 * r.b.w, -0.115, 0.075}), V{0, 1, 0}, V{0.045, 0.045, 0.032}, 0.016, hide, 0)
	r.next()
	r.box(r.waist.add(V{0.115 * r.b.w, -0.090, 0.082}), V{0, 1, 0}, V{0.049, 0.022, 0.033}, 0.010, mat{hide.c.mul(0.7), leather}, 0)
}

// cuff: Stulpe, die sich zum Ellbogen weitet, mit Saum.
func (r *rig) cuff(el, ha V, k mat) {
	l := r.b.limb
	top := ha.lerp(el, 0.62)
	r.cut(top, ha, 0.088*l, 0.052*l, 0, k, 0.012)
	r.next()
	r.ring(top, el.sub(ha), 0.084*l, 0.013, r.b.trimOr(k), 0)
	if k.k == metal {
		r.ring(ha.lerp(el, 0.30), el.sub(ha), 0.064*l, 0.010, r.b.trimOr(k), 0)
	}
	r.next()
}

// hand: Handteller, vier gekrümmte Finger, Daumen.
func (r *rig) hand(h, d V, k mat) {
	l := r.b.limb
	r.ball(h.add(d.mul(0.020)), V{0.046 * l, 0.046 * l, 0.050 * l}, k, 0.02)
	if r.b.claws {
		return
	}
	s := d.cross(V{0, 1, 0}).unit()
	u := s.cross(d).unit()
	for i := range 4 {
		o := s.mul((float64(i) - 1.5) * 0.024 * l)
		p := h.add(d.mul(0.052 * l)).add(o).add(u.mul(0.012))
		q := p.add(d.mul(0.034 * l)).add(u.mul(-0.016 * l))
		r.cone(p, q, 0.0145*l, 0.0135*l, k, 0.008)
		r.cone(q, q.add(d.mul(0.004*l)).add(u.mul(-0.030*l)), 0.0135*l, 0.011*l, k, 0.006)
	}
	r.cone(h.add(d.mul(0.010)).add(u.mul(0.030*l)), h.add(d.mul(0.050*l)).add(u.mul(0.052*l)), 0.016*l, 0.012*l, k, 0.010)
}

// tabard: Schurz vorn, mit Saum und Zeichen, fällt zwischen die Knie.
func (r *rig) tabard() {
	b, w := r.b, r.b.w
	a := r.waist.add(V{0, -0.08, 0.125 * w})
	z := V{r.pelvis.X, r.pelvis.Y - 0.40, 0.215 * w}
	r.next()
	p := r.cone(a, z, 0.066*w, 0.092*w, b.c2, 0.01)
	p.flat, p.front, p.folds, p.nf = 0.26, V{0, 0, 1}, 0.010, 3
	r.next()
	for _, s := range []float64{1, -1} { // Saum
		r.cone(a.add(V{0.060 * w * s, 0, 0.006}), z.add(V{0.085 * w * s, 0.01, 0.012}), 0.007, 0.009, b.trimOr(gold), 0)
	}
	r.next()
	c := a.lerp(z, 0.60).add(V{0, 0, 0.030})
	r.ring(c, V{0, 0.2, 1}, 0.034, 0.007, b.trimOr(gold), 0)
	r.cone(c.add(V{0, 0.050, 0}), c.add(V{0, -0.050, 0}), 0.007, 0.004, b.trimOr(gold), 0)
}

// magic: leuchtende Kugel mit Schlieren in der erhobenen Hand.
func (r *rig) magic(po Pose) {
	if po.Hero != poseCast {
		return
	}
	c := po.Magic
	if c == "" {
		c = "#d070ff"
	}
	g := hx(c)
	h := r.haL.add(V{0.0, 0.13, 0.08})
	r.lamp, r.lampC = h, g.mul(1.6)
	r.next()
	r.ball(h, V{0.036, 0.036, 0.036}, mat{g.mix(rgb{1, 1, 1}, 0.75).mul(2.2), glow}, 0)
}

func (r *rig) cape(mt mat, wind bool) {
	if wind { // weht zur Seite
		w := r.b.w
		top := r.shL.lerp(r.shR, 0.5).add(V{0, 0.02, -0.095})
		mid := V{-0.20 * w, top.Y - 0.48, -0.30}
		end := V{-0.46 * w, 0.42, -0.40}
		r.next()
		for _, s := range [][3]V{{top, mid, {0.17, 0.27, 0}}, {mid, end, {0.27, 0.36, 0}}} {
			p := r.cone(s[1], s[0], s[2].Y*w, s[2].X*w, mt, 0.10)
			p.flat, p.front, p.folds, p.nf = 0.34, V{0.25, 0, 1}.unit(), 0.034, 6
		}
		r.next()
		r.ring(r.neck.add(V{0, -0.035, -0.01}), V{0, 1, 0.3}, 0.115*w, 0.042, mt, 0)
		return
	}
	r.next()
	top := r.shL.lerp(r.shR, 0.5).add(V{0, 0.02, -0.085})
	p := r.cone(V{0, 0.26, -0.24}, top, 0.25*r.b.w, 0.17*r.b.w, mt, 0)
	p.flat, p.front, p.folds, p.nf = 0.42, V{0, 0, 1}, 0.030, 6
	r.next()
	r.ring(r.neck.add(V{0, -0.035, -0.01}), V{0, 1, 0.3}, 0.105*r.b.w, 0.034, mt, 0)
}

func (r *rig) wings(mt mat) {
	for _, s := range []float64{1, -1} {
		r.next()
		a := r.chest.add(V{0.06 * s, 0.10, -0.12})
		k := a.add(V{0.30 * s, 0.36, -0.16})
		r.cone(a, k, 0.030, 0.026, mt, 0.02)
		for i := range 5 {
			t := float64(i) / 4
			e := k.add(V{(0.34 - 0.26*t) * s, 0.12 - 0.72*t, -0.05})
			p := r.cone(k.lerp(a, t*0.7), e, 0.055, 0.020, mt, 0.045)
			p.flat, p.front = 0.35, V{0, 0, 1}
		}
	}
}
