//go:build windows || darwin || linux

package gui

import (
	"image"
	"image/color"
	"math"
	"time"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/db9979/sshtermy/internal/gfx"
)

// Buchkleid (gfx.Layout.Tome): Fenster wie Seiten eines Regelbuchs. Grund aus
// Leder, Rahmen aus Bronze mit Eckbeschlägen, Knöpfe mit Metallkante. Die
// Zellen bleiben dieselben, nur Flächen und Linien sehen anders aus.

// tome: Gehört der Rahmen zum Buch? Meldungen und Menüs darüber behalten das
// übliche Kleid.
func tome(lay *gfx.Layout, x, y int) bool {
	if !lay.Tome {
		return false
	}
	for _, r := range lay.Over {
		if r.Has(x, y) {
			return false
		}
	}
	return true
}

// bronze: Metallton passend zur Rahmenfarbe des Farbschemas.
func bronze(fg color.RGBA) (lo, mid, hi color.RGBA) {
	mid = mix(fg, color.RGBA{0xb8, 0x8a, 0x48, 255}, 0.2)
	return mix(mid, color.RGBA{0x20, 0x12, 0x06, 255}, 0.35), mid, mix(mid, color.RGBA{0xff, 0xee, 0xc0, 255}, 0.45)
}

// leatherSize: Kantenlänge der Kachel in Bildpunkten.
const leatherSize = 256

// leatherTile: nahtlose Lederkörnung, schwarz und weiß mit wenig Deckkraft.
func leatherTile() *image.RGBA {
	const n = leatherSize
	at := func(x, y, step int, seed uint32) float64 { // Rasterrauschen, wiederholt sich nach n
		k := n / step
		h := func(i, j int) float64 {
			v := uint32((i%k+k)%k)*374761393 + uint32((j%k+k)%k)*668265263 + seed*2246822519
			v = (v ^ v>>13) * 1274126177
			return float64((v^v>>16)&0xffff) / 0xffff
		}
		i, j := x/step, y/step
		s := func(t float64) float64 { return t * t * (3 - 2*t) }
		fx, fy := s(float64(x%step)/float64(step)), s(float64(y%step)/float64(step))
		a := h(i, j)*(1-fx) + h(i+1, j)*fx
		b := h(i, j+1)*(1-fx) + h(i+1, j+1)*fx
		return a*(1-fy) + b*fy
	}
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := range n {
		for x := range n {
			v := 0.5*at(x, y, 64, 1) + 0.25*at(x, y, 16, 2) + 0.15*at(x, y, 4, 3) + 0.10*at(x, y, 2, 4) - 0.5
			a := uint8(math.Min(60, math.Abs(v)*150))
			c := color.RGBA{0, 0, 0, a}
			if v > 0 {
				a /= 3
				c = color.RGBA{a, uint8(int(a) * 9 / 10), uint8(int(a) * 7 / 10), a}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func bright(c color.RGBA) bool { return int(c.R)*3+int(c.G)*6+int(c.B) > 1280 }

// tomeGround: Seitengrund, etwas wärmer als der Grund des Farbschemas; helle
// Schemata werden Pergament.
func tomeGround(c color.RGBA) color.RGBA {
	if bright(c) {
		return mix(c, color.RGBA{0xd8, 0xb8, 0x7c, 255}, 0.75)
	}
	return mix(c, color.RGBA{0x6a, 0x42, 0x1e, 255}, 0.72)
}

// tomeFill: Grund einer Seite: Leder, zum Rand hin dunkler.
func (w *window) tomeFill(dst *ebiten.Image, l, t, r, b, rad float64, c color.RGBA) {
	roundRect(dst, l, t, r-l, b-t, rad, tomeGround(c))
	if w.leather == nil {
		w.leather = ebiten.NewImageFromImage(leatherTile())
	}
	in, grain := math.Round(w.scale), float32(1)
	if bright(c) {
		grain = 0.3 // Pergament
	}
	x0, y0, x1, y1 := float32(l+in), float32(t+in), float32(r-in), float32(b-in)
	v := func(x, y float32) ebiten.Vertex {
		return ebiten.Vertex{DstX: x, DstY: y, SrcX: x - x0, SrcY: y - y0, ColorR: grain, ColorG: grain, ColorB: grain, ColorA: grain}
	}
	dst.DrawTriangles([]ebiten.Vertex{v(x0, y0), v(x1, y0), v(x0, y1), v(x1, y1)}, []uint16{0, 1, 2, 1, 3, 2}, w.leather,
		&ebiten.DrawTrianglesOptions{Address: ebiten.AddressRepeat})

	// Abdunkeln am Rand
	d := float32(math.Min(math.Min(r-l, b-t)/3, 3*w.cellH))
	dark := func(x, y, a float32) ebiten.Vertex {
		return ebiten.Vertex{DstX: x, DstY: y, SrcX: 0.5, SrcY: 0.5, ColorA: a}
	}
	a := float32(0.30)
	if bright(c) {
		a = 0.10
	}
	vs := []ebiten.Vertex{
		dark(x0, y0, a), dark(x1, y0, a), dark(x1, y1, a), dark(x0, y1, a),
		dark(x0+d, y0+d, 0), dark(x1-d, y0+d, 0), dark(x1-d, y1-d, 0), dark(x0+d, y1-d, 0),
	}
	var is []uint16
	for i := range uint16(4) {
		j := (i + 1) % 4
		is = append(is, i, j, i+4, j, j+4, i+4)
	}
	dst.DrawTriangles(vs, is, w.white, &ebiten.DrawTrianglesOptions{})
}

// tomeFrame: Bronzerahmen mit Eckbeschlägen, Titel zwischen zwei Rauten.
func (w *window) tomeFrame(dst *ebiten.Image, f frameShape, l, t, r, b, rad float64, inner, fg color.RGBA, cx func(int) float64) {
	s := w.scale
	if f.y1-f.y0 < 4 { // kleiner Kasten: seine Farbe sagt etwas (Güte, Talent frei)
		strokeRoundRect(dst, l, t, r-l, b-t, rad, 3.4*s, color.RGBA{0, 0, 0, 0x60})
		strokeRoundRect(dst, l, t, r-l, b-t, rad, 1.6*s, fg)
		if n := len(f.title); n > 1 {
			w.rect(dst, cx(f.title[0]), t-3*s, float64(n)*w.cellW, 6*s, tomeGround(inner))
		}
		return
	}
	lo, mid, hi := bronze(fg)
	strokeRoundRect(dst, l, t, r-l, b-t, rad, 4.5*s, lo)
	strokeRoundRect(dst, l, t, r-l, b-t, rad, 2.2*s, mid)
	strokeRoundRect(dst, l-0.6*s, t-0.6*s, r-l+1.2*s, b-t+1.2*s, rad, 0.7*s, hi)
	if r-l > 8*w.cellW && b-t > 3*w.cellH {
		k := math.Min(w.cellH*0.62, 14*s)
		for _, c := range [][4]float64{{l, t, 1, 1}, {r, t, -1, 1}, {l, b, 1, -1}, {r, b, -1, -1}} {
			w.tomeCorner(dst, c[0], c[1], c[2], c[3], k, lo, mid, hi)
		}
	}
	// Titelschild auf der oberen Kante; seine Leerzeichen bleiben frei
	if n := len(f.title); n > 0 {
		x0, x1 := cx(f.title[0]), cx(f.title[n-1]+1)
		y, h := t-w.cellH/2, w.cellH
		roundRect(dst, x0-s, y, x1-x0+2*s, h, h*0.25, mix(inner, color.RGBA{0x6a, 0x42, 0x1e, 255}, 0.8))
		strokeRoundRect(dst, x0-s, y, x1-x0+2*s, h, h*0.25, 2.4*s, lo)
		strokeRoundRect(dst, x0-s, y, x1-x0+2*s, h, h*0.25, 1.1*s, mid)
		for _, x := range []float64{x0 - s, x1 + s} {
			diamond(dst, x, t, 4.4*s, lo)
			diamond(dst, x, t, 3.2*s, hi)
		}
	}
}

// tomeCorner: Beschlag auf der Ecke (x, y), dx/dy zeigen nach innen.
func (w *window) tomeCorner(dst *ebiten.Image, x, y, dx, dy, k float64, lo, mid, hi color.RGBA) {
	plate := func(k, o float64) *vector.Path {
		p := &vector.Path{}
		at := func(a, b float64) (float32, float32) { return float32(x + dx*a), float32(y + dy*b) }
		ax, ay := at(-o, -o)
		p.MoveTo(ax, ay)
		p.LineTo(at(k*1.9, -o))
		bx, by := at(k*1.1, o)
		ex, ey := at(k*0.55, k*0.55)
		p.QuadTo(bx, by, ex, ey)
		bx, by = at(o, k*1.1)
		ex, ey = at(-o, k*1.9)
		p.QuadTo(bx, by, ex, ey)
		p.Close()
		return p
	}
	fill := func(p *vector.Path, c color.RGBA) {
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(c)
		vector.FillPath(dst, p, nil, op)
	}
	s := w.scale
	fill(plate(k+1.5*s, 3.2*s), lo)
	fill(plate(k, 2*s), mid)
	diamond(dst, x+dx*k*0.16, y+dy*k*0.16, 2.6*s, lo) // Niete
	diamond(dst, x+dx*k*0.16, y+dy*k*0.16, 1.7*s, hi)
}

func diamond(dst *ebiten.Image, x, y, r float64, c color.RGBA) {
	p := &vector.Path{}
	p.MoveTo(float32(x), float32(y-r))
	p.LineTo(float32(x+r), float32(y))
	p.LineTo(float32(x), float32(y+r))
	p.LineTo(float32(x-r), float32(y))
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.FillPath(dst, p, nil, op)
}

// tomeButton: Metallkante um einen Knopf, oben Licht, unten Schatten.
func (w *window) tomeButton(dst *ebiten.Image, x, y, wd, ht, rad float64, bg color.RGBA) {
	s := math.Max(1, w.scale)
	_, mid, hi := bronze(bg)
	strokeRoundRect(dst, x+s/2, y+s/2, wd-s, ht-s, rad, s, mix(mid, bg, 0.6))
	w.rect(dst, x+rad, y+s, math.Max(0, wd-2*rad), math.Max(1, s/2), premul(color.RGBA{hi.R, hi.G, hi.B, 0x60}))
}

// tomeBack: gemalte Landschaft hinter den Fenstern, stark abgedunkelt zum
// Grund des Farbschemas hin (Text darauf bleibt lesbar).
func (w *window) tomeBack(dst *ebiten.Image, cells []uv.Cell, cw, ch int, pad float64, dFg, dBg color.RGBA) {
	const a = 0.34
	src := w.backScene(time.Now())
	if src == nil {
		img, id := gfx.Backdrop()
		if img == nil {
			return
		}
		if w.back == nil || w.backID != id {
			if w.back != nil {
				w.back.Deallocate()
			}
			w.back, w.backID = ebiten.NewImageFromImage(img), id
		}
		src = w.back
	}
	lay := gfx.CurrentLayout()
	b := src.Bounds()
	fw, fh := float64(cw)*w.cellW, float64(ch)*w.cellH
	k := math.Max(fw/float64(b.Dx()), fh/float64(b.Dy()))
	ox, oy := (float64(b.Dx())*k-fw)/2, (float64(b.Dy())*k-fh)/2
	var vs []ebiten.Vertex
	var is []uint16
	flush := func() {
		if len(is) > 0 {
			dst.DrawTriangles(vs, is, src, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear, ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha})
			vs, is = vs[:0], is[:0]
		}
	}
	quad := func(x0, x1, y int) {
		l, r, t := float64(x0)*w.cellW, float64(x1)*w.cellW, float64(y)*w.cellH
		n := uint16(len(vs))
		for _, p := range [4][2]float64{{l, t}, {r, t}, {l, t + w.cellH}, {r, t + w.cellH}} {
			vs = append(vs, ebiten.Vertex{DstX: float32(pad + p[0]), DstY: float32(pad + p[1]), SrcX: float32((p[0] + ox) / k), SrcY: float32((p[1] + oy) / k), ColorR: a, ColorG: a, ColorB: a, ColorA: a})
		}
		is = append(is, n, n+1, n+2, n+1, n+3, n+2)
	}
	for y := range ch {
		from := -1
		for x := 0; x <= cw; x++ {
			free := x < cw && tome(lay, x, y)
			if free {
				_, bg, _ := cellColors(&cells[y*cw+x].Style, dFg, dBg)
				free = bg == dBg
			}
			if free && from < 0 {
				from = x
			}
			if !free && from >= 0 {
				quad(from, x, y)
				from = -1
			}
		}
	}
	flush()
}
