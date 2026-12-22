package scene

import (
	"math"
	"time"
)

// Bewegung im Kampf: Eine gemalte Figur hat nur eine Haltung. Wucht entsteht
// durch Ausholen, Ausfall, Strecken und Stauchen um den Fußpunkt.

// gait: Versatz (Felder), Neigung (positiv = nach vorn) und Streckung.
type gait struct{ dx, dy, rot, sx, sy float64 }

var rest = gait{sx: 1, sy: 1}

func smooth(q float64) float64 { q = min(max(q, 0), 1); return q * q * (3 - 2*q) }

// between: Anteil von q zwischen a und b, weich.
func between(q, a, b float64) float64 { return smooth((q - a) / (b - a)) }

// strike: Haltung bei Anteil q einer Aktion, hit ist der Anteil, bei dem sie
// trifft. ux/uy zeigt zum Ziel. Ausholen, Ausfall bis zum Treffer, zurück.
func strike(kind string, q, hit, ux, uy float64) gait {
	g := rest
	if q <= 0 || q >= 1 {
		return g
	}
	back, reach, lean := 0.16, 0.52, 0.30
	switch kind {
	case "melee", "push":
	case "leap":
		reach, lean = 0.70, 0.36
	default: // schießen, werfen, zaubern: zurücklehnen, dann Rückstoß
		back, reach, lean = 0.10, 0.12, 0.14
	}
	wind := between(q, 0, hit*0.55) * (1 - between(q, hit*0.55, hit))
	out := between(q, hit*0.55, hit) * (1 - between(q, hit+(1-hit)*0.25, 1))
	d := reach*out - back*wind
	g.dx, g.dy = ux*d, uy*d
	g.rot = lean*out - 0.17*wind
	g.sx, g.sy = 1+0.07*out+0.05*wind, 1-0.04*out-0.07*wind
	if kind == "leap" {
		g.dy -= 0.55 * math.Sin(min(q/hit, 1)*math.Pi)
	}
	return g
}

const (
	reelTime = 340 * time.Millisecond
	fallTime = 380 * time.Millisecond // bis die Figur liegt
)

// reel: Zurückzucken t nach einem Treffer aus Richtung ux/uy.
func reel(t time.Duration, ux, uy float64) gait {
	g := rest
	if t < 0 || t >= reelTime {
		return g
	}
	q := t.Seconds() / reelTime.Seconds()
	k := math.Sin(math.Pow(q, 0.45)*math.Pi) * (1 - 0.3*q) // schnell hin, langsam zurück
	g.dx, g.dy = ux*0.24*k, uy*0.24*k
	g.rot = -0.26 * k
	g.sx, g.sy = 1+0.05*k, 1-0.08*k
	return g
}

// fall: Neigung einer Figur t nach dem Tod, sie federt einmal nach.
func fall(t time.Duration) float64 {
	const flat = 1.42
	q := t.Seconds() / fallTime.Seconds()
	if q <= 0 {
		return 0
	}
	if q >= 1 {
		b := (q - 1) * 2.2
		if b < 1 {
			return flat - 0.13*math.Sin(b*math.Pi)*(1-b*0.5)
		}
		return flat
	}
	return flat * q * q
}

func (g gait) add(o gait) gait {
	return gait{g.dx + o.dx, g.dy + o.dy, g.rot + o.rot, g.sx * o.sx, g.sy * o.sy}
}

// spark: Lichtblitz eines Zaubers, der auch Figuren in der Nähe färbt.
type spark struct {
	x, y, r float64 // Felder
	c       col
	a       float32
}

// sparksNow: Licht der laufenden Aktionen.
func (s *Stage) sparksNow(now time.Time) []spark {
	var out []spark
	for i := range s.acts {
		a := &s.acts[i]
		st := styleOf(a.Style)
		if st.dim || a.Style == "stahl" || now.Before(a.at) {
			continue
		}
		if now.Before(a.hit) { // Glut in der Hand, dann fliegt sie
			q := now.Sub(a.at).Seconds() / max(a.hit.Sub(a.at).Seconds(), 0.001)
			out = append(out, spark{a.From[0] + (a.To[0]-a.From[0])*q, a.From[1] + (a.To[1]-a.From[1])*q, 2.2, st.light, 0.55})
			continue
		}
		q := now.Sub(a.hit).Seconds() / max(a.end.Sub(a.hit).Seconds(), 0.001)
		if q < 1 {
			out = append(out, spark{a.To[0], a.To[1], 2.6 + float64(a.Radius), st.light, float32((1 - q) * (1 - q))})
		}
	}
	return out
}

// lit: Zauberlicht auf einer Figur bei (x, y).
func lit(sp []spark, x, y float64) (col, float32) {
	var c col
	var sum float32
	for _, p := range sp {
		if d := math.Hypot(p.x-x, p.y-y) / p.r; d < 1 {
			a := p.a * float32((1-d)*(1-d))
			c, sum = c.add(p.c.mul(a)), sum+a
		}
	}
	if sum <= 0.01 {
		return c, 0
	}
	return c.mul(1 / sum), min(sum, 1)
}

// shake: Bild zittert, wenn der Held getroffen wird oder ein großer Zauber
// einschlägt (Felder).
func (s *Stage) shake(now time.Time) (float64, float64) {
	k := 0.0
	hit := func(at time.Time, w float64) {
		if t := now.Sub(at).Seconds(); t >= 0 && t < 0.26 {
			k = max(k, w*(1-t/0.26))
		}
	}
	for _, h := range s.hits {
		switch p := s.cast[h.Who]; {
		case h.Kind == "hurt":
			hit(h.at, 0.055)
		case h.Kind == "hit" && p != nil && p.Dead:
			hit(h.at, 0.045)
		}
	}
	for i := range s.acts {
		if s.acts[i].Radius > 0 {
			hit(s.acts[i].hit, 0.05)
		}
	}
	if k == 0 {
		return 0, 0
	}
	t := now.Sub(s.t0).Seconds()
	return k * math.Sin(t*83), k * 0.7 * math.Sin(t*97+1)
}
