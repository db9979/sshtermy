package scene

import (
	"image"
	"math"
)

// Gemalte Hintergründe für große Bilder: ein paar Kulissen hintereinander,
// die im Dunst verblassen, davor der Boden. Alles in breiten Strichen und
// gedämpft, damit die Figur davor steht.

type backdrop struct {
	sky, haze, far, near col // Himmel oben, Dunst am Horizont, ferne und nahe Kulisse
	floor                col
	light                col     // Licht, das von oben hereinfällt
	shape                string  // säulen, stämme, grate, gewölbe, dünen
	horizon              float64 // Höhe des Bodens, 0 oben … 1 unten
}

var backdrops = map[string]backdrop{
	"ruine":  {sky: hx("#8fa4b4"), haze: hx("#8297a8"), far: hx("#5d7282"), near: hx("#1f2a34"), floor: hx("#4a4c48"), light: hx("#d8e4ea"), shape: "saeulen", horizon: 0.74},
	"wald":   {sky: hx("#9db48c"), haze: hx("#7f9a78"), far: hx("#4f6a4c"), near: hx("#16211a"), floor: hx("#3c4428"), light: hx("#e8ecb0"), shape: "staemme", horizon: 0.76},
	"berge":  {sky: hx("#8ea6c4"), haze: hx("#a8b8c8"), far: hx("#66788e"), near: hx("#2a3340"), floor: hx("#5a5850"), light: hx("#ffe8c8"), shape: "grate", horizon: 0.78},
	"schnee": {sky: hx("#a4b8d0"), haze: hx("#c0ccdc"), far: hx("#7c90ac"), near: hx("#34445c"), floor: hx("#a8b4c8"), light: hx("#f4f8ff"), shape: "grate", horizon: 0.76},
	"moor":   {sky: hx("#7c8c70"), haze: hx("#8a9478"), far: hx("#56644e"), near: hx("#1a2018"), floor: hx("#343a26"), light: hx("#c8d8a0"), shape: "tot", horizon: 0.72},
	"gruft":  {sky: hx("#2c2834"), haze: hx("#4c4654"), far: hx("#38333f"), near: hx("#0e0c14"), floor: hx("#2e2a30"), light: hx("#e09850"), shape: "gewoelbe", horizon: 0.76},
	"heide":  {sky: hx("#a8b4c0"), haze: hx("#b8b09c"), far: hx("#7c7c74"), near: hx("#34321f"), floor: hx("#5e5634"), light: hx("#ffe4b0"), shape: "duenen", horizon: 0.74},
	"glut":   {sky: hx("#3a1c18"), haze: hx("#8a4020"), far: hx("#54281c"), near: hx("#160a0a"), floor: hx("#38201a"), light: hx("#ff8840"), shape: "grate", horizon: 0.76},
}

// paint malt den Hintergrund w × h groß.
func (b backdrop) paint(w, h, seed int) *image.NRGBA {
	c := NewCanvas(w, h)
	ar := float64(w) / float64(h)
	const layers = 4
	for y := range h {
		v := (float64(y) + 0.5) / float64(h)
		for x := range w {
			u := (float64(x) + 0.5) / float64(h) // gleiche Maße in beide Richtungen
			// Pinsel: Strichrichtung schwankt
			br := noise(u*9+v*3, v*26-u*4, 201+seed)*0.6 + noise(u*30, v*60, 202+seed)*0.4
			p := b.sky.mix(b.haze, float32(min(max(v/b.horizon, 0), 1)))
			// Lichtschacht von oben, leicht schräg
			lx := (u - ar*0.62 + (v-0.2)*0.25) / 0.30
			shaft := math.Exp(-lx*lx) * (1 - v*0.75)
			p = p.mix(b.light, float32(shaft*0.55))
			p = p.mul(1 + 0.10*float32(br))
			for i := range layers {
				d := float64(i) / (layers - 1) // 0 fern … 1 nah
				if ok, lit := b.solid(u, v, ar, i, seed); ok {
					k := b.far.mix(b.near, float32(d))
					k = k.mix(b.haze, float32((1-d)*0.45)) // Dunst
					k = k.mul(1 + 0.22*float32(br) + 0.25*float32(noise(u*5, v*9, 210+i+seed)))
					k = k.add(b.light.mul(float32(lit * (0.05 + 0.22*(1-d)) * (0.4 + shaft))))
					// unten hüllt Nebel die Kulisse ein
					p = k.mix(b.haze, float32((1-d)*0.6*min(max((v-b.horizon+0.22)/0.22, 0), 1)))
				}
			}
			if v > b.horizon { // Boden: Platten bzw. Erde, perspektivisch gestaucht
				q := (v - b.horizon) / (1 - b.horizon)
				z := 0.35 / (q + 0.16)
				gx, gy := (u-ar/2)*z*3.2, z*5
				n := noise(gx*2, gy*2, 220+seed)*0.5 + noise(gx*7, gy*5, 221+seed)*0.5
				k := b.floor.mul(float32(0.62 + 0.30*n + 0.18*br))
				if b.shape == "saeulen" || b.shape == "gewoelbe" {
					jx := gx + 0.5*math.Mod(math.Floor(gy), 2) + 0.12*noise(gx, gy, 222)
					fx, fy := jx-math.Floor(jx), gy-math.Floor(gy)
					if fx < 0.06 || fy < 0.10 {
						k = k.mul(0.62)
					}
				}
				mid := (u - ar/2) / (ar * 0.45)
				k = k.mix(k.add(b.light.mul(0.16)), float32(math.Exp(-mid*mid*2)*(1-q*0.5)))
				p = k.mix(b.haze, float32(0.55*math.Exp(-q*9)))
			}
			// Rand dunkler
			ex, ey := (u/ar-0.5)*2, (v-0.5)*2
			e := math.Pow(math.Abs(ex), 3)*0.45 + math.Pow(math.Abs(ey), 4)*0.35
			c.px[y*w+x] = p.mul(float32(max(0.92-e, 0.14)))
		}
	}
	return c.NRGBA()
}

// solid: gehört der Punkt zur Kulisse i (0 fern)? lit: Licht auf der Kante.
func (b backdrop) solid(u, v, ar float64, i, seed int) (bool, float64) {
	d := float64(i) / 3
	n := func(f float64, k int) float64 { return noise(u*f, float64(i)*7.7, 230+k+seed) }
	switch b.shape {
	case "saeulen", "tot", "staemme":
		if i == 3 && math.Abs(u-ar/2) < ar*0.36 { // die Mitte bleibt frei
			return false, 0
		}
		step := 0.16 + 0.12*d
		j := math.Floor(u/step + 0.37*float64(i))
		cx := (j + 0.5 - 0.37*float64(i) + 0.30*(hash(int(j), i, 240+seed)-0.5)) * step
		wide := step * (0.16 + 0.20*hash(int(j), i, 241+seed))
		top := 0.02 + 0.50*hash(int(j), i, 242+seed)*(1.15-0.5*d)
		if b.shape != "saeulen" {
			wide *= 0.62 + 0.25*v + 0.12*noise(v*7, float64(j), 243)
			cx += 0.025*noise(v*4, float64(j)*3, 244) + 0.02
			top = -1
			if b.shape == "tot" {
				top = 0.10 + 0.35*hash(int(j), i, 242+seed)
			}
			// Laubdach bzw. kahle Äste
			if b.shape == "staemme" && v < 0.16+0.10*n(5, 1)+0.05*n(14, 2)+0.05*d {
				return true, max(noise(u*22, v*22, 245), 0)
			}
			for k := range 3 {
				by := max(top, 0.05) + 0.10 + 0.13*float64(k) + 0.05*hash(int(j), k, 246+i)
				s := 1.0
				if k%2 == 1 {
					s = -1
				}
				q := (u - cx) * s
				if q > 0 && q < 0.13 && math.Abs(v-(by-q*0.75-0.02*math.Sin(q*40))) < 0.012*(1-q/0.14) {
					return true, 0.3
				}
			}
		} else {
			top += 0.03*noise(u*26, float64(i), 247) + 0.015*noise(u*70, 2, 248) // abgebrochen
			if math.Abs(v-top-0.045) < 0.020 {
				wide *= 1.30 // Kapitell
			}
			// Bogen zur nächsten Säule
			if hash(int(j), i, 249+seed) > 0.45 {
				ax := (u - cx) / step
				if ax > 0 && ax < 1 {
					arc := top + 0.06 + 0.20*step/0.2*(1-math.Sqrt(max(1-math.Pow(2*ax-1, 2), 0)))
					if v > top+0.02+0.01*noise(u*40, 1, 250) && v < arc {
						return true, 0.25
					}
				}
			}
		}
		if q := (u - cx) / wide; math.Abs(q) < 1 && v > top {
			lit := max(q, 0)
			if b.shape == "saeulen" {
				if f := math.Mod(v*11+hash(int(j), i, 251), 1); f < 0.10 { // Fugen
					return true, 0
				}
			}
			return true, lit
		}
		return false, 0
	case "grate", "duenen":
		amp, base := 0.34*(1-0.62*d), 0.30+0.36*d
		if b.shape == "duenen" {
			amp, base = 0.12*(1-0.4*d), 0.50+0.20*d
		}
		r := n(1.7, 1)*0.6 + n(4.6, 2)*0.28
		if b.shape == "grate" {
			r = (1-math.Abs(n(1.9, 1)))*0.9 - 0.55 + n(6, 2)*0.20 + n(17, 3)*0.07
		}
		top := base - amp*r
		return v > top, max(1-(v-top)*9, 0) * (0.5 + 0.5*noise(u*18, v*30, 252))
	default: // Gewölbe: Rückwand mit Bogen, davor Pfeiler
		if i == 0 {
			ax := (u - ar/2) / 0.23
			top := 0.30 - 0.18*math.Sqrt(max(1-ax*ax, 0))
			if math.Abs(ax) < 1 && v > top+0.05 {
				return false, 0 // Durchgang, dahinter Licht
			}
			fx, fy := u*9+0.5*math.Mod(math.Floor(v*14), 2), v*14
			if fx-math.Floor(fx) < 0.05 || fy-math.Floor(fy) < 0.08 {
				return true, -0.35
			}
			return true, 0.25 + 0.2*hash(int(fx), int(fy), 253)
		}
		if i == 1 {
			return false, 0
		}
		e := math.Abs(u-ar/2)/ar - (0.30 + 0.10*float64(i-2))
		e -= 0.10 * max(0.35-v, 0) / 0.35 * -1.6
		return e > 0.012*noise(v*9, float64(i), 254), max(1-e*22, 0) * 0.6
	}
}
