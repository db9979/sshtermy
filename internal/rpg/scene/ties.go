package scene

import (
	"image"
	"math"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// Wappen der Fraktionen und ihr Netz im Ruf-Fenster. Beide sind
// freigestellt: dahinter bleibt der Grund des Fensters stehen.

const crestDir = "frei/wappen/"

// crested: Wappen, das es freigestellt gibt.
func (s StillSpec) crested() bool {
	id, ok := strings.CutPrefix(s.ID, "f/")
	return ok && paint.Has(crestDir+id)
}

// shield: Wappen id, höchstens m × m Bildpunkte (nil: wird noch gemalt).
func (s *Still) shield(id string, m float64, now time.Time) *pic {
	n := max(int(m), 1)
	return s.lib.get(stillKey{"schild:" + id, n, n}, 0, now, func() (*image.NRGBA, float64, float64) {
		return paint.Fit(crestDir+id, n, n), 0, 0
	})
}

// crest: Wappen um (x, y), k hellt auf oder dunkelt ab.
func (f *frame) crest(p *pic, x, y float64, k float32) {
	b := p.img.Bounds()
	f.base(f.st.soft, x, y+float64(b.Dy())*0.06, float64(b.Dx())*1.25, float64(b.Dy())*1.2, 0, col{}, 0.55)
	f.base(p.img, x, y, float64(b.Dx()), float64(b.Dy()), 0, col{k, k, k}, 1)
}

func (s *Still) crest(f *frame, now time.Time) *gfx.Frame {
	f.Clear = true
	p := s.shield(strings.TrimPrefix(s.ID, "f/"), min(f.W, f.H)*0.96, now)
	if p == nil || p.img == nil {
		f.Next = 60 * time.Millisecond
		return f.Frame
	}
	k := float32(1)
	if s.Pale {
		k = 0.62
	}
	f.crest(p, f.W/2, f.H/2, k)
	return f.Frame
}

var tieAlly, tieFoe = hx("#7fd48a"), hx("#e8566a")

// ties malt das Netz: grüne Bänder verbünden, rote gestrichelte verfeinden.
// Was die gewählte Fraktion berührt, leuchtet. ID: netz/<Fraktion>.
func (s *Still) ties(f *frame, rows int, now time.Time) *gfx.Frame {
	f.Clear = true
	facs := content.Get().Quests.Factions
	sel := strings.TrimPrefix(s.ID, "netz/")
	m := min(f.W, f.H)
	at, near := map[string][2]float64{}, map[string]bool{sel: true}
	for i, fc := range facs {
		x, y := game.FactionRing(i, len(facs))
		at[fc.ID] = [2]float64{x * f.W, y * f.H}
	}
	type tie struct {
		a, b string
		foe  bool
	}
	var list []tie
	seen := map[tie]bool{}
	for _, fc := range facs {
		for k, ids := range [][]string{fc.Allies, fc.Foes} {
			for _, id := range ids {
				if t := (tie{fc.ID, id, k == 1}); !seen[t] && !seen[tie{id, fc.ID, k == 1}] {
					seen[t], list = true, append(list, t)
				}
			}
		}
	}
	for _, lit := range []bool{false, true} { // Leuchtendes zuletzt, obenauf
		for _, t := range list {
			if (t.a == sel || t.b == sel) != lit {
				continue
			}
			near[t.a], near[t.b] = near[t.a] || lit, near[t.b] || lit
			f.tie(at[t.a], at[t.b], m, t.foe, lit)
		}
	}
	for _, fc := range facs {
		q := at[fc.ID]
		size, k := m*game.CrestShare(rows, fc.ID == sel), float32(0.50)
		if near[fc.ID] {
			k = 0.95
		}
		if fc.ID == sel {
			k = 1.08
			f.base(f.st.halo, q[0], q[1], size*1.45, size*1.45, 0, hx("#f0c060"), 0.55)
		}
		if p := s.shield(fc.ID, size, now); p != nil && p.img != nil {
			f.crest(p, q[0], q[1], k)
			continue
		}
		if paint.Has(crestDir + fc.ID) {
			f.Next = 60 * time.Millisecond
		}
		f.base(f.st.disc, q[0], q[1], size*0.5, size*0.5, 0, hx("#8a7f6c").mul(k), 1)
	}
	if f.motion > 1 && f.Next == 0 {
		f.Next = 50 * time.Millisecond
	}
	return f.Frame
}

// tie: ein Band von a nach b, zur Mitte hin gebogen.
func (f *frame) tie(a, b [2]float64, m float64, foe, lit bool) {
	cx, cy := (a[0]+b[0])/2, (a[1]+b[1])/2
	cx, cy = cx+(f.W/2-cx)*0.35, cy+(f.H*0.475-cy)*0.35
	pt := func(t float64) (float64, float64) {
		u := 1 - t
		return u*u*a[0] + 2*u*t*cx + t*t*b[0], u*u*a[1] + 2*u*t*cy + t*t*b[1]
	}
	c, w, al := tieAlly, m*0.006, float32(0.30)
	if foe {
		c = tieFoe
	}
	if lit {
		w, al = m*0.011, 0.95
	}
	const n = 48
	for i := range n {
		if foe && i%4 > 1 {
			continue
		}
		x0, y0 := pt(float64(i) / n)
		x1, y1 := pt(float64(i+1) / n)
		l, r := math.Hypot(x1-x0, y1-y0), math.Atan2(y1-y0, x1-x0)
		if lit {
			f.base(f.st.soft, (x0+x1)/2, (y0+y1)/2, l*2.4, w*6, r, c, 0.22)
		}
		f.base(f.st.white, (x0+x1)/2, (y0+y1)/2, l+0.8, max(w, 1.5), r, c, al)
	}
	if lit && f.motion > 1 { // Lichtpunkte wandern das Band entlang
		for i := range 3 {
			x, y := pt(math.Mod(f.t*0.12+float64(i)/3, 1))
			f.base(f.st.soft, x, y, m*0.034, m*0.034, 0, c.mix(col{1, 1, 1}, 0.6), 0.9)
		}
	}
}
