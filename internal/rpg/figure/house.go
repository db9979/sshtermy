package figure

import "math"

// Häuser im Ortsplan: ein Feld ist eine Einheit breit, von vorn und steiler
// von oben gesehen als die Figuren, damit der Grundriss auf die Felder passt.

const (
	townPitch = 0.62
	houseDeep = 0.98 // halbe Tiefe
)

// Building malt ein Haus der Breite w (Felder). door ist die Tür, gemessen
// von der Mitte; front: Tür zum Betrachter, sonst liegt sie hinten.
func Building(kind string, w int, door float64, front bool, v int, px float64) Pic {
	o := building(kind, float64(w)/2-0.10, door, front, v)
	o.lift = mapLift
	img, x, y := o.render(view{yaw: 0, pitch: townPitch, px: px})
	return Pic{Img: img, X: x, Y: y}
}

// plan: Bauweise eines Hauses.
type plan struct {
	wall, tiles mat
	h, rh       float64 // halbe Wandhöhe je Haus, Dachhöhe
	thin        float64 // so viel schmaler als das Grundstück, je Seite
	beams       bool    // Fachwerk
	logs        bool    // Blockhaus
	gable       bool    // Zwerchgiebel zur Straße
	front       bool    // First quer zur Straße: der Giebel schaut her
	chimney     float64 // Schornstein bei dieser Breite (0: keiner)
}

func (p plan) floors() int { return max(1, int(p.h/0.42)) }

// homes: Wohnhäuser, keine zwei Nachbarn gleich.
var homes = []plan{
	{wall: m("#dcb878", stone), tiles: m("#7a3420", scale), h: 0.66, rh: 0.80, beams: true, gable: true, chimney: 0.5},
	{wall: m("#9a9488", stone), tiles: m("#b8964a", foliage), h: 0.48, rh: 1.20, chimney: -0.4},
	{wall: m("#7a5030", wood), tiles: m("#5c564c", scale), h: 0.54, rh: 0.74, thin: 0.15, logs: true, chimney: 0.6},
	{wall: m("#e8e4d8", stone), tiles: m("#34424e", scale), h: 0.94, rh: 1.30, thin: 0.35, beams: true, front: true, chimney: 0.45},
	{wall: m("#a8543c", stone), tiles: m("#3c5038", scale), h: 0.70, rh: 0.70, gable: true, chimney: -0.6},
	{wall: m("#a8b88c", stone), tiles: m("#94602c", scale), h: 0.52, rh: 1.50, beams: true, front: true, chimney: -0.5},
}

var plans = map[string]plan{
	"taverne":    {wall: m("#e0b464", stone), tiles: m("#8a3a1c", scale), h: 0.98, rh: 0.84, beams: true, gable: true, chimney: 0.6},
	"schmiede":   {wall: m("#5c5650", stone), tiles: m("#2c2a2c", scale), h: 0.52, rh: 0.66, chimney: -0.5},
	"laden":      {wall: m("#5c9088", stone), tiles: m("#c07838", scale), h: 0.80, rh: 1.10, thin: 0.20, front: true, chimney: 0.6},
	"tempel":     {wall: m("#dcd6c8", stone), tiles: m("#3c6484", scale), h: 0.90, rh: 0.72},
	"gildenhaus": {wall: m("#8c4a3c", stone), tiles: m("#2c3c4c", scale), h: 1.22, rh: 0.70, gable: true},
	"turm":       {wall: m("#746c8c", stone), tiles: m("#4a2c7c", scale), h: 0.40, rh: 0.50, thin: 0.55},
}

func building(kind string, w, door float64, front bool, v int) *model {
	o := &model{}
	q, ok := plans[kind]
	if !ok {
		q = homes[((v%len(homes))+len(homes))%len(homes)]
	}
	// schmalere Häuser rücken so weit, dass die Tür an ihrem Feld bleibt
	mid := 0.0
	if q.thin > 0 && w-q.thin > 1.2 {
		w -= q.thin
		mid = min(max(door*0.8, -q.thin), q.thin)
		door -= mid
	}
	q.build(o, kind, w, door, front, v)
	if mid != 0 {
		o.shift(V{mid, 0, 0})
	}
	return o
}

func (q plan) build(o *model, kind string, w, door float64, front bool, v int) {
	d, h := houseDeep, q.h
	wall, tiles, beam := q.wall, q.tiles, m("#4a3020", wood)
	wall.c = wall.c.mul(1.9) // die Vorderseite liegt im Schatten des Dachs
	lamp := mat{rgb{1.25, 0.82, 0.32}, glow}
	pane := m("#26343f", metal)
	o.next()
	o.box(V{0, h, 0}, V{0, 1, 0}, V{w, h, d}, 0.02, wall, 0)
	// Sockel aus Stein
	o.next()
	o.box(V{0, 0.07, 0}, V{0, 1, 0}, V{w + 0.03, 0.08, d + 0.03}, 0.02, m("#77716c", stone), 0)
	if q.beams {
		o.next()
		n := int(w*2/0.9) + 1
		for i := range n + 1 {
			x := -w + 2*w*float64(i)/float64(n)
			o.cone(V{x, 0.1, d + 0.01}, V{x, 2 * h, d + 0.01}, 0.045, 0.045, beam, 0)
		}
		for y := 0.66; y < 2*h; y += 0.66 {
			o.cone(V{-w, y, d + 0.01}, V{w, y, d + 0.01}, 0.040, 0.040, beam, 0)
		}
		o.cone(V{-w, 0.12, d + 0.005}, V{-w + 2*w/float64(n), 0.66, d + 0.005}, 0.032, 0.032, beam, 0)
		o.cone(V{w, 0.12, d + 0.005}, V{w - 2*w/float64(n), 0.66, d + 0.005}, 0.032, 0.032, beam, 0)
	}
	if q.logs {
		o.next()
		for y := 0.20; y < 2*h; y += 0.17 {
			o.cone(V{-w - 0.08, y, d}, V{w + 0.08, y, d}, 0.080, 0.080, wall, 0)
		}
	}
	// Tür und Fenster
	if front {
		o.next()
		o.box(V{door, 0.36, d + 0.03}, V{0, 1, 0}, V{0.24, 0.36, 0.05}, 0.02, m("#4a2f1f", wood), 0)
		o.next()
		o.ball(V{door + 0.14, 0.36, d + 0.09}, V{0.03, 0.03, 0.03}, gold, 0)
		o.next()
		o.box(V{door, 0.03, d + 0.16}, V{0, 1, 0}, V{0.32, 0.04, 0.14}, 0.02, m("#8a847c", stone), 0)
	}
	step := 0.95
	if kind == "laden" || kind == "gildenhaus" {
		step = 0.72
	}
	for f := range q.floors() {
		y := (float64(f) + 0.58) * 2 * h / float64(q.floors())
		n := 0
		for x := -w + 0.5; x < w-0.3; x += step {
			n++
			if f == 0 && (front && x > door-0.5 && x < door+0.5 || kind == "tempel") {
				continue
			}
			k := pane
			if (n*3+f*5+v)%4 != 0 {
				k = lamp
			}
			o.next()
			o.box(V{x, y, d + 0.03}, V{0, 1, 0}, V{0.16, 0.17, 0.03}, 0.01, k, 0)
			o.next()
			o.cone(V{x, y - 0.17, d + 0.07}, V{x, y + 0.17, d + 0.07}, 0.018, 0.018, beam, 0)
			o.cone(V{x - 0.17, y, d + 0.07}, V{x + 0.17, y, d + 0.07}, 0.018, 0.018, beam, 0)
			if !q.logs && !q.beams && kind == "haus" { // Läden
				o.next()
				for _, s := range []float64{-1, 1} {
					o.box(V{x + 0.24*s, y, d + 0.02}, V{0, 1, 0}, V{0.07, 0.18, 0.02}, 0.01, m("#4c6c4a", wood), 0)
				}
			}
		}
	}
	rh := q.rh
	switch {
	case kind == "turm":
	case q.front:
		y, wide := 2*h-0.02, w+0.14
		o.next()
		for i := range 16 { // bleibt überall unter dem Dach
			t := float64(i) / 16
			o.box(V{0, y + rh*(t+0.03), 0}, V{0, 1, 0}, V{w * (1 - t - 0.06), rh * 0.034, d}, 0.005, wall, 0)
		}
		for _, s := range []float64{1, -1} {
			o.next()
			b := o.box(V{s * wide / 2, y + rh/2 + 0.03, 0.04}, V{-s * wide, rh, 0}, V{d + 0.10, math.Hypot(wide, rh) / 2, 0.035}, 0.01, tiles, 0)
			b.front = V{s * rh, wide, 0}
			o.next()
			o.cone(V{s * wide, y, d + 0.13}, V{0, y + rh + 0.03, d + 0.13}, 0.045, 0.045, beam, 0)
		}
		o.next()
		o.box(V{0, y + rh*0.36, d + 0.02}, V{0, 1, 0}, V{0.19, 0.20, 0.03}, 0.01, lamp, 0)
		o.next()
		o.cone(V{0, y + rh*0.36 - 0.2, d + 0.06}, V{0, y + rh*0.36 + 0.2, d + 0.06}, 0.018, 0.018, beam, 0)
	default:
		roof(o, 2*h-0.02, w+0.12, d+0.09, rh, tiles)
		o.next()
		o.cone(V{-w - 0.14, 2*h - 0.06 + rh, 0}, V{w + 0.14, 2*h - 0.06 + rh, 0}, 0.05, 0.05, mat{tiles.c.mul(0.75), wood}, 0)
	}
	// Zwerchgiebel zur Straße: bricht die lange Dachfläche
	gable := func(x, g float64) {
		y, z := 2*h-0.10, d+0.02
		o.next()
		for i := range 6 {
			t := float64(i) / 6
			o.box(V{x, y + g*0.95*(t+0.08), z - 0.45}, V{0, 1, 0}, V{g * (1 - t), g * 0.09, 0.45}, 0.005, wall, 0)
		}
		for _, s := range []float64{1, -1} {
			o.next()
			b := o.box(V{x + s*g*0.56, y + g*0.50, z - 0.42}, V{-s, 1, 0}, V{g * 0.80, g * 0.80, 0.03}, 0.01, tiles, 0)
			b.front = V{s, 1, 0}
			b.s = V{0.52, g * 0.80, 0.03}
		}
		o.next()
		o.box(V{x, y + g*0.30, z + 0.01}, V{0, 1, 0}, V{0.13, 0.15, 0.02}, 0.01, lamp, 0)
		o.next()
		o.cone(V{x, y + g*0.30 - 0.15, z + 0.04}, V{x, y + g*0.30 + 0.15, z + 0.04}, 0.016, 0.016, beam, 0)
	}
	switch {
	case q.gable && kind == "gildenhaus":
		gable(0, 0.62)
	case q.gable && front:
		gable(door, 0.55)
	case q.gable:
		gable(-w*0.45, 0.50)
	}
	top := 2*h + rh
	if q.chimney != 0 {
		x, wide := w*q.chimney, 0.17
		c := m("#1c1818", stone)
		if kind == "schmiede" { // die Esse: breit und glühend
			c, wide = mat{rgb{2.0, 0.6, 0.12}, glow}, 0.27
		}
		o.next()
		o.box(V{x, top - 0.1, -0.35}, V{0, 1, 0}, V{wide, 0.42 + wide*0.4, wide}, 0.02, m("#6f686a", stone), 0)
		o.next()
		o.box(V{x, top + 0.32 + wide*0.4, -0.35}, V{0, 1, 0}, V{wide * 0.65, 0.02, wide * 0.65}, 0.01, c, 0)
	}
	side := door + 0.62
	if side > w-0.2 {
		side = door - 0.62
	}
	switch kind {
	case "taverne": // Balkon über der Tür, Schild und Fass
		o.next()
		o.box(V{0, 0.96, d + 0.20}, V{0, 1, 0}, V{w * 0.8, 0.035, 0.22}, 0.01, oak, 0)
		o.next()
		o.cone(V{-w * 0.8, 1.22, d + 0.40}, V{w * 0.8, 1.22, d + 0.40}, 0.03, 0.03, beam, 0)
		for i := range 9 {
			x := w * 0.8 * (float64(i)/4 - 1)
			o.cone(V{x, 0.97, d + 0.40}, V{x, 1.22, d + 0.40}, 0.022, 0.022, beam, 0)
		}
		o.next()
		o.cone(V{side, 0.88, d}, V{side, 0.88, d + 0.52}, 0.03, 0.03, iron, 0)
		o.next()
		o.box(V{side, 0.64, d + 0.46}, V{0, 1, 0}, V{0.20, 0.18, 0.03}, 0.02, m("#c89040", wood), 0)
		o.next()
		o.cone(V{-w + 0.3, 0, d + 0.3}, V{-w + 0.3, 0.42, d + 0.3}, 0.17, 0.17, oak, 0)
		o.ring(V{-w + 0.3, 0.12, d + 0.3}, V{0, 1, 0}, 0.175, 0.018, iron, 0)
		o.ring(V{-w + 0.3, 0.32, d + 0.3}, V{0, 1, 0}, 0.175, 0.018, iron, 0)
	case "schmiede": // offene Werkstatt neben der Tür: Feuer unter der Traufe
		x := -w * 0.5
		if door < 0 {
			x = w * 0.5
		}
		o.next()
		o.box(V{x, 0.40, d + 0.02}, V{0, 1, 0}, V{0.46, 0.38, 0.03}, 0.01, m("#120c0a", stone), 0)
		o.next()
		o.box(V{x, 0.22, d + 0.06}, V{0, 1, 0}, V{0.30, 0.12, 0.03}, 0.01, mat{rgb{2.2, 0.7, 0.12}, glow}, 0)
		for _, s := range []float64{-1, 1} {
			o.next()
			o.cone(V{x + s*0.5, 0, d + 0.42}, V{x + s*0.5, 0.82, d + 0.42}, 0.04, 0.04, oak, 0)
		}
		o.next()
		o.box(V{x, 0.90, d + 0.24}, V{0, 1, 0.35}, V{0.60, 0.03, 0.30}, 0.01, tiles, 0)
		o.next()
		o.box(V{side, 0.16, d + 0.35}, V{0, 1, 0}, V{0.12, 0.16, 0.12}, 0.02, oak, 0)
		o.next()
		o.box(V{side, 0.38, d + 0.35}, V{0, 1, 0}, V{0.24, 0.07, 0.10}, 0.02, iron, 0)
	case "laden":
		o.next() // Markise über die ganze Breite
		n := int(w * 2 / 0.25)
		for i := range n {
			c := m("#b83a30", cloth)
			if i%2 == 1 {
				c = m("#ece4d0", cloth)
			}
			o.box(V{-w + 0.125 + 2*w*float64(i)/float64(n), 0.86, d + 0.26}, V{0, 0.75, 0.66}, V{0.125, 0.03, 0.30}, 0.01, c, 0).front = V{0, -0.66, 0.75}
		}
		o.next()
		o.box(V{side, 0.14, d + 0.34}, V{0, 1, 0}, V{0.20, 0.14, 0.16}, 0.02, oak, 0)
		o.next()
		for i := range 4 {
			o.ball(V{side - 0.11 + 0.075*float64(i), 0.30, d + 0.34}, V{0.05, 0.05, 0.05}, m("#b84a30", skin), 0)
		}
	case "tempel": // Säulen und Glockenturm
		n := int(w / 0.5)
		for i := range n + 1 {
			x := -w + 0.12 + (2*w-0.24)*float64(i)/float64(n)
			if front && x > door-0.32 && x < door+0.32 {
				continue
			}
			o.next()
			o.cone(V{x, 0.05, d + 0.22}, V{x, 2*h - 0.06, d + 0.22}, 0.10, 0.085, wall, 0)
		}
		o.next()
		o.box(V{0, 2*h - 0.02, d + 0.14}, V{0, 1, 0}, V{w + 0.06, 0.07, 0.24}, 0.01, wall, 0)
		o.next()
		o.box(V{0, top + 0.20, 0.1}, V{0, 1, 0}, V{0.34, 0.62, 0.34}, 0.02, wall, 0)
		o.next()
		o.cone(V{0, top + 0.80, 0.1}, V{0, top + 2.05, 0.1}, 0.44, 0.02, tiles, 0)
		o.next()
		o.ball(V{0, top + 2.08, 0.1}, V{0.08, 0.08, 0.08}, gold, 0)
		o.next()
		o.ball(V{0, top + 0.38, 0.45}, V{0.14, 0.19, 0.03}, lamp, 0)
	case "turm": // schlanker Rundturm auf breitem Sockel
		o.next()
		o.box(V{0, 2*h + 0.03, 0}, V{0, 1, 0}, V{w + 0.08, 0.06, d + 0.08}, 0.02, m("#5c5470", stone), 0)
		o.next()
		o.cone(V{0, 0.4, 0}, V{0, 3.1, 0}, 0.80, 0.62, wall, 0)
		o.next()
		o.cut(V{0, 3.0, 0}, V{0, 3.35, 0}, 0.66, 0.84, 24, wall, 0)
		o.next()
		o.cone(V{0, 3.35, 0}, V{0, 5.1, 0}, 0.94, 0.02, tiles, 0)
		o.next()
		o.ball(V{0, 5.16, 0}, V{0.11, 0.11, 0.11}, mat{rgb{0.7, 0.55, 1.8}, glow}, 0)
		for i, y := range []float64{1.35, 2.05, 2.75} {
			o.next()
			o.ball(V{0.22 * float64(i-1), y, 0.72 - 0.03*float64(i)}, V{0.10, 0.17, 0.05}, mat{rgb{0.7, 0.55, 1.6}, glow}, 0)
		}
	case "gildenhaus": // Ecktürme, Banner und Fahne
		for _, s := range []float64{-1, 1} {
			o.next()
			o.cone(V{s * (w - 0.10), 0, d - 0.12}, V{s * (w - 0.10), 2*h + 0.35, d - 0.12}, 0.34, 0.32, wall, 0)
			o.next()
			o.cone(V{s * (w - 0.10), 2*h + 0.35, d - 0.12}, V{s * (w - 0.10), 2*h + 1.25, d - 0.12}, 0.44, 0.02, tiles, 0)
			o.next()
			o.box(V{s * (w - 0.72), 1.05, d + 0.08}, V{0, 1, 0}, V{0.15, 0.46, 0.015}, 0.01, m("#2f5f9a", cloth), 0)
		}
		o.next()
		o.cone(V{0, top, 0}, V{0, top + 0.9, 0}, 0.03, 0.02, oak, 0)
		o.next()
		o.box(V{0.27, top + 0.72, 0}, V{0, 1, 0}, V{0.25, 0.15, 0.015}, 0.01, m("#d0a030", cloth), 0)
	}
}

// shift verschiebt alles, was schon da ist.
func (o *model) shift(d V) {
	for i := range o.ps {
		o.ps[i].a, o.ps[i].b = o.ps[i].a.add(d), o.ps[i].b.add(d)
	}
}
