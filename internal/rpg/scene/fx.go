package scene

import (
	"image"
	"math"
	"time"
)

// Zauber und Hiebe. Jede Schule hat ihr eigenes Aussehen (style), jede Art
// von Zauber ihre eigene Form (Geschoss, Fläche, Schild, Heilung …). Alles
// besteht aus den Stempeln in stamps.go und wirft Licht auf die Umgebung.

type style struct {
	core, main, dark col
	light            col
	dim              bool // schluckt Licht (Schatten): dunkel statt leuchtend
}

var styles = map[string]style{
	"feuer":    {core: hx("#fff2c0"), main: hx("#ff8a2c"), dark: hx("#b02c0a"), light: hx("#ff8a48")},
	"eis":      {core: hx("#f4fcff"), main: hx("#8ad0f4"), dark: hx("#3a78b0"), light: hx("#8ac8ff")},
	"blitz":    {core: hx("#ffffff"), main: hx("#a8c0ff"), dark: hx("#5a68d8"), light: hx("#b0c0ff")},
	"licht":    {core: hx("#ffffff"), main: hx("#ffe49a"), dark: hx("#d8a03c"), light: hx("#ffe6a8")},
	"schatten": {core: hx("#c89af0"), main: hx("#5a3480"), dark: hx("#140a20"), light: hx("#7a50b0"), dim: true},
	"blut":     {core: hx("#ff8a7a"), main: hx("#b0181c"), dark: hx("#4a0608"), light: hx("#c83a34")},
	"natur":    {core: hx("#e0f4a0"), main: hx("#6aa03c"), dark: hx("#2c4a1c"), light: hx("#98c860")},
	"rune":     {core: hx("#e4fbff"), main: hx("#4cc4c8"), dark: hx("#1c6a78"), light: hx("#6ad4e0")},
	"klang":    {core: hx("#fff0d8"), main: hx("#d8a868"), dark: hx("#8a5a34"), light: hx("#e0b880")},
	"kniffe":   {core: hx("#f0f0f0"), main: hx("#a8a8b0"), dark: hx("#5a5048"), light: hx("#c0b8a8")},
	"gift":     {core: hx("#e0ff90"), main: hx("#88b830"), dark: hx("#34501a"), light: hx("#a0d050")},
	"stahl":    {core: hx("#ffffff"), main: hx("#d8dce4"), dark: hx("#6a6e78"), light: hx("#c8ccd8")},
}

func styleOf(id string) style {
	if s, ok := styles[id]; ok {
		return s
	}
	return styles["stahl"]
}

func (s *Stage) effects(f *frame, now time.Time) {
	for i := range s.acts {
		a := &s.acts[i]
		if now.Before(a.at) {
			continue
		}
		fly := now.Sub(a.at).Seconds() / max(a.hit.Sub(a.at).Seconds(), 0.001) // 0 … 1 bis zum Treffer
		after := now.Sub(a.hit).Seconds() / max(a.end.Sub(a.hit).Seconds(), 0.001)
		f.act(&a.Act, i, fly, after, s.hitAt(i))
	}
}

// hitAt: getroffene Figuren einer Aktion.
func (s *Stage) hitAt(act int) [][2]float64 {
	var out [][2]float64
	for _, h := range s.hits {
		if h.Act == act && h.Kind != "miss" {
			out = append(out, [2]float64{h.X, h.Y})
		}
	}
	return out
}

func (f *frame) act(a *Act, seed int, fly, after float64, hits [][2]float64) {
	st := styleOf(a.Style)
	ax, ay := f.pos(a.From[0], a.From[1]-0.62)
	bx, by := f.pos(a.To[0], a.To[1]-0.55)
	fx, fy := f.pos(a.From[0], a.From[1])
	gx, gy := f.pos(a.To[0], a.To[1])
	seed = seed*31 + int(a.From[0]*7+a.From[1]*13+a.To[0]*17)
	boom := func() {
		if after >= 0 && after < 1 {
			f.impact(a.Style, st, bx, by, after, 1, seed)
		}
	}
	switch a.Kind {
	case "melee", "push", "leap":
		if after >= -0.3 && after < 0.8 {
			f.slash(st, bx, by, math.Atan2(by-ay, bx-ax), (after+0.3)/1.1)
		}
		if a.Style != "stahl" {
			boom()
		}
	case "shot":
		if fly < 1 {
			f.arrow(f.st.arrow, ax, ay, bx, by, fly, hx("#d8c8a8"), 0)
		} else if after < 0.5 {
			f.sparks(bx, by, after*2, 0.35, 7, hx("#ffe0b0"), seed)
		}
	case "throw":
		if fly < 1 {
			f.arrow(f.st.drop, ax, ay, bx, by, fly, st.main, fly*14)
		} else {
			boom()
		}
	case "bolt", "drain":
		if a.Style == "blitz" {
			if fly >= 0.5 && after < 0.45 {
				k := float32(1 - max(after, 0)/0.45)
				f.bolt(st, ax, ay, bx, by, seed+int(f.t*24), k)
			}
		} else if fly < 1 {
			f.missile(a.Style, st, ax, ay, bx, by, fly, seed)
		}
		if a.Kind == "drain" && after > 0 { // es fließt zurück
			for i := range 16 {
				q := after*1.5 - float64(i)*0.035
				if q <= 0 || q >= 1 {
					continue
				}
				x, y := bx+(ax-bx)*q, by+(ay-by)*q-math.Sin(q*math.Pi)*f.fh*0.7+f.fh*0.10*math.Sin(float64(i)*2.4)
				f.glow(f.st.disc, x, y, f.fh*0.14, f.fh*0.14, 0, st.main, 0.95, false)
				f.glow(f.st.halo, x, y, f.fh*0.5, f.fh*0.5, 0, st.main, 0.35, true)
			}
		}
		boom()
	case "chain":
		px, py := ax, ay
		k := float32(min(max(1-after, 0), 1))
		for _, h := range append([][2]float64{a.To}, hits...) {
			x, y := f.pos(h[0], h[1]-0.55)
			if math.Hypot(x-px, y-py) > 2 {
				f.bolt(st, px, py, x, y, seed+int(f.t*24), k)
			}
			if after >= 0 {
				f.impact(a.Style, st, x, y, min(after, 0.99), 0.7, seed)
			}
			px, py = x, y
		}
	case "area", "rain", "nova", "wave", "blast", "wall":
		r := max(1, float64(a.Radius)) + 0.4
		if a.Kind == "area" && fly < 1 {
			f.missile(a.Style, st, ax, ay, bx, by, fly, seed)
		}
		x, y := gx, gy
		if a.Kind == "nova" || a.Kind == "wave" {
			x, y = fx, fy
		}
		if after >= 0 && after < 1 {
			f.burst(a.Style, st, x, y, r, after, seed)
		}
	case "heal":
		f.heal(st, gx, gy, min((fly*0.2+max(after, 0)*0.8), 1), seed)
	case "shield", "buff", "cleanse", "calm", "light", "ally":
		q := min(fly*0.2+max(after, 0)*0.8, 1)
		if a.Kind == "shield" || a.Kind == "calm" {
			f.shield(st, fx, fy, q)
		}
		f.aura(a.Style, st, fx, fy, q, seed)
	case "hold", "weaken", "curse", "counter", "reveal":
		if fly < 1 {
			f.missile(a.Style, st, ax, ay, bx, by, fly, seed)
		}
		if after > 0 {
			f.bind(a.Style, st, gx, gy, after, seed)
		}
	default: // Blinzeln, Klingenwirbel
		q := min(fly*0.2+max(after, 0)*0.8, 1)
		f.aura(a.Style, st, fx, fy, q, seed)
	}
}

func (f *frame) sparks(x, y, q, r float64, n int, c col, seed int) {
	for i := range n {
		an := hash(seed, i, 120) * 2 * math.Pi
		d := (1 - math.Pow(1-q, 2)) * r * f.fh * (0.5 + 0.8*hash(seed, i, 121))
		sx, sy := x+math.Cos(an)*d, y+math.Sin(an)*d*0.8+q*q*f.fh*0.25
		f.glow(f.st.streak, sx, sy, f.fh*0.22*(1-q), max(1.5, f.fh*0.04), an, c, float32(1-q), true)
	}
}

// slash: Hieb als heller Bogen quer zur Richtung.
func (f *frame) slash(st style, x, y, dir, q float64) {
	for i := range 16 {
		p := float64(i) / 15
		if p > q*2 || p < q*2-1.2 {
			continue
		}
		an := dir - 1.2 + 2.4*p
		r := f.fh * 0.50
		px, py := x-math.Cos(dir)*r*0.7+math.Cos(an)*r, y-math.Sin(dir)*r*0.7+math.Sin(an)*r
		w := math.Sin(p * math.Pi)
		f.glow(f.st.streak, px, py, f.fh*0.30, f.fh*0.15*w, an+math.Pi/2, st.core, float32((1-q)*w), true)
	}
}

func (f *frame) arrow(img *image.NRGBA, ax, ay, bx, by, q float64, c col, spin float64) {
	arc := func(t float64) (float64, float64) {
		return ax + (bx-ax)*t, ay + (by-ay)*t - math.Sin(t*math.Pi)*f.fh*0.22
	}
	x, y := arc(q)
	x2, y2 := arc(min(q+0.02, 1.02))
	rot := math.Atan2(y2-y, x2-x) + spin
	w := f.fh * 0.75
	f.glow(img, x, y, w, w*float64(img.Rect.Dy())/float64(img.Rect.Dx()), rot, c, 1, false)
}

// bolt: gezackter Blitz mit Ästen.
func (f *frame) bolt(st style, ax, ay, bx, by float64, seed int, k float32) {
	var walk func(ax, ay, bx, by float64, w float64, seed, depth int)
	walk = func(ax, ay, bx, by, w float64, seed, depth int) {
		d := math.Hypot(bx-ax, by-ay)
		n := max(2, int(d/(f.fh*0.28)))
		nx, ny := -(by-ay)/max(d, 1), (bx-ax)/max(d, 1)
		px, py := ax, ay
		for i := 1; i <= n; i++ {
			t := float64(i) / float64(n)
			off := (hash(seed, i, 122) - 0.5) * f.fh * 0.42 * math.Sin(t*math.Pi)
			x, y := ax+(bx-ax)*t+nx*off, ay+(by-ay)*t+ny*off
			l, r := math.Hypot(x-px, y-py), math.Atan2(y-py, x-px)
			f.glow(f.st.streak, (x+px)/2, (y+py)/2, l*1.9, w*5, r, st.dark, 0.55*k, true)
			f.glow(f.st.white, (x+px)/2, (y+py)/2, l+w*0.6, w*1.5, r, st.main, 0.9*k, false)
			f.glow(f.st.white, (x+px)/2, (y+py)/2, l+w*0.5, w*0.7, r, st.core, k, false)
			if depth > 0 && hash(seed, i, 123) > 0.70 {
				an := r + (hash(seed, i, 124)-0.5)*2.2
				q := f.fh * (0.5 + 0.8*hash(seed, i, 125))
				walk(x, y, x+math.Cos(an)*q, y+math.Sin(an)*q, w*0.55, seed+i*7, depth-1)
			}
			px, py = x, y
		}
	}
	walk(ax, ay, bx, by, max(1.6, f.fh*0.045), seed, 1)
	f.light((ax+bx)/2, (ay+by)/2, f.fh*4, st.light, 0.8*k)
	f.light(bx, by, f.fh*3, st.light, 0.9*k)
}

// missile: fliegendes Geschoss je Schule.
func (f *frame) missile(id string, st style, ax, ay, bx, by, q float64, seed int) {
	at := func(t float64) (float64, float64) {
		return ax + (bx-ax)*t, ay + (by-ay)*t - math.Sin(t*math.Pi)*f.fh*0.30
	}
	x, y := at(q)
	x2, y2 := at(q + 0.02)
	rot := math.Atan2(y2-y, x2-x)
	u := f.fh
	d := max(math.Hypot(bx-ax, by-ay), 1)
	if !st.dim {
		f.light(x, y, u*3, st.light, 0.8)
	}
	trail := func(n int, gap float64, fn func(i int, x, y, k float64)) {
		for i := 1; i <= n; i++ {
			t := q - float64(i)*gap*u/d
			if t < 0 {
				return
			}
			tx, ty := at(t)
			fn(i, tx, ty, 1-float64(i)/float64(n+1))
		}
	}
	jit := func(i, n int) float64 { return (hash(seed+i, n+int(f.t*30), 126) - 0.5) }
	switch id {
	case "feuer":
		trail(18, 0.075, func(i int, tx, ty, k float64) {
			j := u * 0.20 * (1 - k)
			f.glow(f.st.smoke, tx+jit(i, 1)*j*2, ty+jit(i, 2)*j*2-(1-k)*u*0.12, u*(0.16+0.30*k), u*(0.16+0.30*k), float64(i), st.main.mix(st.dark, float32(1-k)), float32(0.75*k), true)
		})
		f.glow(f.st.halo, x, y, u*1.6, u*1.6, 0, st.main, 0.7, true)
		f.glow(f.st.smoke, x, y, u*0.52, u*0.52, f.t*9, st.main, 1, false)
		f.glow(f.st.soft, x, y, u*0.42, u*0.42, 0, st.core, 1, false)
	case "eis":
		trail(14, 0.09, func(i int, tx, ty, k float64) {
			f.glow(f.st.star, tx+jit(i, 1)*u*0.22, ty+jit(i, 2)*u*0.22, u*0.22*k, u*0.22*k, float64(i), st.core, float32(0.8*k), true)
			f.glow(f.st.soft, tx, ty, u*0.4*k, u*0.4*k, 0, st.main, float32(0.22*k), true)
		})
		f.glow(f.st.shard, x-math.Cos(rot-0.5)*u*0.20, y-math.Sin(rot-0.5)*u*0.20, u*0.45, u*0.12, rot-0.12, st.main, 0.95, false)
		f.glow(f.st.shard, x-math.Cos(rot+0.5)*u*0.22, y-math.Sin(rot+0.5)*u*0.22, u*0.45, u*0.12, rot+0.12, st.main, 0.95, false)
		f.glow(f.st.shard, x, y, u*0.80, u*0.22, rot, st.core, 1, false)
		f.glow(f.st.halo, x, y, u, u, 0, st.main, 0.35, true)
	case "licht":
		trail(12, 0.10, func(i int, tx, ty, k float64) {
			f.glow(f.st.soft, tx, ty, u*0.5*k, u*0.5*k, 0, st.main, float32(0.45*k), true)
		})
		f.glow(f.st.star, x, y, u*1.5, u*1.5, f.t*2, st.main, 0.9, true)
		f.glow(f.st.halo, x, y, u*1.5, u*1.5, 0, st.main, 0.6, true)
		f.glow(f.st.soft, x, y, u*0.45, u*0.45, 0, st.core, 1, false)
	case "schatten":
		trail(16, 0.09, func(i int, tx, ty, k float64) {
			w := math.Sin(float64(i)*0.9-f.t*16) * u * 0.16 * (1 - k)
			f.glow(f.st.smoke, tx+w, ty+w, u*(0.2+0.32*k), u*(0.2+0.32*k), float64(i), st.dark.mix(st.main, float32(1-k)*0.6), float32(0.80*k), false)
		})
		f.glow(f.st.halo, x, y, u*1.2, u*1.2, 0, st.main, 0.7, true)
		f.glow(f.st.smoke, x, y, u*0.62, u*0.62, f.t*7, st.dark, 1, false)
		f.glow(f.st.vortex, x, y, u*0.62, u*0.62, f.t*12, st.core, 0.9, true)
	case "blut":
		trail(16, 0.065, func(i int, tx, ty, k float64) {
			f.glow(f.st.disc, tx+jit(i, 1)*u*0.06, ty+math.Sin(float64(i)*0.9)*u*0.07, u*(0.05+0.15*k), u*(0.05+0.15*k), 0, st.main.mix(st.dark, float32(1-k)), float32(0.5+0.5*k), false)
		})
		f.glow(f.st.drop, x, y, u*0.24, u*0.42, rot-math.Pi/2, st.main, 1, false)
		f.glow(f.st.halo, x, y, u*0.9, u*0.9, 0, st.main, 0.45, true)
	case "natur":
		trail(10, 0.12, func(i int, tx, ty, k float64) {
			f.glow(f.st.leaf, tx+math.Sin(float64(i)*2+f.t*9)*u*0.16, ty+math.Cos(float64(i)*2+f.t*9)*u*0.16, u*0.26*k, u*0.13*k, f.t*8+float64(i), st.main, float32(k), false)
		})
		f.glow(f.st.halo, x, y, u*0.9, u*0.9, 0, st.light, 0.3, true)
		f.glow(f.st.shard, x, y, u*0.62, u*0.18, rot, st.dark.mix(st.main, 0.5), 1, false)
		f.glow(f.st.leaf, x, y, u*0.34, u*0.16, f.t*14, st.main, 1, false)
	case "rune":
		f.glow(f.st.halo, x, y, u*1.3, u*1.3, 0, st.main, 0.5, true)
		f.glow(f.st.rune, x, y, u*0.85, u*0.85, f.t*7, st.core, 1, true)
		trail(5, 0.2, func(i int, tx, ty, k float64) {
			f.glow(f.st.rune, tx, ty, u*0.7*k, u*0.7*k, -f.t*5, st.main, float32(0.45*k), true)
		})
	case "klang":
		for i := range 4 {
			t := q - float64(i)*0.22*u/d
			if t < 0 {
				break
			}
			tx, ty := at(t)
			w := u * (0.45 + 0.16*float64(i))
			f.glow(f.st.ring, tx, ty, w*0.45, w, rot, st.core.mix(st.main, float32(i)*0.3), float32(0.95-0.2*float64(i)), true)
		}
	case "gift":
		trail(12, 0.09, func(i int, tx, ty, k float64) {
			f.glow(f.st.bubble, tx+jit(i, 1)*u*0.2, ty+jit(i, 2)*u*0.2, u*0.18*k, u*0.18*k, 0, st.main, float32(k), false)
		})
		f.glow(f.st.smoke, x, y, u*0.6, u*0.6, f.t*5, st.main, 0.9, false)
		f.glow(f.st.halo, x, y, u, u, 0, st.main, 0.3, true)
	case "blitz":
		f.glow(f.st.star, x, y, u*1.1, u*1.1, f.t*11, st.core, 1, true)
		f.glow(f.st.halo, x, y, u*1.4, u*1.4, 0, st.main, 0.8, true)
	default: // Kniffe: Messer
		f.glow(f.st.knife, x, y, u*0.62, u*0.20, rot+f.t*20, st.main, 1, false)
	}
}

// impact: Treffer an einer Stelle, q 0 … 1, Größe k.
func (f *frame) impact(id string, st style, x, y, q, k float64, seed int) {
	u := f.fh * k
	a := float32((1 - q) * (1 - q))
	if !st.dim {
		f.light(x, y, f.fh*3.2*k, st.light, 0.95*a)
	}
	if q < 0.35 {
		w := u * (0.6 + 3*q)
		f.glow(f.st.star, x, y, w*1.4, w*1.4, 0.4, st.core, float32(1-q/0.35), true)
	}
	grow := 1 - math.Pow(1-q, 3)
	switch id {
	case "eis":
		for i := range 9 {
			an := float64(i)*0.7 + hash(seed, i, 127)
			d := grow * u * (0.5 + 0.4*hash(seed, i, 128))
			f.glow(f.st.shard, x+math.Cos(an)*d, y+math.Sin(an)*d*0.8, u*0.38, u*0.11, an, st.main.mix(st.core, 0.5), a*1.6, false)
		}
	case "feuer":
		for i := range 8 {
			an := float64(i) * 0.8
			d := grow * u * 0.45
			f.glow(f.st.smoke, x+math.Cos(an)*d, y+math.Sin(an)*d*0.8-q*u*0.4, u*(0.4+0.4*q), u*(0.4+0.4*q), float64(i)+q*3, st.main.mix(st.dark, float32(q)), a, true)
		}
	case "schatten":
		for i := range 7 {
			an := float64(i)*0.9 + q*3
			d := grow * u * 0.5
			f.glow(f.st.smoke, x+math.Cos(an)*d, y+math.Sin(an)*d*0.8, u*0.6, u*0.6, an, st.dark, a, false)
		}
		f.glow(f.st.vortex, x, y, u*1.3*(1-q*0.4), u*1.3*(1-q*0.4), q*9, st.core, a, true)
	case "blut":
		for i := range 12 {
			an := hash(seed, i, 129) * 2 * math.Pi
			d := grow * u * (0.3 + 0.6*hash(seed, i, 130))
			w := u * (0.06 + 0.10*hash(seed, i, 131))
			f.glow(f.st.disc, x+math.Cos(an)*d, y+math.Sin(an)*d*0.7+q*q*u*0.5, w, w, 0, st.main, float32(1-q), false)
		}
	case "natur":
		for i := range 9 {
			an := float64(i) * 0.7
			d := grow * u * 0.7
			f.glow(f.st.leaf, x+math.Cos(an)*d, y+math.Sin(an)*d*0.8, u*0.26, u*0.12, an+q*7, st.main.mix(st.core, float32(hash(seed, i, 132))*0.5), float32(1-q), false)
		}
	case "klang":
		for i := range 3 {
			w := u * (0.4 + 1.6*max(0, q-0.12*float64(i)))
			f.glow(f.st.ring, x, y, w, w, 0, st.core, a, true)
		}
	case "rune":
		f.glow(f.st.rune, x, y, u*(0.7+0.9*grow), u*(0.7+0.9*grow), q*2, st.core, a, true)
	case "gift":
		for i := range 8 {
			p := math.Mod(q+hash(seed, i, 133), 1)
			f.glow(f.st.bubble, x+(hash(seed, i, 134)-0.5)*u, y-p*u*0.7+u*0.2, u*0.18, u*0.18, 0, st.main, float32((1-q)*math.Sin(p*math.Pi)), false)
		}
	case "licht":
		f.glow(f.st.soft, x, y-u*1.2, u*0.7*(1-q*0.6), u*4, 0, st.main, a*0.8, true)
		f.sparks(x, y, q, k*0.9, 10, st.main, seed)
	default:
		f.sparks(x, y, q, k*0.7, 9, st.core, seed)
	}
}

// burst: Fläche mit Radius r Felder.
func (f *frame) burst(id string, st style, x, y, r, q float64, seed int) {
	u := f.fh
	R := r * u
	grow := 1 - math.Pow(1-min(q*2.2, 1), 3)
	a := float32(min((1-q)*1.6, 1))
	f.base(f.st.soft, x, y, 2.3*R*grow, 1.9*R*grow, 0, st.dark, 0.55*a)
	if !st.dim {
		f.light(x, y-u*0.4, R*2+u*1.5, st.light, 1.1*a*float32(0.4+0.6*grow))
	}
	f.glow(f.st.ring, x, y, 2*R*grow, 1.7*R*grow, 0, st.main, a*0.8*float32(1-q), true)
	// Streuung über die Fläche
	each := func(n int, fn func(i int, px, py, p float64)) {
		for i := range n {
			an, d := hash(seed, i, 140)*2*math.Pi, math.Sqrt(hash(seed, i, 141))
			p := (q - 0.35*hash(seed, i, 142)) / 0.65
			if p <= 0 || p >= 1 {
				continue
			}
			fn(i, x+math.Cos(an)*d*R*0.92, y+math.Sin(an)*d*R*0.80, p)
		}
	}
	n := int(8 + r*r*6)
	switch id {
	case "feuer":
		each(n, func(i int, px, py, p float64) {
			h := u * (0.7 + 0.8*hash(seed, i, 143)) * math.Sin(math.Sqrt(p)*math.Pi)
			f.glow(f.st.flame[(i*5+int(f.t*18))%flameN], px, py-h*0.4, h*0.8, h, 0, col{1, 1, 1}, a, false)
		})
		each(n/2, func(i int, px, py, p float64) {
			f.glow(f.st.smoke, px, py-p*u*1.4, u*(0.4+p), u*(0.4+p), float64(i)+p, hx("#4a4040"), float32(0.45*math.Sin(p*math.Pi)), false)
		})
		f.glow(f.st.halo, x, y-u*0.3, 2.6*R, 2.2*R, 0, st.main, 0.5*a, true)
	case "eis":
		each(n, func(i int, px, py, p float64) { // Zapfen brechen aus dem Boden
			h := u * (0.5 + 0.7*hash(seed, i, 143)) * min(p*5, 1)
			lean := (hash(seed, i, 144) - 0.5) * 0.7
			f.glow(f.st.shard, px, py-h*0.45, h, h*0.30, -math.Pi/2+lean, st.main.mix(st.core, 0.55), float32(min((1-p)*2.5, 1)), false)
		})
		f.glow(f.st.smoke, x, y, 2.2*R*grow, 1.5*R*grow, q, st.core, 0.30*a, false)
	case "blitz":
		each(max(3, n/4), func(i int, px, py, p float64) {
			if k := float32(1 - p*2.2); k > 0 {
				f.bolt(st, px+(hash(seed, i, 143)-0.5)*u*2, py-u*5, px, py, seed+i*17+int(f.t*20), k)
			}
		})
	case "licht":
		f.glow(f.st.soft, x, y-u*1.6, 1.5*R, u*5.5, 0, st.main, 0.75*a, true)
		f.glow(f.st.rune, x, y, 1.9*R*grow, 1.6*R*grow, q, st.core, 0.55*a, true)
		each(n, func(i int, px, py, p float64) {
			f.glow(f.st.star, px, py-p*u*1.6, u*0.35, u*0.35, 0, st.core, float32(math.Sin(p*math.Pi)), true)
		})
	case "schatten":
		f.base(f.st.soft, x, y, 2.4*R*grow, 2*R*grow, 0, st.dark, 0.9*a)
		f.glow(f.st.vortex, x, y, 2*R*grow, 1.7*R*grow, q*5, st.main.mix(st.core, 0.3), 0.9*a, true)
		each(n, func(i int, px, py, p float64) {
			f.glow(f.st.smoke, px, py-p*u*0.7, u*0.8, u*0.8, p*3+float64(i), st.dark, float32(0.85*math.Sin(p*math.Pi)), false)
		})
	case "blut":
		each(n*2, func(i int, px, py, p float64) {
			f.glow(f.st.drop, px, py-(1-p)*u*2.4, u*0.10, u*0.26, 0, st.main, float32(min(p*4, 1)), false)
		})
		f.base(f.st.soft, x, y, 2*R*grow, 1.6*R*grow, 0, st.main, 0.55*a)
	case "natur":
		each(n, func(i int, px, py, p float64) {
			h := u * (0.7 + 0.7*hash(seed, i, 143)) * min(p*3, 1) * min((1-p)*4, 1)
			f.glow(f.st.thorn, px, py-h*0.45, h*0.42, h, (hash(seed, i, 144)-0.5)*0.6, st.main, 1, false)
		})
		each(n, func(i int, px, py, p float64) {
			f.glow(f.st.leaf, px+math.Sin(p*8+float64(i))*u*0.3, py-p*u*1.2, u*0.22, u*0.11, p*9, st.main.mix(st.core, 0.3), float32(1-p), false)
		})
	case "rune":
		f.glow(f.st.rune, x, y, 2.1*R*grow, 1.8*R*grow, q*1.5, st.core, a, true)
		f.glow(f.st.soft, x, y-u*0.8, 1.6*R, u*3, 0, st.main, 0.35*a, true)
	case "klang":
		for i := range 5 {
			p := q*1.5 - float64(i)*0.13
			if p > 0 && p < 1 {
				f.glow(f.st.ring, x, y, 2*R*p, 1.7*R*p, 0, st.core.mix(st.main, float32(i)*0.2), float32(1-p), true)
			}
		}
	case "gift":
		each(n, func(i int, px, py, p float64) {
			f.glow(f.st.smoke, px, py-u*0.3, u*(0.8+p), u*(0.8+p), p*2+float64(i), st.main, float32(0.55*math.Sin(p*math.Pi)), false)
			f.glow(f.st.bubble, px, py-p*u*0.8, u*0.2, u*0.2, 0, st.core, float32(math.Sin(p*math.Pi)), false)
		})
	default:
		each(n, func(i int, px, py, p float64) {
			f.glow(f.st.knife, px, py-(1-p)*(1-p)*u*2, u*0.4, u*0.13, math.Pi/2, st.main, float32(min((1-p)*3, 1)), false)
		})
		f.glow(f.st.smoke, x, y, 2*R*grow, 1.4*R*grow, q, hx("#8a7c68"), 0.35*a, false)
	}
}

// heal: aufsteigende Lichter und eine sanfte Säule.
func (f *frame) heal(st style, x, y, q float64, seed int) {
	u := f.fh
	a := float32(math.Sin(q * math.Pi))
	c, warmC := st.main.mix(hx("#9ae07a"), 0.5), st.core
	f.light(x, y-u*0.6, u*3, c, 0.8*a)
	f.glow(f.st.soft, x, y-u*0.9, u*1.3, u*3.2, 0, c, 0.40*a, true)
	f.base(f.st.ring, x, y, u*1.5, u*0.65, 0, c, a)
	for i := range 14 {
		p := math.Mod(q*1.4+hash(seed, i, 150), 1)
		an := float64(i)*2.4 + p*4
		px, py := x+math.Cos(an)*u*0.42, y-p*u*1.7+math.Sin(an)*u*0.12
		f.glow(f.st.star, px, py, u*0.30, u*0.30, 0, warmC, a*float32(math.Sin(p*math.Pi)), true)
		f.glow(f.st.halo, px, py, u*0.30, u*0.30, 0, c, a*0.5, true)
	}
}

func (f *frame) shield(st style, x, y, q float64) {
	u := f.fh
	a := float32(min(q*6, 1) * min((1-q)*3, 1))
	k := 1 + 0.25*math.Pow(1-min(q*4, 1), 2)
	f.light(x, y-u*0.6, u*2.6, st.light, 0.6*a)
	f.glow(f.st.bubble, x, y-u*0.62, u*1.8*k, u*2.0*k, 0, st.main.mix(st.core, 0.4), 0.95*a, !st.dim)
	f.glow(f.st.ring, x, y, u*1.7*k, u*0.7*k, 0, st.core, 0.7*a, true)
	sweep := math.Mod(q*2.2, 1)
	f.glow(f.st.streak, x, y+u*0.25-sweep*u*1.7, u*1.5*math.Sin(sweep*math.Pi), u*0.16, 0, st.core, 0.8*a, true)
}

// aura: Kraft sammelt sich um die Figur.
func (f *frame) aura(id string, st style, x, y, q float64, seed int) {
	u := f.fh
	a := float32(math.Sin(min(q*1.2, 1) * math.Pi))
	if !st.dim {
		f.light(x, y-u*0.5, u*2.6, st.light, 0.7*a)
	}
	circle := f.st.ring
	if id == "rune" || id == "licht" || id == "schatten" {
		circle = f.st.rune
	}
	f.glow(circle, x, y, u*1.9, u*0.95, 0, st.main.mix(st.core, 0.4), 0.9*a, true)
	img, w, h := f.st.star, 0.26, 0.26
	switch id {
	case "natur":
		img, w, h = f.st.leaf, 0.26, 0.13
	case "blut":
		img, w, h = f.st.drop, 0.10, 0.20
	case "eis":
		img, w, h = f.st.shard, 0.30, 0.09
	case "feuer":
		img, w, h = f.st.flame[int(f.t*16)%flameN], 0.26, 0.40
	case "schatten":
		img, w, h = f.st.smoke, 0.5, 0.5
	case "klang":
		img, w, h = f.st.ring, 0.34, 0.34
	}
	for i := range 12 {
		p := math.Mod(q*1.3+float64(i)/12, 1)
		an := float64(i)*0.55 + q*7
		px, py := x+math.Cos(an)*u*0.62, y-p*u*1.5+math.Sin(an)*u*0.24
		c := st.main.mix(st.core, 0.35)
		if st.dim {
			c = st.dark
		}
		f.glow(img, px, py, u*w, u*h, map[bool]float64{true: an}[id == "natur" || id == "eis"], c, a*float32(math.Sin(p*math.Pi)), !st.dim && id != "natur" && id != "blut" && id != "feuer")
	}
}

// bind: etwas legt sich um das Ziel und hält oder schwächt es.
func (f *frame) bind(id string, st style, x, y, q float64, seed int) {
	u := f.fh
	a := float32(min(q*8, 1) * min((1-q)*3, 1))
	if !st.dim {
		f.light(x, y-u*0.5, u*2.2, st.light, 0.6*a)
	}
	switch id {
	case "natur":
		for i := range 5 {
			h := u * (0.8 + 0.4*hash(seed, i, 151)) * min(q*4, 1)
			f.glow(f.st.thorn, x+(float64(i)-2)*u*0.22, y-h*0.45, h*0.4, h, (float64(i)-2)*-0.12, st.main, a, false)
		}
		return
	case "eis":
		for i := range 6 {
			h := u * (0.6 + 0.5*hash(seed, i, 151)) * min(q*5, 1)
			f.glow(f.st.shard, x+(float64(i)-2.5)*u*0.18, y-h*0.42, h, h*0.32, -math.Pi/2+(float64(i)-2.5)*0.13, st.main.mix(st.core, 0.5), a*0.9, false)
		}
		return
	case "schatten":
		f.base(f.st.soft, x, y, u*2, u, 0, st.dark, 0.9*a)
	}
	for i := range 4 { // Ringe ziehen sich zusammen
		p := math.Mod(q*1.6+float64(i)/4, 1)
		w := u * (1.7 - 0.9*p)
		f.glow(f.st.ring, x, y-u*1.2*p, w, w*0.42, 0, st.main.mix(st.core, float32(p)*0.6), a*float32(math.Sin(p*math.Pi)), true)
	}
	if id == "rune" || id == "licht" || id == "schatten" {
		f.glow(f.st.rune, x, y, u*1.9, u*0.95, 0, st.core, 0.8*a, true)
	}
	f.sparks(x, y-u*0.5, min(q*1.5, 1), 0.7, 8, st.core, seed)
}
