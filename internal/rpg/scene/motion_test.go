package scene

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// TestStrike: jede Bewegung beginnt und endet in Ruhe, holt erst aus und ist
// beim Treffer am weitesten vorn.
func TestStrike(t *testing.T) {
	for _, k := range []string{"melee", "push", "leap", "bolt", "shot"} {
		if strike(k, 0, 0.45, 1, 0) != rest || strike(k, 1, 0.45, 1, 0) != rest {
			t.Errorf("%s: nicht in Ruhe", k)
		}
		if g := strike(k, 0.2, 0.45, 1, 0); g.dx >= 0 || g.rot >= 0 {
			t.Errorf("%s: holt nicht aus: %+v", k, g)
		}
		top := strike(k, 0.45, 0.45, 1, 0).dx
		last := rest
		for q := 0.0; q <= 1; q += 0.01 {
			g := strike(k, q, 0.45, 1, 0)
			if g.dx > top+1e-9 {
				t.Errorf("%s: weiter vorn als beim Treffer bei %.2f", k, q)
			}
			if math.Abs(g.dx-last.dx) > 0.12 || math.Abs(g.rot-last.rot) > 0.10 {
				t.Errorf("%s: Sprung bei %.2f", k, q)
			}
			last = g
		}
	}
	if fall(0) != 0 || math.Abs(fall(fallTime+time.Second)-math.Pi/2) > 0.2 {
		t.Error("liegt nicht")
	}
	if reel(reelTime, 1, 0) != rest || reel(reelTime/4, 1, 0).dx < 0.1 {
		t.Error("Zurückzucken")
	}
}

// TestKillShown: ein getöteter Gegner bleibt bis zum Treffer stehen, fällt um
// und verschwindet; der Held steht danach wieder auf seinem Platz.
func TestKillShown(t *testing.T) {
	gfx.Enable()
	gfx.SetMotion(2)
	t.Cleanup(gfx.Disable)
	paint.Put("frei/gegner/skelett", plain(200, 300, color.NRGBA{250, 0, 250, 255}))
	t.Cleanup(func() { paint.Put("frei/gegner/skelett", nil) })
	s := NewStage()
	s.lib.inner = true
	w := Window{CW: 8, CH: 4, Cols: 7, Rows: 3}
	s.Set(arenaModel(), t0)
	frameOf(s, w, 18, time.Second, 2)
	m := arenaModel()
	m.Seq = 1
	m.Actors[1].Dead = true
	m.Acts = []Act{{By: "u0", From: [2]float64{1.5, 1.93}, To: [2]float64{4.5, 1.93}, Kind: "melee", Style: "stahl"}}
	m.Hits = []Hit{{Who: "u1", X: 4.5, Y: 1.93, Text: "−9", Kind: "hit"}}
	s.Set(m, t0.Add(time.Second))
	size := func(d time.Duration) (int, int) {
		img := frameOf(s, w, 18, time.Second+d, 2)
		r := image.Rectangle{}
		for y := range img.Bounds().Dy() {
			for x := range img.Bounds().Dx() {
				if c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); int(c.R) > 60+2*int(c.G) && int(c.B) > 60+2*int(c.G) {
					r = r.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		return r.Dx(), r.Dy()
	}
	hit, _ := timing("melee", 3)
	if w, h := size(hit / 2); h <= w {
		t.Fatalf("vor dem Treffer schon gefallen: %d × %d", w, h)
	}
	if w, h := size(hit + fallTime + 100*time.Millisecond); w <= h {
		t.Fatalf("liegt nicht: %d × %d", w, h)
	}
	if w, h := size(hit + 1500*time.Millisecond); w+h > 0 {
		t.Fatalf("noch zu sehen: %d × %d", w, h)
	}
}
