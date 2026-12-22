package scene

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/figure"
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

// TestPaintedLand: gemalte Dinge behalten Größe und Fuß der berechneten, jede
// Spielart findet ein Bild, Häuser füllen ihren Grundriss.
func TestPaintedLand(t *testing.T) {
	c := color.NRGBA{120, 160, 90, 255}
	for _, n := range []string{"probe_0", "probe_1", "tanne_0", "truhe_0", "bau_taverne"} {
		paint.Put("frei/land/"+n, plain(300, 400, c))
		t.Cleanup(func() { paint.Put("frei/land/"+n, nil) })
	}
	if landPic("probe", 5) != "frei/land/probe_1" || landPic("probe", 2) != "frei/land/probe_0" || landPic("fehlt", 1) != "" || landPic("bau_taverne", 0) != "frei/land/bau_taverne" {
		t.Fatal("falsche Spielart")
	}
	for _, id := range []string{"tanne", "truhe"} {
		img, x, y := paintedThing(landPic(id, 0), id, 0, 64)
		p, _ := figure.Thing(id, 0, 64)
		b := solid2D(p.Img)
		h, w := img.Bounds().Dy(), img.Bounds().Dx()
		if a, q := h*w, b.Dx()*b.Dy(); a > q*5/4 || a < q/2 || x != float64(w)/2 || y < float64(h)/2 {
			t.Errorf("%s: %d × %d statt %v, Fuß %v/%v", id, w, h, b, x, y)
		}
	}
	for _, w := range []int{4, 7} {
		for _, d := range []float64{0, -0.5, 1} {
			q, ok := homePic("taverne", 0)
			img, x, y := paintedHouse(q, House{Kind: "taverne", W: w, Door: d, Front: true}, 40)
			l, r := -x/40, float64(img.Bounds().Dx())/40-x/40
			if side := float64(w)/2 + 0.2; !ok || l < -side || r > side || y <= 0 || math.Abs(l+(r-l)*q.door-d) > 0.1 {
				t.Errorf("Breite %d, Tür %v: von %.2f bis %.2f, Fuß %v", w, d, l, r, y)
			}
		}
	}
}
