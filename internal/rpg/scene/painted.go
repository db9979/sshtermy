package scene

import (
	"image"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/figure"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// Gemalte 2D-Bilder (rpg/paint) gehen den berechneten Figuren vor. Was noch
// nicht gemalt ist, zeigt weiter das berechnete Bild.

// paintDirs: Ordner der gemalten Bilder je Vorsilbe der Bildkennung.
var paintDirs = map[string]string{
	"i": "ding/", "u": "einzig/", "m": "stoff/", "rw": "rune/", "z": "zauber/", "f": "wappen/", "fs": "szene/f_", "t": "szene/",
	"kd": "kueche/kd_", "kf": "kueche/kf_", "p": "leute/p_", "c": "leute/c_", "v": "leute/v_",
	"eigen": "eigen/", "ta": "talent/", "n": "klein/n_", "wg": "klein/", "w": "klein/w_",
	"g": "szene/g_", "x": "szene/x_", "o": "szene/o_", "e": "szene/e_",
}

// painting: Name des gemalten Bilds, leer = noch keins.
func (s StillSpec) painting() string {
	if name := s.painted2D(); paint.Has(name) {
		return name
	}
	return ""
}

// Painting: Name des gemalten Bilds, leer = keins.
func (s StillSpec) Painting() string { return s.painting() }

// painted2D: wie das gemalte Bild heißt, ob es schon da ist oder nicht.
func (s StillSpec) painted2D() string {
	name := ""
	switch kind, id, ok := strings.Cut(s.ID, "/"); {
	case kind == "bild": // Bild mit vollem Namen (Malstube)
		name = id
	case s.Look != nil:
		name = "held/" + s.Look.Race + "_" + s.Look.Class
	case !ok:
		name = "gegner/" + content.Tinted(content.Form(s.ID))
	case kind == "i" && s.Mark.Uniq != "" && paint.Has("einzig/"+s.Mark.Uniq):
		name = "einzig/" + s.Mark.Uniq
	case paintDirs[kind] != "":
		name = paintDirs[kind] + id
	}
	return name
}

// facePart: so viel von oben zeigt ein Heldenbild als Gesicht.
const facePart = 0.40

// painted malt das 2D-Bild: es füllt die Fläche, atmet kaum merklich und
// trägt den Schein seiner Seltenheit.
func (s *Still) painted(f *frame, name string, now time.Time) {
	w, h := max(int(f.W), 1), max(int(f.H), 1)
	if free := "frei/" + name; s.Shadow && paint.Has(free) {
		s.outline(f, free, now)
		return
	}
	p := s.lib.get(stillKey{"bild:" + name + faceKey(s.Face), w, h}, 0, now, func() (*image.NRGBA, float64, float64) {
		if s.Face { // Kopf und Schultern: oberer Teil, auf Breite gezogen
			big := paint.Cover(name, int(float64(w)/faceZoom), int(float64(h)/facePart), 0)
			return cut(big, w, h), 0, 0
		}
		return paint.Cover(name, w, h, 0.3), 0, 0
	})
	if p == nil || p.img == nil {
		f.Next = 60 * time.Millisecond
		return
	}
	if strings.HasPrefix(s.ID, "bild/") {
		f.motion = 0 // in der Malstube zählt das Bild, nicht die Stimmung
	}
	g, dx := 1.0, 0.0
	if f.motion > 1 && !s.Shadow && !s.lib.inner {
		g = 1.035 + 0.02*math.Sin(f.t*0.35)
		dx = math.Sin(f.t*0.23) * f.W * 0.006
		f.Next = 50 * time.Millisecond
	}
	c := col{1, 1, 1}
	switch {
	case s.Shadow:
		c = col{0.05, 0.05, 0.08}
	case s.Pale:
		c = col{0.50, 0.50, 0.54}
	case s.Ghost:
		c = col{0.60, 0.85, 1.05}
	}
	f.base(p.img, f.W/2+dx, f.H/2, f.W*g, f.H*g, 0, c, 1)
	if s.Shadow || s.Pale {
		return
	}
	if r, gr, b, ok := figure.RarColor(s.Mark); ok {
		m, q := min(f.W, f.H), float32(1)
		if f.motion > 1 {
			q = float32(0.8 + 0.2*math.Sin(f.t*2.2))
		}
		f.glow(f.st.halo, f.W/2, f.H/2, m*1.2, m*1.2, 0, col{r, gr, b}, 0.16*q, true)
	}
	if f.motion > 1 {
		if !s.Face {
			f.flicker(p.glowing(), dx, g)
		}
		f.air(moodFor(name))
	}
}

// outline: noch unbekannt, also nur der dunkle Umriss vor einem fahlen Schein.
func (s *Still) outline(f *frame, name string, now time.Time) {
	w, h := int(f.W*0.9), int(f.H*0.88)
	p := s.lib.get(stillKey{"umriss:" + name, w, h}, 0, now, func() (*image.NRGBA, float64, float64) {
		return paint.Fit(name, w, h), 0, 0
	})
	if p == nil || p.img == nil {
		f.Next = 60 * time.Millisecond
		return
	}
	m := min(f.W, f.H)
	f.base(f.st.soft, f.W/2, f.H*0.52, m*1.5, m*1.25, 0, hx("#8a7f6c"), 0.55)
	b := p.img.Bounds()
	f.base(p.img, f.W/2, f.H/2, float64(b.Dx()), float64(b.Dy()), 0, col{0.03, 0.03, 0.05}, 1)
}

const faceZoom = 0.62

func faceKey(face bool) string {
	if face {
		return "|kopf"
	}
	return ""
}

// cut: Ausschnitt w × h oben in der Mitte.
func cut(img *image.NRGBA, w, h int) *image.NRGBA {
	if img == nil {
		return nil
	}
	x := max((img.Bounds().Dx()-w)/2, 0)
	return img.SubImage(image.Rect(x, 0, min(x+w, img.Bounds().Dx()), min(h, img.Bounds().Dy()))).(*image.NRGBA)
}

// cutout: freigestellte gemalte Figur für Karte und Kampf, leer = keine.
func cutout(a *Actor) string {
	name := "frei/" + StillSpec{ID: a.Fig, Look: a.Look}.painted2D()
	if !paint.Has(name) {
		return ""
	}
	return name
}

// paintedFigure passt die gemalte Figur in den Kasten der berechneten ein,
// damit ein Riese neben einer Ratte seine Größe behält. px wie figure.Enemy.
func paintedFigure(name, fig string, look *content.Look, px float64) (*image.NRGBA, float64, float64) {
	const probe = 32 // grob gemalt reicht zum Messen
	var p figure.Pic
	if look != nil {
		p = figure.Hero(*look, probe, false, figure.Pose{})
	} else if q, ok := figure.Enemy(fig, probe, false, figure.Pose{}); ok {
		p = q
	} else {
		p, _ = figure.Enemy("schatten", probe, false, figure.Pose{})
	}
	b := solid2D(p.Img)
	k := px / probe
	w, h := float64(b.Dx())*k, float64(b.Dy())*k
	// Fläche statt Kante: die gemalte Haltung ist oft breiter als hoch
	img := paint.Area(name, w*h, max(w, h)*1.25)
	if img == nil {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1)), 0, 0
	}
	return img, float64(img.Bounds().Dx()) / 2, float64(img.Bounds().Dy()) * 0.97
}

// landPic: gemaltes Ding der Landschaft, v wählt die Spielart (leer = keins).
func landPic(fig string, v int) string {
	n := 0
	for paint.Has("frei/land/" + fig + "_" + strconv.Itoa(n)) {
		n++
	}
	if n == 0 {
		if name := "frei/land/" + fig; paint.Has(name) {
			return name
		}
		return ""
	}
	return "frei/land/" + fig + "_" + strconv.Itoa(((v%n)+n)%n)
}

// landSize: Breite und Höhe in Feldern für Dinge, die es nur gemalt gibt.
var landSize = map[string][2]float64{
	"tisch": {1.25, 0.95}, "bett": {1.2, 1.85}, "bett_quer": {1.95, 1.1}, "kamin": {1.5, 1.6}, "regal": {1.0, 1.6},
	"buecher": {1.02, 1.75}, "stuhl": {0.7, 0.95}, "kiste": {0.95, 0.75}, "webstuhl": {1.3, 1.55}, "saecke": {1.15, 0.85},
	"waffen": {1.25, 1.5}, "kerzen": {0.6, 1.35}, "banner": {0.75, 1.3}, "altar": {1.35, 1.0}, "amboss": {0.95, 0.9}, "schmiede": {1.4, 1.65},
	"kessel": {0.85, 1.1}, "fass": {0.8, 0.95}, "zaun": {1.12, 0.75}, "beet": {1.05, 0.8}, "heu": {1.15, 0.95},
	"marktstand": {1.7, 1.75}, "karren": {1.4, 1.0}, "laterne": {0.6, 1.8}, "holz": {1.1, 0.8}, "pfosten": {0.4, 0.9},
	"sockel_waffe": {0.95, 1.75}, "sockel_ruestung": {0.95, 1.6}, "sockel_schmuck": {0.95, 1.45}, "sockel_buch": {0.95, 1.4}, "sockel_zu": {0.95, 1.6}, "sockel_leer": {0.95, 1.0},
}

// paintedThing passt das gemalte Ding in den Kasten des berechneten ein; px
// sind Bildpunkte je Feld. Unten steht es auf derselben Stelle.
func paintedThing(name, fig string, v int, px float64) (*image.NRGBA, float64, float64) {
	if fig == "theke" || fig == "bank" { // v Felder in einem Stück, so hoch wie nötig
		w, h := float64(max(v, 1)), 0.72
		if fig == "bank" {
			w, h = 1.05, 0.38
		}
		if img := paint.Stretch(name, int(w*px), int(h*px)); img != nil {
			return img, float64(img.Bounds().Dx()) / 2, float64(img.Bounds().Dy()) * 0.95
		}
	}
	if q, ok := landSize[fig]; ok {
		img := paint.Fit(name, int(q[0]*px), int(q[1]*px))
		if img == nil {
			return image.NewNRGBA(image.Rect(0, 0, 1, 1)), 0, 0
		}
		return img, float64(img.Bounds().Dx()) / 2, float64(img.Bounds().Dy()) * 0.95
	}
	const probe = 32
	p, ok := figure.Thing(fig, v, probe)
	if !ok {
		p, _ = figure.Thing("fels", v, probe)
	}
	b := solid2D(p.Img)
	k := px / probe
	w, h := float64(b.Dx())*k, float64(b.Dy())*k
	img := paint.Area(name, w*h, max(w, h)*1.2)
	if img == nil {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1)), 0, 0
	}
	foot := (p.Y - float64(b.Min.Y)) / float64(max(b.Dy(), 1))
	return img, float64(img.Bounds().Dx()) / 2, float64(img.Bounds().Dy()) * min(foot, 0.97)
}

// paintedHome: gemaltes Bild eines Hauses. Die Tür liegt bei door (Anteil der
// Bildbreite), wide begrenzt die Breite in Feldern, smoke ist der Schornstein.
type paintedHome struct {
	pic         string
	door, wide  float64
	smoke, tall float64 // Höhe des Schornsteins im Bild; Streckung der Höhe
}

var paintedHomes = map[string]paintedHome{
	"taverne": {"bau_taverne", 0.50, 6.2, 0, 1}, "laden": {"bau_laden", 0.50, 4.0, 0, 0.95}, "schmiede": {"bau_schmiede", 0.49, 5.6, 0.92, 1},
	"tempel": {"bau_tempel", 0.51, 5.8, 0, 1}, "gildenhaus": {"bau_gildenhaus", 0.50, 6.8, 0, 1}, "turm": {"bau_turm", 0.48, 2.3, 0, 0.9},
	"haus0": {"bau_haus_0", 0.49, 5.8, 0, 1}, "haus1": {"bau_haus_1", 0.48, 5.8, 0, 1},
	"haus2": {"bau_haus_2", 0.50, 5.8, 0.70, 1}, "haus3": {"bau_haus_3", 0.50, 3.3, 0, 0.9}, "haus4": {"bau_haus_4", 0.49, 5.8, 0, 1}, "haus5": {"bau_haus_5", 0.50, 5.0, 0, 1},
}

// homePic: gemaltes Bild dieses Hauses, false = das berechnete nehmen.
func homePic(kind string, v int) (paintedHome, bool) {
	if _, ok := paintedHomes[kind]; !ok {
		kind = "haus" + strconv.Itoa(((v%game.HomeKinds)+game.HomeKinds)%game.HomeKinds)
	}
	q, ok := paintedHomes[kind]
	return q, ok && paint.Has("frei/land/"+q.pic)
}

// paintedHouse malt das Haus so breit wie seinen Grundriss, ohne es zu
// verzerren. Die gemalte Tür steht auf dem Feld der Tür.
func paintedHouse(q paintedHome, h House, px float64) (*image.NRGBA, float64, float64) {
	w := min(q.wide, float64(h.W)-0.1)
	room := float64(h.W)/2 + 0.1 // so weit reicht das Grundstück
	if d := h.Door; d-q.door*w < -room || d+(1-q.door)*w > room {
		w = min(w, (room+d)/q.door, (room-d)/(1-q.door))
	}
	img := paint.Wide("frei/land/"+q.pic, int(w*px), q.tall)
	if img == nil {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1)), 0, 0
	}
	return img, (q.door*w - h.Door) * px, float64(img.Bounds().Dy()) - 0.42*px
}

// solid2D: Kasten um alles, was nicht durchsichtig ist.
func solid2D(img *image.NRGBA) image.Rectangle {
	r, b := image.Rectangle{}, img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.NRGBAAt(x, y).A > 100 {
				r = r.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return r
}
