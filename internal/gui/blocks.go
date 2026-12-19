package gui

// Runde Flächen: Was die Oberfläche mit eigenem Hintergrund absetzt
// (Tasten in der Fußzeile, Knöpfe, Marken wie PRODUKTIV, Reiter,
// Auswahlbalken, Codeblöcke), malt das Fenster mit runden Ecken als Chip
// oder Karte. Der Grund, der eine Zeile fast ganz füllt (Kopf- und
// Fußleiste), bleibt eckig; Server-Ausgabe bleibt unberührt.

import (
	"image/color"

	uv "github.com/charmbracelet/ultraviolet"
)

// bgBlock: Zellen x0 … x1, y0 … y1 mit gleichem Grund.
type bgBlock struct {
	x0, y0, x1, y1 int
	bg             color.RGBA
	// Grund links und rechts daneben (scheint an runden Ecken durch).
	// Stößt die Fläche an eine andere farbige Fläche, bleibt die Seite eckig.
	outerL, outerR       color.RGBA
	outerLSet, outerRSet bool
	roundL, roundR       bool
}

// minTallBlock: ab dieser Breite verbinden sich gleiche Flächen
// untereinander zu einer Karte.
const minTallBlock = 12

// findBlocks sucht die Flächen und markiert ihre Zellen mit skipBg.
func findBlocks(cells []uv.Cell, cw, ch int, raw func(x, y int) bool, colors cellColorsFn, flag []uint8, cursor func(x, y int) bool) []bgBlock {
	if raw == nil {
		raw = func(int, int) bool { return false }
	}
	type run struct {
		x0, x1 int
		bg     color.RGBA
	}
	bgAt := func(x, y int) (color.RGBA, bool) {
		c := &cells[y*cw+x]
		if c.Width == 0 && c.Content == "" && x > 0 { // zweite Hälfte eines breiten Zeichens
			c = &cells[y*cw+x-1]
		}
		_, b, set := colors(c)
		return b, set
	}
	usable := func(x, y int) bool {
		return flag[y*cw+x]&(skipGlyph|skipBorder) == 0 && !raw(x, y) && !cursor(x, y)
	}
	// Grund des ganzen Bilds (meist Theme-Hintergrund): nie eine Fläche,
	// auch wenn er in einer Zeile weniger als die Hälfte deckt (markierte
	// Zeile in einer Tabelle)
	var page color.RGBA
	pageSet := false
	{
		all := map[color.RGBA]int{}
		for y := 0; y < ch; y++ {
			for x := 0; x < cw; x++ {
				if b, set := bgAt(x, y); set {
					all[b]++
				}
			}
		}
		best := 0
		for c, n := range all {
			if n > best {
				page, best = c, n
			}
		}
		pageSet = best*3 > cw*ch
	}
	isPage := func(b color.RGBA) bool { return pageSet && b == page }
	var out []bgBlock
	open := map[[2]int]int{} // (x0,x1) → Index in out, nur für die Zeile darüber
	for y := 0; y < ch; y++ {
		// Grund der Zeile: deckt er mehr als die halbe Breite, bleibt er eckig
		count := map[color.RGBA]int{}
		for x := 0; x < cw; x++ {
			if b, set := bgAt(x, y); set {
				count[b]++
			}
		}
		// Seite: rund, wenn daneben nichts Farbiges oder nur der Grund der Zeile liegt
		side := func(x int) (color.RGBA, bool, bool) {
			if x < 0 || x >= cw {
				return color.RGBA{}, false, true
			}
			b, set := bgAt(x, y)
			return b, set, !set || count[b]*2 > cw || isPage(b)
		}
		// Verläufe (jede Zelle eine andere Farbe, z. B. die Kopfleiste)
		// bleiben eckig
		grad := make([]bool, cw)
		for x := 0; x < cw; {
			if _, set := bgAt(x, y); !set {
				x++
				continue
			}
			x1, colorsSeen := x, map[color.RGBA]bool{}
			for x1 < cw {
				b, set := bgAt(x1, y)
				if !set {
					break
				}
				colorsSeen[b] = true
				x1++
			}
			if len(colorsSeen) > 6 && (x1-x) < 4*len(colorsSeen) {
				for i := x; i < x1; i++ {
					grad[i] = true
				}
			}
			x = x1
		}
		var runs []run
		for x := 0; x < cw; {
			b, set := bgAt(x, y)
			if !set || !usable(x, y) || count[b]*2 > cw || isPage(b) || grad[x] {
				x++
				continue
			}
			x1 := x
			for x1+1 < cw && usable(x1+1, y) {
				nb, ns := bgAt(x1+1, y)
				if !ns || nb != b || grad[x1+1] {
					break
				}
				x1++
			}
			// schmaler Rand am Rahmen (Polster links/rechts einer markierten
			// Zeile) ist kein Chip
			atEdge := func(xx int) bool {
				return xx < 0 || xx >= cw || flag[y*cw+xx]&skipBorder != 0 || edgeV[cellRune(&cells[y*cw+xx])]
			}
			pad := x1-x < 2 && (atEdge(x-1) || atEdge(x1+1))
			if (x > 0 || x1 < cw-1) && !pad {
				runs = append(runs, run{x, x1, b})
			}
			x = x1 + 1
		}
		next := map[[2]int]int{}
		for _, r := range runs {
			k := [2]int{r.x0, r.x1}
			// nur breite Flächen (Karten, Codeblöcke) wachsen nach unten;
			// schmale wie Tasten in der Hilfe bleiben je Zeile ein Chip
			if i, ok := open[k]; ok && out[i].bg == r.bg && r.x1-r.x0+1 >= minTallBlock {
				out[i].y1 = y
				next[k] = i
				continue
			}
			blk := bgBlock{x0: r.x0, y0: y, x1: r.x1, y1: y, bg: r.bg}
			blk.outerL, blk.outerLSet, blk.roundL = side(r.x0 - 1)
			blk.outerR, blk.outerRSet, blk.roundR = side(r.x1 + 1)
			out = append(out, blk)
			next[k] = len(out) - 1
		}
		open = next
	}
	for _, b := range out {
		for y := b.y0; y <= b.y1; y++ {
			for x := b.x0; x <= b.x1; x++ {
				flag[y*cw+x] |= skipBg
			}
		}
	}
	return out
}
