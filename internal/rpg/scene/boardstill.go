package scene

import (
	"image"
	"math"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// boardStill: eine Figur als großes Zeichen in einem Fenster.
type boardStill struct {
	StillSpec
	lib *lib
}

// HasBoardStill: gibt es zu diesem Bild ein Zeichen? Gegenstände und Zauber
// behalten ihr Pixelbild.
func HasBoardStill(s StillSpec) bool {
	return s.Chart == nil && (s.Look != nil && s.ID == "" || s.ID != "" && paint.Has("frei/"+s.painted2D()))
}

// NewBoardStill: die Figur als Zeichen.
func NewBoardStill(s StillSpec) gfx.Scene { return &boardStill{StillSpec: s, lib: stillLib} }

func (s *boardStill) image(w, h int) *image.NRGBA {
	a := Actor{Fig: s.ID, Look: s.Look}
	m := actorMosaic(&a)
	c1, c2 := m.c1, m.c2
	switch {
	case s.Shadow:
		c1, c2 = inkBrown, inkBrown
	case s.Pale:
		c1, c2 = inkDim, inkDim
	case s.Ghost:
		c1, c2 = inkIce, inkTeal
	}
	return m.draw(w, h, c1, c2, false)
}

func (s *boardStill) Compose(v gfx.View, now time.Time) *gfx.Frame {
	f := &gfx.Frame{Clear: true, Ambient: [3]float32{1, 1, 1}}
	k := min(v.W/mosW, v.H/(mosH+1)) // ein Punkt Luft, falls Bilder übereinander stehen
	if q := math.Floor(k); q >= 2 { // ganze Punkte sind am schärfsten
		k = q
	}
	w, h := max(int(k*mosW), 1), max(int(k*mosH), 1)
	p := s.lib.get(stillKey{"zeichen:" + s.Key(), w, h}, 0, now, func() (*image.NRGBA, float64, float64) { return s.image(w, h), 0, 0 })
	if p == nil {
		f.Next = 40 * time.Millisecond
		return f
	}
	x, y := math.Floor((v.W-float64(w))/2), math.Floor((v.H-float64(h))/2)
	f.Base = append(f.Base, gfx.Op{Img: p.img, X: x + float64(w)/2, Y: y + float64(h)/2, W: float64(w), H: float64(h), A: 1, Tint: [3]float32{1, 1, 1}})
	return f
}

// BoardStillImage: dasselbe für das Terminal, ein Punkt je Spalte und zwei je
// Zeile. nil, wenn es dafür zu klein ist.
func BoardStillImage(s StillSpec, w, h int, base [3]uint8) *image.NRGBA {
	k := min(w/mosW, h/mosH)
	if k < 1 {
		return nil
	}
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(out.Pix); i += 4 {
		out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = base[0], base[1], base[2], 255
	}
	b := boardStill{StillSpec: s}
	p := b.image(k*mosW, k*mosH)
	ox, oy := (w-k*mosW)/2, (h-k*mosH)/2
	for y := range k * mosH {
		for x := range k * mosW {
			if c := p.NRGBAAt(x, y); c.A > 127 {
				c.A = 255
				out.SetNRGBA(ox+x, oy+y, c)
			}
		}
	}
	return out
}
