package scene

import (
	"image"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Leben in gemalten Bildern: Nebel zieht, Schnee und Asche fallen, Blätter
// treiben. Wo das Bild selbst leuchtet (Fackel, Glut, Zauber), flackert Licht.

// mood: was in der Luft liegt.
type mood uint8

const (
	moodDust mood = iota
	moodFog
	moodSnow
	moodEmber
	moodLeaf
	moodSpray
	moodRain
	moodStill // Gegenstände: nichts
)

var moodOf = func() map[string]mood {
	m := map[string]mood{}
	for k, ids := range map[mood]string{
		moodFog: `gegner/irrlicht gegner/moorschlinger gegner/sumpfnatter gegner/moorkoloss gegner/moorhexe gegner/salzgeist gegner/schatten gegner/ghul
			gegner/nachtmahr gegner/schwarzer_reiter grund/moor szene/o_gruft szene/h_rand szene/h_ende szene/g_auftakt szene/b_ruf szene/x_grab`,
		moodSnow: `gegner/frostfuchs gegner/frostwolf gegner/eisgeist gegner/schneetroll gegner/frostriese gegner/eiswitwe gegner/frostkoenigin gegner/maskierter
			grund/schnee szene/w_auftakt szene/w_glut szene/w_finale szene/k_tat szene/k_jagd szene/k_ende szene/winter szene/mord szene/e_tod`,
		moodEmber: `gegner/feuerschrat gegner/flammenwaechter gegner/kriegstreiber gegner/lindwurm grund/glut szene/n_turm szene/n_krieg szene/banner leute/p_schmied leute/c_funke`,
		moodLeaf:  `gegner/wolf gegner/keiler gegner/waldtroll gegner/werwolf gegner/hainwaechter gegner/wegelagerer grund/wald`,
		moodSpray: `gegner/kuestenkrebs grund/kueste`,
		moodRain:  `gegner/armbruster gegner/raubritter gegner/sturmadler szene/o_turm`,
	} {
		for _, id := range strings.Fields(ids) {
			m[id] = k
		}
	}
	for c, k := range map[string]mood{"waldlaeufer": moodLeaf, "druide": moodLeaf, "berserker": moodSnow, "runenschmied": moodSnow, "paktierer": moodFog, "klingensturm": moodSpray} {
		m["klasse/"+c] = k
	}
	return m
}()

// moodFor: Stimmung zum Bild name.
func moodFor(name string) mood {
	dir, id, _ := strings.Cut(name, "/")
	switch dir {
	case "held":
		_, c, _ := strings.Cut(id, "_")
		return moodOf["klasse/"+c]
	case "gegner", "leute", "szene", "grund", "eigen":
		return moodOf[content.Kind(name)]
	}
	return moodStill
}

// air: die Luft vor dem Bild.
func (f *frame) air(k mood) {
	m := min(f.W, f.H)
	loop := func(i, n int, v float64) float64 { return math.Mod(f.t*v+hash(i, n, 161), 1) }
	fade := func(q float64) float32 { return float32(math.Sin(q * math.Pi)) }
	switch k {
	case moodDust:
		for i := range 8 {
			q := loop(i, 1, 0.06)
			r := m * (0.005 + 0.006*hash(i, 3, 141))
			f.glow(f.st.disc, (hash(i, 2, 141)+0.05*math.Sin(f.t*0.5+float64(i)))*f.W, f.H*(1-q), r, r, 0, col{1, 0.86, 0.62}, 0.35*fade(q), true)
		}
	case moodFog:
		for i := range 6 {
			q := loop(i, 1, 0.018+0.012*hash(i, 2, 161))
			w := f.W * (0.6 + 0.5*hash(i, 3, 161))
			f.glow(f.st.smoke, -w/2+(f.W+w)*q, f.H*(0.72+0.26*hash(i, 4, 161)), w, w*0.36, 0, col{0.62, 0.70, 0.72}, 0.20*fade(q), false)
		}
	case moodSnow:
		for i := range 34 {
			d := 0.4 + 0.6*hash(i, 5, 161) // nah = groß und schnell
			q := loop(i, 1, 0.10+0.16*d)
			x := hash(i, 2, 161)*1.3 - 0.15 + 0.05*math.Sin(f.t*0.8+float64(i)) - q*0.18
			r := m * (0.006 + 0.012*d*d)
			f.glow(f.st.soft, x*f.W, f.H*(q*1.06-0.03), r*2, r*2, 0, col{0.95, 0.97, 1}, float32(0.35+0.5*d), false)
		}
	case moodEmber:
		for i := range 20 {
			q := loop(i, 1, 0.10+0.12*hash(i, 2, 161))
			x := hash(i, 3, 161) + 0.05*math.Sin(f.t*1.3+float64(i)*2)
			r := m * (0.005 + 0.007*hash(i, 4, 161))
			c := hx("#ffb050").mix(hx("#ff4a18"), float32(q))
			f.glow(f.st.disc, x*f.W, f.H*(1.02-q), r, r, 0, c, 0.95*fade(q), true)
			f.glow(f.st.halo, x*f.W, f.H*(1.02-q), r*5, r*5, 0, c, 0.22*fade(q), true)
		}
	case moodLeaf:
		for i := range 7 {
			q := loop(i, 1, 0.05+0.03*hash(i, 2, 161))
			x := hash(i, 3, 161)*1.2 - 0.1 + 0.08*math.Sin(f.t*0.9+float64(i)*1.7)
			w := m * (0.025 + 0.015*hash(i, 4, 161))
			f.glow(f.st.leaf, x*f.W, f.H*(q*1.1-0.05), w, w*0.5, f.t*(0.6+hash(i, 5, 161))+float64(i), hx("#7f9a48").mix(hx("#c08a3c"), float32(hash(i, 6, 161))), 0.8*fade(q), false)
		}
	case moodSpray:
		for i := range 16 {
			q := loop(i, 1, 0.16+0.1*hash(i, 2, 161))
			r := m * (0.004 + 0.007*hash(i, 4, 161))
			f.glow(f.st.disc, (hash(i, 3, 161)+q*0.12)*f.W, f.H*(1-0.55*math.Sin(q*math.Pi)*hash(i, 5, 161)-0.02), r, r, 0, col{0.8, 0.92, 1}, 0.5*fade(q), true)
		}
	case moodRain:
		for i := range 26 {
			q := loop(i, 1, 0.9+0.5*hash(i, 2, 161))
			f.glow(f.st.streak, (hash(i, 3, 161)*1.2-q*0.12)*f.W, f.H*(q*1.2-0.1), m*0.09, max(1, m*0.004), 1.72, col{0.72, 0.80, 0.92}, 0.28, true)
		}
	}
}

// ember: leuchtende Stelle eines Bildes, Lage und Größe als Anteil.
type ember struct {
	x, y, r float64
	c       col
	w       float64 // Gewicht beim Suchen
}

// embers sucht höchstens drei helle, farbige Stellen.
func embers(img *image.NRGBA) []ember {
	const n = 20
	b := img.Bounds()
	if b.Dx() < n || b.Dy() < n {
		return nil
	}
	type cell struct {
		c col
		v float32
	}
	var g [n][n]cell
	var mean float32
	for j := range n {
		for i := range n {
			var c col
			for q := range 16 {
				p := img.NRGBAAt(b.Min.X+(i*4+q%4)*b.Dx()/(n*4), b.Min.Y+(j*4+q/4)*b.Dy()/(n*4))
				c = c.add(col{float32(p.R), float32(p.G), float32(p.B)})
			}
			c = c.mul(1.0 / (16 * 255))
			hi, lo := max(c.r, c.g, c.b), min(c.r, c.g, c.b)
			g[j][i] = cell{c, hi * (hi - lo)}
			mean += lum(c) / (n * n)
		}
	}
	var out []ember
	var all []([2]int)
	for j := range n {
		for i := range n {
			if g[j][i].v > 0.28 && lum(g[j][i].c) > mean+0.16 {
				all = append(all, [2]int{i, j})
			}
		}
	}
	if len(all) > n*n/8 { // ein leuchtendes Bild ist keine Lampe
		return nil
	}
	sort.SliceStable(all, func(a, b int) bool { return g[all[a][1]][all[a][0]].v > g[all[b][1]][all[b][0]].v })
	for _, p := range all {
		x, y, v := (float64(p[0])+0.5)/n, (float64(p[1])+0.5)/n, float64(g[p[1]][p[0]].v)
		near := false
		for k := range out {
			if math.Hypot(out[k].x-x, out[k].y-y) < 0.22 {
				near = true
				o := &out[k] // Schwerpunkt der ganzen Flamme
				o.w += v
				o.x, o.y, o.r = o.x+(x-o.x)*v/o.w, o.y+(y-o.y)*v/o.w, min(o.r+0.012, 0.30)
				break
			}
		}
		if c := g[p[1]][p[0]].c; !near && len(out) < 3 {
			out = append(out, ember{x, y, 0.13, c.mul(1 / max(c.r, c.g, c.b)), v})
		}
	}
	return out
}

// flicker: Licht an den leuchtenden Stellen, g ist die Vergrößerung.
func (f *frame) flicker(es []ember, dx, g float64) {
	m := max(f.W, f.H)
	for i, e := range es {
		q := 0.5 + 0.22*math.Sin(f.t*7.3+float64(i)*2) + 0.16*math.Sin(f.t*13.1+float64(i)) + 0.12*math.Sin(f.t*3.1)
		x, y := f.W/2+dx+(e.x-0.5)*f.W*g, f.H/2+(e.y-0.5)*f.H*g
		w := m * e.r * (3 + 0.4*q)
		f.glow(f.st.halo, x, y, w, w, 0, e.c, float32(0.08+0.22*q), true)
	}
	if len(es) > 0 {
		f.Next = 50 * time.Millisecond
	}
}
