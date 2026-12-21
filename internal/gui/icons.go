//go:build windows || darwin || linux

package gui

import (
	"math"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Symbole der Menüs (ui/icons.go) kommen im eigenen Fenster als
// Nerd-Font-Zeichen aus der eingebauten Cascadia Mono NF. In einer Zelle
// wären sie klein und ungleich hoch; steht rechts daneben eine leere Zelle
// (in Menüs immer), zeichnet das Fenster sie größer und mittig über beide.

// iconScale: Schriftgröße der Symbole im Verhältnis zur Textschrift.
const iconScale = 1.3

// isIcon: Zeichen aus den Symbolbereichen der Nerd Font, ohne die
// Powerline-Trenner (U+E0A0 … U+E0D7), die genau eine Zelle füllen müssen.
func isIcon(s string) bool {
	r, n := utf8.DecodeRuneInString(s)
	if n != len(s) || n == 0 {
		return false
	}
	switch {
	case r >= 0xE0A0 && r <= 0xE0D7:
		return false
	case r >= 0xE000 && r <= 0xF8FF, r >= 0xF0000 && r <= 0xFFFFD:
		return true
	}
	return false
}

// iconAt: Steht an x,y ein Symbol mit freier Zelle rechts daneben?
func (w *window) iconAt(x, y, cw int) bool {
	c := &w.cells[y*cw+x]
	if c.Width > 1 || !isIcon(c.Content) || x+1 >= cw {
		return false
	}
	n := &w.cells[y*cw+x+1]
	return n.Content == "" || n.Content == " "
}

// iconGlyph: Symbol in größerer Schrift, mittig auf zwei Zellen.
func (w *window) iconGlyph(s string) *ebiten.Image {
	cw, ch := int(2*w.cellW), int(w.cellH)
	img := ebiten.NewImage(cw, ch)
	gw, _ := text.Measure(s, w.iconFace, 0)
	m := w.iconFace.Metrics()
	op := &text.DrawOptions{}
	// Waagrecht: Mitte der ersten Zelle plus ein wenig Luft nach rechts,
	// aber nie über die zweite Zelle hinaus.
	x := math.Max(0, math.Min(float64(cw)-gw, w.cellW*0.6-gw/2))
	y := (float64(ch) - (m.HAscent + m.HDescent)) / 2
	op.GeoM.Translate(math.Round(x), math.Round(y))
	text.Draw(img, s, w.iconFace, op)
	return img
}
