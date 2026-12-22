package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/termemu"
)

// TestSceneLayout: mit Szene bleibt jede Zeile genau so breit wie das
// Fenster, und die Felder sind groß und quadratisch.
func TestSceneLayout(t *testing.T) {
	g := testGame()
	for _, plane := range []string{"welt", "kampf"} {
		if plane == "kampf" && !g.Fight() {
			t.Fatal("kein Kampf")
		}
		for _, c := range [][2]int{{80, 24}, {120, 35}, {200, 60}} {
			var got Grid
			var iw, ih int
			o := Options{Scene: func(gr Grid, w, h int) []string {
				got, iw, ih = gr, w, h
				return gfx.ScenePlate(0, w, h, termemu.KittyDiacritics())
			}}
			img := Render(g, c[0], c[1], pal, o)
			if got.Plane != plane || got.CW != 2*got.CH || got.CH < 1 || iw < 20 || ih < 8 {
				t.Errorf("%s %v: Ausschnitt %+v (%d×%d)", plane, c, got, iw, ih)
			}
			lines := strings.Split(img, "\n")
			if len(lines) != c[1] {
				t.Errorf("%s %v: %d Zeilen", plane, c, len(lines))
			}
			for i, l := range lines {
				if w := ansi.StringWidth(l); w > c[0] {
					t.Errorf("%s %v: Zeile %d ist %d breit", plane, c, i, w)
				}
			}
		}
	}
}
