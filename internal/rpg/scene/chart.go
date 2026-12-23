package scene

import (
	"image"
	"math"
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/paint"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Landkarte für Übersicht und Aufträge: weiches Gelände aus den Farben der
// Felder, Tusche an den Ufern, darauf kleine gemalte Bäume und Berge.
// Unbekanntes bleibt dunkles Pergament.

var chartInk, chartVoid, chartWay = hx("#1a1410"), hx("#2a221b"), hx("#ffd873")

// chartStamps: Bilder je Gelände, mit Größe in Bildpunkten einer Marke.
var chartStamps = map[world.Biome]struct {
	pics []string
	size float64
	part float64 // Anteil der Plätze mit Bild
}{
	world.Forest: {[]string{"tanne_1", "tanne_2", "laubbaum_1"}, 1.25, 0.95},
	world.Mount:  {[]string{"berg_0", "berg_1"}, 1.7, 0.8},
	world.Snow:   {[]string{"schneeberg_0", "schneeberg_1"}, 1.7, 0.6},
	world.Hill:   {[]string{"huegel_0", "huegel_1"}, 1.4, 0.45},
	world.Swamp:  {[]string{"schilf_0"}, 0.9, 0.35},
}

// chartTrees: Wald in Herbst und Winter.
var chartTrees = map[int][]string{
	game.Autumn: {"tanne_1", "herbstbaum_0", "tanne_2", "herbstbaum_1", "herbstbaum_2"},
	game.Winter: {"schneetanne_0", "schneetanne_1", "schneebaum_0"},
}

var chartPlaces = map[world.PlaceKind]string{
	world.Village: "bau_haus_0", world.Town: "bau_haus_1", world.Ruin: "ruine_0", world.Tower: "turm_0", world.Shrine: "schrein_0",
}

// chartImage malt die Karte in w × h Bildpunkten.
func chartImage(c *game.Chart, w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	kx, ky := c.Wide/float64(w), c.High/float64(h)
	at := func(x, y int) game.ChartCell {
		if x < 0 || y < 0 || x >= c.W || y >= c.H {
			return game.ChartCell{}
		}
		return c.Cells[y*c.W+x]
	}
	ease := func(t float64) float64 { return t * t * (3 - 2*t) }
	warp := max(0.3, 7*kx) // Ufer und Waldränder laufen unregelmäßig
	for py := range h {
		for px := range w {
			fx, fy := (float64(px)+0.5)*kx-c.OX, (float64(py)+0.5)*ky-c.OY
			ux := fx + warp*(0.65*noise(float64(px)*0.05, float64(py)*0.05, 11)+0.35*noise(float64(px)*0.16, float64(py)*0.16, 15)-0.5) - 0.5
			uy := fy + warp*(0.65*noise(float64(px)*0.05, float64(py)*0.05, 12)+0.35*noise(float64(px)*0.16, float64(py)*0.16, 16)-0.5) - 0.5
			ix, iy := int(math.Floor(ux)), int(math.Floor(uy))
			u, v := ux-float64(ix), uy-float64(iy)
			var sum col
			var seen, wet float64
			for k := range 4 {
				a, b := 1-u, 1-v
				if k&1 == 1 {
					a = u
				}
				if k>>1 == 1 {
					b = v
				}
				m := at(ix+k&1, iy+k>>1)
				if !m.Seen {
					continue
				}
				q := a * b
				seen += q
				sum = sum.add(col{float32(m.C[0]), float32(m.C[1]), float32(m.C[2])}.mul(float32(q / 255)))
				if m.Kind == world.Water || m.Kind == world.Deep {
					wet += q
				}
			}
			grain := noise(float64(px)*0.35, float64(py)*0.35, 13) - 0.5
			broad := noise(float64(px)*0.03, float64(py)*0.03, 14) - 0.5
			out := chartVoid.mul(float32(1 + 0.22*grain + 0.5*broad))
			if seen > 0 {
				land := sum.mul(float32(1 / seen))
				wetPart := wet / seen
				land = land.mul(float32(1.12 + (0.10-0.05*wetPart)*grain + 0.18*broad))
				if wetPart > 0.02 && wetPart < 0.98 { // Uferlinie mit Tusche, davor ein heller Saum
					d := math.Abs(wetPart - 0.5)
					land = land.mix(chartInk, float32(0.62*max(0, 1-d/0.13)))
					if wetPart > 0.5 {
						land = land.mix(hx("#9fc4d8"), float32(0.35*max(0, 1-math.Abs(wetPart-0.74)/0.14)))
					}
				}
				e := ease(min(max((seen-0.25)/0.5, 0), 1))
				out = out.mix(land, float32(e))
			}
			p := img.PixOffset(px, py)
			img.Pix[p], img.Pix[p+1], img.Pix[p+2], img.Pix[p+3] = b8(out.r), b8(out.g), b8(out.b), 255
		}
	}
	// Bilder auf einem lockeren Raster, von hinten nach vorn
	step := max(1/kx, 13.0)
	cache := map[string]*image.NRGBA{}
	stamp := func(name string, x, y, size float64) {
		if c.Season == game.Winter && strings.HasPrefix(name, "berg_") {
			name = "schnee" + name
		}
		key := name
		n := int(size + 0.5)
		if cache[key] == nil {
			cache[key] = paint.Fit("frei/land/"+name, n*2, n)
		}
		if s := cache[key]; s != nil {
			dim := 256
			if strings.HasPrefix(name, "huegel") {
				dim = 190 // sonst stechen die Hügel heraus
			}
			over(img, s, dim, int(x)-s.Bounds().Dx()/2, int(y)-s.Bounds().Dy())
		}
	}
	for gy := 0; float64(gy)*step*0.72 < float64(h)+step; gy++ {
		for gx := -1; float64(gx)*step < float64(w)+step; gx++ {
			x := (float64(gx) + 0.5*float64(gy&1) + 0.5*hash(gx, gy, 21)) * step
			y := (float64(gy) + 0.4*hash(gx, gy, 22)) * step * 0.72
			m := at(int(math.Floor(x*kx-c.OX)), int(math.Floor(y*ky-c.OY)))
			st, ok := chartStamps[m.Kind]
			if m.Kind == world.Forest && chartTrees[c.Season] != nil {
				st.pics = chartTrees[c.Season]
			}
			if !ok || !m.Seen || hash(gx, gy, 23) > st.part {
				continue
			}
			stamp(st.pics[int(hash(gx, gy, 24)*float64(len(st.pics)))], x, y+step*0.4, step*st.size)
		}
	}
	for _, m := range c.Marks {
		if n := chartPlaces[m.Kind]; n != "" {
			stamp(n, (m.X+c.OX)/kx, (m.Y+c.OY)/ky+step*0.7, max(step*2.1, 26))
		}
	}
	for i := 1; i < len(c.Route); i++ { // gestrichelter Weg
		x0, y0 := (c.Route[i-1][0]+c.OX)/kx, (c.Route[i-1][1]+c.OY)/ky
		x1, y1 := (c.Route[i][0]+c.OX)/kx, (c.Route[i][1]+c.OY)/ky
		l := math.Hypot(x1-x0, y1-y0)
		for d := 0.0; d < l; d++ {
			if math.Mod(d, 12) > 7 {
				continue
			}
			t := d / l
			bend := math.Sin(t*math.Pi) * l * 0.06
			x, y := x0+(x1-x0)*t-(y1-y0)/l*bend, y0+(y1-y0)*t+(x1-x0)/l*bend
			dot(img, x+1, y+1, 2.6, chartInk, 0.45)
			dot(img, x, y, 1.9, chartWay, 0.95)
		}
	}
	// dunkler Rand wie bei einem alten Blatt
	for py := range h {
		for px := range w {
			d := min(float64(px), float64(py), float64(w-1-px), float64(h-1-py)) / 22
			if d >= 1 {
				continue
			}
			k := 0.55 + 0.45*ease(d)
			p := img.PixOffset(px, py)
			for i := range 3 {
				img.Pix[p+i] = uint8(float64(img.Pix[p+i]) * k)
			}
		}
	}
	return img
}

func b8(v float32) uint8 { return uint8(min(max(v*255+0.5, 0), 255)) }

// over legt s mit seiner Deckung auf img, dim/256 so hell.
func over(img, s *image.NRGBA, dim, x0, y0 int) {
	b := s.Bounds()
	for y := range b.Dy() {
		for x := range b.Dx() {
			if !(image.Point{X: x0 + x, Y: y0 + y}).In(img.Rect) {
				continue
			}
			q, p := s.PixOffset(x, y), img.PixOffset(x0+x, y0+y)
			a := int(s.Pix[q+3])
			for i := range 3 {
				img.Pix[p+i] = uint8((int(s.Pix[q+i])*dim/256*a + int(img.Pix[p+i])*(255-a)) / 255)
			}
		}
	}
}

// dot: weicher Punkt.
func dot(img *image.NRGBA, x, y, r float64, c col, a float64) {
	for py := int(y - r - 1); py <= int(y+r+1); py++ {
		for px := int(x - r - 1); px <= int(x+r+1); px++ {
			if !(image.Point{X: px, Y: py}).In(img.Rect) {
				continue
			}
			k := a * min(max(r+0.5-math.Hypot(float64(px)-x, float64(py)-y), 0), 1)
			p := img.PixOffset(px, py)
			for i, v := range []float32{c.r, c.g, c.b} {
				img.Pix[p+i] = uint8(float64(img.Pix[p+i])*(1-k) + float64(v)*255*k)
			}
		}
	}
}
