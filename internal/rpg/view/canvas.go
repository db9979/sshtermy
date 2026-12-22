package view

import (
	"math"
	"slices"
	"strings"
)

// canvas: kleine Zeichenfläche aus Halbblöcken (w Zeichen breit, h Zeilen
// hoch, also 2h Pixel). Schilder liegen als fertiger Text darüber.
type canvas struct {
	w, h int
	px   [][]string
	tags []canvasTag
}

type canvasTag struct {
	x, y, w int
	s       string
}

func newCanvas(w, h int) *canvas {
	c := &canvas{w: w, h: h, px: make([][]string, 2*h)}
	for y := range c.px {
		c.px[y] = make([]string, w)
	}
	return c
}

func (c *canvas) set(x, y int, col rgb) {
	if x >= 0 && x < c.w && y >= 0 && y < 2*c.h {
		c.px[y][x] = col.hex()
	}
}

func (c *canvas) rect(x0, y0, x1, y1 int, col rgb) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			c.set(x, y, col)
		}
	}
}

// line: Gerade; dash lässt jede zweite Zweiergruppe aus.
func (c *canvas) line(x0, y0, x1, y1 int, col rgb, dash bool) {
	n := max(abs0(x1-x0), abs0(y1-y0), 1)
	for i := range n + 1 {
		if dash && i/2%2 == 1 {
			continue
		}
		t := float64(i) / float64(n)
		c.set(x0+int(math.Round(t*float64(x1-x0))), y0+int(math.Round(t*float64(y1-y0))), col)
	}
}

// tag: Text s (w Zeichen breit) ab Zelle x, y; rückt ins Bild.
func (c *canvas) tag(x, y, w int, s string) {
	c.tags = append(c.tags, canvasTag{min(max(0, x), max(0, c.w-w)), y, w, s})
}

func (c *canvas) rows(base rgb) []string {
	out := make([]string, c.h)
	slices.SortStableFunc(c.tags, func(a, b canvasTag) int { return a.x - b.x })
	for y := range out {
		var b strings.Builder
		x := 0
		for _, t := range c.tags {
			if t.y != y || t.x < x {
				continue
			}
			if t.x > x {
				b.WriteString(pixelRows(c.px, x, 2*y, t.x-x, 2, base)[0])
			}
			b.WriteString(t.s)
			x = t.x + t.w
		}
		if x < c.w {
			b.WriteString(pixelRows(c.px, x, 2*y, c.w-x, 2, base)[0])
		}
		out[y] = b.String()
	}
	return out
}
