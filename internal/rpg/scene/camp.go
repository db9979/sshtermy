package scene

import (
	"image"
	"math"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// Das eigene Lager als Bild: Zelt, Feuer, Truhe … stehen erst da, wenn sie
// gebaut sind. Was gerade ausgewählt ist und noch fehlt, erscheint als
// blasse Vorschau an seinem Platz.
//
// Kennung: hof/<Jahreszeit>/<Gebautes, mit + verbunden>/<Auswahl>

type campThing struct {
	id, pic string
	x, y, h float64 // Mitte, Fuß und Höhe als Anteil des Bilds
}

// campThings: von hinten nach vorn.
var campThings = []campThing{
	{game.TrekCamp, "land/zelt_0", 0.50, 0.70, 0.46},
	{game.TrekGarden, "land/beet_0", 0.17, 0.83, 0.23},
	{game.TrekPony, "leute/v_pony", 0.82, 0.70, 0.36},
	{game.TrekMule, "leute/v_maultier", 0.82, 0.70, 0.38},
	{game.TrekHorse, "leute/v_pferd", 0.82, 0.71, 0.44},
	{game.TrekChest, "land/truhe_0", 0.73, 0.80, 0.17},
	{game.TrekAnvil, "land/amboss_0", 0.88, 0.91, 0.23},
	{game.TrekKettle, "land/kessel_0", 0.62, 0.97, 0.21},
	{game.TrekHearth, "land/feuerstelle_0", 0.42, 0.95, 0.21},
}

func campGround(season string) (back string, trees [2]string) {
	switch season {
	case "1":
		return "grund/schnee", [2]string{"land/schneetanne_0", "land/schneetanne_1"}
	case "2":
		return "grund/heide", [2]string{"land/laubbaum_0", "land/laubbaum_1"}
	case "3":
		return "grund/heide", [2]string{"land/laubbaum_1", "land/tanne_0"}
	}
	return "grund/heide", [2]string{"land/herbstbaum_0", "land/herbstbaum_1"}
}

func (s StillSpec) isCamp() bool { return strings.HasPrefix(s.ID, "hof/") && paint.Has("grund/heide") }

func (s *Still) camp(f *frame, now time.Time) {
	part := strings.Split(s.ID, "/")
	for len(part) < 4 {
		part = append(part, "")
	}
	have := map[string]bool{}
	for _, id := range strings.Split(part[2], "+") {
		have[id] = true
	}
	back, trees := campGround(part[1])
	w, h := max(int(f.W), 1), max(int(f.H), 1)
	get := func(key string, w, h int, fit bool) *pic {
		p := s.lib.get(stillKey{"hof:" + key, w, h}, 0, now, func() (*image.NRGBA, float64, float64) {
			if fit {
				return paint.Fit(key, w, h), 0, 0
			}
			return paint.Cover(key, w, h, 0.9), 0, 0
		})
		if p == nil || p.img == nil {
			f.Next = 60 * time.Millisecond
			return nil
		}
		return p
	}
	light := col{0.86, 0.86, 0.90}
	if p := get(back, w, h, false); p != nil {
		f.base(p.img, f.W/2, f.H/2, f.W, f.H, 0, light, 1)
	}
	put := func(name string, x, y, high float64, c col, a float32) {
		m := min(f.H, f.W*0.62) // in schmalen Bildern rückt nichts übereinander
		hh := max(int(high*m), 1)
		p := get("frei/"+name, hh*2, hh, true)
		if p == nil {
			return
		}
		b := p.img.Bounds()
		pw, ph := float64(b.Dx()), float64(b.Dy())
		px, py := x*f.W, y*f.H
		if a == 1 {
			f.base(f.st.soft, px, py-ph*0.06, pw*1.25, ph*0.30, 0, col{0.02, 0.02, 0.03}, 0.75)
		}
		f.base(p.img, px, py-ph/2, pw, ph, 0, c, a)
	}
	for i, t := range trees {
		if paint.Has("frei/" + t) {
			put(t, []float64{0.10, 0.93}[i], []float64{0.66, 0.62}[i], 0.52, col{0.66, 0.66, 0.70}, 1)
		}
	}
	pulse := float32(1)
	if f.motion > 1 {
		pulse = float32(0.88 + 0.08*math.Sin(f.t*7.1) + 0.04*math.Sin(f.t*12.7))
		f.Next = 50 * time.Millisecond
	}
	for _, t := range campThings {
		pick := part[3] == t.id
		if !have[t.id] && !pick || !paint.Has("frei/"+t.pic) {
			continue
		}
		x, y, r := t.x*f.W, (t.y-t.h*0.45)*f.H, t.h*f.H
		if !have[t.id] {
			f.glow(f.st.halo, x, y, r*1.7, r*1.5, 0, col{0.45, 0.65, 1}, 0.30, true)
			put(t.pic, t.x, t.y, t.h, col{0.95, 1.05, 1.25}, 0.70)
			continue
		}
		if pick {
			f.base(f.st.soft, x, y, r*1.8, r*1.6, 0, col{1, 0.80, 0.40}, 0.35)
		}
		put(t.pic, t.x, t.y, t.h, light, 1)
		if t.id == game.TrekHearth || t.id == game.TrekKettle {
			f.glow(f.st.halo, x, y+r*0.1, r*2.6, r*2.2, 0, col{1, 0.55, 0.20}, 0.42*pulse, true)
		}
	}
	if f.motion > 1 {
		if part[1] == "1" {
			f.air(moodFor("grund/schnee"))
		} else {
			f.air(moodFor(back))
		}
	}
}
