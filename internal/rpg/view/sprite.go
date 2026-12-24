package view

import (
	"strings"

	"charm.land/lipgloss/v2"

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
	if l := spriteArt(id).lines(base); l != nil {
		return l
	}
	sp, ok := content.Get().Sprite(id)
	if !ok || len(sp.Px) < content.SpriteH {
		return nil
	}
	col := func(ch byte) (rgb, bool) {
		if s, ok := sp.Pal[string(ch)]; ok {
			if c := hexc(s); Board() {
				return ink(c), true
			} else {
				return c, true
			}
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

// pic: gemaltes Bild in einem Fenster, auf großen Bildschirmen größer als
// das Pixelbild; w: freie Breite.
func (st sty) pic(id string, w int) []string {
	for _, s := range artSizes {
		if s[1] <= SpriteRows+st.extra && s[0] <= w {
			if l := (Art{ID: id, Cols: s[0], Rows: s[1]}).lines(st.base); l != nil {
				return l
			}
		}
	}
	return spriteLines(id, st.base)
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

// dimLines: Pixelbild blass, part Farbe auf dem Grund (noch nicht verdient).
func dimLines(id string, base rgb, part float64) []string {
	a := spriteArt(id)
	a.Pale = true
	if l := a.lines(base); l != nil {
		return l
	}
	sp, ok := content.Get().Sprite(id)
	if !ok || len(sp.Px) < content.SpriteH {
		return nil
	}
	px := make([][]string, content.SpriteH)
	for y := range px {
		px[y] = make([]string, content.SpriteW)
		for x := range px[y] {
			if c, solid := sp.Pal[sp.Px[y][x:x+1]]; solid {
				px[y][x] = base.mix(hexc(c), part).hex()
			}
		}
	}
	return pixelRows(px, 0, 0, content.SpriteW, content.SpriteH, base)
}

// spriteArt: das räumliche Gegenstück in derselben Größe.
func spriteArt(id string) Art { return Art{ID: id, Cols: SpriteCols, Rows: SpriteRows} }

// centeredIn: Bild beliebiger Breite mittig in iw Zeichen.
func centeredIn(lines []string, iw int) []string {
	if len(lines) == 0 {
		return nil
	}
	pad := strings.Repeat(" ", max(0, (iw-lipgloss.Width(lines[0]))/2))
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = pad + l
	}
	return out
}
