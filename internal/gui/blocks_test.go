package gui

import (
	"image/color"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
)

// Zeile mit Grund: Fußleiste (ganze Breite) und darin zwei Tasten.
func TestFindBlocksChipsOnBar(t *testing.T) {
	cells, w, h := grid(
		"Strg+Space Befehle  e bearbeiten      ",
		"Auswahl  hier                         ",
		"Auswahl  hier                         ",
		"Server                                ",
	)
	bar, key, sel := color.RGBA{30, 30, 40, 255}, color.RGBA{60, 60, 90, 255}, color.RGBA{80, 80, 120, 255}
	bg := map[*uv.Cell]color.RGBA{}
	for x := 0; x < w; x++ {
		bg[&cells[x]] = bar
	}
	for _, x := range []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 20} {
		bg[&cells[x]] = key
	}
	for y := 1; y <= 2; y++ {
		for x := 0; x < 13; x++ {
			bg[&cells[y*w+x]] = sel
		}
	}
	for x := 0; x < 6; x++ {
		bg[&cells[3*w+x]] = key // Server-Ausgabe: bleibt eckig
	}
	colors := func(c *uv.Cell) (color.RGBA, color.RGBA, bool) {
		b, ok := bg[c]
		return color.RGBA{200, 200, 200, 255}, b, ok
	}
	flag := make([]uint8, w*h)
	raw := func(_, y int) bool { return y == 3 }
	blocks := findBlocks(cells, w, h, raw, colors, flag, func(int, int) bool { return false })
	if len(blocks) != 3 {
		t.Fatalf("blocks = %+v", blocks)
	}
	if b := blocks[0]; b.x0 != 0 || b.x1 != 9 || b.bg != key || !b.outerRSet || b.outerR != bar || !b.roundL || !b.roundR {
		t.Fatalf("Taste Strg+Space: %+v", b)
	}
	if b := blocks[1]; b.x0 != 20 || b.x1 != 20 {
		t.Fatalf("Taste e: %+v", b)
	}
	if b := blocks[2]; b.y0 != 1 || b.y1 != 2 || b.x1 != 12 {
		t.Fatalf("Auswahl über zwei Zeilen: %+v", b)
	}
	if flag[0+15]&skipBg != 0 {
		t.Fatal("Leiste selbst darf nicht rund werden")
	}
	if flag[3*w]&skipBg != 0 {
		t.Fatal("Server-Ausgabe angefasst")
	}
}

func TestFindBlocksSkipsGradient(t *testing.T) {
	cells, w, h := grid("sshTermy                    ")
	bg := map[*uv.Cell]color.RGBA{}
	for x := 0; x < 20; x++ {
		bg[&cells[x]] = color.RGBA{uint8(10 * x), 40, 90, 255}
	}
	colors := func(c *uv.Cell) (color.RGBA, color.RGBA, bool) { b, ok := bg[c]; return color.RGBA{}, b, ok }
	if b := findBlocks(cells, w, h, nil, colors, make([]uint8, w*h), func(int, int) bool { return false }); len(b) != 0 {
		t.Fatalf("Verlauf als Flächen erkannt: %d", len(b))
	}
}

func BenchmarkFindBlocks(b *testing.B) {
	lines := make([]string, 40)
	for i := range lines {
		lines[i] = "  Strg+Space Befehle  e bearbeiten  d löschen  v verschieben  / suchen                              "
	}
	cells, w, h := grid(lines...)
	colors := func(c *uv.Cell) (color.RGBA, color.RGBA, bool) {
		if c.Content == " " {
			return color.RGBA{}, color.RGBA{}, false
		}
		return color.RGBA{}, color.RGBA{50, 50, 70, 255}, true
	}
	flag := make([]uint8, w*h)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		clear(flag)
		findBlocks(cells, w, h, nil, colors, flag, func(int, int) bool { return false })
	}
}

// Taste direkt neben ihrer Beschriftung: die Berührungsseiten bleiben eckig.
func TestFindBlocksTouchingStaySquare(t *testing.T) {
	cells, w, h := grid(" 1Hilfe                       ")
	keyC, labC := color.RGBA{90, 120, 200, 255}, color.RGBA{50, 50, 70, 255}
	bg := map[*uv.Cell]color.RGBA{&cells[1]: keyC}
	for x := 2; x <= 6; x++ {
		bg[&cells[x]] = labC
	}
	colors := func(c *uv.Cell) (color.RGBA, color.RGBA, bool) { b, ok := bg[c]; return color.RGBA{}, b, ok }
	b := findBlocks(cells, w, h, nil, colors, make([]uint8, w*h), func(int, int) bool { return false })
	if len(b) != 2 || !b[0].roundL || b[0].roundR || b[1].roundL || !b[1].roundR {
		t.Fatalf("blocks = %+v", b)
	}
}
