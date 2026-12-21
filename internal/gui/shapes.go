package gui

// Echte Grafik (gfx): Die Oberfläche zeichnet Rahmen, Balken und Kurven aus
// Zeichen, wie im Terminal. Das Fenster erkennt sie in den Zellen und malt
// sie stattdessen als Formen: Rahmen rund mit weichem Schatten, Balken als
// abgerundete Pillen, Braille-Kurven als glatte Fläche mit Verlauf.
//
// Die Erkennung arbeitet nur auf dem fertigen Zellbild. Was nicht eindeutig
// passt, bleibt Zeichen; Server-Ausgabe in den Terminals (gfx.Layout.Raw)
// wird nie angefasst. Dieser Teil braucht keine Grafikkarte und ist mit
// reinen Zellen testbar (shapes_test.go).

import (
	"image/color"
	"unicode/utf8"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/db9979/sshtermy/internal/gfx"
)

// Rahmenzeichen: Ecken und Kanten in dünn, rund, dick und doppelt.
var (
	cornerTL = runeSet("┌╭┏╔")
	cornerTR = runeSet("┐╮┓╗")
	cornerBL = runeSet("└╰┗╚")
	cornerBR = runeSet("┘╯┛╝")
	edgeH    = runeSet("─━═")
	edgeV    = runeSet("│┃║")
	barPart  = map[rune]int{'▏': 1, '▎': 2, '▍': 3, '▌': 4, '▋': 5, '▊': 6, '▉': 7}
)

func runeSet(s string) map[rune]bool {
	m := map[rune]bool{}
	for _, r := range s {
		m[r] = true
	}
	return m
}

// frameShape: Rahmen von (x0,y0) bis (x1,y1) einschließlich der Randzellen.
type frameShape struct {
	x0, y0, x1, y1 int
	title          []int // Spalten der oberen Kante mit Text (Titel)
	heavy          bool  // dicker oder doppelter Rahmen
}

// barShape: Balken in Zeile y, Spalten x0 … x1, gefüllt bis fill Zellen.
type barShape struct {
	y, x0, x1     int
	fill          float64
	fillC, trackC color.RGBA
}

// cellColorsFn: Vorder- und Hintergrund einer Zelle (set = eigener Grund).
type cellColorsFn func(c *uv.Cell) (fg, bg color.RGBA, set bool)

// chartShape: Braille-Kurve, Zellen x0 … x1, Zeilen y0 … y1.
type chartShape struct {
	x0, y0, x1, y1 int
	data           *gfx.Chart // nil = aus den Punkten gelesen
	vals           []float64  // Werte, wenn data nil ist
}

// shapes: alles, was das Fenster in diesem Bild selbst malt.
type shapes struct {
	frames []frameShape
	bars   []barShape
	charts []chartShape
	blocks []bgBlock // runde Flächen (blocks.go)
	// je Zelle: 0 normal, skipGlyph = Zeichen nicht zeichnen,
	// skipBorder = Randzelle eines Rahmens (Hintergrund von außen)
	flag []uint8
	// edgeBg: Grund außen an einer Rahmenkante (Rahmen, Kante 0 oben,
	// 1 unten, 2 links, 3 rechts), einmal je Bild bestimmt (borderBg).
	edgeBg map[[2]int]color.RGBA
}

const (
	skipGlyph  = 1
	skipBorder = 2
	skipInner  = 16 // innen in einem Rahmen: Grund erst nach der Rahmenfläche
	skipBg     = 8  // Grund gehört zu einer runden Fläche (blocks.go)
)

// cellRune: das eine Zeichen einer Zelle (0 = leer oder mehrere).
func cellRune(c *uv.Cell) rune {
	if c.Content == "" {
		return ' '
	}
	r, n := utf8.DecodeRuneInString(c.Content)
	if n != len(c.Content) {
		return 0
	}
	return r
}

// findShapes sucht Rahmen, Balken und Kurven. raw sagt, welche Zellen
// Server-Ausgabe zeigen (dort nichts erkennen).
func findShapes(cells []uv.Cell, cw, ch int, raw func(x, y int) bool, colors cellColorsFn) *shapes {
	s := &shapes{flag: make([]uint8, cw*ch)}
	at := func(x, y int) *uv.Cell { return &cells[y*cw+x] }
	r := func(x, y int) rune { return cellRune(at(x, y)) }
	if raw == nil {
		raw = func(int, int) bool { return false }
	}
	fgOf := func(c *uv.Cell) color.RGBA { f, _, _ := colors(c); return f }
	bgOf := func(c *uv.Cell) color.RGBA { _, b, _ := colors(c); return b }
	sameBg := func(a, b *uv.Cell) bool { return bgOf(a) == bgOf(b) }
	sameFg := func(a, b *uv.Cell) bool { return fgOf(a) == fgOf(b) }

	// Rahmen: von jeder Ecke oben links nach unten und rechts gehen
	for y := 0; y+2 < ch; y++ {
		for x := 0; x+3 < cw; x++ {
			if !cornerTL[r(x, y)] || raw(x, y) {
				continue
			}
			y1 := y + 1
			for y1 < ch && edgeV[r(x, y1)] {
				y1++
			}
			if y1 >= ch || y1 < y+2 || !cornerBL[r(x, y1)] {
				continue
			}
			x1 := x + 1
			for x1 < cw && edgeH[r(x1, y1)] {
				x1++
			}
			if x1 >= cw || x1 < x+3 || !cornerBR[r(x1, y1)] || !cornerTR[r(x1, y)] || raw(x1, y1) {
				continue
			}
			ok := true
			for yy := y + 1; yy < y1 && ok; yy++ {
				ok = edgeV[r(x1, yy)]
			}
			if !ok {
				continue
			}
			f := frameShape{x0: x, y0: y, x1: x1, y1: y1}
			switch r(x, y) {
			case '┏', '╔':
				f.heavy = true
			}
			for xx := x + 1; xx < x1; xx++ {
				if !edgeH[r(xx, y)] {
					f.title = append(f.title, xx)
				}
			}
			// Titel dürfen die Kante nicht ganz füllen, sonst ist es kein Rahmen
			if len(f.title) > (x1-x)*3/4 {
				continue
			}
			s.frames = append(s.frames, f)
			mark := func(xx, yy int) { s.flag[yy*cw+xx] |= skipGlyph | skipBorder }
			for xx := x; xx <= x1; xx++ {
				if edgeH[r(xx, y)] || xx == x || xx == x1 {
					mark(xx, y)
				}
				mark(xx, y1)
			}
			for yy := y + 1; yy < y1; yy++ {
				mark(x, yy)
				mark(x1, yy)
				for xx := x + 1; xx < x1; xx++ {
					s.flag[yy*cw+xx] |= skipInner
				}
			}
		}
	}

	// Balken (smoothBar): █… ▌ dann Leerzeichen, alles auf demselben Grund
	for y := 0; y < ch; y++ {
		for x := 0; x < cw; {
			c0 := at(x, y)
			r0 := r(x, y)
			if (r0 != '█' && barPart[r0] == 0) || c0.Style.Bg == nil || raw(x, y) || s.flag[y*cw+x]&^skipInner != 0 {
				x++
				continue
			}
			fill := 0.0
			done := false
			x1 := x
			for ; x1 < cw; x1++ {
				c := at(x1, y)
				rr := r(x1, y)
				if !sameBg(c0, c) || s.flag[y*cw+x1]&^skipInner != 0 {
					break
				}
				if rr == '█' && !done {
					if !sameFg(c0, c) {
						break
					}
					fill++
					continue
				}
				if p := barPart[rr]; p > 0 && !done {
					fill += float64(p) / 8
					done = true
					continue
				}
				if rr == ' ' {
					done = true
					continue
				}
				break
			}
			if x1-x >= 4 && x1-x > int(fill) { // nur echte Balken mit Rest
				s.bars = append(s.bars, barShape{y: y, x0: x, x1: x1 - 1, fill: fill, fillC: fgOf(c0), trackC: bgOf(c0)})
				for xx := x; xx < x1; xx++ {
					s.flag[y*cw+xx] |= skipGlyph
				}
			}
			x = max(x+1, x1)
		}
	}

	// Balken aus █ und ░ (Belegung in der Host-Übersicht): gefüllt, dann Rest
	for y := 0; y < ch; y++ {
		for x := 0; x < cw; {
			r0 := r(x, y)
			if (r0 != '█' && r0 != '░') || raw(x, y) || s.flag[y*cw+x]&^skipInner != 0 || (x > 0 && (r(x-1, y) == '█' || r(x-1, y) == '░')) {
				x++
				continue
			}
			x1, full := x, 0
			for x1 < cw && r(x1, y) == '█' && sameFg(at(x, y), at(x1, y)) && s.flag[y*cw+x1]&^skipInner == 0 {
				x1++
				full++
			}
			shade := x1
			for x1 < cw && r(x1, y) == '░' && (x1 == shade || sameFg(at(shade, y), at(x1, y))) && s.flag[y*cw+x1]&^skipInner == 0 {
				x1++
			}
			if x1-x >= 4 && x1 > shade && (x1 == cw || (r(x1, y) != '█' && r(x1, y) != '░')) {
				b := barShape{y: y, x0: x, x1: x1 - 1, fill: float64(full), trackC: fgOf(at(shade, y))}
				b.trackC.A = 0x55 // ░ ist ein Viertel gedeckt
				b.trackC = premul(b.trackC)
				if full > 0 {
					b.fillC = fgOf(at(x, y))
				}
				s.bars = append(s.bars, b)
				for xx := x; xx < x1; xx++ {
					s.flag[y*cw+xx] |= skipGlyph
				}
			}
			x = max(x+1, x1)
		}
	}

	// Kurven: Blöcke aus Braille-Zeichen, Zeile für Zeile gleich breit
	isBraille := func(x, y int) bool { rr := r(x, y); return rr >= 0x2800 && rr <= 0x28FF }
	used := make([]bool, cw*ch)
	for y := 0; y < ch; y++ {
		for x := 0; x < cw; x++ {
			if used[y*cw+x] || !isBraille(x, y) || raw(x, y) {
				continue
			}
			x1 := x
			for x1+1 < cw && isBraille(x1+1, y) {
				x1++
			}
			if x1-x < 3 {
				continue
			}
			// eine einzeln gemeldete Zeile (Verlauf 24 h: CPU, RAM
			// untereinander) bleibt eine eigene Kurve
			rowAt := func(yy int) string {
				var b []rune
				for xx := x; xx <= x1; xx++ {
					b = append(b, r(xx, yy))
				}
				return string(b)
			}
			single := gfx.GetChart([]string{rowAt(y)}) != nil
			y1 := y
			for !single && y1+1 < ch && isBraille(x, y1+1) && isBraille(x1, y1+1) && (x1+1 >= cw || !isBraille(x1+1, y1+1)) && (x == 0 || !isBraille(x-1, y1+1)) {
				y1++
			}
			lines := make([]string, 0, y1-y+1)
			for yy := y; yy <= y1; yy++ {
				var b []rune
				for xx := x; xx <= x1; xx++ {
					b = append(b, r(xx, yy))
					used[yy*cw+xx] = true
				}
				lines = append(lines, string(b))
			}
			c := chartShape{x0: x, y0: y, x1: x1, y1: y1, data: gfx.GetChart(lines)}
			if c.data == nil {
				c.vals = brailleValues(lines)
			}
			s.charts = append(s.charts, c)
			for yy := y; yy <= y1; yy++ {
				for xx := x; xx <= x1; xx++ {
					s.flag[yy*cw+xx] |= skipGlyph
				}
			}
		}
	}
	return s
}

// premul: Farbe mit Deckkraft A als vormultipliziertes RGBA.
func premul(c color.RGBA) color.RGBA {
	return color.RGBA{uint8(int(c.R) * int(c.A) / 255), uint8(int(c.G) * int(c.A) / 255), uint8(int(c.B) * int(c.A) / 255), c.A}
}

// brailleValues liest eine Flächenkurve (ui/graph.go) aus den Punkten:
// je Spalte zwei Werte, Höhe = gefüllte Punkte von unten.
func brailleValues(lines []string) []float64 {
	rows := len(lines)
	if rows == 0 {
		return nil
	}
	grid := make([][]rune, rows)
	for i, l := range lines {
		grid[i] = []rune(l)
	}
	w := len(grid[0])
	bits := [4][2]rune{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}
	dots := rows * 4
	out := make([]float64, 0, 2*w)
	for x := 0; x < 2*w; x++ {
		h := 0
		for d := dots - 1; d >= 0; d-- {
			row := grid[d/4]
			if x/2 >= len(row) || (row[x/2]-0x2800)&bits[d%4][x%2] == 0 {
				break
			}
			h++
		}
		out = append(out, float64(h)/float64(dots))
	}
	return out
}
