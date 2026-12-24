package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// TestBoardLook: in der Zeichenansicht steht derselbe Text an derselben
// Stelle, nur die Farben sind andere, und alles passt ins Fenster.
func TestBoardLook(t *testing.T) {
	draw := func(on bool) []shot {
		SetBoard(on)
		return shots(t)
	}
	t.Cleanup(func() { SetBoard(false) })
	painted, board := draw(false), draw(true)
	for i, s := range board {
		a, b := strings.Split(painted[i].out, "\n"), strings.Split(s.out, "\n")
		if len(a) != len(b) {
			t.Errorf("%s: %d statt %d Zeilen", s.name, len(b), len(a))
			continue
		}
		for k := range a {
			if x, y := ansi.StringWidth(a[k]), ansi.StringWidth(b[k]); x != y {
				t.Errorf("%s Zeile %d: %d statt %d Zeichen breit", s.name, k, y, x)
				break
			}
		}
	}
	p := BoardPalette()
	for name, c := range map[string]rgb{"Text": toRGB(p.Text), "Muted": toRGB(p.Muted), "Accent": toRGB(p.Accent), "Gold": toRGB(p.Gold), "Danger": toRGB(p.Danger), "OK": toRGB(p.OK)} {
		if q := contrast(c, toRGB(p.Bg)); q < 4.5 {
			t.Errorf("%s auf dem Grund: Kontrast %.1f", name, q)
		}
	}
}

// TestBoardDump: RPG_DUMP=/ordner schreibt die Zeichenansicht fürs Terminal.
func TestBoardDump(t *testing.T) {
	SetBoard(true)
	t.Cleanup(func() { SetBoard(false) })
	TestDumpShots(t)
}
