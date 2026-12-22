package scene

import (
	"image"
	"math"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// Banner: großer Auftritt über der Bühne: Bild, Name und ein Satz. Ein Herr
// betritt so den Kampf, wechselt die Phase und fällt. Er kommt je Key einmal
// und verschwindet beim nächsten Zug.
type Banner struct {
	Key        string
	Fig        string // gemalte Figur, leer = nur Schrift
	Title, Sub string
	Wait, Hold time.Duration
	Bright     bool // gutes Ende: goldener Schein statt rotem
}

const (
	bannerIn  = 280 * time.Millisecond
	bannerOut = 320 * time.Millisecond
	// so lange wartet ein Auftritt höchstens auf sein Bild
	bannerPatience = 1500 * time.Millisecond
)

// raise: neuer Stand m; ein neues Banner beginnt, ein altes weicht dem Zug.
func (s *Stage) raise(m *Model, moved bool, now time.Time) {
	b := m.Banner
	switch {
	case b.Key != "" && b.Key != s.shown:
		s.shown, s.banner, s.bannerLate = b.Key, b, 0
		s.bannerAt, s.bannerEnd = now.Add(b.Wait), now.Add(b.Wait+b.Hold)
	case moved && now.Before(s.bannerEnd):
		s.bannerEnd = now
	}
}

// herald malt das Banner; true, solange es zu sehen ist.
func (s *Stage) herald(f *frame, now time.Time) bool {
	b := &s.banner
	if b.Key == "" || f.motion == 0 || now.After(s.bannerEnd.Add(bannerOut)) {
		return false
	}
	if now.Before(s.bannerAt) {
		return true
	}
	in := min(now.Sub(s.bannerAt).Seconds()/bannerIn.Seconds(), 1)
	out := min(max(now.Sub(s.bannerEnd).Seconds()/bannerOut.Seconds(), 0), 1)
	q := in * (2 - in) * (1 - out)
	a := float32(q)
	W, H := f.W, f.H
	f.Texts = nil // Namen und Zahlen darunter stören nur
	f.glow(f.st.white, W/2, H/2, W+4, H+4, 0, col{0.02, 0.02, 0.03}, 0.62*a, false)
	glow := hx("#c0301c")
	if b.Bright {
		glow = hx("#ffc860")
	}
	band := H * 0.30
	y := H * 0.68
	px := int(H * 0.58)
	name := cutout(&Actor{Fig: b.Fig})
	if b.Fig != "" && name != "" && px > 8 {
		p := s.lib.get(stillKey{"auftritt:" + name, px, px}, 0, now, func() (*image.NRGBA, float64, float64) { return paint.Fit(name, px, px), 0, 0 })
		if (p == nil || p.img == nil) && now.Sub(s.bannerAt) < 200*time.Millisecond && s.bannerLate < bannerPatience {
			// das Bild wird noch geladen: der Auftritt wartet darauf
			d := now.Sub(s.bannerAt) + 30*time.Millisecond
			s.bannerAt, s.bannerEnd, s.bannerLate = s.bannerAt.Add(d), s.bannerEnd.Add(d), s.bannerLate+d
		}
		if p != nil && p.img != nil {
			t := now.Sub(s.bannerAt).Seconds()
			z := 1.10 - 0.10*q + 0.012*t
			w, h := float64(p.img.Bounds().Dx())*z, float64(p.img.Bounds().Dy())*z
			c := col{1, 1, 1}
			if b.Bright { // gefallen
				c = col{0.55, 0.55, 0.62}
			}
			f.glow(f.st.halo, W/2, H*0.36, H*1.3, H*1.1, 0, glow, 0.55*a, true)
			f.glow(p.img, W/2, H*0.62-h/2, w, h, 0, c, a, false)
		}
	} else {
		f.glow(f.st.halo, W/2, y, W*0.8, band*1.8, 0, glow, 0.35*a, true)
	}
	f.glow(f.st.white, W/2, y, W+4, band, 0, col{0.02, 0.015, 0.02}, 0.72*a, false)
	for _, side := range []float64{-1, 1} {
		f.glow(f.st.white, W/2, y+side*band/2, W*q, max(2, H*0.004), 0, hx("#c89a50"), a, false)
	}
	// Schrift: so groß, wie sie in die Breite passt
	size := func(txt string, want float64) float64 {
		n := float64(len([]rune(txt)))
		return math.Max(0.8, math.Min(want, W*0.9/(max(n, 1)*f.cell)))
	}
	slide := (1 - q) * W * 0.04
	gold := cGold
	f.Texts = append(f.Texts, gfx.SceneText{X: W/2 - slide, Y: y - band*0.14, S: b.Title, Size: size(b.Title, 3.2), C: gold, A: a})
	if b.Sub != "" {
		f.Texts = append(f.Texts, gfx.SceneText{X: W/2 + slide, Y: y + band*0.24, S: b.Sub, Size: size(b.Sub, 1.5), C: cCalm, A: a})
	}
	return true
}
