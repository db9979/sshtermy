package scene

import (
	"image"
	"math"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Landkarte in der Zeichenansicht: ein Zeichen je Stück Land, dieselben wie
// draußen in der Gegend. Unbekanntes bleibt leer.

// chartTiles: Dinge, die für ein Gelände stehen, und auf welchem Anteil der
// Felder sie erscheinen.
var chartTiles = map[world.Biome]struct {
	fig  string
	n    int
	part float64
}{
	world.Forest: {"laubbaum", 2, 0.9}, world.Hill: {"huegel", 2, 0.6}, world.Mount: {"berg", 2, 0.9},
	world.Snow: {"schneeberg", 2, 0.55}, world.Swamp: {"schilf", 1, 0.6},
}

// chartInks: Farben für Boden und Land ohne eigenes Zeichen.
var chartInks = map[world.Biome]inkID{
	world.Plain: inkMoss, world.Forest: inkMoss, world.Steppe: inkBrown, world.Sand: inkYellow, world.Swamp: inkMoss,
	world.Hill: inkBrown, world.Mount: inkGrey, world.Snow: inkWhite, world.Water: inkSky, world.Deep: inkBlue,
}

var chartSigns = map[world.PlaceKind]string{
	world.Village: "haus", world.Town: "haus", world.Ruin: "ruine", world.Tower: "turm", world.Shrine: "schrein",
}

// chartBoard malt die Karte w × h groß. cell: Höhe einer Textzeile, danach
// richtet sich die Größe der Zeichen.
func chartBoard(c *game.Chart, w, h int, cell float64) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		g := inks[inkGround]
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = g.R, g.G, g.B, 255
	}
	k := max(int(cell/mosH+0.5), 1)
	tw, th := k*mosW, k*mosH
	kx, ky := c.Wide/float64(w), c.High/float64(h)
	type look struct {
		fig    string
		v      int
		c1, c2 inkID
	}
	made := map[look]*image.NRGBA{}
	put := func(l look, x, y int, fn func() mosaic) {
		p := made[l]
		if p == nil {
			m := fn()
			if l.c1 == 0 {
				p = m.draw(tw, th, m.c1, m.c2, true)
			} else {
				p = m.draw(tw, th, l.c1, l.c2, true)
			}
			made[l] = p
		}
		over(img, p, 256, x, y)
	}
	fill := func(x, y int, q col) {
		for py := max(y, 0); py < min(y+th, h); py++ {
			for px := max(x, 0); px < min(x+tw, w); px++ {
				p := img.PixOffset(px, py)
				img.Pix[p], img.Pix[p+1], img.Pix[p+2] = b8(q.r), b8(q.g), b8(q.b)
			}
		}
	}
	// was in einem Zeichen am häufigsten vorkommt, bestimmt es
	pick := func(tx, ty int) (game.ChartCell, bool) {
		var n [32]int
		var one [32]game.ChartCell
		best := -1
		for j := range 3 {
			for i := range 3 {
				x := int(math.Floor((float64(tx*tw)+(float64(i)+0.5)/3*float64(tw))*kx - c.OX))
				y := int(math.Floor((float64(ty*th)+(float64(j)+0.5)/3*float64(th))*ky - c.OY))
				if x < 0 || y < 0 || x >= c.W || y >= c.H {
					continue
				}
				m := c.Cells[y*c.W+x]
				b := int(m.Kind) & 31
				if !m.Seen {
					continue
				}
				n[b]++
				one[b] = m
				if best < 0 || n[b] > n[best] {
					best = b
				}
			}
		}
		if best < 0 {
			return game.ChartCell{}, false
		}
		return one[best], true
	}
	taken := map[[2]int]world.PlaceKind{}
	for _, m := range c.Marks {
		taken[[2]int{int(math.Floor((m.X + c.OX) / kx / float64(tw))), int(math.Floor((m.Y + c.OY) / ky / float64(th)))}] = m.Kind
	}
	for ty := 0; ty*th < h; ty++ {
		for tx := 0; tx*tw < w; tx++ {
			if kind, ok := taken[[2]int{tx, ty}]; ok && chartSigns[kind] != "" {
				l := look{fig: chartSigns[kind]}
				if kind == world.Town {
					l.v, l.c1, l.c2 = 1, inkAmber, inkRed
				}
				put(l, tx*tw, ty*th, func() mosaic { return thingMosaic(l.fig, l.v) })
				continue
			}
			m, ok := pick(tx, ty)
			if !ok {
				continue
			}
			r := hash(tx, ty, 171)
			v := int(hash(tx, ty, 172) * 12)
			if m.Kind == world.Water || m.Kind == world.Deep {
				fill(tx*tw, ty*th, inkGround.col().mix(hx("#0a3a68"), 0.75))
				if r < 0.45 {
					key := boardKey{name: "wasser", x: v, near: 1}
					put(look{"wasser", v, chartInks[m.Kind], inkBlue}, tx*tw, ty*th, func() mosaic { return groundMosaic(key, Mat{}) })
				}
				continue
			}
			c1, c2 := chartInks[m.Kind], inkDim
			zone := chartZone(m)
			if zone != 0 {
				c1 = zone
			}
			if s, ok := chartTiles[m.Kind]; ok && r < s.part {
				l := look{fig: s.fig, v: v % s.n}
				if m.Kind == world.Forest {
					switch {
					case c.Season == game.Winter:
						l.fig = "schneetanne"
					case v%3 == 0:
						l.fig = "tanne"
					case c.Season == game.Autumn:
						l.fig = "herbstbaum"
					}
				}
				if zone != 0 {
					l.c1, l.c2 = zone, inkGrey
				}
				put(l, tx*tw, ty*th, func() mosaic { return thingMosaic(l.fig, l.v) })
				continue
			}
			if r > 0.72 {
				continue
			}
			name := "gras"
			switch m.Kind {
			case world.Sand, world.Snow, world.Mount:
				name = "sand"
			}
			key := boardKey{name: name, x: v}
			put(look{name, v, c1, c2}, tx*tw, ty*th, func() mosaic { return groundMosaic(key, Mat{}) })
		}
	}
	for i := 1; i < len(c.Route); i++ { // Weg aus einzelnen Punkten
		x0, y0 := (c.Route[i-1][0]+c.OX)/kx, (c.Route[i-1][1]+c.OY)/ky
		x1, y1 := (c.Route[i][0]+c.OX)/kx, (c.Route[i][1]+c.OY)/ky
		l := math.Hypot(x1-x0, y1-y0)
		for d := 0.0; d < l; d += float64(8 * k) {
			x, y := int(x0+(x1-x0)*d/l), int(y0+(y1-y0)*d/l)
			for _, q := range []struct {
				r int
				c inkID
			}{{2 * k, inkGround}, {k, inkYellow}} {
				for py := y - q.r; py < y+q.r; py++ {
					for px := x - q.r; px < x+q.r; px++ {
						if image.Pt(px, py).In(img.Rect) {
							img.SetNRGBA(px, py, inks[q.c])
						}
					}
				}
			}
		}
	}
	return img
}

// chartZone: Totenland ist violett, Unland rostrot, 0 = gewöhnliches Land.
func chartZone(m game.ChartCell) inkID {
	h, _, s := hls(col{float32(m.C[0]) / 255, float32(m.C[1]) / 255, float32(m.C[2]) / 255})
	switch {
	case h > 0.70 && h < 0.92 && s > 0.12:
		return inkPurple
	case (h < 0.085 || h > 0.95) && s > 0.28 && m.Kind != world.Sand:
		return inkRust
	}
	return 0
}
