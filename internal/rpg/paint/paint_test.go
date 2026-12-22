package paint

import (
	"image"
	"image/color"
	"testing"
)

// TestPictures: jedes eingebaute Bild lässt sich öffnen.
func TestPictures(t *testing.T) {
	for n := range names {
		if load(n) == nil {
			t.Errorf("%s lässt sich nicht öffnen", n)
		}
	}
}

func TestCoverFit(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 100, 200))
	for y := range 200 {
		for x := range 100 {
			c := color.NRGBA{255, 0, 0, 255}
			if y >= 100 {
				c = color.NRGBA{0, 0, 255, 255}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	Put("t/x", img)
	t.Cleanup(func() { Put("t/x", nil) })
	if !Has("t/x") || Has("t/y") {
		t.Fatal("Has stimmt nicht")
	}
	c := Cover("t/x", 50, 50, 0)
	if c.Bounds().Dx() != 50 || c.Bounds().Dy() != 50 || c.NRGBAAt(25, 40).R < 200 {
		t.Errorf("Cover oben: %v %v", c.Bounds(), c.NRGBAAt(25, 40))
	}
	if c := Cover("t/x", 50, 50, 1); c.NRGBAAt(25, 10).B < 200 {
		t.Error("Cover unten zeigt nicht den unteren Teil")
	}
	if f := Fit("t/x", 60, 60); f.Bounds().Dx() != 30 || f.Bounds().Dy() != 60 {
		t.Errorf("Fit: %v", f.Bounds())
	}
	if Cover("t/y", 5, 5, 0) != nil {
		t.Error("fehlendes Bild")
	}
}
