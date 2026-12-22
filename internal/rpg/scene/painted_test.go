package scene

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/paint"
)

func plain(w, h int, c color.NRGBA) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(m.Pix); i += 4 {
		m.Pix[i], m.Pix[i+1], m.Pix[i+2], m.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return m
}

// TestPaintedStill: ein gemaltes Bild geht dem berechneten vor, füllt die
// Fläche und bleibt als Schatten unkenntlich.
func TestPaintedStill(t *testing.T) {
	red := color.NRGBA{220, 30, 20, 255}
	for _, n := range []string{"gegner/wolf", "held/zwerg_krieger", "einzig/morgenrot", "szene/winter"} {
		paint.Put(n, plain(200, 260, red))
		t.Cleanup(func() { paint.Put(n, nil) })
	}
	for _, s := range []StillSpec{
		{ID: "wolf"}, {ID: "t/winter"}, {Look: &content.Look{Race: "zwerg", Class: "krieger"}},
		{Look: &content.Look{Race: "zwerg", Class: "krieger"}, Face: true},
		{ID: "i/langschwert", Mark: content.Mark{Uniq: "morgenrot", Rar: 6}},
	} {
		if !HasStill(s) {
			t.Fatalf("%+v: kein Bild", s)
		}
		img := StillImage(s, 40, 30)
		for _, p := range [][2]int{{1, 1}, {38, 1}, {20, 15}, {1, 28}, {38, 28}} {
			if c := img.NRGBAAt(p[0], p[1]); c.R < 150 || c.B > 160 {
				t.Errorf("%s: Punkt %v ist %v", s.Key(), p, c)
			}
		}
	}
	if c := StillImage(StillSpec{ID: "wolf", Shadow: true}, 40, 30).NRGBAAt(20, 15); c.R > 40 {
		t.Errorf("Schatten zu hell: %v", c)
	}
}

// TestPaintedFigure: gemalte Figuren behalten auf der Karte ihre Größe.
func TestPaintedFigure(t *testing.T) {
	for _, n := range []string{"ratte", "frostriese"} {
		paint.Put("frei/gegner/"+n, plain(300, 400, color.NRGBA{200, 200, 200, 255}))
		t.Cleanup(func() { paint.Put("frei/gegner/"+n, nil) })
	}
	h := func(id string) int {
		s := &Stage{lib: newLib()}
		s.lib.inner = true
		a := &Actor{Fig: id}
		if cutout(a) == "" {
			t.Fatalf("%s: keine gemalte Figur", id)
		}
		return s.figure(a, 100, 0, 0, time.Unix(0, 0)).img.Bounds().Dy()
	}
	if r, f := h("ratte"), h("frostriese"); f < 2*r {
		t.Errorf("Riese %d, Ratte %d", f, r)
	}
}
