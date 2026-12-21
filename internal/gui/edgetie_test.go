package gui

import (
	"image/color"
	"testing"
)

// Gleichstand zweier fremder Gründe an einer Kante: immer derselbe
// (zuerst gesehene), nicht je nach Map-Reihenfolge.
func TestEdgeOutsideTieDeterministic(t *testing.T) {
	cells, w, h := grid(
		"      ",
		"╭────╮",
		"│ ab │",
		"╰────╯",
	)
	red, blue := color.RGBA{200, 0, 0, 255}, color.RGBA{0, 0, 200, 255}
	for x := 0; x < 6; x++ {
		cells[x].Style.Bg = red
		if x >= 3 {
			cells[x].Style.Bg = blue
		}
	}
	sh := findShapes(cells, w, h, nil, plainColors)
	if len(sh.frames) != 1 {
		t.Fatalf("Rahmen: %d", len(sh.frames))
	}
	for i := 0; i < 50; i++ {
		if got := edgeOutside(sh, sh.frames[0], 0, cells, w, h, defaultFg, defaultBg); got != red {
			t.Fatalf("Durchlauf %d: %v, erwartet die zuerst gesehene Farbe", i, got)
		}
	}
}
