package scene

import (
	"image"
	"math"

	"github.com/db9979/sshtermy/internal/rpg/paint"
)

// Dinge stehen auf dem Boden: ihr Schatten folgt der Unterkante des Bildes,
// auch zwischen Tischbeinen, statt als Fleck daneben zu liegen.

// shade: Bodenschatten eines Bildes in einem Viertel seiner Größe.
type shade struct {
	img  *image.NRGBA
	x, y float64 // Mitte gegen die Mitte des Bildes, in dessen Punkten
	w, h float64
}

const shadeStep = 4

// sole: tiefster deckender Punkt je Spalte (−1: keiner).
func sole(img *image.NRGBA) []int {
	b := img.Bounds()
	out := make([]int, b.Dx())
	for x := range out {
		out[x] = -1
		for y := b.Dy() - 1; y >= 0; y-- {
			if img.Pix[img.PixOffset(b.Min.X+x, b.Min.Y+y)+3] > 110 {
				out[x] = y
				break
			}
		}
	}
	return out
}

// hull: untere Hülle der Standfläche, von Spalte x0 bis x1. Was weit über
// dem Boden endet (Krone, Schild), gehört nicht dazu.
func hull(low []int) (x0, x1 int, y []float64) {
	deep := -1
	for _, v := range low {
		deep = max(deep, v)
	}
	if deep < 0 {
		return 0, -1, nil
	}
	reach := max(len(low)*45/100, 2)
	var pts [][2]int
	for x, v := range low {
		if v < 0 || deep-v > reach {
			continue
		}
		p := [2]int{x, v}
		for len(pts) > 1 { // nur was nach unten vorsteht
			a, b := pts[len(pts)-2], pts[len(pts)-1]
			if (b[0]-a[0])*(p[1]-a[1])-(b[1]-a[1])*(p[0]-a[0]) < 0 {
				break
			}
			pts = pts[:len(pts)-1]
		}
		pts = append(pts, p)
	}
	x0, x1 = pts[0][0], pts[len(pts)-1][0]
	y = make([]float64, x1-x0+1)
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		for x := a[0]; x <= b[0]; x++ {
			y[x-x0] = float64(a[1]) + float64((b[1]-a[1])*(x-a[0]))/float64(b[0]-a[0])
		}
	}
	if len(pts) == 1 {
		y[0] = float64(pts[0][1])
	}
	return x0, x1, y
}

// groundShade malt den Schatten: dicht an der Unterkante dunkel, nach außen
// weich.
func groundShade(img *image.NRGBA) *shade {
	x0, x1, low := hull(sole(img))
	if x1 < x0 {
		return nil
	}
	wide := float64(x1 - x0 + 1)
	pad := max(int(wide*0.14), shadeStep*3)
	top, deep := math.Inf(1), 0.0
	for _, v := range low {
		top, deep = min(top, v), max(deep, v)
	}
	back := wide * 0.26 // so tief ist die Standfläche nach hinten
	top -= back
	w, h := (int(wide)+2*pad)/shadeStep+1, (int(deep-top)+2*pad)/shadeStep+1
	a := make([]float32, w*h)
	for i := range w {
		x := i*shadeStep - pad
		if x < 0 || x >= len(low) {
			continue
		}
		for j := range h {
			if y := float64(j*shadeStep-pad) + top; y >= low[x]-back && y <= low[x]+wide*0.012 {
				a[j*w+i] = 1
			}
		}
	}
	near := blur(a, w, h, max(int(wide*0.022)/shadeStep, 1))
	far := blur(a, w, h, max(int(wide*0.075)/shadeStep, 2))
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range a {
		out.Pix[i*4], out.Pix[i*4+1], out.Pix[i*4+2] = 255, 255, 255
		out.Pix[i*4+3] = uint8(255 * min(0.62*near[i]+0.38*far[i], 1))
	}
	b := img.Bounds()
	W, H := float64(w*shadeStep), float64(h*shadeStep)
	return &shade{img: out, w: W, h: H, x: float64(x0-pad) + W/2 - float64(b.Dx())/2, y: top - float64(pad) + H/2 - float64(b.Dy())/2}
}

// blur: dreimal gemittelt, fast eine Glocke.
func blur(a []float32, w, h, r int) []float32 {
	src := append([]float32(nil), a...)
	dst := make([]float32, len(a))
	line := func(n, step, at int) {
		var sum float32
		get := func(i int) float32 {
			if i < 0 || i >= n {
				return 0
			}
			return src[at+i*step]
		}
		for i := -r; i < r; i++ {
			sum += get(i)
		}
		for i := range n {
			sum += get(i + r)
			dst[at+i*step] = sum / float32(2*r+1)
			sum -= get(i - r)
		}
	}
	for range 3 {
		for y := range h {
			line(w, 1, y*w)
		}
		src, dst = dst, src
		for x := range w {
			line(h, w, x)
		}
		src, dst = dst, src
	}
	return src
}

// Rug: Teppich, W × H Felder ab der linken oberen Ecke (X, Y).
type Rug struct {
	W, H int
	C    col
}

// rugArt: der gemalte Teppich, umgefärbt und bei Bedarf gedreht. Für sehr
// schmale taugt er nicht.
func rugArt(r Rug, w, h int) *image.NRGBA {
	turn := h > w
	if turn {
		w, h = h, w
	}
	if w > h*5/2 {
		return nil
	}
	art := paint.Stretch("frei/land/teppich_0", w, h)
	if art == nil {
		return nil
	}
	if r.C.r < 2*max(r.C.g, r.C.b) { // nicht rot: das Rot wird zur Farbe des Hauses
		for i := 0; i < len(art.Pix); i += 4 {
			p := col{float32(art.Pix[i]), float32(art.Pix[i+1]), float32(art.Pix[i+2])}
			q := p.mix(r.C.mul(p.r*1.5), min(max((p.r-1.5*p.g)/max(p.r, 1)*2, 0), 1))
			art.Pix[i], art.Pix[i+1], art.Pix[i+2] = uint8(min(q.r, 255)), uint8(min(q.g, 255)), uint8(min(q.b, 255))
		}
	}
	if !turn {
		return art
	}
	out := image.NewNRGBA(image.Rect(0, 0, h, w))
	for y := range w {
		for x := range h {
			out.SetNRGBA(x, y, art.NRGBAAt(y, h-1-x))
		}
	}
	return out
}

// paintRug: gemalter Teppich, sonst ein gewebter mit Bordüre, Rauten und
// Fransen. px sind Bildpunkte je Feld.
func paintRug(r Rug, px int) *image.NRGBA {
	w, h := r.W*px*94/100, r.H*px*90/100
	if art := rugArt(r, w, h); art != nil {
		return art
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	set := func(x, y int, k col, a float32) {
		b := func(f float32) uint8 { return uint8(min(max(f, 0), 1)*255 + 0.5) }
		i := img.PixOffset(x, y)
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = b(k.r), b(k.g), b(k.b), b(a)
	}
	unit := float64(px)
	gold, dark, cream := hx("#c69a4c"), r.C.mul(0.42), hx("#d8c49a")
	for y := range h {
		for x := range w {
			u, v := float64(x)/unit, float64(y)/unit
			W, H := float64(w)/unit, float64(h)/unit
			side := min(u, W-u)
			if side < 0.07 { // Fransen an den kurzen Seiten
				if frac(v*22) < 0.55 {
					set(x, y, cream.mul(0.62+0.3*float32(side/0.07)), 0.95)
				}
				continue
			}
			e := min(side-0.07, v, H-v)
			k := r.C
			switch {
			case e < 0.035:
				k = dark
			case e < 0.065:
				k = gold
			case e < 0.20: // Bordüre mit kleinen Rauten
				k = dark
				along := u
				if e == side-0.07 {
					along = v
				}
				if math.Abs(frac(along*4)-0.5)/4+math.Abs(e-0.132) < 0.045 {
					k = gold
				}
			case e < 0.23:
				k = gold
			default:
				a, b := math.Abs(u-W/2), math.Abs(v-H/2)
				m := a/(W/2-0.3) + b/(H/2-0.26) // Medaillon in der Mitte
				switch {
				case m < 0.16:
					k = gold
				case m < 0.42:
					k = dark
				case m < 0.47:
					k = gold
				case math.Abs(frac(u*3)-0.5)+math.Abs(frac(v*3)-0.5) < 0.13 && m > 0.6:
					k = gold.mix(r.C, 0.35)
				}
			}
			f := 0.90 + 0.10*noise(u*3, v*3, 131) + 0.07*noise(u*30, v*9, 132) // Flor
			if int(v*unit)%3 == 0 {
				f *= 0.94
			}
			set(x, y, k.mul(float32(f)), 1)
		}
	}
	return img
}
