package scene

import (
	"image"
	"math"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/figure"
	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// Gemalte 2D-Bilder (rpg/paint) gehen den berechneten Figuren vor. Was noch
// nicht gemalt ist, zeigt weiter das berechnete Bild.

// paintDirs: Ordner der gemalten Bilder je Vorsilbe der Bildkennung.
var paintDirs = map[string]string{
	"i": "ding/", "u": "einzig/", "m": "stoff/", "rw": "rune/", "z": "zauber/", "f": "wappen/", "t": "szene/",
	"kd": "kueche/kd_", "kf": "kueche/kf_", "p": "leute/p_", "c": "leute/c_",
	"g": "szene/g_", "x": "szene/x_", "o": "szene/o_", "e": "szene/e_",
}

// painting: Name des gemalten Bilds, leer = noch keins.
func (s StillSpec) painting() string {
	name := ""
	switch kind, id, ok := strings.Cut(s.ID, "/"); {
	case s.Look != nil:
		name = "held/" + s.Look.Race + "_" + s.Look.Class
	case !ok:
		name = "gegner/" + s.ID
	case kind == "i" && s.Mark.Uniq != "" && paint.Has("einzig/"+s.Mark.Uniq):
		name = "einzig/" + s.Mark.Uniq
	case paintDirs[kind] != "":
		name = paintDirs[kind] + id
	}
	if !paint.Has(name) {
		return ""
	}
	return name
}

// facePart: so viel von oben zeigt ein Heldenbild als Gesicht.
const facePart = 0.40

// painted malt das 2D-Bild: es füllt die Fläche, atmet kaum merklich und
// trägt den Schein seiner Seltenheit.
func (s *Still) painted(f *frame, name string, now time.Time) {
	w, h := max(int(f.W), 1), max(int(f.H), 1)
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
	case s.Ghost:
		c = col{0.60, 0.85, 1.05}
	}
	f.base(p.img, f.W/2+dx, f.H/2, f.W*g, f.H*g, 0, c, 1)
	if s.Shadow {
		return
	}
	if r, gr, b, ok := figure.RarColor(s.Mark); ok {
		m, q := min(f.W, f.H), float32(1)
		if f.motion > 1 {
			q = float32(0.8 + 0.2*math.Sin(f.t*2.2))
		}
		f.glow(f.st.halo, f.W/2, f.H/2, m*1.2, m*1.2, 0, col{r, gr, b}, 0.16*q, true)
	}
	if f.motion > 1 { // Staub und Funken in der Luft
		for i := range 8 {
			q := math.Mod(f.t*0.06+hash(i, 1, 141), 1)
			x := (hash(i, 2, 141) + 0.05*math.Sin(f.t*0.5+float64(i))) * f.W
			r := min(f.W, f.H) * (0.005 + 0.006*hash(i, 3, 141))
			f.glow(f.st.disc, x, f.H*(1-q), r, r, 0, col{1, 0.86, 0.62}, float32(0.35*math.Sin(q*math.Pi)), true)
		}
	}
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
