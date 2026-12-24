package scene

import (
	"fmt"
	"image"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/figure"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// Einzelbilder: ein Gegner, ein Mensch, ein Gegenstand oder ein Zauber groß
// für sich, mit denselben Modellen und Effekten wie auf der Karte. Die
// Oberfläche zeigt sie dort, wo sonst ein Pixelbild steht.

// StillSpec beschreibt ein Einzelbild.
type StillSpec struct {
	ID     string        // Kennung wie in bilder.json (wolf, p/wirt, i/schwert, z/feuerball)
	Look   *content.Look // statt ID: der Held
	Face   bool          // nur Kopf und Schultern
	Ghost  bool          // Wiedergänger: blass und kalt
	Mark   content.Mark  // Seltenheit des Gegenstands
	Shadow bool          // noch unbekannt: nur der Umriss
	Pale   bool          // noch nicht errungen: blass
	Base   [3]uint8      // Farbe des Fensters dahinter
	Chart  *game.Chart   // Landkarte statt eines Bilds
}

// Key: gleiche Bilder haben denselben Schlüssel.
func (s StillSpec) Key() string {
	if s.Chart != nil {
		return fmt.Sprintf("karte|%x", s.Chart.Sum())
	}
	l := ""
	if s.Look != nil {
		l = fmt.Sprintf("%+v", *s.Look)
	}
	return fmt.Sprint(s.ID, "|", l, "|", s.Face, s.Ghost, s.Mark, s.Shadow, s.Pale, s.Base)
}

// HasStill: gibt es dazu ein räumliches Bild?
func HasStill(s StillSpec) bool {
	if strings.HasPrefix(s.ID, "probe/") { // ohne Vorführung kein Bild, sonst stünde da nur der Held
		return s.Look != nil && drillOf(s.ID) != nil
	}
	if s.Chart != nil || s.crested() || s.isCamp() || strings.HasPrefix(s.ID, "netz/") {
		return true
	}
	if s.painting() != "" || s.Look != nil || figure.Known(s.ID) || figure.Known(wild(s.ID)) {
		return true
	}
	kind, id, _ := strings.Cut(s.ID, "/")
	if kind == "z" {
		_, ok := content.Get().Spell(id)
		return ok
	}
	return figure.HasItem(s.ID)
}

func wild(id string) string { return strings.TrimPrefix(id, "n/") }

// Still: ein Einzelbild als Szene.
type Still struct {
	StillSpec
	key  string
	lib  *lib
	once sync.Once
	t0   time.Time
}

// stillLib: Bilder aller Einzelbilder, damit Blättern nicht neu malt.
var stillLib = newLib()

// NewStill: Einzelbild zu s (HasStill vorher fragen).
func NewStill(s StillSpec) *Still { return &Still{StillSpec: s, key: s.Key(), lib: stillLib} }

// stillHot: wo im Bild der Zauber in der Hand sitzt, je Schlüssel.
var stillHot sync.Map

// scenery: gemalter Hintergrund, passend zum Lebensraum.
func (s *Still) scenery(f *frame, now time.Time) {
	id := s.place()
	b := backdrops[id]
	w, h := max(min(int(f.W), 520), 24), max(min(int(f.H), 520), 24)
	p := s.lib.get(stillKey{"grund:" + id, w, h}, 0, now, func() (*image.NRGBA, float64, float64) {
		if img := paint.Cover("grund/"+id, w, h, 0.6); img != nil {
			return img, 0, 0
		}
		return b.paint(w, h, len(id)), 0, 0
	})
	if p == nil {
		f.Next = 60 * time.Millisecond
		return
	}
	f.base(p.img, f.W/2, f.H/2, f.W, f.H, 0, col{1, 1, 1}, 1)
	if f.motion > 1 { // Glut bzw. Staub in der Luft
		for i := range 10 {
			q := math.Mod(f.t*0.07+hash(i, 1, 131), 1)
			x := (hash(i, 2, 131) + 0.06*math.Sin(f.t*0.5+float64(i))) * f.W
			r := min(f.W, f.H) * (0.006 + 0.008*hash(i, 3, 131))
			f.glow(f.st.disc, x, f.H*(1-q), r, r, 0, b.light, float32(0.5*math.Sin(q*math.Pi)), true)
		}
	}
}

var biomeDrop = map[string]string{
	"sand": "heide", "fels": "berge",
	"forest": "wald", "wald": "wald", "swamp": "moor", "moor": "moor", "heath": "heide", "heide": "heide", "meadow": "heide", "wiese": "heide",
	"hills": "berge", "huegel": "berge", "mountain": "berge", "gebirge": "berge", "berge": "berge", "snow": "schnee", "schnee": "schnee",
	"coast": "heide", "kueste": "heide", "gruft": "gruft", "crypt": "gruft", "ruine": "ruine",
}

// place: Hintergrund zur Figur.
func (s *Still) place() string {
	if s.Look != nil || strings.HasPrefix(s.ID, "c/") {
		return "ruine"
	}
	if strings.HasPrefix(s.ID, "p/") {
		return "heide"
	}
	e, ok := content.Get().Enemy(s.ID)
	if !ok || len(e.Biomes) == 0 {
		e, _ = content.Get().Enemy(content.Kind(s.ID))
	}
	for _, b := range e.Biomes {
		if p := biomeDrop[b]; p != "" {
			return p
		}
	}
	switch {
	case e.ID == "flammenwaechter":
		return "glut"
	case e.ID == "eiswitwe" || e.ID == "frostkoenigin":
		return "schnee"
	case e.ID == "moorhexe":
		return "moor"
	case e.ID == "":
		return "wald"
	}
	return "gruft"
}

type stillKey struct {
	key  string
	w, h int
}

// stillDraft: Kantenlänge der groben Vorschau, bis das Bild fertig ist.
const stillDraft = 72

// Compose: Bild zum Zeitpunkt now.
func (s *Still) Compose(v gfx.View, now time.Time) *gfx.Frame {
	s.once.Do(func() { s.t0 = now })
	f := &frame{Frame: &gfx.Frame{Ambient: [3]float32{1, 1, 1}}, st: stamps(), W: v.W, H: v.H, motion: v.Motion, t: now.Sub(s.t0).Seconds()}
	if v.Motion == 0 {
		f.t = 0
	}
	if s.Chart != nil {
		p := s.lib.get(stillKey{s.key, int(v.W), int(v.H)}, 0, now, func() (*image.NRGBA, float64, float64) {
			return chartImage(s.Chart, max(int(v.W), 1), max(int(v.H), 1)), 0, 0
		})
		f.base(f.st.white, v.W/2, v.H/2, v.W+2, v.H+2, 0, chartVoid, 1)
		if p == nil || p.img == nil {
			f.Next = 60 * time.Millisecond
			return f.Frame
		}
		f.base(p.img, v.W/2, v.H/2, v.W, v.H, 0, col{1, 1, 1}, 1)
		return f.Frame
	}
	if s.crested() {
		return s.crest(f, now)
	}
	if strings.HasPrefix(s.ID, "netz/") {
		return s.ties(f, int(v.H/max(v.CellH, 1)+0.5), now)
	}
	base := col{float32(s.Base[0]), float32(s.Base[1]), float32(s.Base[2])}.mul(1.0 / 255)
	f.base(f.st.white, v.W/2, v.H/2, v.W+2, v.H+2, 0, base, 1)
	if s.Look != nil && drillOf(s.ID) != nil {
		s.drill(f, now)
		return f.Frame
	}
	if s.isCamp() {
		s.camp(f, now)
		return f.Frame
	}
	if name := s.painting(); name != "" {
		s.painted(f, name, now)
		return f.Frame
	}
	m := min(v.W, v.H)
	back := func(c col, a float32) {
		if lum(base) > 0.5 { // helles Theme: Farbe legt sich als Hauch darüber
			a *= 0.6
		}
		f.base(f.st.soft, v.W/2, v.H*0.52, m*1.5, m*1.25, 0, c, a)
	}
	if sp, ok := content.Get().Spell(strings.TrimPrefix(s.ID, "z/")); ok && strings.HasPrefix(s.ID, "z/") {
		back(hx("#10101a"), 0.9)
		s.spell(f, sp, m, now)
		f.Lights = f.lights
		if v.Motion > 0 {
			f.Next = 33 * time.Millisecond
		}
		return f.Frame
	}
	item := s.Look == nil && figure.HasItem(s.ID)
	if !item && !s.Shadow { // Figuren stehen vor einem gemalten Hintergrund
		s.scenery(f, now)
	}
	glowC, glowA := s.halo()
	if item && glowA > 0 {
		back(glowC, 0.30)
	} else if item || s.Shadow {
		back(base.mix(col{1, 1, 1}, 0.14), 0.8)
	}
	w, h := v.W*0.90, v.H*0.88
	if s.Face {
		h = v.H * 0.95
	}
	p := s.pic(w, h, now)
	if p == nil {
		f.Next = 60 * time.Millisecond
		return f.Frame
	}
	b := p.img.Bounds()
	k := min(w/float64(b.Dx()), h/float64(b.Dy()))
	if s.Face {
		k = h / float64(b.Dy())
	}
	pw, ph := float64(b.Dx())*k, float64(b.Dy())*k
	x, y := v.W/2, v.H/2
	c := col{1, 1, 1}
	switch {
	case s.Shadow:
		c = base.mix(col{0.02, 0.02, 0.04}, 0.55).mul(0.35)
	case s.Pale:
		c = col{0.30, 0.31, 0.36}
	case s.Ghost:
		c = col{0.62, 0.86, 1.05}
	}
	o := gfx.Op{Img: p.img, X: x, Y: y, W: pw, H: ph, A: 1, Tint: tint(c)}
	switch {
	case s.Face:
		o.Y = v.H - ph/2 + 1
	case item:
		if v.Motion > 1 { // schwebt kaum merklich
			o.Y += math.Sin(f.t*1.6) * v.H * 0.012
		}
	default:
		o.Y = v.H*0.95 - ph/2
		f.base(f.st.soft, x, v.H*0.93, pw*1.15, v.H*0.14, 0, col{0.02, 0.02, 0.05}, 0.8)
	}
	if !item && v.Motion > 1 && !s.Shadow { // Atem
		g := 1 + 0.008*math.Sin(f.t*2)
		o.Y -= o.H * (g - 1) / 2
		o.H *= g
	}
	f.Base = append(f.Base, o)
	if h, ok := stillHot.Load(s.key); ok && !s.Face {
		h := h.(figure.Spark)
		f.handMagic(o.X-o.W/2+h.X*o.W, o.Y-o.H/2+h.Y*o.H, m, col{h.R, h.G, h.B})
	}
	if s.Ghost {
		o.Add, o.A = true, 0.16
		f.Glow = append(f.Glow, o)
	}
	if glowA > 0 && !s.Shadow {
		q := float32(1)
		if v.Motion > 1 {
			q = float32(0.8 + 0.2*math.Sin(f.t*2.2))
		}
		f.glow(f.st.halo, x, o.Y, m*1.1, m*1.1, 0, glowC, glowA*q, true)
		if item && s.Mark.Rar >= content.RarUnique {
			f.twinkle(x, o.Y, pw, ph, glowC)
		}
	}
	if v.Motion > 1 && !s.Shadow {
		f.Next = 50 * time.Millisecond
	}
	return f.Frame
}

// halo: Schein nach Seltenheit bzw. nach dem, was der Held trägt.
func (s *Still) halo() (col, float32) {
	if s.Look != nil {
		if r, g, b, a := figure.Shine(*s.Look); a > 0 && !s.Face {
			return col{r, g, b}, a * 0.6
		}
		return col{}, 0
	}
	if r, g, b, ok := figure.RarColor(s.Mark); ok {
		return col{r, g, b}, 0.20
	}
	return col{}, 0
}

// twinkle: Funkeln über besonderen Stücken.
func (f *frame) twinkle(x, y, w, h float64, c col) {
	for i := range 6 {
		q := math.Mod(f.t*0.35+hash(i, 1, 120), 1)
		n := int(f.t*0.35 + hash(i, 1, 120))
		px, py := x+(hash(i, n, 121)-0.5)*w*0.9, y+(hash(i, n, 122)-0.5)*h*0.9
		r := min(w, h) * 0.10 * math.Sin(q*math.Pi)
		f.glow(f.st.star, px, py, r*2, r*2, 0, c.mix(col{1, 1, 1}, 0.6), 0.9, true)
	}
}

// pic: das gemalte Bild, solange es fehlt eine grobe Fassung.
func (s *Still) pic(w, h float64, now time.Time) *pic {
	get := func(w, h float64, rank int) *pic {
		return s.lib.get(stillKey{s.key, int(w), int(h)}, rank, now, func() (*image.NRGBA, float64, float64) {
			p := s.paint(w, h)
			if p.Hot != nil { // Anteil im Bild, gilt für jede Größe
				q := *p.Hot
				q.X, q.Y = q.X/float64(p.Img.Bounds().Dx()), q.Y/float64(p.Img.Bounds().Dy())
				stillHot.Store(s.key, q)
			}
			return paintPic(p)
		})
	}
	// in Stufen, damit eine andere Fenstergröße nicht alles neu malt
	m := max(w, h)
	k := math.Ceil(m/24) * 24 / m
	if p := get(w*k, h*k, 1); p != nil || m <= stillDraft || s.lib.inner {
		return p
	}
	return get(w*stillDraft/m, h*stillDraft/m, 0)
}

func (s *Still) paint(w, h float64) figure.Pic {
	if s.Look != nil {
		return figure.HeroPortrait(*s.Look, w, h, s.Face)
	}
	for _, id := range []string{s.ID, wild(s.ID)} {
		if p, ok := figure.Portrait(id, w, h, figure.Pose{}); ok {
			return p
		}
	}
	p, _ := figure.Item(s.ID, s.Mark, w, h)
	return p
}

// spell: der Zauber läuft in einer Schleife ab, so wie er im Kampf aussieht.
func (s *Still) spell(f *frame, sp content.Spell, m float64, now time.Time) {
	seed := 0
	for _, r := range sp.ID {
		seed = seed*31 + int(r)
	}
	a := Act{Kind: sp.Kind, Radius: 1, Style: actStyle(game.Act{Kind: sp.Kind, Spell: sp.ID, El: sp.Element, Radius: sp.Radius})}
	st := styleOf(a.Style)
	dummy, self := false, false
	unit := 0.42 // Feld im Verhältnis zum Bild
	wide := f.W / f.H
	a.From, a.To = [2]float64{0, 0}, [2]float64{0, 0}
	cx := f.W / 2
	switch sp.Kind {
	case "bolt", "drain", "chain", "melee", "push", "leap", "shot", "throw", "flurry":
		dummy = true
		a.From, a.To = [2]float64{-0.95 * wide, 0.12}, [2]float64{0.42 * wide, 0}
	case "hold", "weaken", "curse", "counter", "reveal":
		dummy = true
		a.From = [2]float64{-1.4 * wide, 0}
	case "area", "rain", "nova", "wave", "blast", "wall":
		unit = 0.27 // Radius 1 füllt das Bild
		a.From = [2]float64{-1.6 * wide, -0.4}
		unit += 0.012 * float64(min(sp.Level, 9)-3) // mächtige füllen es ganz
		if sp.Kind == "nova" || sp.Kind == "wave" {
			a.From = [2]float64{0, 0}
		}
	default:
		self = true
	}
	f.fw, f.fh = m*unit, m*unit
	f.x, f.y = -cx, -f.H*0.80
	if unit < 0.3 {
		f.y = -f.H * 0.62
	}
	f.Ambient = [3]float32{0.75, 0.75, 0.85}
	if self || dummy { // eine dunkle Gestalt, an der der Zauber zu sehen ist
		id := "p/lehrerin"
		x, y := f.pos(a.To[0], a.To[1])
		if dummy {
			id = "skelett"
		}
		who := Still{StillSpec: StillSpec{ID: id}, key: "z:" + id, lib: s.lib}
		size := m * 0.62
		if p := who.pic(size, size, now); p != nil {
			k := size / float64(p.img.Bounds().Dy())
			f.base(f.st.soft, x, y, size*0.7, size*0.2, 0, col{0.02, 0.02, 0.05}, 0.8)
			f.Base = append(f.Base, f.foot(p, x, y, k, dummy, 0, 1, col{0.62, 0.62, 0.70}))
		}
	}
	d := math.Hypot(a.To[0]-a.From[0], a.To[1]-a.From[1])
	hit, end := timing(a.Kind, max(d, 1)*1.5)
	hs, es := hit.Seconds(), end.Seconds()
	t := math.Mod(f.t*0.7, es+0.25)
	if f.motion == 0 { // Standbild: der Augenblick, in dem am meisten zu sehen ist
		t = hs + (es-hs)*0.30
		if sp.Kind == "bolt" {
			t = hs * 0.62
		}
	}
	hits := [][2]float64{a.To}
	if sp.Kind == "chain" {
		hits = append(hits, [2]float64{-0.35, -0.9}, [2]float64{0.75, -0.8})
	}
	f.act(&a, seed%97, t/hs, (t-hs)/(es-hs), hits)
	if a.Kind == "bolt" || a.Kind == "throw" { // hohe Zauber kommen als Schwarm
		for i := range min((sp.Level-1)/3, 3) {
			b, late := a, hs*0.16*float64(i+1)
			dy := 0.24 * float64(i/2+1) * float64(1-2*(i%2))
			b.From[1], b.To[1] = b.From[1]+dy*1.6, b.To[1]+dy
			f.act(&b, seed%97+i+1, (t-late)/hs, (t-late-hs)/(es-hs), nil)
		}
	}
	f.light(cx, f.H*0.55, m*0.8, st.light, 0.35)
	f.glow(f.st.halo, cx, f.H*0.52, m*1.3, m*1.3, 0, st.main, 0.10, true)
}

// StillImage malt ein Einzelbild sofort, w × h Bildpunkte, ohne Bewegung
// (Terminal: ein Bildpunkt je halbem Zeichen).
func StillImage(s StillSpec, w, h int) *image.NRGBA {
	x := NewStill(s)
	x.lib = newLib()
	x.lib.inner = true
	const over = 2 // größer malen und verkleinern: feine Kanten
	f := x.Compose(gfx.View{W: float64(w * over), H: float64(h * over), CellW: over, CellH: 2 * over}, time.Unix(0, 0))
	big := Raster(f, w*over, h*over)
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			var sum [3]int
			for j := range over {
				p := big.PixOffset(x*over, y*over+j)
				for i := range over {
					for k := range sum {
						sum[k] += int(big.Pix[p+i*4+k])
					}
				}
			}
			q := out.PixOffset(x, y)
			for k := range sum {
				out.Pix[q+k] = uint8(sum[k] / (over * over))
			}
			out.Pix[q+3] = 255
		}
	}
	return out
}

// handMagic: Zauber in der Hand des Helden: heller Kern, Schlieren, Funken und
// ein Strahl, der schräg durchs Bild zieht.
func (f *frame) handMagic(x, y, m float64, c col) {
	hot := c.mix(col{1, 1, 1}, 0.7)
	f.glow(f.st.halo, x, y, m*0.70, m*0.70, 0, c, 0.55, true)
	f.glow(f.st.halo, x, y, m*0.26, m*0.26, 0, hot, 0.9, true)
	for i := range 9 { // Schlieren drehen sich um den Kern
		a := float64(i)*2.4 + f.t*(1.2+0.5*hash(i, 1, 130))
		r := m * (0.045 + 0.055*hash(i, 2, 130))
		f.glow(f.st.streak, x+math.Cos(a)*r, y+math.Sin(a)*r*0.75, m*(0.13+0.07*hash(i, 3, 130)), m*0.013, a+math.Pi/2+0.5, c.mix(hot, float32(hash(i, 4, 130))), 0.85, true)
	}
	for _, s := range []float64{1, -1} {
		f.glow(f.st.streak, x+s*m*0.10, y-s*m*0.028, m*0.42, m*0.016, -0.28, hot, 0.75, true)
	}
	for i := range 12 {
		q := math.Mod(f.t*0.5+hash(i, 5, 130), 1)
		a := hash(i, 6, 130) * 2 * math.Pi
		f.glow(f.st.disc, x+math.Cos(a)*m*0.20*q, y+math.Sin(a)*m*0.16*q-q*q*m*0.08, m*0.011, m*0.011, 0, hot, float32(1-q), true)
	}
	f.glow(f.st.star, x, y, m*0.20, m*0.20, f.t*0.2, col{1, 1, 1}, 0.9, true)
}
