package paint

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

// TestMotifs: zu jedem eingebauten Bild ist bekannt, was es zeigen soll.
func TestMotifs(t *testing.T) {
	for n := range names {
		if strings.HasPrefix(n, "frei/land/bau_") {
			continue // Häuser lassen sich nicht neu malen
		}
		m, ok := MotifOf(n)
		if !ok || m.Text == "" || m.Style == "" || m.W < 256 || m.H < 256 {
			t.Errorf("%s: %+v", n, m)
		}
	}
}

// TestFinish: Figuren verlieren den einfarbigen Grund, ein Loch im Inneren
// bleibt; Böden passen an den Rändern zusammen.
func TestFinish(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 128, 128))
	for y := range 128 {
		for x := range 128 {
			c := color.NRGBA{210, 210, 205, 255}
			if x >= 30 && x < 90 && y >= 20 && y < 110 && !(x > 50 && x < 60 && y > 50 && y < 60) {
				c = color.NRGBA{40, 90, 40, 255}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	out, ok := Finish("frei/held/x", img)
	if !ok || out.Bounds().Dx() != 60 || out.Bounds().Dy() != 90 || out.NRGBAAt(25, 35).A != 255 {
		t.Fatalf("freigestellt: %v", out)
	}
	for y := range 128 {
		for x := range 128 {
			img.SetNRGBA(x, y, color.NRGBA{uint8(x * 2), uint8(y * 2), 90, 255})
		}
	}
	if _, ok := Finish("frei/held/x", img); ok {
		t.Error("bunter Grund gilt als einfarbig")
	}
	tl, _ := Finish("boden/x", img)
	n := tl.Bounds().Dx()
	for i := range n {
		a, b := tl.NRGBAAt(0, i), tl.NRGBAAt(n-1, i)
		if abs(int(a.R)-int(b.R)) > 6 {
			t.Fatalf("Naht bei %d: %v %v", i, a, b)
		}
	}
}

func TestSwap(t *testing.T) {
	const n = "gegner/wolf"
	w, _ := Size(n)
	r := Rev()
	Swap(n, "gibt-es-nicht.jpg")
	t.Cleanup(func() { Swap(n, "") })
	if x, _ := Size(n); !Swapped(n) || Rev() == r || x != w {
		t.Error("fehlende Datei verdeckt das eingebaute Bild")
	}
	if !Has(Fixed(n)) {
		t.Error("Original fehlt")
	}
}
