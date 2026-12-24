//go:build windows || darwin || linux

package gui

import (
	"image"
	"image/color"
	"math"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/db9979/sshtermy/internal/gfx"
)

// Zeichnen der erkannten Formen (shapes.go). Reihenfolge in Draw:
// Hintergründe → Schatten, Flächen, Rahmen, Balken, Kurven → Schrift.

// analyze: Formen dieses Bildes (nil = Grafik aus).
func (w *window) analyze(cells []uv.Cell, cw, ch int, dFg, dBg color.RGBA) *shapes {
	if !gfx.On() || w.opts.attach {
		return nil
	}
	lay := gfx.CurrentLayout()
	return findShapes(cells, cw, ch, lay.IsRaw, func(c *uv.Cell) (color.RGBA, color.RGBA, bool) { return cellColors(&c.Style, dFg, dBg) })
}

// borderBg: Hintergrund einer Randzelle = der Grund außerhalb des Rahmens
// (die Ecken sind rund, außen scheint durch, was daneben liegt).
func (w *window) borderBg(sh *shapes, cells []uv.Cell, cw, ch, x, y int, dFg, dBg color.RGBA) color.RGBA {
	if g := gfx.CurrentLayout().Ground; g.A > 0 {
		dBg = g
	}
	for i, f := range sh.frames {
		if x < f.x0 || x > f.x1 || y < f.y0 || y > f.y1 {
			continue
		}
		edge := 0
		switch {
		case y == f.y0:
		case y == f.y1:
			edge = 1
		case x == f.x0:
			edge = 2
		default:
			edge = 3
		}
		k := [2]int{i, edge}
		if c, ok := sh.edgeBg[k]; ok {
			return c
		}
		c := edgeOutside(sh, f, edge, cells, cw, ch, dFg, dBg)
		if sh.edgeBg == nil {
			sh.edgeBg = map[[2]int]color.RGBA{}
		}
		sh.edgeBg[k] = c
		return c
	}
	return dBg
}

// edgeOutside: häufigster Grund der Zellen direkt außen an einer Kante.
// Eine einzelne Zelle reicht nicht: Liegt oben eine Leiste mit Chips, zog
// jede Randzelle die Farbe des Chips darüber nach unten, und unter den
// Chips standen helle Streifen über dem Rahmen.
func edgeOutside(sh *shapes, f frameShape, edge int, cells []uv.Cell, cw, ch int, dFg, dBg color.RGBA) color.RGBA {
	count := map[color.RGBA]int{}
	var order []color.RGBA // Reihenfolge des ersten Auftretens (für Gleichstand)
	bump := func(c color.RGBA) {
		if count[c] == 0 {
			order = append(order, c)
		}
		count[c]++
	}
	add := func(x, y int) {
		if x < 0 || y < 0 || x >= cw || y >= ch || sh.flag[y*cw+x]&skipBorder != 0 {
			bump(dBg) // Fensterrand oder gleich noch ein Rahmen
			return
		}
		_, b, _ := cellColors(&cells[y*cw+x].Style, dFg, dBg)
		bump(b)
	}
	switch edge {
	case 0, 1:
		y := f.y0 - 1
		if edge == 1 {
			y = f.y1 + 1
		}
		for x := f.x0; x <= f.x1; x++ {
			add(x, y)
		}
	default:
		x := f.x0 - 1
		if edge == 3 {
			x = f.x1 + 1
		}
		for y := f.y0; y <= f.y1; y++ {
			add(x, y)
		}
	}
	// Gleichstand: Standardgrund gewinnt, sonst die zuerst gesehene Farbe
	// (nicht die Reihenfolge der Map, sonst flackert der Rand zwischen Bildern).
	best, n := dBg, count[dBg]
	for _, c := range order {
		if count[c] > n {
			best, n = c, count[c]
		}
	}
	return best
}

// drawUnder malt Schatten und Flächen der Rahmen. Danach kommen die
// Gründe der Zellen innen (Auswahlbalken, Knöpfe), dann drawShapes.
func (w *window) drawUnder(dst *ebiten.Image, sh *shapes, cells []uv.Cell, cw, ch int, pad float64, dFg, dBg color.RGBA) {
	cx := func(x int) float64 { return pad + float64(x)*w.cellW }
	cy := func(y int) float64 { return pad + float64(y)*w.cellH }
	at := func(x, y int) *uv.Cell { return &cells[y*cw+x] }
	s, lay := w.scale, gfx.CurrentLayout()
	for _, f := range sh.frames {
		l, r := cx(f.x0)+w.cellW/2, cx(f.x1)+w.cellW/2
		t, b := cy(f.y0)+w.cellH/2, cy(f.y1)+w.cellH/2
		rad := math.Min(w.cellH*0.7, math.Min(r-l, b-t)/2)
		// schwebend (nicht über die ganze Breite): weicher Schatten
		if f.x0 > 0 && f.x1 < cw-1 {
			for i := 6; i >= 1; i-- {
				g := float64(i) * 2 * s
				roundRect(dst, l-g/2, t-g/3+3*s, r-l+g, b-t+g, rad+g/2, color.RGBA{0, 0, 0, uint8(14 + 4*(6-i))})
			}
		}
		_, inner, _ := cellColors(&at(min(f.x0+1, f.x1), min(f.y0+1, f.y1)).Style, dFg, dBg)
		if tome(lay, f.x0, f.y0) {
			w.tomeFill(dst, l, t, r, b, w.cellH*0.2, inner)
			continue
		}
		roundRect(dst, l, t, r-l, b-t, rad, inner)
	}
}

// drawShapes malt runde Rahmenlinien, Balken und Kurven.
func (w *window) drawShapes(dst *ebiten.Image, sh *shapes, cells []uv.Cell, cw, ch int, pad float64, dFg, dBg color.RGBA) {
	cx := func(x int) float64 { return pad + float64(x)*w.cellW }
	cy := func(y int) float64 { return pad + float64(y)*w.cellH }
	at := func(x, y int) *uv.Cell { return &cells[y*cw+x] }
	s, lay := w.scale, gfx.CurrentLayout()

	for _, f := range sh.frames {
		l, r := cx(f.x0)+w.cellW/2, cx(f.x1)+w.cellW/2
		t, b := cy(f.y0)+w.cellH/2, cy(f.y1)+w.cellH/2
		rad := math.Min(w.cellH*0.7, math.Min(r-l, b-t)/2)
		_, inner, _ := cellColors(&at(min(f.x0+1, f.x1), min(f.y0+1, f.y1)).Style, dFg, dBg)
		fg, _, _ := cellColors(&at(f.x0, min(f.y0+1, f.y1)).Style, dFg, dBg)
		width := math.Max(1, math.Round(1.25*s))
		if f.heavy {
			width = math.Max(2, math.Round(2*s))
		}
		if tome(lay, f.x0, f.y0) {
			w.tomeFrame(dst, f, l, t, r, b, w.cellH*0.2, inner, fg, cx)
			continue
		}
		strokeRoundRect(dst, l, t, r-l, b-t, rad, width, fg)
		// Titel in der oberen Kante: Grund der Titelzellen darüber, damit
		// die Linie den Text nicht durchstreicht
		for _, x := range f.title {
			_, tb, _ := cellColors(&at(x, f.y0).Style, dFg, inner)
			w.rect(dst, cx(x), t-width, w.cellW, 2*width, tb)
		}
	}

	for _, br := range sh.bars {
		fg, bg := br.fillC, br.trackC
		x, y := cx(br.x0), cy(br.y)
		full := float64(br.x1-br.x0+1) * w.cellW
		h := math.Max(4*s, math.Round(w.cellH*0.42))
		top := y + (w.cellH-h)/2
		// Grund der Zellen wie links daneben, der Balken selbst als Pille
		outer := dBg
		if br.x0 > 0 {
			_, outer, _ = cellColors(&at(br.x0-1, br.y).Style, dFg, dBg)
		}
		// links endet eine Markierung (gewählte Zeile), rechts geht die Zeile
		// normal weiter: dann zählt rechts, sonst stehen helle Ecken am Balken
		if br.x1+1 < cw {
			if _, right, _ := cellColors(&at(br.x1+1, br.y).Style, dFg, dBg); right != outer && (br.x0 == 0 || sh.flag[br.y*cw+br.x0-1]&skipBg != 0 || right == dBg) {
				outer = right
			}
		}
		if outer != dBg || !tome(lay, br.x0, br.y) {
			w.rect(dst, x, y, full, w.cellH, outer)
		}
		roundRect(dst, x+s, top, full-2*s, h, h/2, bg)
		if br.fill > 0 && fg.A > 0 && fg != bg { // fg = bg: leerer Balken (smoothBar)
			fw := math.Max(h, br.fill*w.cellW-2*s)
			roundRect(dst, x+s, top, math.Min(fw, full-2*s), h, h/2, fg)
		}
	}

	for _, c := range sh.charts {
		w.drawChart(dst, c, cells, cw, cx(c.x0), cy(c.y0), float64(c.x1-c.x0+1)*w.cellW, float64(c.y1-c.y0+1)*w.cellH, dFg, dBg)
	}
}

// drawChart: Fläche mit Verlauf und Linie darüber, glatt (Catmull-Rom).
func (w *window) drawChart(dst *ebiten.Image, c chartShape, cells []uv.Cell, cw int, x, y, width, height float64, dFg, dBg color.RGBA) {
	var vals []float64
	slots := 2 * (c.x1 - c.x0 + 1)
	var col color.RGBA
	if c.data != nil {
		vals, col = c.data.Vals, c.data.Lo
		if c.data.Slots > 0 {
			slots = c.data.Slots
		}
	} else {
		vals = c.vals
		col, _, _ = cellColors(&cells[c.y1*cw+c.x0].Style, dFg, dBg)
	}
	if col.A == 0 {
		return
	}
	inset := math.Max(1, w.scale)
	top, bottom := y+inset+w.scale, y+height-inset
	// Spur: zarte Fläche und Grundlinie über die ganze Breite, damit eine
	// junge Kurve (wenige Werte rechts) oder eine flache (alles 0 %) nicht
	// als verlorener Strich dasteht
	tr := col
	tr.A = 0x12
	roundRect(dst, x+inset, y+inset, width-2*inset, height-2*inset, math.Min(6*w.scale, height/4), premul(tr))
	base := col
	base.A = 0x50
	w.rect(dst, x+inset, bottom-math.Max(1, w.scale)/2, width-2*inset, math.Max(1, w.scale), premul(base))
	if len(vals) < 2 {
		return
	}
	off := slots - len(vals)
	step := width / float64(slots)
	pts := make([][2]float64, len(vals))
	for i, v := range vals {
		if math.IsNaN(v) {
			v = 0
		}
		v = math.Max(0, math.Min(1, v))
		pts[i] = [2]float64{x + (float64(off+i)+0.5)*step, bottom - v*(bottom-top)}
	}
	line := &vector.Path{}
	smoothPath(line, pts, top, bottom)

	// Fläche: Kurve abtasten, je Abschnitt ein Viereck bis zur Grundlinie,
	// oben kräftiger, unten fast durchsichtig (Farbe je Ecke).
	curve := sampleSmooth(pts, top, bottom, 6)
	shade := func(yy float64) (r, g, b, a float32) {
		k := (yy - top) / math.Max(1, bottom-top) // 0 oben … 1 unten
		a = float32(0.55 * (1 - math.Max(0, math.Min(1, k))*0.85))
		return float32(col.R) / 255 * a, float32(col.G) / 255 * a, float32(col.B) / 255 * a, a
	}
	vs := make([]ebiten.Vertex, 0, 2*len(curve))
	is := make([]uint16, 0, 6*len(curve))
	for i, pt := range curve {
		for _, yy := range []float64{pt[1], bottom} {
			r, g, b, a := shade(yy)
			vs = append(vs, ebiten.Vertex{DstX: float32(pt[0]), DstY: float32(yy), SrcX: 0.5, SrcY: 0.5, ColorR: r, ColorG: g, ColorB: b, ColorA: a})
		}
		if i > 0 {
			n := uint16(2 * i)
			is = append(is, n-2, n-1, n, n-1, n+1, n)
		}
	}
	dst.DrawTriangles(vs, is, w.white, &ebiten.DrawTrianglesOptions{})

	sop := &vector.StrokeOptions{Width: float32(math.Max(1.5, 1.6*w.scale)), LineJoin: vector.LineJoinRound, LineCap: vector.LineCapRound}
	dop := &vector.DrawPathOptions{AntiAlias: true}
	dop.ColorScale.ScaleWithColor(col)
	vector.StrokePath(dst, line, sop, dop)
	if c.data != nil {
		for i, ex := range c.data.Extra {
			if i >= len(c.data.ExtraC) || len(ex) < 2 {
				continue
			}
			eoff := slots - len(ex)
			ep := make([][2]float64, len(ex))
			for j, v := range ex {
				ep[j] = [2]float64{x + (float64(eoff+j)+0.5)*step, bottom - math.Max(0, math.Min(1, v))*(bottom-top)}
			}
			p := &vector.Path{}
			smoothPath(p, ep, top, bottom)
			o := &vector.DrawPathOptions{AntiAlias: true}
			o.ColorScale.ScaleWithColor(c.data.ExtraC[i])
			vector.StrokePath(dst, p, sop, o)
		}
	}
}

// smoothPath: Catmull-Rom-Kurve durch pts, Stützpunkte auf [top,bottom]
// begrenzt (keine Ausschläge über den Rand).
func smoothPath(p *vector.Path, pts [][2]float64, top, bottom float64) {
	clampY := func(v float64) float32 { return float32(math.Max(top, math.Min(bottom, v))) }
	p.MoveTo(float32(pts[0][0]), float32(pts[0][1]))
	for i := 0; i+1 < len(pts); i++ {
		p0 := pts[max(0, i-1)]
		p1, p2 := pts[i], pts[i+1]
		p3 := pts[min(len(pts)-1, i+2)]
		c1x, c1y := p1[0]+(p2[0]-p0[0])/6, p1[1]+(p2[1]-p0[1])/6
		c2x, c2y := p2[0]-(p3[0]-p1[0])/6, p2[1]-(p3[1]-p1[1])/6
		p.CubicTo(float32(c1x), clampY(c1y), float32(c2x), clampY(c2y), float32(p2[0]), float32(p2[1]))
	}
}

// sampleSmooth tastet dieselbe Catmull-Rom-Kurve wie smoothPath ab
// (per Abschnitt n Punkte), für Flächen mit Farbverlauf.
func sampleSmooth(pts [][2]float64, top, bottom float64, n int) [][2]float64 {
	clampY := func(v float64) float64 { return math.Max(top, math.Min(bottom, v)) }
	out := [][2]float64{pts[0]}
	for i := 0; i+1 < len(pts); i++ {
		p0 := pts[max(0, i-1)]
		p1, p2 := pts[i], pts[i+1]
		p3 := pts[min(len(pts)-1, i+2)]
		c1 := [2]float64{p1[0] + (p2[0]-p0[0])/6, clampY(p1[1] + (p2[1]-p0[1])/6)}
		c2 := [2]float64{p2[0] - (p3[0]-p1[0])/6, clampY(p2[1] - (p3[1]-p1[1])/6)}
		for j := 1; j <= n; j++ {
			t := float64(j) / float64(n)
			u := 1 - t
			a, b, c, d := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
			out = append(out, [2]float64{
				a*p1[0] + b*c1[0] + c*c2[0] + d*p2[0],
				a*p1[1] + b*c1[1] + c*c2[1] + d*p2[1],
			})
		}
	}
	return out
}

func roundRectPath(x, y, w, h, r float64) *vector.Path {
	r = math.Max(0, math.Min(r, math.Min(w, h)/2))
	p := &vector.Path{}
	x0, y0, x1, y1 := float32(x), float32(y), float32(x+w), float32(y+h)
	rr := float32(r)
	p.MoveTo(x0+rr, y0)
	p.LineTo(x1-rr, y0)
	p.ArcTo(x1, y0, x1, y0+rr, rr)
	p.LineTo(x1, y1-rr)
	p.ArcTo(x1, y1, x1-rr, y1, rr)
	p.LineTo(x0+rr, y1)
	p.ArcTo(x0, y1, x0, y1-rr, rr)
	p.LineTo(x0, y0+rr)
	p.ArcTo(x0, y0, x0+rr, y0, rr)
	p.Close()
	return p
}

func roundRect(dst *ebiten.Image, x, y, w, h, r float64, c color.RGBA) {
	if w <= 0 || h <= 0 || c.A == 0 {
		return
	}
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.FillPath(dst, roundRectPath(x, y, w, h, r), nil, op)
}

func strokeRoundRect(dst *ebiten.Image, x, y, w, h, r, width float64, c color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.StrokePath(dst, roundRectPath(x, y, w, h, r), &vector.StrokeOptions{Width: float32(width), LineJoin: vector.LineJoinRound}, op)
}

// drawBlocks malt die runden Flächen (blocks.go): erst der Grund daneben
// (für die Ecken), dann die Fläche mit runden Ecken.
func (w *window) drawBlocks(dst *ebiten.Image, sh *shapes, cells []uv.Cell, cw, ch int, pad float64, dFg, dBg color.RGBA) {
	lay := gfx.CurrentLayout()
	for _, b := range sh.blocks {
		x, y := pad+float64(b.x0)*w.cellW, pad+float64(b.y0)*w.cellH
		wd, ht := float64(b.x1-b.x0+1)*w.cellW, float64(b.y1-b.y0+1)*w.cellH
		if o := w.shiftAt(b.x0, b.y0, cw); o > 0 && b.y0 == b.y1 {
			// Satzfluss (flow.go): der Knopf rückt nach links, seine alte
			// Stelle bekommt den Grund daneben
			if b.outerRSet {
				w.rect(dst, x, y, wd, ht, b.outerR)
			}
			x -= o
		}
		half := wd / 2
		if book := tome(lay, b.x0, b.y0); book { // Leder und Landschaft scheinen an den Ecken durch
			b.outerLSet, b.outerRSet = b.outerLSet && b.outerL != dBg, b.outerRSet && b.outerR != dBg
		}
		if b.outerLSet {
			w.rect(dst, x, y, half, ht, b.outerL)
		}
		if b.outerRSet {
			w.rect(dst, x+half, y, wd-half, ht, b.outerR)
		}
		inset, rad := 0.0, w.cellH*0.45
		if b.y0 == b.y1 {
			if b.roundL && b.roundR {
				inset = math.Round(math.Max(1, w.scale)) // Chip: oben und unten etwas Luft
			}
			rad = (w.cellH - 2*inset) * 0.32
		}
		w.fastRoundRect(dst, x, y+inset, wd, ht-2*inset, rad, b.roundL, b.roundR, b.bg)
		if b.y0 == b.y1 && b.roundL && b.roundR && b.x1-b.x0 < 40 && tome(lay, b.x0, b.y0) {
			w.tomeButton(dst, x, y+inset, wd, ht-2*inset, rad, b.bg)
		}
	}
}

// fastRoundRect: abgerundetes Rechteck aus Rechtecken und vier
// Viertelkreisen (vorberechnet, eingefärbt). Viel billiger als ein
// Vektorpfad und lässt sich mit den Zellhintergründen bündeln.
func (w *window) fastRoundRect(dst *ebiten.Image, x, y, wd, ht, rad float64, left, right bool, c color.RGBA) {
	r := int(math.Round(math.Min(rad, math.Min(wd, ht)/2)))
	if r < 1 || (!left && !right) {
		w.rect(dst, x, y, wd, ht, c)
		return
	}
	disc := w.disc(r)
	rf := float64(r)
	l, rr := 0.0, 0.0 // Breite der runden Seiten
	if left {
		l = rf
		w.rect(dst, x, y+rf, rf, ht-2*rf, c)
	}
	if right {
		rr = rf
		w.rect(dst, x+wd-rf, y+rf, rf, ht-2*rf, c)
	}
	w.rect(dst, x+l, y, wd-l-rr, ht, c)
	for _, q := range [4][4]float64{{0, 0, x, y}, {1, 0, x + wd - rf, y}, {0, 1, x, y + ht - rf}, {1, 1, x + wd - rf, y + ht - rf}} {
		if (q[0] == 0 && !left) || (q[0] == 1 && !right) {
			continue
		}
		sx, sy := int(q[0])*r, int(q[1])*r
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(q[2], q[3])
		op.ColorScale.ScaleWithColor(c)
		dst.DrawImage(disc.SubImage(image.Rect(sx, sy, sx+r, sy+r)).(*ebiten.Image), op)
	}
}

// disc: weißer Kreis (Durchmesser 2r) mit weicher Kante, je Radius einmal.
func (w *window) disc(r int) *ebiten.Image {
	if d, ok := w.discs[r]; ok {
		return d
	}
	if w.discs == nil || len(w.discs) > 64 {
		w.discs = map[int]*ebiten.Image{}
	}
	n := 2 * r
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	for py := 0; py < n; py++ {
		for px := 0; px < n; px++ {
			// Abdeckung per 4×4 Unterabtastung
			hit := 0
			for sy := 0; sy < 4; sy++ {
				for sx := 0; sx < 4; sx++ {
					dx := float64(px) + (float64(sx)+0.5)/4 - float64(r)
					dy := float64(py) + (float64(sy)+0.5)/4 - float64(r)
					if dx*dx+dy*dy <= float64(r*r) {
						hit++
					}
				}
			}
			a := uint8(hit * 255 / 16)
			img.SetRGBA(px, py, color.RGBA{a, a, a, a})
		}
	}
	d := ebiten.NewImageFromImage(img)
	w.discs[r] = d
	return d
}
