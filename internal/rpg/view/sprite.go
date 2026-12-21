package view

import (
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// SpriteCols, SpriteRows: Größe eines Pixelbilds in Zeichen.
const (
	SpriteCols = content.SpriteW
	SpriteRows = content.SpriteH / 2
)

// spriteLines: Pixelbild als Zeilen aus Halbblöcken (nil: kein Bild). Zwei
// Pixel übereinander teilen sich ein Zeichen: ▀ in der oberen Farbe auf der
// unteren. Durchsichtiges zeigt den Grund base.
func spriteLines(id string, base rgb) []string {
	sp, ok := content.Get().Sprite(id)
	if !ok || len(sp.Px) < content.SpriteH {
		return nil
	}
	col := func(ch byte) (rgb, bool) {
		if s, ok := sp.Pal[string(ch)]; ok {
			return hexc(s), true
		}
		return base, false
	}
	out := make([]string, 0, SpriteRows)
	for y := 0; y+1 < content.SpriteH; y += 2 {
		var cw cellWriter
		for x := range content.SpriteW {
			var t, b byte = '.', '.'
			if x < len(sp.Px[y]) {
				t = sp.Px[y][x]
			}
			if x < len(sp.Px[y+1]) {
				b = sp.Px[y+1][x]
			}
			tc, tok := col(t)
			bc, bok := col(b)
			switch {
			case !tok && !bok:
				cw.put(' ', base, base, false)
			case !tok:
				cw.put('▄', bc, base, false)
			default:
				cw.put('▀', tc, bc, false)
			}
		}
		out = append(out, cw.String())
	}
	return out
}

// centered: Zeilen um pad Leerzeichen eingerückt (Bild mittig im Kasten).
func centered(lines []string, iw int) []string {
	pad := strings.Repeat(" ", max(0, (iw-SpriteCols)/2))
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = pad + l
	}
	return out
}

// spritePair: zwei Bilder nebeneinander (nil, wenn eins fehlt).
func spritePair(a, b string, base rgb) []string {
	pa, pb := spriteLines(a, base), spriteLines(b, base)
	if pa == nil || pb == nil {
		return nil
	}
	return joinH(pa, pb, 2)
}
