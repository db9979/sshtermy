package figure

import (
	"image"
	"image/draw"
	"math"
	"strings"
	"sync"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Gegenstände als räumliche Bilder: Waffen und Rüstung aus denselben Teilen,
// die der Held trägt, dazu Tränke, Steine, Werkstoffe, Essen.

// Item: Modell zu einer Bildkennung (i/, u/, m/, rw/, kd/, kf/, w/), auf
// w × h Bildpunkte eingepasst. false = dazu gibt es kein Modell.
func Item(id string, k content.Mark, w, h float64) (Pic, bool) {
	o, vw := itemModel(id, k)
	if o == nil {
		return Pic{}, false
	}
	return dyed(fit(o, vw, w, h), id), true
}

// fit: so groß wie möglich in w × h Bildpunkte.
func fit(o *model, vw view, w, h float64) Pic {
	ew, eh := o.extent(vw)
	vw.px = min(w/max(ew, 0.01), h/max(eh, 0.01))
	img, x, y := o.render(vw)
	r := tight(img)
	out := image.NewNRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(out, out.Bounds(), img, r.Min, draw.Src)
	p := Pic{Img: out, X: x - float64(r.Min.X), Y: y - float64(r.Min.Y)}
	if c := o.lampC; c != (rgb{}) {
		q := o.lamp.rotY(vw.yaw).rotX(vw.pitch)
		p.Hot = &Spark{X: p.X + q.X*vw.px, Y: p.Y - q.Y*vw.px, R: float32(math.Sqrt(c.r / 1.6)), G: float32(math.Sqrt(c.g / 1.6)), B: float32(math.Sqrt(c.b / 1.6))}
	}
	return p
}

// tight: durchsichtigen Rand wegschneiden.
func tight(img *image.NRGBA) image.Rectangle {
	b := img.Bounds()
	r := image.Rectangle{Min: b.Max, Max: b.Min}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.Pix[img.PixOffset(x, y)+3] > 24 {
				r.Min.X, r.Min.Y = min(r.Min.X, x), min(r.Min.Y, y)
				r.Max.X, r.Max.Y = max(r.Max.X, x+1), max(r.Max.Y, y+1)
			}
		}
	}
	if r.Empty() {
		return b
	}
	return r
}

// extent: Ausdehnung im Bild, aus einer kleinen Probe gemessen.
func (o *model) extent(vw view) (w, h float64) {
	vw.px = 30
	img, _, _ := o.render(vw)
	b := tight(img)
	return float64(b.Dx()) / vw.px, float64(b.Dy()) / vw.px
}

func gemC(id string) mat {
	return mat{map[string]rgb{"rubin": hx("#e02840"), "saphir": hx("#2a6cf0"), "topas": hx("#ffb020"), "smaragd": hx("#22b860"),
		"amethyst": hx("#a040e0"), "diamant": hx("#9cc0d4")}[id], gemst}
}

// facet: geschliffener Stein der Größe s um c.
func (o *model) facet(c V, s float64, k mat) {
	o.next()
	o.cut(c.add(V{0, 0.10 * s, 0}), c.add(V{0, 0.42 * s, 0}), 0.80*s, 0.46*s, 8, k, 0)
	o.cut(c.add(V{0, 0.02 * s, 0}), c.add(V{0, 0.10 * s, 0}), 0.80*s, 0.80*s, 8, k, 0)
	o.cut(c.add(V{0, -0.72 * s, 0}), c.add(V{0, 0.02 * s, 0}), 0.02*s, 0.80*s, 8, mat{k.c.mul(0.8), k.k}, 0)
	o.next()
	o.cut(c.add(V{0, 0.42 * s, 0}), c.add(V{0, 0.43 * s, 0}), 0.36*s, 0.36*s, 8, mat{k.c.mix(rgb{1, 1, 1}, 0.45), k.k}, 0)
}

func bottle(liquid mat, size float64, tall bool) *model {
	o := &model{}
	r, n := 0.34*size, 0.36*size
	if tall {
		r, n = 0.26*size, 0.52*size
	}
	glass := mat{liquid.c.mix(hx("#c8dce0"), 0.35), gemst}
	o.next()
	o.ball(V{0, r, 0}, V{r, r, r}, mat{liquid.c.mul(1.1), gemst}, 0.05)
	o.cone(V{0, r * 1.5, 0}, V{0, r*1.5 + n, 0}, 0.13*size, 0.095*size, glass, 0.10)
	o.next()
	o.ring(V{0, r*1.5 + n, 0}, V{0, 1, 0}, 0.095*size, 0.028*size, glass, 0)
	o.next()
	o.cone(V{0, r*1.5 + n - 0.02, 0}, V{0, r*1.5 + n + 0.12*size, 0}, 0.075*size, 0.088*size, m("#a07850", wood), 0)
	o.next() // Schnur mit Anhänger
	o.ring(V{0, r*1.5 + n*0.45, 0}, V{0.1, 1, 0}, 0.120*size, 0.016*size, hide, 0)
	o.box(V{0.13 * size, r*1.5 + n*0.18, 0.10 * size}, V{0.2, 1, 0}, V{0.045 * size, 0.065 * size, 0.008}, 0.004, m("#d8c8a0", cloth), 0)
	o.next() // Glanz
	o.ball(V{-r * 0.42, r * 1.35, r * 0.80}, V{0.055 * size, 0.085 * size, 0.02}, mat{rgb{1.5, 1.55, 1.6}, glow}, 0)
	for i := range 5 { // Bläschen
		a := float64(i) * 2.1
		o.ball(V{r * 0.5 * math.Cos(a), r * (0.6 + 0.16*float64(i)), r * 0.88}, V{0.018, 0.018, 0.018}, mat{liquid.c.mul(2.2), glow}, 0)
	}
	return o
}

func scroll(seal mat, runes string) *model {
	o := &model{}
	par := m("#dcc898", cloth)
	o.next()
	o.box(V{0, 0.42, 0}, V{0, 1, 0}, V{0.32, 0.34, 0.012}, 0.01, par, 0)
	for _, s := range []float64{0, 1} {
		y := 0.06 + 0.72*s
		o.next()
		o.cone(V{-0.36, y, 0.03}, V{0.36, y, 0.03}, 0.062, 0.062, par, 0)
		o.next()
		o.cone(V{-0.46, y, 0.03}, V{0.46, y, 0.03}, 0.026, 0.026, oak, 0)
		o.ball(V{-0.47, y, 0.03}, V{0.045, 0.045, 0.045}, gold, 0)
		o.ball(V{0.47, y, 0.03}, V{0.045, 0.045, 0.045}, gold, 0)
	}
	o.next()
	g := mat{hx(runes).mul(1.3), glow}
	for i := range 4 {
		y := 0.64 - 0.12*float64(i)
		for j := range 4 {
			x := -0.21 + 0.14*float64(j)
			o.cone(V{x - 0.025, y - 0.03*rnd(i, j), 0.018}, V{x + 0.03, y + 0.03*rnd(j, i+5), 0.018}, 0.010, 0.010, g, 0)
		}
	}
	o.next()
	o.ball(V{0.20, 0.14, 0.04}, V{0.065, 0.065, 0.022}, seal, 0)
	return o
}

func tome(cover mat, sign mat) *model {
	o := &model{}
	o.next()
	o.box(V{0, 0.42, 0}, V{0, 1, 0}, V{0.30, 0.40, 0.095}, 0.02, cover, 0)
	o.next()
	o.box(V{0.022, 0.42, 0}, V{0, 1, 0}, V{0.30, 0.375, 0.070}, 0.01, ivory, 0)
	o.next()
	for _, s := range [][2]float64{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}} { // Ecken
		o.box(V{0.265 * s[0], 0.42 + 0.365*s[1], 0}, V{0, 1, 0}, V{0.045, 0.045, 0.104}, 0.01, gold, 0)
	}
	o.next()
	o.ring(V{0, 0.42, 0.098}, V{0, 0, 1}, 0.13, 0.014, gold, 0)
	o.next()
	o.ball(V{0, 0.42, 0.098}, V{0.06, 0.075, 0.03}, sign, 0)
	return o
}

func amulet(gem mat, frame mat, spikes bool) *model {
	o := &model{}
	o.next()
	for i := range 22 { // Kette
		a := -math.Pi/2 + 0.32 + float64(i)/21*(2*math.Pi-0.64)
		p := V{0.36 * math.Cos(a), 0.66 + 0.40*math.Sin(a), 0}
		o.ring(p, V{math.Sin(a) * float64(i%2), -math.Cos(a) * float64(i%2), 1 - float64(i%2)*0.8}, 0.034, 0.011, frame, 0)
	}
	c := V{0, 0.14, 0.02}
	o.next()
	o.ring(c, V{0, 0, 1}, 0.15, 0.034, frame, 0)
	if spikes {
		for i := range 8 {
			a := float64(i) * math.Pi / 4
			d := V{math.Cos(a), math.Sin(a), 0}
			o.cone(c.add(d.mul(0.16)), c.add(d.mul(0.25)), 0.030, 0.004, frame, 0.01)
		}
	}
	o.next()
	o.ball(c, V{0.125, 0.125, 0.065}, gem, 0)
	o.next()
	o.ball(c.add(V{-0.045, 0.05, 0.055}), V{0.022, 0.028, 0.012}, mat{rgb{1.6, 1.6, 1.7}, glow}, 0)
	return o
}

func ring(band, gem mat, signet bool) *model {
	o := &model{}
	o.next()
	o.ring(V{0, 0.32, 0}, V{0, 0, 1}, 0.29, 0.058, band, 0)
	o.next()
	if signet {
		o.box(V{0, 0.66, 0}, V{0, 1, 0}, V{0.15, 0.045, 0.12}, 0.03, band, 0.03)
		o.next()
		o.ring(V{0, 0.71, 0}, V{0, 1, 0}, 0.075, 0.014, gem, 0)
		return o
	}
	for i := range 4 {
		a := float64(i)*math.Pi/2 + 0.7
		o.cone(V{0.05 * math.Cos(a), 0.60, 0.05 * math.Sin(a)}, V{0.12 * math.Cos(a), 0.76, 0.12 * math.Sin(a)}, 0.022, 0.016, band, 0.01)
	}
	o.facet(V{0, 0.76, 0}, 0.19, gem)
	return o
}

func boots(b build, high float64) *model {
	o := &model{}
	for i, x := range []float64{-0.17, 0.17} {
		z := -0.05 + 0.10*float64(i)
		o.next()
		o.cone(V{x, 0.10, z}, V{x, high, z - 0.02}, 0.105, 0.135, b.boots, 0.05)
		o.cone(V{x, 0.075, z - 0.02}, V{x * 1.12, 0.070, z + 0.26}, 0.092, 0.078, b.boots, 0.06)
		o.next()
		o.box(V{x * 1.05, 0.012, z + 0.10}, V{0, 1, 0}, V{0.085, 0.018, 0.23}, 0.015, dark, 0)
		o.next()
		o.ring(V{x, high, z - 0.02}, V{0, 1, 0}, 0.130, 0.022, b.trimOr(b.boots), 0)
		o.next()
		o.ball(V{x, high + 0.012, z - 0.02}, V{0.105, 0.012, 0.105}, black, 0)
		if b.boots.k == metal {
			for j := range 3 {
				o.ring(V{x, 0.16 + 0.10*float64(j), z}, V{0, 1, 0.1}, 0.112+0.008*float64(j), 0.018, b.boots, 0)
			}
		} else {
			o.ring(V{x, 0.20, z}, V{0, 1, 0}, 0.112, 0.016, hide, 0)
			o.box(V{x, 0.20, z + 0.115}, V{0, 1, 0}, V{0.024, 0.024, 0.010}, 0.005, gold, 0)
		}
		if b.bootTrim != nil {
			o.next()
			o.ring(V{x, high - 0.05, z - 0.02}, V{0, 1, 0}, 0.133, 0.010, *b.bootTrim, 0)
		}
	}
	return o
}

func gloves(k mat, f finish) *model {
	o := &model{}
	_, trim, _ := f.or(k, gold, oak)
	for _, s := range []float64{-1, 1} {
		c := V{0.21 * s, 0.42, 0}
		o.next()
		o.cone(c.add(V{0, -0.38, 0}), c.add(V{0, -0.10, 0}), 0.125, 0.085, k, 0.03)
		o.box(c, V{0, 1, 0}, V{0.095, 0.105, 0.045}, 0.04, k, 0.05)
		for i := range 4 {
			x := (float64(i) - 1.5) * 0.050
			l := 0.17 - 0.02*math.Abs(float64(i)-1.5)
			a := c.add(V{x, 0.09, 0})
			b := a.add(V{x * 0.25, l * 0.55, 0.012})
			o.cone(a, b, 0.030, 0.027, k, 0.015)
			o.cone(b, b.add(V{x * 0.1, l * 0.5, 0.035}), 0.027, 0.022, k, 0.008)
		}
		t := c.add(V{-0.085 * s, -0.02, 0.01})
		o.cone(t, t.add(V{-0.085 * s, 0.10, 0.04}), 0.034, 0.026, k, 0.02)
		o.next()
		o.ring(c.add(V{0, -0.36, 0}), V{0, 1, 0}, 0.128, 0.020, trim, 0)
		if k.k == metal {
			for i := range 3 {
				o.ring(c.add(V{0, -0.28 + 0.07*float64(i), 0}), V{0, 1, 0}, 0.115-0.010*float64(i), 0.018, k, 0)
			}
			for i := range 4 {
				o.ball(c.add(V{(float64(i) - 1.5) * 0.050, 0.095, 0.045}), V{0.022, 0.022, 0.020}, trim, 0)
			}
		}
		if f.lvl > 0 {
			o.next()
			o.ball(c.add(V{0, 0.01, 0.048}), V{0.032, 0.038, 0.020}, f.rune(0), 0)
		}
	}
	return o
}

// stand: Rüstung auf einem Ständer.
func stand(l content.Look) *model {
	b := heroBuild(l)
	b.skin, b.weapon, b.off, b.cape, b.hat = oak, "", "", nil, ""
	if l.Body != "robe" && l.Body != "magierrobe" {
		b.belt = pm(hide)
	}
	r := newRig(b, Pose{})
	r.elL, r.elR = r.shL.add(V{0.09, -0.22, 0.02}), r.shR.add(V{-0.09, -0.22, 0.02})
	r.haL, r.haR = r.elL.add(V{0.02, -0.17, 0.05}), r.elR.add(V{-0.02, -0.17, 0.05})
	r.torso()
	sl := b.c1
	switch b.torso {
	case "leder", "platte", "schuppen", "beschlagen":
		sl = b.c2
	}
	r.next()
	for _, j := range [2][3]V{{r.shL, r.elL, r.haL}, {r.shR, r.elR, r.haR}} {
		r.cone(j[0], j[1], 0.074, 0.070, sl, 0.03)
		if b.torso == "robe" || b.torso == "kette" || b.torso == "gambeson" {
			p := r.cone(j[2], j[1], 0.095*boolf(b.torso == "robe")+0.066*boolf(b.torso != "robe"), 0.068, sl, 0.03)
			p.folds, p.nf = 0.006, 5
		}
	}
	r.next()
	r.cone(V{0, 0.02, 0}, r.neck.add(V{0, 0.10, 0}), 0.030, 0.030, oak, 0)
	r.cone(V{-0.20, 0.03, 0}, V{0.20, 0.03, 0}, 0.030, 0.030, oak, 0.01)
	r.cone(V{0, 0.03, -0.2}, V{0, 0.03, 0.2}, 0.030, 0.030, oak, 0.01)
	r.ball(r.neck.add(V{0, 0.12, 0}), V{0.05, 0.05, 0.05}, oak, 0.02)
	return r.model
}

func helmet(l content.Look) *model {
	b := heroBuild(l)
	b.c2 = m("#a83232", cloth)
	r := &rig{model: &model{}, b: b, hr: 0.40, skul: V{0, 0.45, 0}}
	if b.hat != "stirnreif" {
		r.next()
		r.ball(V{0, 0.42, -0.02}, V{0.34, 0.36, 0.34}, black, 0)
	}
	r.hat()
	if b.hat == "kapuze" {
		r.next()
		r.ball(V{0, 0.45, 0.24}, V{0.27, 0.33, 0.20}, black, 0)
	}
	return r.model
}

func weaponItem(kind string, f finish) *model {
	r := &rig{model: &model{}, b: build{weapon: kind, mw: f}, gripUp: V{0.52, 0.85, 0}.unit(), haL: V{9, 0, 0}}
	switch kind {
	case "bogen", "langbogen", "komposit":
		r.gripUp = V{0.30, 0.95, 0}.unit()
	}
	r.arm()
	return r.model
}

func shieldItem(off string, f finish) *model {
	r := &rig{model: &model{}, b: build{off: off, mo: f}, gripUp: V{0, 1, 0}, haR: V{0, 0, 0}}
	r.arm()
	return r.model
}

func pile(n int, r float64, fn func(o *model, i int, p V)) *model {
	o := &model{}
	for i := range n {
		a := float64(i) * 2.4
		q := r * math.Sqrt(float64(i)/float64(n))
		o.next()
		fn(o, i, V{q * math.Cos(a), 0.05 + 0.10*(1-q/max(r, 0.01)), q * math.Sin(a) * 0.8})
	}
	return o
}

func bowl(c mat, bits []mat, steam bool) *model {
	o := &model{}
	o.next()
	o.cut(V{0, 0.02, 0}, V{0, 0.28, 0}, 0.20, 0.40, 0, m("#7a5030", wood), 0)
	o.cut(V{0, 0, 0}, V{0, 0.04, 0}, 0.16, 0.16, 0, m("#7a5030", wood), 0.03)
	o.next()
	o.ring(V{0, 0.30, 0}, V{0, 1, 0}, 0.40, 0.030, m("#8a6038", wood), 0)
	o.next()
	o.ball(V{0, 0.29, 0}, V{0.385, 0.045, 0.385}, c, 0)
	for i := range 14 {
		if len(bits) == 0 {
			break
		}
		a, q := float64(i)*2.4, 0.30*math.Sqrt(float64(i)/14)
		o.ball(V{q * math.Cos(a), 0.325, q * math.Sin(a)}, V{0.055, 0.038, 0.048}, bits[i%len(bits)], 0.01)
	}
	if steam {
		o.next() // Löffel
		o.cone(V{0.18, 0.33, 0.10}, V{0.52, 0.62, 0.02}, 0.022, 0.026, oak, 0)
	}
	return o
}

func board2(fn func(o *model)) *model { // Holzbrett mit Speise
	o := &model{}
	o.next()
	o.box(V{0, 0.03, 0}, V{0, 1, 0}, V{0.48, 0.030, 0.30}, 0.03, oak, 0)
	fn(o)
	return o
}

func fish(o *model, c V, l float64, k mat) {
	o.next()
	p := o.ball(c, V{l * 0.50, l * 0.13, l * 0.10}, k, 0.02)
	_ = p
	q := o.cone(c.add(V{-l * 0.42, 0, 0}), c.add(V{-l * 0.66, 0, 0}), 0.02, l*0.15, k, 0.03)
	q.flat, q.front = 0.25, V{0, 0, 1}
	o.next()
	o.ball(c.add(V{l * 0.38, l * 0.03, l * 0.08}), V{0.018, 0.018, 0.012}, black, 0)
}

func bread(o *model, c V, l float64, k mat) {
	o.next()
	o.ball(c, V{l, l * 0.52, l * 0.55}, k, 0)
	o.next()
	for i := range 3 {
		x := (float64(i) - 1) * l * 0.5
		o.cone(c.add(V{x - 0.05, l * 0.46, -0.10}), c.add(V{x + 0.05, l * 0.46, 0.10}), 0.018, 0.018, m("#e8cc98", cloth), 0)
	}
}

func itemModel(id string, k content.Mark) (*model, view) {
	std := view{yaw: 0.35, pitch: 0.38}
	flat := view{yaw: 0.12, pitch: 0.10}
	pre, name, _ := strings.Cut(content.Kind(id), "/")
	if pre == "u" { // mythisches oder einzigartiges Stück über seiner Grundform
		for _, u := range content.Get().Items.Uniques {
			if u.ID == name {
				return itemModel("i/"+u.Base, content.Mark{Uniq: u.ID, Rar: k.Rar})
			}
		}
		return nil, std
	}
	f := finishOf(k)
	if pre == "i" {
		if w := heroWeapon[name]; w != "" {
			vw := flat
			if w == "armbrust" { // von oben
				vw = view{yaw: -0.9, pitch: 0.75}
			}
			return weaponItem(w, f), vw
		}
		if name == "zauberbuch" {
			sign := mat{hx("#ff80c0").mul(1.6), glow}
			if f.lvl > 0 {
				sign = f.rune(0)
			}
			return tome(m("#6a2a5a", leather), sign), view{yaw: -0.45, pitch: 0.2}
		}
		b, _ := content.Get().Base(name)
		l := content.Look{Race: "mensch", Class: "krieger", Worn: true}
		for i := range l.Marks {
			l.Marks[i] = k
		}
		gem := func(def string) mat {
			if f.lvl > 0 {
				return f.rune(0)
			}
			return mat{hx(def), gemst}
		}
		met, _, _ := f.or(gold, gold, gold)
		if name == "ring" || name == "talisman" {
			met, _, _ = f.or(steel, steel, steel)
		}
		switch b.Slot {
		case content.SlotOffhand:
			return shieldItem(name, f), view{yaw: -0.15, pitch: 0.12}
		case content.SlotHead:
			l.Head = name
			return helmet(l), view{yaw: 0.55, pitch: 0.22}
		case content.SlotBody:
			l.Body = name
			if name == "robe" || name == "magierrobe" {
				l.Class = "magier"
			}
			return stand(l), view{yaw: 0.45, pitch: 0.18}
		case content.SlotHands:
			q := hide
			if name == "panzerhandschuhe" {
				q = steel
			}
			q, _, _ = f.or(q, q, q)
			return gloves(q, f), view{yaw: 0.25, pitch: 0.15}
		case content.SlotFeet:
			l.Feet = name
			return boots(heroBuild(l), map[string]float64{"lederstiefel": 0.46, "reisestiefel": 0.62, "eisenstiefel": 0.52}[name]), view{yaw: 0.75, pitch: 0.35}
		case content.SlotNeck:
			return amulet(gem(map[bool]string{true: "#2a8ae0", false: "#c04030"}[name == "amulett"]), met, name == "talisman"), flat
		case content.SlotRing:
			return ring(met, gem("#e02840"), name == "siegelring"), view{yaw: 0.55, pitch: 0.35}
		}
		switch name {
		case "heiltrank":
			return bottle(m2("#e0283c"), 1, false), std
		case "grosser_heiltrank":
			return bottle(m2("#ff2038"), 1.25, true), std
		case "manatrank":
			return bottle(m2("#2a68ff"), 1, true), std
		case "eisphiole":
			return bottle(m2("#90e8ff"), 0.9, true), std
		case "feuerflasche":
			o := bottle(m2("#ff7a1c"), 1, false)
			o.next()
			for i := range 4 {
				o.ball(V{0.03 * rnd(i, 1), 1.0 + 0.06*float64(i), 0}, V{0.07 - 0.014*float64(i), 0.08, 0.06}, flameM, 0.04)
			}
			return o, std
		case "donnerkugel":
			o := &model{}
			o.next()
			o.ball(V{0, 0.34, 0}, V{0.34, 0.34, 0.34}, m("#4a4e58", metal), 0)
			o.next()
			o.ring(V{0, 0.34, 0}, V{0.3, 1, 0}, 0.34, 0.035, gold, 0)
			o.cone(V{0, 0.66, 0}, V{0, 0.74, 0}, 0.08, 0.07, gold, 0)
			o.next()
			o.cone(V{0, 0.74, 0}, V{0.10, 0.92, 0.03}, 0.018, 0.014, hide, 0)
			o.next()
			o.ball(V{0.10, 0.94, 0.03}, V{0.05, 0.06, 0.05}, mat{rgb{1.6, 1.9, 2.4}, glow}, 0)
			for i := range 6 { // Funken über der Schale
				a := float64(i) * 1.05
				p := V{0.345 * math.Cos(a), 0.34 + 0.16*math.Sin(a*2.3), 0.30 * math.Abs(math.Sin(a))}
				o.cone(p, p.add(V{0.07, 0.06, 0.02}), 0.010, 0.006, mat{rgb{1.1, 1.5, 2.4}, glow}, 0)
			}
			return o, std
		case "rolle_erkennen":
			return scroll(m("#a83232", metal), "#4a90ff"), view{yaw: 0.3, pitch: 0.2}
		case "zauberrolle":
			return scroll(m("#6a3a9a", metal), "#b050ff"), view{yaw: 0.3, pitch: 0.2}
		case "zauberfibel":
			return tome(m("#3a4a8a", leather), mat{hx("#ffd070").mul(1.6), glow}), view{yaw: 0.5, pitch: 0.2}
		case "verband":
			o := &model{}
			lin := m("#e8e0cc", cloth)
			o.next()
			o.cone(V{-0.22, 0.24, 0}, V{0.22, 0.24, 0}, 0.22, 0.22, lin, 0)
			for i := range 4 {
				o.next()
				o.ring(V{0.22, 0.24, 0}, V{1, 0, 0}, 0.05+0.05*float64(i), 0.012, m("#b8ac90", cloth), 0)
			}
			o.next()
			o.box(V{0.05, 0.02, 0.32}, V{0, 1, 0}, V{0.20, 0.012, 0.26}, 0.01, lin, 0.02)
			o.next()
			o.box(V{-0.02, 0.24, 0.222}, V{0, 1, 0}, V{0.035, 0.11, 0.010}, 0.005, m("#c02a30", cloth), 0)
			o.box(V{-0.02, 0.24, 0.222}, V{0, 1, 0}, V{0.11, 0.035, 0.010}, 0.005, m("#c02a30", cloth), 0)
			return o, view{yaw: 0.6, pitch: 0.4}
		case "wetzstein":
			o := &model{}
			o.next()
			o.box(V{0, 0.10, 0}, V{0, 1, 0}, V{0.46, 0.10, 0.17}, 0.03, m("#8a9098", stone), 0)
			o.next()
			o.box(V{0, 0.205, 0}, V{0, 1, 0}, V{0.42, 0.012, 0.13}, 0.01, m("#aab4bc", stone), 0)
			o.next()
			p := o.cone(V{-0.38, 0.27, 0.10}, V{0.30, 0.30, -0.02}, 0.055, 0.050, mat{steel.c, edge}, 0)
			p.flat, p.front = 0.25, V{0, 1, 0.3}
			o.next()
			o.cone(V{-0.38, 0.27, 0.10}, V{-0.60, 0.26, 0.14}, 0.034, 0.036, hide, 0)
			return o, std
		}
		return nil, std
	}
	if g, tier, ok := strings.Cut(name, "_"); pre == "m" && ok {
		n := float64(tier[0] - '0')
		o := &model{}
		if n == 1 { // Splitter
			for i := range 3 {
				p := V{0.26 * (float64(i) - 1), 0.12, 0.08 * rnd(i, 3)}
				o.next()
				o.cut(p, p.add(V{0.10 * rnd(i, 1), 0.34 + 0.08*rnd(i, 2), 0}), 0.12, 0.012, 5, gemC(g), 0)
				o.cut(p.add(V{0, -0.14, 0}), p, 0.04, 0.12, 5, gemC(g), 0)
			}
			return o, std
		}
		o.facet(V{0, 0.5, 0}, 0.5+0.12*n, gemC(g))
		if n == 3 {
			o.next()
			for i := range 6 { // Funkeln
				a := float64(i) * 1.05
				p := V{0.72 * math.Cos(a), 0.55 + 0.45*math.Sin(a), 0.1}
				o.cone(p.add(V{0, -0.06, 0}), p.add(V{0, 0.06, 0}), 0.004, 0.010, mat{gemC(g).c.mix(rgb{1, 1, 1}, 0.7).mul(1.8), glow}, 0)
				o.cone(p.add(V{-0.06, 0, 0}), p.add(V{0.06, 0, 0}), 0.004, 0.010, mat{gemC(g).c.mix(rgb{1, 1, 1}, 0.7).mul(1.8), glow}, 0)
			}
		}
		return o, view{yaw: 0.2, pitch: 0.45}
	}
	switch id {
	case "m/eisen":
		return pile(7, 0.36, func(o *model, i int, p V) {
			q := o.box(p, V{rnd(i, 1), 1, rnd(i, 2)}, V{0.15, 0.030, 0.09}, 0.012, m([]string{"#7c838e", "#8a6a54", "#5f6670"}[i%3], metal), 0)
			q.front = V{rnd(i, 3), 0.2, 1}
			if i%2 == 0 {
				o.next()
				o.ring(p.add(V{0.05, 0.08, 0}), V{rnd(i, 4), 1, 0.4}, 0.08, 0.022, iron, 0)
			}
		}), std
	case "m/sternmetall":
		return pile(4, 0.26, func(o *model, i int, p V) {
			o.box(p.add(V{0, 0.05, 0}), V{0.1 * rnd(i, 1), 1, 0.1}, V{0.22, 0.075, 0.11}, 0.03, m("#8a9ad8", metal), 0)
			o.next()
			o.ball(p.add(V{0.08, 0.13, 0.06}), V{0.024, 0.012, 0.024}, mat{rgb{1.6, 1.8, 2.6}, glow}, 0)
		}), std
	case "m/holz", "n/r_holz":
		return pile(6, 0.30, func(o *model, i int, p V) {
			y := []float64{0.10, 0.10, 0.10, 0.28, 0.28, 0.46}[i]
			x := []float64{-0.21, 0, 0.21, -0.105, 0.105, 0}[i]
			o.cone(V{x, y, -0.36}, V{x, y, 0.36}, 0.10, 0.10, oak, 0)
			o.next()
			o.cut(V{x, y, 0.40}, V{x, y, 0.46}, 0.086, 0.086, 0, m("#d8b078", wood), 0)
			o.next()
			o.ring(V{x, y, 0.462}, V{0, 0, 1}, 0.045, 0.006, m("#a07848", wood), 0)
		}), view{yaw: 0.6, pitch: 0.3}
	case "m/leder":
		return pile(3, 0.05, func(o *model, i int, p V) {
			y := 0.05 + 0.09*float64(i)
			q := o.ball(V{0.05 * rnd(i, 1), y, 0}, V{0.44 - 0.05*float64(i), 0.045, 0.32 - 0.03*float64(i)}, m([]string{"#6b4527", "#8a5a32", "#5a3820"}[i], leather), 0)
			_ = q
			o.cone(V{0.36, y, 0.1}, V{0.52, y - 0.02, 0.2}, 0.07, 0.03, m([]string{"#6b4527", "#8a5a32", "#5a3820"}[i], leather), 0.06)
		}), std
	case "m/stoff":
		return pile(3, 0.2, func(o *model, i int, p V) {
			x := []float64{-0.19, 0.19, 0}[i]
			y := []float64{0.17, 0.17, 0.46}[i]
			c := m([]string{"#8a3a4a", "#3a5a8a", "#c8b890"}[i], cloth)
			o.cut(V{x, y, -0.36}, V{x, y, 0.36}, 0.175, 0.175, 0, c, 0)
			for j := range 3 {
				o.next()
				o.ring(V{x, y, 0.362}, V{0, 0, 1}, 0.04+0.05*float64(j), 0.010, mat{c.c.mul(0.7), cloth}, 0)
			}
			o.next()
			o.cone(V{x, y, -0.36}, V{x, y, 0.42}, 0.030, 0.030, oak, 0)
		}), view{yaw: 0.7, pitch: 0.3}
	case "m/knochen":
		return bones(1), std
	case "m/kraut", "kf/kraut":
		return pile(9, 0.12, func(o *model, i int, p V) {
			a := float64(i)/8*2.4 - 1.2
			t := V{0.60 * math.Sin(a), 0.75 * math.Cos(a), 0.10 * rnd(i, 1)}
			o.cone(V{0, 0, 0}, t, 0.016, 0.010, m("#6a8a3a", foliage), 0)
			for j := range 4 {
				q := t.mul(0.45 + 0.17*float64(j))
				l := o.ball(q, V{0.045, 0.11, 0.02}, m([]string{"#4a8a3a", "#6aa84a"}[(i+j)%2], leather), 0)
				l.b = q.add(V{math.Pow(-1, float64(j)), 0.6, 0})
			}
			if i%3 == 0 {
				o.next()
				o.ball(t, V{0.05, 0.05, 0.05}, m("#e8d0f0", cloth), 0)
			}
			if i == 8 {
				o.next()
				o.ring(V{0, 0.10, 0}, V{0, 1, 0}, 0.07, 0.03, m("#c8a868", cloth), 0)
			}
		}), flat
	case "m/salzkristall", "m/seelensplitter":
		c := mat{hx("#a8c0cc"), gemst}
		if id != "m/salzkristall" {
			c = mat{hx("#7a50e0"), gemst}
		}
		return pile(7, 0.26, func(o *model, i int, p V) {
			d := V{0.35 * p.X, 1, 0.3 * p.Z}.unit()
			l := 0.62 - 0.06*float64(i)
			o.cut(p, p.add(d.mul(l*0.75)), 0.115, 0.095, 6, c, 0)
			o.cut(p.add(d.mul(l*0.75)), p.add(d.mul(l)), 0.095, 0.005, 6, c, 0)
			if c.c.b > c.c.g*1.5 {
				o.next()
				o.cone(p.add(d.mul(l*0.2)), p.add(d.mul(l*0.7)).add(V{0, 0, 0.09}), 0.012, 0.012, mat{rgb{1.5, 1.0, 2.6}, glow}, 0)
			}
		}), std
	case "m/runenstaub":
		o := &model{}
		o.next()
		o.cut(V{0, 0.0, 0}, V{0, 0.32, 0}, 0.44, 0.03, 0, m("#7ab0c8", stone), 0)
		for i := range 26 {
			a, q := float64(i)*2.4, 0.42*math.Sqrt(float64(i)/26)
			o.next()
			o.ball(V{q * math.Cos(a), 0.34 - 0.70*q + 0.05*math.Abs(rnd(i, 1)), q * math.Sin(a)}, V{0.016, 0.016, 0.016}, mat{rgb{0.7, 1.7, 2.3}, glow}, 0)
		}
		return o, std
	case "m/essenz":
		o := &model{}
		o.next()
		o.ball(V{0, 0.45, 0}, V{0.22, 0.22, 0.22}, mat{hx("#b070ff").mul(1.5), glow}, 0)
		for i := range 3 {
			o.next()
			o.ring(V{0, 0.45, 0}, V{math.Cos(float64(i) * 1.05), 0.7, math.Sin(float64(i) * 1.05)}, 0.36, 0.016, mat{[]rgb{{1.3, 0.7, 2.2}, {0.7, 1.1, 2.4}, {1.9, 0.9, 1.6}}[i], glow}, 0)
		}
		return o, std
	}
	switch pre {
	case "rw":
		return wordStone(name), view{yaw: 0.3, pitch: 0.15}
	case "kd", "kf":
		return food(id), view{yaw: 0.3, pitch: 0.55}
	case "w":
		return service(name), std
	}
	return nil, std
}

func m2(s string) mat { return mat{hx(s), ice} }

// wordStone: Tafel mit den Steinen eines Runenworts.
func wordStone(id string) *model {
	for _, w := range content.Get().Craft.Words {
		if w.ID != id {
			continue
		}
		o := &model{}
		o.next()
		o.box(V{0, 0.5, 0}, V{0, 1, 0}, V{0.34, 0.46, 0.085}, 0.07, m("#5c5c68", wood), 0)
		o.next()
		c := gemC(w.Gems[0]).c.mix(rgb{1, 1, 1}, 0.15).mul(1.8)
		for i := range 5 { // Rune: für jedes Wort eine andere
			a, b := V{0.17 * rnd(len(id)*3+i, int(id[0])), 0.30 + 0.09*float64(i), 0.165}, V{0.17 * rnd(i, int(id[len(id)-1])), 0.36 + 0.09*float64(i), 0.165}
			o.cone(a, b, 0.014, 0.014, mat{c, glow}, 0)
		}
		o.cone(V{0, 0.26, 0.165}, V{0, 0.80, 0.165}, 0.016, 0.016, mat{c, glow}, 0)
		for i, g := range w.Gems {
			x := (float64(i) - float64(len(w.Gems)-1)/2) * 0.19
			o.next()
			o.ring(V{x, 0.14, 0.160}, V{0, 0, 1}, 0.062, 0.018, gold, 0)
			o.next()
			o.ball(V{x, 0.14, 0.168}, V{0.055, 0.055, 0.035}, gemC(g), 0)
		}
		return o
	}
	return nil
}

func food(id string) *model {
	broth := func(s string) mat { return m(s, skin) }
	switch id {
	case "kf/fleisch", "kd/braten":
		return board2(func(o *model) {
			o.next()
			o.ball(V{-0.05, 0.20, 0}, V{0.28, 0.17, 0.19}, m("#8a3a28", skin), 0.03)
			o.cone(V{0.15, 0.20, 0}, V{0.34, 0.24, 0}, 0.12, 0.05, m("#8a3a28", skin), 0.06)
			o.next()
			o.cone(V{0.30, 0.235, 0}, V{0.52, 0.27, 0}, 0.030, 0.026, boneM, 0)
			o.ball(V{0.54, 0.29, 0.02}, V{0.045, 0.04, 0.04}, boneM, 0.01)
			o.ball(V{0.54, 0.25, -0.02}, V{0.045, 0.04, 0.04}, boneM, 0.01)
			if id == "kd/braten" {
				for i := range 5 {
					o.next()
					a := float64(i)*0.9 + 0.5
					o.ball(V{0.36 * math.Cos(a), 0.09, 0.24 * math.Sin(a)}, V{0.055, 0.045, 0.05}, m([]string{"#c87a2a", "#7a9a3a"}[i%2], foliage), 0)
				}
			}
		})
	case "kf/fisch", "kd/aal", "kd/hering":
		return board2(func(o *model) {
			c := m(map[string]string{"kf/fisch": "#8a9aa8", "kd/aal": "#5a4430", "kd/hering": "#a0acb8"}[id], scale)
			fish(o, V{0, 0.12, -0.08}, 0.70, c)
			fish(o, V{0.04, 0.12, 0.13}, 0.60, c)
			if id == "kd/hering" {
				o.next()
				o.ball(V{-0.28, 0.12, 0.10}, V{0.13, 0.08, 0.11}, m("#d88a40", skin), 0)
			}
		})
	case "kf/pilz", "kd/pilzpfanne":
		o := pile(6, 0.28, func(o *model, i int, p V) {
			h := 0.16 + 0.05*rnd(i, 1)
			o.cone(p, p.add(V{0, h, 0}), 0.05, 0.04, ivory, 0)
			o.next()
			o.ball(p.add(V{0, h, 0}), V{0.12, 0.075, 0.12}, m([]string{"#8a5a34", "#a8683a"}[i%2], skin), 0)
		})
		if id == "kd/pilzpfanne" {
			o.next()
			o.cut(V{0, -0.04, 0}, V{0, 0.06, 0}, 0.38, 0.44, 0, m("#3a3c42", metal), 0)
			o.next()
			o.cone(V{0.40, 0.04, 0}, V{0.85, 0.12, 0}, 0.035, 0.030, oak, 0)
		}
		return o
	case "kf/beere":
		return pile(16, 0.32, func(o *model, i int, p V) {
			o.ball(p.add(V{0, 0.05, 0}), V{0.085, 0.085, 0.085}, m([]string{"#4a3a8a", "#8a2a4a", "#3a3a78"}[i%3], ice), 0)
		})
	case "kf/korn":
		return pile(9, 0.10, func(o *model, i int, p V) {
			a := float64(i)/8*1.4 - 0.7
			t := V{0.55 * math.Sin(a), 0.85 * math.Cos(a), 0.05 * rnd(i, 1)}
			o.cone(V{}, t, 0.012, 0.010, m("#c8a048", cloth), 0)
			for j := range 6 {
				q := t.mul(0.72 + 0.06*float64(j))
				l := o.ball(q.add(V{0.022 * math.Pow(-1, float64(j)), 0, 0}), V{0.022, 0.050, 0.022}, m("#e0b850", cloth), 0)
				l.b = q.add(V{math.Pow(-1, float64(j)), 1.4, 0})
			}
		})
	case "kf/ruebe", "kd/kuerbis":
		o := &model{}
		for i := range 8 {
			a := float64(i) * math.Pi / 4
			o.next()
			o.ball(V{0.15 * math.Cos(a), 0.24, 0.15 * math.Sin(a)}, V{0.19, 0.23, 0.19}, m("#d07828", skin), 0.01)
		}
		o.next()
		o.cone(V{0, 0.44, 0}, V{0.05, 0.60, 0}, 0.045, 0.030, m("#6a7a3a", wood), 0)
		if id == "kf/ruebe" {
			o.next()
			o.cone(V{0.52, 0.17, 0.12}, V{0.62, -0.02, 0.36}, 0.13, 0.01, m("#b04870", skin), 0)
			o.next()
			for i := range 4 {
				o.cone(V{0.50, 0.26, 0.10}, V{0.40 + 0.1*float64(i), 0.52, 0.02}, 0.02, 0.04, m("#5a8a3a", foliage), 0)
			}
		} else {
			o.next()
			o.ball(V{0, 0.49, 0.10}, V{0.10, 0.03, 0.08}, m("#f0d8a0", ice), 0.02)
		}
		return o
	case "kf/honig":
		o := &model{}
		o.next()
		o.ball(V{0, 0.28, 0}, V{0.30, 0.28, 0.30}, m("#a86a38", stone), 0)
		o.next()
		o.ring(V{0, 0.50, 0}, V{0, 1, 0}, 0.19, 0.045, m("#a86a38", stone), 0)
		o.next()
		o.ball(V{0, 0.52, 0}, V{0.18, 0.03, 0.18}, mat{hx("#ffb020").mul(1.1), ice}, 0)
		o.cone(V{0.12, 0.52, 0.14}, V{0.16, 0.30, 0.27}, 0.045, 0.03, mat{hx("#ffb020"), ice}, 0.03)
		o.next()
		o.cone(V{0.02, 0.50, 0}, V{0.28, 0.92, -0.05}, 0.022, 0.022, oak, 0)
		return o
	case "kd/schmalzbrot", "kd/beerenkuchen":
		return board2(func(o *model) {
			if id == "kd/schmalzbrot" {
				bread(o, V{-0.10, 0.20, -0.05}, 0.27, m("#6a4426", cloth))
				o.next()
				o.box(V{0.27, 0.09, 0.10}, V{0, 1, 0}, V{0.14, 0.03, 0.11}, 0.03, m("#8a5c34", cloth), 0)
				o.next()
				o.box(V{0.27, 0.125, 0.10}, V{0, 1, 0}, V{0.12, 0.012, 0.09}, 0.01, ivory, 0)
				return
			}
			o.next()
			o.cut(V{0, 0.06, 0}, V{0, 0.18, 0}, 0.28, 0.33, 0, m("#c08a48", cloth), 0)
			o.next()
			o.ball(V{0, 0.19, 0}, V{0.29, 0.04, 0.29}, m("#4a2a6a", ice), 0)
			for i := range 12 {
				a, q := float64(i)*2.4, 0.25*math.Sqrt(float64(i)/12)
				o.next()
				o.ball(V{q * math.Cos(a), 0.225, q * math.Sin(a)}, V{0.042, 0.042, 0.042}, m([]string{"#5a3a9a", "#8a2a5a"}[i%2], ice), 0)
			}
		})
	case "kd/graupen":
		return bowl(broth("#c8a868"), []mat{m("#e0c890", skin), m("#c87a2a", skin), m("#7a9a3a", foliage)}, true)
	case "kd/nesselsuppe":
		return bowl(broth("#5a8a3a"), []mat{m("#8ab850", foliage), ivory}, true)
	case "kd/honigbrei":
		return bowl(broth("#e0c878"), []mat{mat{hx("#ffb020"), ice}}, true)
	case "kd/linsen":
		return bowl(broth("#8a5a30"), []mat{m("#6a4424", skin), m("#c0504a", skin)}, true)
	case "kd/krabbensuppe":
		return bowl(broth("#d0683a"), []mat{m("#f0a080", skin), m("#e8584a", skin), m("#7a9a3a", foliage)}, true)
	}
	return nil
}

// service: Dienste an der Werkbank.
func service(id string) *model {
	o := anvil(0)
	switch id {
	case "bohren", "loesen", "ziehen", "praegen":
		g := map[string]string{"bohren": "saphir", "loesen": "rubin", "ziehen": "amethyst", "praegen": "topas"}[id]
		o.facet(V{0, 1.02, 0}, 0.20, gemC(g))
	case "aufwerten":
		for i := range 3 {
			o.next()
			y := 0.95 + 0.16*float64(i)
			for _, s := range []float64{1, -1} {
				o.cone(V{0, y + 0.10, 0}, V{0.14 * s, y, 0}, 0.024, 0.018, mat{rgb{2.2, 1.6, 0.6}, glow}, 0.01)
			}
		}
	default:
		o.next()
		o.box(V{0.02, 0.92, 0}, V{0, 1, 0}, V{0.26, 0.035, 0.05}, 0.02, mat{rgb{2.4, 1.0, 0.3}, glow}, 0)
	}
	return o
}

// HasItem: gibt es zu dieser Bildkennung ein Modell?
func HasItem(id string) bool {
	if v, ok := hasItem.Load(id); ok {
		return v.(bool)
	}
	o, _ := itemModel(id, content.Mark{})
	hasItem.Store(id, o != nil)
	return o != nil
}

var hasItem sync.Map

// RarColor: Leuchtfarbe eines besonderen Stücks.
func RarColor(k content.Mark) (r, g, b float32, ok bool) {
	f := finishOf(k)
	if f.lvl < 1 || len(f.runes) == 0 {
		return 0, 0, 0, false
	}
	c := f.runes[0]
	return float32(c.r), float32(c.g), float32(c.b), true
}
