package scene

import (
	"image"
	"image/color"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// TestFloorTex: die Kachel wiederholt sich nahtlos, färbt den Boden nicht um
// und fehlt still, wenn es sie nicht gibt.
func TestFloorTex(t *testing.T) {
	if floorTex("fehlt", 24) != nil || floorTex("", 24) != nil {
		t.Fatal("Kachel ohne Bild")
	}
	img := image.NewNRGBA(image.Rect(0, 0, 200, 200))
	for y := range 200 {
		for x := range 200 {
			img.SetNRGBA(x, y, color.NRGBA{uint8(60 + x/2), uint8(120 + y/3), 40, 255})
		}
	}
	paint.Put("boden/probe", img)
	f := floorTex("probe", 24)
	if f == nil {
		t.Fatal("keine Kachel")
	}
	if a, b := f.pick(1.3, 2.7), f.pick(1.3-3*floorN, 2.7+floorN); a != b {
		t.Errorf("Wiederholung: %v und %v", a, b)
	}
	var sum col
	for _, c := range f.px {
		sum = sum.add(c)
	}
	if l := lum(sum.mul(1 / float32(len(f.px)))); l < 0.97 || l > 1.03 {
		t.Errorf("Kachel ändert die Helligkeit: %.2f", l)
	}
}
