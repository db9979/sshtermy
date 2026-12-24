package scene

import (
	"image"
	"image/color"
	"math"

	"github.com/db9979/sshtermy/internal/rpg/figure"
	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// Zeichenansicht: jedes Feld ist ein kleines Bild aus 16 × 24 Punkten in zwei
// Farben auf dunklem Grund. Die Figuren und Dinge entstehen aus den gemalten
// Bildern, so passt alles zusammen und jedes neue Bild hat gleich sein Zeichen.

const (
	mosW = 16
	mosH = 24
)

// mosaic: 0 = Grund, 1 = Hauptfarbe, 2 = zweite Farbe.
type mosaic struct {
	px     [mosH][mosW]uint8
	c1, c2 inkID
}

type inkID uint8

// Die Farben der Zeichenansicht. Alles, was darin vorkommt, hat eine davon.
const (
	inkGround inkID = iota // Grund
	inkDim                 // gesehen, aber gerade nicht im Blick
	inkRust
	inkRed
	inkOrange
	inkAmber
	inkBrown
	inkYellow
	inkMoss
	inkGreen
	inkBlue
	inkSky
	inkTeal
	inkIce
	inkPurple
	inkPink
	inkGrey
	inkWhite
	numInks
)

var inks = [numInks]color.NRGBA{
	inkGround: {0x0f, 0x33, 0x33, 255}, inkDim: {0x1f, 0x58, 0x56, 255},
	inkRust: {0xa8, 0x4c, 0x30, 255}, inkRed: {0xd8, 0x44, 0x20, 255}, inkOrange: {0xf0, 0x68, 0x28, 255}, inkAmber: {0xe8, 0xa0, 0x20, 255},
	inkBrown: {0x98, 0x84, 0x60, 255}, inkYellow: {0xd0, 0xc0, 0x48, 255}, inkMoss: {0x1c, 0x90, 0x2c, 255}, inkGreen: {0x38, 0xc0, 0x40, 255},
	inkBlue: {0x20, 0x58, 0xc0, 255}, inkSky: {0x30, 0x98, 0xf0, 255}, inkTeal: {0x40, 0xa4, 0xb8, 255}, inkIce: {0x80, 0xc4, 0xd4, 255},
	inkPurple: {0xac, 0x58, 0xd0, 255}, inkPink: {0xd8, 0x64, 0xd0, 255}, inkGrey: {0xb0, 0xc8, 0xc0, 255}, inkWhite: {0xff, 0xff, 0xff, 255},
}

func (i inkID) col() col { return toCol(color.RGBA{inks[i].R, inks[i].G, inks[i].B, 255}) }

func hls(c col) (h, l, s float64) {
	hi, lo := float64(max(c.r, c.g, c.b)), float64(min(c.r, c.g, c.b))
	l = (hi + lo) / 2
	d := hi - lo
	if d < 1e-6 {
		return 0, l, 0
	}
	if s = d / (hi + lo); l > 0.5 {
		s = d / (2 - hi - lo)
	}
	switch float32(hi) {
	case c.r:
		h = math.Mod(float64(c.g-c.b)/d+6, 6)
	case c.g:
		h = float64(c.b-c.r)/d + 2
	default:
		h = float64(c.r-c.g)/d + 4
	}
	return h / 6, l, s
}

// inkFor: die nächste Farbe der Palette, not ausgenommen.
func inkFor(c col, not inkID) inkID {
	h, l, s := hls(c)
	best, at := math.Inf(1), inkGrey
	for i := inkRust; i < numInks; i++ {
		if i == not {
			continue
		}
		ih, il, is := hls(i.col())
		dh := math.Abs(h - ih)
		dh = min(dh, 1-dh)
		if d := dh*6*min(s*1.6, 1) + math.Abs(s-is)*0.9 + math.Abs(l-il)*0.6; d < best {
			best, at = d, i
		}
	}
	return at
}

// kin: Farben, die nebeneinander kaum zu unterscheiden sind.
var kin = map[inkID]inkID{inkPurple: inkPink, inkPink: inkPurple, inkMoss: inkGreen, inkGreen: inkMoss, inkRust: inkRed, inkRed: inkRust,
	inkTeal: inkIce, inkIce: inkTeal, inkGrey: inkWhite, inkAmber: inkYellow, inkYellow: inkAmber, inkOrange: inkRed}

// partner: zweite Farbe, die sich von der ersten abhebt.
func partner(c col, first inkID) inkID {
	at := inkFor(c, first)
	if kin[first] == at || at == inkOrange && first == inkRed {
		switch first {
		case inkGrey, inkIce, inkTeal:
			return inkBrown
		case inkAmber, inkYellow:
			return inkBrown
		}
		return inkGrey
	}
	return at
}

// wallInk: Farbe einer Mauer. Fast graue Steine werden grau, nicht bunt.
func wallInk(c col) inkID {
	if h, _, s := hls(c); s < 0.24 {
		if h > 0.04 && h < 0.2 && s > 0.08 {
			return inkBrown
		}
		return inkGrey
	}
	return inkFor(c.mul(0.745/max(c.r, c.g, c.b, 0.05)), inkGround)
}

// mosaicOf: Bild auf 16 × 24 Punkte und zwei Farben gebracht. Der Umriss
// kommt aus der Deckkraft, dunkle Falten und Ränder werden zu Grund.
func mosaicOf(img *image.NRGBA) mosaic {
	var m mosaic
	b := solid2D(img)
	if b.Empty() {
		return m
	}
	k := min(float64(mosW)/float64(b.Dx()), float64(mosH)/float64(b.Dy()))
	w, h := max(int(float64(b.Dx())*k+0.5), 1), max(int(float64(b.Dy())*k+0.5), 1)
	var on [mosH][mosW]bool
	var cs [mosH][mosW]col
	var ls [mosH][mosW]float64
	n := 0
	for y := range h {
		for x := range w {
			x0, x1 := b.Min.X+x*b.Dx()/w, b.Min.X+max((x+1)*b.Dx()/w, x*b.Dx()/w+1)
			y0, y1 := b.Min.Y+y*b.Dy()/h, b.Min.Y+max((y+1)*b.Dy()/h, y*b.Dy()/h+1)
			var r, g, bl, a, cnt float64
			for j := y0; j < y1; j++ {
				for i := x0; i < x1; i++ {
					c := img.NRGBAAt(i, j)
					q := float64(c.A) / 255
					r, g, bl, a, cnt = r+float64(c.R)*q, g+float64(c.G)*q, bl+float64(c.B)*q, a+q, cnt+1
				}
			}
			if a/max(cnt, 1) <= 0.42 {
				continue
			}
			c := col{float32(r / a / 255), float32(g / a / 255), float32(bl / a / 255)}
			on[y][x], cs[y][x] = true, c
			ls[y][x] = float64(c.r)*0.3 + float64(c.g)*0.59 + float64(c.b)*0.11
			n++
		}
	}
	if n == 0 {
		return m
	}
	// zwei Farbgruppen, Helligkeit zählt weniger als der Farbton
	feat := func(c col) [3]float64 {
		q := 0.63 / max(float64(max(c.r, c.g, c.b)), 0.16)
		return [3]float64{float64(c.r) * (q + 0.35), float64(c.g) * (q + 0.35), float64(c.b) * (q + 0.35)}
	}
	dist := func(a, b [3]float64) float64 {
		return (a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2])
	}
	var mid [2][3]float64
	lo, hi := math.Inf(1), math.Inf(-1)
	each := func(fn func(x, y int)) {
		for y := range h {
			for x := range w {
				if on[y][x] {
					fn(x, y)
				}
			}
		}
	}
	each(func(x, y int) {
		f := feat(cs[y][x])
		s := f[0] + f[1] + f[2]
		if s < lo {
			lo, mid[0] = s, f
		}
		if s > hi {
			hi, mid[1] = s, f
		}
	})
	var lab [mosH][mosW]uint8
	for range 12 {
		var sum [2][3]float64
		var cnt [2]float64
		each(func(x, y int) {
			f, g := feat(cs[y][x]), uint8(0)
			if dist(f, mid[1]) < dist(f, mid[0]) {
				g = 1
			}
			lab[y][x] = g
			cnt[g]++
			for i := range 3 {
				sum[g][i] += f[i]
			}
		})
		for g := range 2 {
			if cnt[g] > 0 {
				mid[g] = [3]float64{sum[g][0] / cnt[g], sum[g][1] / cnt[g], sum[g][2] / cnt[g]}
			}
		}
	}
	// Farbe einer Gruppe: ihre hellere Hälfte, kräftig gemacht
	tone := func(g uint8) (col, int) {
		var avg float64
		k := 0
		each(func(x, y int) {
			if lab[y][x] == g {
				avg += ls[y][x]
				k++
			}
		})
		var c col
		q := float32(0)
		each(func(x, y int) {
			if lab[y][x] == g && ls[y][x]*float64(k) >= avg-1e-9 {
				p := cs[y][x]
				c, q = col{c.r + p.r, c.g + p.g, c.b + p.b}, q+1
			}
		})
		if q == 0 {
			return col{1, 1, 1}, 0
		}
		c = c.mul(1 / q)
		return c.mul(0.745 / max(c.r, c.g, c.b, 0.02)), k
	}
	c0, n0 := tone(0)
	c1, n1 := tone(1)
	main := uint8(0)
	if n1 > n0 {
		c0, c1, main = c1, c0, 1
	}
	m.c1 = inkFor(c0, inkGround)
	m.c2 = partner(c1.mul(1.15), m.c1)
	// Falten: dunkler als die Umgebung
	ox, oy := (mosW-w)/2, mosH-h
	near := func(x, y int) float64 {
		var s, q float64
		for j := max(y-4, 0); j <= min(y+4, h-1); j++ {
			for i := max(x-4, 0); i <= min(x+4, w-1); i++ {
				if on[j][i] {
					g := math.Exp(-float64((i-x)*(i-x)+(j-y)*(j-y)) / 9)
					s, q = s+ls[j][i]*g, q+g
				}
			}
		}
		return s / q
	}
	each(func(x, y int) {
		v := uint8(1)
		if lab[y][x] != main {
			v = 2
		}
		edge := x == 0 || y == 0 || x == w-1 || y == h-1 || !on[y-1][x] || !on[y+1][x] || !on[y][x-1] || !on[y][x+1]
		if ls[y][x]-near(x, y) < -0.035 {
			if v = 0; edge { // der Umriss bleibt ganz
				v = 1
			}
		}
		m.px[oy+y][ox+x] = v
	})
	return m
}

// dyes: feste Farben, wo die gemalten nicht deutlich genug sind.
var dyes = map[string][2]inkID{
	"fels": {inkGrey, inkBrown}, "stein": {inkGrey, inkBrown}, "berg": {inkGrey, inkBrown}, "schneeberg": {inkGrey, inkWhite},
	"huegel": {inkBrown, inkMoss}, "busch": {inkMoss, inkGreen}, "schilf": {inkMoss, inkYellow}, "beet": {inkMoss, inkRust},
	"truhe": {inkBrown, inkAmber}, "treppe_hinab": {inkGrey, inkYellow}, "treppe_hinauf": {inkGrey, inkYellow},
	"brunnen": {inkGrey, inkSky}, "knochen": {inkGrey, inkWhite}, "laterne": {inkBrown, inkYellow}, "fackel": {inkBrown, inkOrange},
	"schrein": {inkGrey, inkSky}, "raetsel": {inkGrey, inkPurple}, "altar": {inkGrey, inkRed}, "haus": {inkBrown, inkRust}, "turm": {inkGrey, inkAmber},
	"ruine": {inkGrey, inkMoss}, "sockel_zu": {inkBrown, inkGrey}, "sockel_leer": {inkBrown, inkGrey}, "heu": {inkYellow, inkAmber},
	"regal": {inkBrown, inkAmber}, "tisch": {inkBrown, inkAmber}, "bank": {inkBrown, inkAmber}, "stuhl": {inkBrown, inkAmber}, "kiste": {inkBrown, inkAmber}, "zaun": {inkBrown, inkRust},
}

// crowns: Bäume haben eine Krone und einen Stamm.
var crowns = map[string][2]inkID{
	"laubbaum": {inkMoss, inkGreen}, "tanne": {inkMoss, inkTeal}, "herbstbaum": {inkRust, inkAmber}, "schneebaum": {inkGrey, inkWhite}, "schneetanne": {inkTeal, inkWhite},
}

// thingMosaic: Zeichen eines Dings (Bäume, Möbel, Häuser …).
func thingMosaic(fig string, v int) mosaic {
	if m, ok := drawnMosaics[fig]; ok {
		return m
	}
	name := landPic(fig, v)
	var img *image.NRGBA
	if name != "" {
		img = paint.Fit(name, mosW*8, mosH*8)
	}
	if img == nil {
		t, ok := figure.Thing(fig, v, mosH*4)
		if !ok {
			t, _ = figure.Thing("fels", v, mosH*4)
		}
		img = t.Img
	}
	m := mosaicOf(img)
	if c, ok := dyes[fig]; ok {
		m.c1, m.c2 = c[0], c[1]
	}
	if c, ok := crowns[fig]; ok {
		m.c1, m.c2 = c[0], c[1]
		low := false
		for y := range mosH { // unten der Stamm: schmale Zeilen in der zweiten Farbe
			n := 0
			for x := range mosW {
				n += int(b2f(m.px[y][x] > 0))
			}
			low = low || y > mosH*6/10 && n > 0 && n <= 6
			for x := range mosW {
				if m.px[y][x] == 0 {
					continue
				}
				m.px[y][x] = 1
				if low {
					m.px[y][x] = 3
				} else if hash(x+v*17, y, 131) > 0.80 {
					m.px[y][x] = 2
				}
			}
		}
	}
	return m
}

// actorMosaic: Zeichen einer Figur.
func actorMosaic(a *Actor) mosaic {
	if name := cutout(a); name != "" {
		if img := paint.Fit(name, mosW*8, mosH*8); img != nil {
			return mosaicOf(img)
		}
	}
	if a.Look != nil {
		return mosaicOf(figure.Hero(*a.Look, mosH*4, false, figure.Pose{}).Img)
	}
	p, ok := figure.Enemy(a.Fig, mosH*4, false, figure.Pose{})
	if !ok {
		p, _ = figure.Enemy("schatten", mosH*4, false, figure.Pose{})
	}
	return mosaicOf(p.Img)
}

// drawnMosaics: von Hand gesetzte Zeichen.
var drawnMosaics = map[string]mosaic{
	"fass":   handMosaic(inkBrown, inkAmber, "................", "................", "................", "................", "................", "................", "................", "....11111111....", "...1222222221...", "...1122222211...", "..111111111111..", "..222222222222..", "..11.111.11.11..", ".111.111.11.111.", ".111.111.11.111.", ".111.111.11.111.", ".111.111.11.111.", "..11.111.11.11..", "..222222222222..", "..11.111.11.11..", "...1.111.11.1...", "...1111111111...", "................", "................"),
	"banner": handMosaic(inkRed, inkYellow, "................", ".22222222222222.", "..1..........1..", "..111111111111..", "..111111111111..", "..111111111111..", "..111112211111..", "..111122221111..", "..111222222111..", "..112222222211..", "..111222222111..", "..111122221111..", "..111112211111..", "..111112211111..", "..111111111111..", "..111111111111..", "..111111111111..", "..111111111111..", "..1111.11.1111..", "..111..11..111..", "..11...11...11..", "..1....11....1..", "................", "................"),
	"tuer": handMosaic(inkBrown, inkAmber,
		"................", "................", "..111111111111..", ".11111111111111.", ".11..........11.", ".11.11.11.11.11.", ".11.11.11.11.11.", ".11.11.11.11.11.",
		".11.11.11.11.11.", ".11.11.11.11.11.", ".11..........11.", ".11.11.11.22.11.", ".11.11.11.22.11.", ".11.11.11.11.11.", ".11.11.11.11.11.", ".11.11.11.11.11.",
		".11..........11.", ".11.11.11.11.11.", ".11.11.11.11.11.", ".11.11.11.11.11.", ".11.11.11.11.11.", ".11.11.11.11.11.", ".11111111111111.", "................"),
	"flamme": handMosaic(inkOrange, inkYellow,
		"................", "................", ".......1........", ".......11.......", "......111..1....", "...1..1111.1....", "...1.11111.11...", "...11111.1111...",
		"..1111111111.1..", "..11.1111111.1..", ".1111112111111..", ".1111122211111..", ".1111222211111..", ".11.12222.1111..", ".111122222.111..", "..11.222221111..",
		"..1112222211.1..", "...1112221111...", "...1111211111...", "....11111111....", "......1111......", "................", "................", "................"),
	"funke": handMosaic(inkWhite, inkYellow,
		"................", "................", "................", "................", "................", "................", ".......1........", ".......1........",
		"....1..1..1.....", ".....1.2.1......", "......222.......", "..1112222211.1..", "......222.......", ".....1.2.1......", "....1..1..1.....", ".......1........",
		".......1........", "................", "................", "................", "................", "................", "................", "................"),
}

func handMosaic(c1, c2 inkID, rows ...string) mosaic {
	m := mosaic{c1: c1, c2: c2}
	for y, r := range rows {
		for x := range min(len(r), mosW) {
			switch r[x] {
			case '1':
				m.px[y][x] = 1
			case '2':
				m.px[y][x] = 2
			}
		}
	}
	return m
}

// draw malt das Zeichen w × h groß. Ganze Felder (fill) werden gezogen, damit
// Mauern lückenlos sind, Figuren behalten ihre Form und stehen unten.
func (m *mosaic) draw(w, h int, c1, c2 inkID, fill bool) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	kx, ky := float64(w)/mosW, float64(h)/mosH
	ox, oy := 0.0, 0.0
	if !fill {
		k := min(kx, ky)
		if kx < ky { // schmale Felder: etwas strecken statt klein werden
			ky = min(ky, kx*1.12)
		} else {
			kx = k
		}
		ox, oy = math.Round((float64(w)-kx*mosW)/2), math.Round(float64(h)-ky*mosH)
	}
	pal := [4]color.NRGBA{{}, inks[c1], inks[c2], inks[inkBrown]}
	if c1 == inkDim {
		pal[3] = inks[inkDim]
	}
	for y := range h {
		v := (float64(y) - oy) / ky
		for x := range w {
			u := (float64(x) - ox) / kx
			if u < 0 || v < 0 || u >= mosW || v >= mosH {
				continue
			}
			// Kanten zwischen zwei Punkten anteilig mischen, sonst sind sie ungleich breit
			var r, g, b, a float64
			for _, q := range spans(v, 1/ky, mosH) {
				for _, p := range spans(u, 1/kx, mosW) {
					c := pal[m.px[q.at][p.at]]
					t := q.n * p.n * float64(c.A) / 255
					r, g, b, a = r+float64(c.R)*t, g+float64(c.G)*t, b+float64(c.B)*t, a+t
				}
			}
			if a > 0 {
				img.SetNRGBA(x, y, color.NRGBA{uint8(r/a + 0.5), uint8(g/a + 0.5), uint8(b/a + 0.5), uint8(min(a, 1)*255 + 0.5)})
			}
		}
	}
	return img
}

type span struct {
	at int
	n  float64
}

// spans: welche der n Punkte eine Strecke der Länge d ab u wie weit bedeckt.
func spans(u, d float64, n int) []span {
	i := int(u)
	if e := float64(i + 1); u+d > e+1e-9 && i+1 < n && d <= 1 {
		q := (e - u) / d
		return []span{{i, q}, {i + 1, 1 - q}}
	}
	return []span{{i, 1}}
}
