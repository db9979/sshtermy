package view

import (
	"image/color"
	"strings"
	"testing"
)

func TestReadable(t *testing.T) {
	light, dark := color.RGBA{0xfa, 0xfa, 0xfa, 255}, color.RGBA{0x10, 0x10, 0x20, 255}
	in := "\x1b[1;38;2;255;215;95mSpuren\x1b[m \x1b[38;2;255;215;95m▀▀\x1b[m \x1b[38;2;255;215;95;48;2;0;0;0mKarte\x1b[m \x1b[38;2;0;0;0mText"
	if Readable(in, dark) != in {
		t.Error("dunkler Grund: verändert")
	}
	out := Readable(in, light)
	if strings.Contains(out, "95mSpuren") || !strings.Contains(out, "\x1b[1;38;2;") {
		t.Errorf("heller Grund: %q", out)
	}
	if _, rest, _ := strings.Cut(in, "Spuren"); !strings.HasSuffix(out, rest) {
		t.Errorf("Bild, Fläche oder dunkler Text verändert: %q", out)
	}
}
