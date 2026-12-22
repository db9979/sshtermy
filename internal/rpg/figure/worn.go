package figure

import (
	"math"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Getragene Ausrüstung: Stoff, Leder und Metall nach dem Stück, Beschläge
// und Leuchten nach der Seltenheit; Einzigartiges hat eigene Farben.

// finish: Aussehen eines Stücks über seine Grundform hinaus.
type finish struct {
	main  *mat // Klinge, Platte, Stoff
	trim  *mat // Beschläge, Säume
	shaft *mat // Holz
	runes []rgb
	lvl   int // 0 schlicht, 1 Edelstein, 2 Runen, 3 Runen und Schein
}

func fin(main, trim, shaft string, lvl int, runes ...string) finish {
	f := finish{lvl: lvl}
	kind := func(s string, k int) *mat {
		if s == "" {
			return nil
		}
		return pm(m(s, k))
	}
	f.main, f.trim, f.shaft = kind(main, metal), kind(trim, metal), kind(shaft, wood)
	for _, r := range runes {
		f.runes = append(f.runes, hx(r))
	}
	return f
}

// uniqFinish: Einzigartige, Set- und mythische Stücke.
var uniqFinish = map[string]finish{
	"salzbrecher":       fin("#d8dce0", "#8fb4c8", "#8a7a68", 3, "#bfe8ff"),
	"moorlicht":         fin("#5a6a4a", "#7a8a4a", "", 2, "#9aff70"),
	"fahlbergs_zorn":    fin("", "#8a2f2a", "#4a3a36", 3, "#ff6a40"),
	"stiller_gast":      fin("#8a90a0", "#3a3a48", "", 2, "#8a90ff"),
	"eschenrinde":       fin("#8a7a5c", "#6f8a4a", "", 2, "#a8e070"),
	"gezeitenkrone":     fin("#5aa0b0", "#c8e0e0", "", 3, "#5ce0ff"),
	"frostbiss":         fin("#a8d8f0", "#5a80a8", "", 3, "#8fe0ff"),
	"schaeferstab":      fin("", "#c8b070", "#9a7a4a", 2, "#ffe6a0"),
	"koboldfluch":       fin("", "#6a8a3a", "", 2, "#b0ff50"),
	"schwurhand":        fin("#d8c890", "#ffffff", "", 2, "#ffe690"),
	"nebelgaenger":      fin("#7a8490", "#b0bcc8", "", 2, "#c8dcf0"),
	"eulenkappe":        fin("#8a7458", "#d8c090", "", 1, "#ffc850"),
	"riesentoeter":      fin("#b8b0a8", "#7a3a2a", "", 3, "#ff7a3c"),
	"wurmschuppe":       fin("#4a7a4e", "#8a9a50", "", 2, "#90e060"),
	"sturmsaite":        fin("", "#6a88b8", "#3a4456", 3, "#8ab8ff"),
	"werwolfzahn":       fin("#e0d8c0", "#6a4a3a", "", 2, "#ff5040"),
	"salzwacht":         fin("#c8d0d8", "#7a9ab0", "", 2, "#c8ecff"),
	"reiterkrone":       fin("#3a3440", "#8a2f3a", "", 3, "#ff4a50"),
	"frostrieses_faust": fin("#9ac8e0", "#5a7a9a", "#5a5a60", 3, "#90e0ff"),
	"ww_helm":           fin("#8a98a8", "#4a78a0", "", 2, "#70b8e8"),
	"ww_hemd":           fin("#8a98a8", "#4a78a0", "", 2, "#70b8e8"),
	"ww_schild":         fin("#4a6a88", "#c0ccd8", "", 2, "#70b8e8"),
	"ss_robe":           fin("#2a2f66", "#c8c0e8", "", 2, "#b0b8ff"),
	"ss_kristall":       fin("#8a80e0", "#c8c0e8", "", 3, "#b0b8ff"),
	"jg_kappe":          fin("#6a5236", "#a88a50", "", 1, "#d0b060"),
	"jg_wams":           fin("#6a5236", "#a88a50", "", 1, "#d0b060"),
	"jg_stiefel":        fin("#6a5236", "#a88a50", "", 1, "#d0b060"),
	"ew_helm":           fin("#4c525c", "#b08840", "", 1, "#e0a040"),
	"ew_platte":         fin("#4c525c", "#b08840", "", 1, "#e0a040"),
	"ew_handschuhe":     fin("#4c525c", "#b08840", "", 1, "#e0a040"),
	"morgenrot":         fin("#ffd8a8", "#e08040", "", 3, "#ffb060", "#ff7a70", "#ffd880"),
	"weltenspalter":     fin("#a898b8", "#c06a3a", "#4a3636", 3, "#ff6030", "#b060ff"),
	"letztes_fluestern": fin("#8478a0", "#6a5a8a", "", 3, "#b080ff", "#ff70c0"),
	"sternenregen":      fin("", "#d8d8f0", "#2a3058", 3, "#c0d0ff", "#ffe8a0"),
	"erster_zweig":      fin("", "#7aa050", "#7a8a4a", 3, "#a0ff70", "#ffe870"),
	"salzkrone":         fin("#e8eef4", "#a8c8d8", "", 3, "#e8f8ff", "#90d8ff"),
	"spiegelwall":       fin("#d8e4f0", "#8fa8c8", "", 3, "#d0f0ff", "#f0d0ff"),
	"aschemantel":       fin("#3a3636", "#a04a28", "", 3, "#ff7a30", "#ffc050"),
	"drachenherz":       fin("#8a2a24", "#d09040", "", 3, "#ff5a28", "#ffb040"),
	"windlaeufer":       fin("#9ab8b0", "#e0e8d8", "", 3, "#a0ffe0", "#e0fff0"),
	"koenigsfaust":      fin("#d8b050", "#8a2f3a", "", 3, "#ffd860", "#ff7060"),
	"letzte_rast":       fin("#8a8f98", "", "", 2, "#a0b8d0"),
	"rabenfeder":        fin("#4a4654", "", "", 2, "#8a70ff"),
	"ss_amulett":        fin("#c8c0e8", "", "", 2, "#b0b8ff"),
	"glutherz":          fin("#a86a3a", "", "", 2, "#ff6a28"),
	"hirschgeweih":      fin("#b89a68", "", "", 2, "#a8e070"),
	"seefahrerring":     fin("#6a98a8", "", "", 2, "#50c8e8"),
	"auge_der_tiefe":    fin("#3a5a70", "", "", 3, "#30e0d0"),
	"siebter_ring":      fin("#5a4a7a", "", "", 3, "#e070ff", "#70c0ff"),
	"seelenlaterne":     fin("#4a4460", "#8a80b0", "", 3, "#80c8ff", "#c090ff"),
}

var rarRunes = [8]string{"", "", "#5c9cff", "#b06aff", "#ffa840", "#ffd070", "#4fe0b8", "#ffffff"}

func finishOf(k content.Mark) finish {
	if f, ok := uniqFinish[k.Uniq]; ok && k.Uniq != "" {
		return f
	}
	switch k.Rar {
	case content.RarRare:
		return fin("", "#b8c0cc", "", 1, rarRunes[k.Rar])
	case content.RarEpic:
		return fin("", "#c0a0e0", "", 2, rarRunes[k.Rar])
	case content.RarLegendary, content.RarUnique, content.RarSet, content.RarMythic:
		return fin("", "", "", 3, rarRunes[min(k.Rar, len(rarRunes)-1)])
	}
	return finish{}
}

// rune: Leuchtfarbe Nummer i.
func (f finish) rune(i int) mat {
	if len(f.runes) == 0 {
		return mat{rgb{1, 1, 1}, glow}
	}
	return mat{f.runes[((i%len(f.runes))+len(f.runes))%len(f.runes)].mul(1.9), glow}
}

func (f finish) or(a, b, c mat) (mat, mat, mat) {
	if f.main != nil {
		a = mat{f.main.c, a.k}
	}
	if f.trim != nil {
		b = *f.trim
	}
	if f.shaft != nil {
		c = *f.shaft
	}
	return a, b, c
}

// Shine: Farbe und Stärke des Scheins, den Waffe und Rüstung werfen
// (0 = keiner).
func Shine(l content.Look) (r, g, b float32, a float32) {
	for _, i := range []int{content.MarkWeapon, content.MarkOffhand, content.MarkBody, content.MarkHead} {
		if f := finishOf(l.Marks[i]); f.lvl >= 2 && len(f.runes) > 0 {
			c := f.runes[0]
			return float32(c.r), float32(c.g), float32(c.b), 0.16 * float32(f.lvl-1)
		}
	}
	return 0, 0, 0, 0
}

// wear zieht an, was der Held wirklich trägt; die Farben der Klasse bleiben
// in Umhang, Hut und Untergewand.
func (b *build) wear(l content.Look, d dress) {
	f := finishOf(l.Marks[content.MarkBody])
	pick := func(c mat) mat { a, _, _ := f.or(c, c, c); return a }
	trim := d.trim
	if f.trim != nil {
		trim = *f.trim
	}
	if f.lvl >= 1 && l.Body != "" {
		b.gem, b.gemBig = pm(f.rune(0)), f.lvl >= 2
	}
	b.trim, b.pauld = trim, nil
	robed := d.torso == "robe"
	cl := func(c mat) mat { // Klassenfarbe als Tuch
		if c.k == cloth {
			return c
		}
		return d.c2
	}
	b.legs = cl(d.legs)
	if b.legs.c == (rgb{}) {
		b.legs = brownC
	}
	switch l.Body {
	case "robe":
		b.torso, b.c1, b.c2 = "robe", pick(cl(d.c1).fade(0.75)), d.c2
	case "magierrobe":
		b.torso, b.c1, b.c2 = "robe", pick(cl(d.c1)), d.c2
		b.pauld = pm(mat{b.c1.c.mul(0.8), cloth})
	case "gambeson":
		b.torso, b.c1 = "gambeson", pick(cl(d.c1).fade(0.8))
	case "lederruestung":
		b.torso, b.c1, b.c2 = "leder", pick(m("#7a5233", leather)), cl(d.c2)
	case "beschlagenes_leder":
		b.torso, b.c1, b.c2 = "beschlagen", pick(m("#5a4030", leather)), cl(d.c2)
		b.pauld = pm(b.c1)
	case "kettenhemd":
		b.torso, b.c1, b.c2 = "kette", pick(m("#8a8f98", mail)), cl(d.c2)
	case "schuppenpanzer":
		b.torso, b.c1, b.c2 = "schuppen", pick(m("#7c8590", scale)), cl(d.c2)
		b.pauld = pm(b.c1)
	case "plattenruestung":
		b.torso, b.c1, b.c2 = "platte", pick(steel), cl(d.c2)
		b.pauld, b.legs = pm(b.c1), mat{b.c1.c.mul(0.8), metal}
	default: // nichts: Hemd, Robe oder bloße Haut
		b.trim = d.trim
		switch {
		case robed:
			b.torso, b.c1, b.c2 = "robe", cl(d.c1).fade(0.6), d.c2
		case d.torso == "nackt":
			b.torso = "nackt"
		default:
			b.torso, b.c1 = "tunika", m("#a89a80", cloth)
		}
	}
	if b.pauld == nil && d.pauld != nil && d.pauld.k == fur { // Fell gehört zur Klasse
		b.pauld = d.pauld
	}
	b.gloves = nil
	g := finishOf(l.Marks[content.MarkHands])
	switch l.Hands {
	case "lederhandschuhe":
		c, _, _ := g.or(hide, hide, hide)
		b.gloves = pm(c)
	case "panzerhandschuhe":
		c, _, _ := g.or(steel, steel, steel)
		b.gloves = pm(c)
	default:
		if d.gloves != nil && d.gloves.k == cloth {
			b.gloves = d.gloves // Handwickel
		}
	}
	s := finishOf(l.Marks[content.MarkFeet])
	b.boots, b.low = m("#6a5a48", cloth), true
	switch l.Feet {
	case "lederstiefel":
		b.boots, _, _ = s.or(hide, hide, hide)
		b.low = false
	case "reisestiefel":
		b.boots, _, _ = s.or(m("#8a6238", leather), hide, hide)
		b.low = false
	case "eisenstiefel":
		b.boots, _, _ = s.or(iron, iron, iron)
		b.low = false
	}
	if s.lvl >= 2 && !b.low {
		b.bootTrim = pm(s.rune(0))
	}
}

// fade: verwaschener Stoff.
func (t mat) fade(k float64) mat {
	g := t.c.r*0.3 + t.c.g*0.59 + t.c.b*0.11
	t.c = rgb{g + (t.c.r-g)*k, g + (t.c.g-g)*k, g + (t.c.b-g)*k}
	return t
}

// runed: leuchtende Zeichen auf einer Waffe, von t0 bis t1 entlang des Griffs.
func (r *rig) runed(f finish, at func(t, s float64) V, u V, t0, t1, wide float64, round bool) {
	if f.lvl == 0 {
		return
	}
	r.next()
	if f.lvl == 1 { // ein Stein am Ansatz
		r.ball(at(t0-0.03, 0), V{0.022, 0.026, wide + 0.016}, f.rune(0), 0)
		return
	}
	n := 4
	for i := range n {
		t := t0 + (t1-t0)*(float64(i)+0.5)/float64(n)
		if round {
			r.ring(at(t, 0), u, wide+0.004, 0.0085, f.rune(i), 0)
			continue
		}
		s := 0.011 * math.Pow(-1, float64(i))
		p := r.cone(at(t-0.035, -s), at(t+0.035, s), 0.008, 0.008, f.rune(i), 0)
		p.a.Z, p.b.Z = p.a.Z+wide, p.b.Z+wide
		q := r.cone(at(t-0.035, -s), at(t+0.035, s), 0.008, 0.008, f.rune(i), 0)
		q.a.Z, q.b.Z = q.a.Z-wide, q.b.Z-wide
	}
}
