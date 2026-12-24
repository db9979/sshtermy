package view

import (
	"math"

	"charm.land/lipgloss/v2"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Landkarten: die Farben der Felder, wie der Held sie kennt. Im eigenen
// Fenster malt rpg/scene daraus eine Karte (game.Chart), im Terminal bleiben
// es Halbblöcke.

// landColor: Farbe eines gesehenen Feldes in dieser Jahreszeit.
func landColor(g *game.Game, base rgb) func(x, y int) rgb {
	frost, season := g.FrostMap(), g.Season()
	return func(x, y int) rgb {
		bg, _, _ := cellColors(g.W.At(x, y))
		bg, _ = seasonTint(g.W.At(x, y).Biome, season, season == game.Winter, bg, bg)
		if g.Mist(x, y) {
			return mistColor(g, x, y, base)
		}
		bg = zoneTint(bg, g.Zone(x, y))
		if frost(x, y) {
			return frostTint(bg)
		}
		return bg
	}
}

// chartOf: Karte für cols × rows Zeichen mit s Feldern je Zeichen quer (und
// je halber Zeile), linke obere Ecke bei Weltfeld (left, top).
func chartOf(g *game.Game, left, top, s float64, cols, rows int, base rgb) *game.Chart {
	x0, y0 := max(0, int(math.Floor(left))-1), max(0, int(math.Floor(top))-1)
	x1 := min(g.W.W-1, int(math.Ceil(left+s*float64(cols)))+1)
	y1 := min(g.W.H-1, int(math.Ceil(top+s*float64(2*rows)))+1)
	if x1 < x0 || y1 < y0 {
		return nil
	}
	c := &game.Chart{W: x1 - x0 + 1, H: y1 - y0 + 1, OX: float64(x0) - left, OY: float64(y0) - top, Wide: s * float64(cols), High: s * float64(2*rows), Season: g.Season()}
	c.Cells = make([]game.ChartCell, c.W*c.H)
	land := landColor(g, base)
	for y := range c.H {
		for x := range c.W {
			if !g.Seen(x0+x, y0+y) {
				continue
			}
			k := land(x0+x, y0+y)
			b := g.W.At(x0+x, y0+y).Biome
			if g.Mist(x0+x, y0+y) {
				b = world.Plain // im Nebel ragt nichts heraus
			}
			c.Cells[y*c.W+x] = game.ChartCell{C: [3]uint8{k.r, k.g, k.b}, Kind: b, Seen: true}
		}
	}
	return c
}

// inChart: Weltfeld als Feld der Karte c, Mitte des Feldes.
func inChart(c *game.Chart, left, top float64, x, y int) (float64, float64) {
	return float64(x) - left - c.OX + 0.5, float64(y) - top - c.OY + 0.5
}

// charted: Schilder einer Zeichenkarte über die gemalte Karte legen. Alles
// außer dem Gelände („▀“) bleibt Text.
func charted(plate []string, grid [][]mcell) []string {
	var tags []canvasTag
	for y, row := range grid {
		for x := 0; x < len(row); {
			if row[x].ch == '▀' {
				x++
				continue
			}
			var cw cellWriter
			x0 := x
			for ; x < len(row) && row[x].ch != '▀'; x++ {
				cw.put(row[x].ch, row[x].fg, row[x].bg, row[x].bold)
			}
			tags = append(tags, canvasTag{x0, y, x - x0, cw.String()})
		}
	}
	return overlay(plate, tags, len(grid[0]))
}

// wayChart: kleine Karte vom Helden zum Ziel to, w × h Zeichen. goal: Name am
// Ziel. nil, wenn dafür kein Platz ist.
func wayChart(g *game.Game, to game.Point, goal string, w, h int, st sty, o Options) []string {
	if w < 16 || h < 5 {
		return nil
	}
	p := g.S.Pos
	// ringsum Luft, damit Schilder nicht am Rand kleben
	s := max(float64(abs0(to.X-p.X)+1)/float64(w-14), float64(abs0(to.Y-p.Y)+1)/float64(2*h-6), 0.4)
	left := float64(to.X+p.X+1)/2 - s*float64(w)/2
	top := float64(to.Y+p.Y+1)/2 - s*float64(h)
	at := func(x, y int) (int, int) {
		return int((float64(x) + 0.5 - left) / s), int((float64(y)+0.5-top)/s) / 2
	}
	var rows []string
	if o.Scene != nil {
		if c := chartOf(g, left, top, s, w, h, st.base); c != nil {
			x0, y0 := inChart(c, left, top, p.X, p.Y)
			x1, y1 := inChart(c, left, top, to.X, to.Y)
			c.Route = [][2]float64{{x0, y0}, {x1, y1}}
			for i, pl := range g.W.Places {
				if g.Found(i) {
					x, y := inChart(c, left, top, pl.X, pl.Y)
					c.Marks = append(c.Marks, game.ChartMark{X: x, Y: y, Kind: pl.Kind})
				}
			}
			rows = Art{Chart: c, Cols: w, Rows: h}.lines(st.base)
		}
	}
	land := landColor(g, st.base)
	tag := func(name string, x, y int, fg, bg rgb) canvasTag {
		var cw cellWriter
		cw.text(" "+name+" ", fg, bg, true)
		return canvasTag{min(max(0, x-1), max(0, w-cw.n)), min(max(0, y), h-1), cw.n, cw.String()}
	}
	hx, hy := at(p.X, p.Y)
	gx, gy := at(to.X, to.Y)
	if hy == gy && gx < hx+3 && gx > hx-3 { // dicht beieinander: das Schild weicht aus
		gy = min(h-1, gy+1)
	}
	tags := []canvasTag{tag("@", hx, hy, heroFg, heroBg), tag("◎ "+goal, gx, gy, storyFg, labelBg)}
	if len(rows) == h {
		return overlay(rows, tags, w)
	}
	c := newCanvas(w, h)
	for y := range 2 * h {
		for x := range w {
			wx, wy := int(math.Floor(left+(float64(x)+0.5)*s)), int(math.Floor(top+(float64(y)+0.5)*s))
			col := st.base.mix(rgb{}, 0.25)
			if g.W.In(wx, wy) && g.Seen(wx, wy) {
				if col = land(wx, wy); Board() {
					col = ink(col).mix(st.base, 0.55)
				}
			}
			c.set(x, y, col)
		}
	}
	c.line(hx, 2*hy, gx, 2*gy, storyFg, true)
	c.tags = tags
	return c.rows(st.base)
}

// chips: kleine Bilder mit zwei Zeilen Text daneben (Lohn, Kosten), so viele
// nebeneinander, wie in w passen.
type chip struct{ art, top, sub string }

const chipCols, chipRows = 4, 2

func chipRow(cs []chip, w int, st sty, o Options) []string {
	var out, row []string
	x := 0
	for _, c := range cs {
		cell := []string{st.gold.Render(c.top), st.muted.Render(c.sub)}
		if o.Scene != nil && c.art != "" {
			if p := (Art{ID: c.art, Cols: chipCols, Rows: chipRows}).lines(st.base); p != nil {
				cell = joinH(p, cell, 1)
			}
		}
		n := width(cell)
		if x > 0 && x+3+n > w {
			out, row, x = append(append(out, row...), ""), nil, 0
		}
		if x == 0 {
			row, x = cell, n
			continue
		}
		row, x = joinH(row, cell, 3), x+3+n
	}
	return append(out, row...)
}

func width(ls []string) int {
	n := 0
	for _, l := range ls {
		n = max(n, lipgloss.Width(l))
	}
	return n
}
