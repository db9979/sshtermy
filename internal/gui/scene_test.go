package gui

import (
	"image/color"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/termemu"
)

// TestFindScenes: Platzhalter werden zu Rechtecken; ein Popup schneidet
// hinein, abgedunkelte Zellen tragen ihr Maß.
func TestFindScenes(t *testing.T) {
	const cw, ch = 10, 5
	cells := make([]uv.Cell, cw*ch)
	for y := range 4 {
		for x := range 8 {
			cells[(y+1)*cw+x+1] = uv.Cell{Content: gfx.SceneCell(3, y, x, termemu.KittyDiacritics()), Width: 1}
		}
	}
	r := findScenes(cells, cw, ch)
	if len(r) != 1 || r[0].x != 1 || r[0].y != 1 || r[0].w != 8 || r[0].h != 4 || r[0].slot != 3 || r[0].col != 0 || r[0].row != 0 {
		t.Fatalf("eine Fläche erwartet: %+v", r)
	}
	for y := 2; y < 4; y++ { // Popup mitten drauf
		for x := 4; x < 6; x++ {
			cells[y*cw+x] = uv.Cell{Content: "x", Width: 1}
		}
	}
	area := 0
	for _, q := range findScenes(cells, cw, ch) {
		area += q.w * q.h
		if q.x-1 != q.col || q.y-1 != q.row {
			t.Errorf("verschoben: %+v", q)
		}
	}
	if area != 8*4-4 {
		t.Errorf("Fläche %d, erwartet 28", area)
	}
	dim := color.RGBA{100, 100, 100, 255}
	cells[cw+1].Style.Fg = dim
	if r := findScenes(cells, cw, ch); r[0].fg != dim || r[0].w != 1 {
		t.Errorf("Abdunkeln fehlt: %+v", r[0])
	}
}
