//go:build windows || darwin || linux

package gui

import (
	"image/color"
	"testing"

	"github.com/db9979/sshtermy/internal/gfx"
)

// TestTome: Das Buchkleid gilt nur im Spiel und nicht für Meldungen darüber;
// Pergament und Leder bleiben nah am Grund, damit Text lesbar bleibt.
func TestTome(t *testing.T) {
	lay := &gfx.Layout{Tome: true, Over: []gfx.Rect{{X: 10, Y: 2, W: 5, H: 3}}}
	if !tome(lay, 0, 0) || tome(lay, 11, 3) || tome(&gfx.Layout{}, 0, 0) {
		t.Fatal("falsches Kleid")
	}
	for _, c := range []color.RGBA{{0x1a, 0x1b, 0x26, 255}, {0, 0, 0, 255}, {0xfa, 0xfa, 0xfa, 255}, {0xee, 0xe8, 0xd5, 255}} {
		if g := tomeGround(c); bright(g) != bright(c) || g.R < g.B {
			t.Errorf("Grund %v wird %v", c, g)
		}
	}
	// Kachel: linker und rechter Rand passen aneinander
	img := leatherTile()
	for y := range leatherSize {
		a, b := img.RGBAAt(0, y), img.RGBAAt(leatherSize-1, y)
		if d := int(a.A) - int(b.A); d > 40 || d < -40 {
			t.Fatalf("Naht in Zeile %d: %v %v", y, a, b)
		}
	}
}
