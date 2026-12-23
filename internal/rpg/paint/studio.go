package paint

import (
	"bytes"
	_ "embed" // motive.json
	"encoding/json"
	"image"
	"image/color"
	"math"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"golang.org/x/image/webp"
)

// Bilder neu malen lassen: zu jedem Bild ist gemerkt, was es zeigen soll.
// Ein neues Bild liegt als Datei neben dem Spielstand und geht dem
// eingebauten vor; das eingebaute bleibt unter „fest/<name>“ erreichbar.

//go:embed motive.json
var motiveRaw []byte

// Motif: Beschreibung für die Bild-KI (englisch) und Größe des Bilds.
type Motif struct {
	Text, Style string
	W, H        int
}

var motifs = sync.OnceValue(func() map[string]Motif {
	var in struct {
		Styles []string                      `json:"styles"`
		Motifs map[string][4]json.RawMessage `json:"motifs"`
	}
	out := map[string]Motif{}
	if json.Unmarshal(motiveRaw, &in) != nil {
		return out
	}
	for n, x := range in.Motifs {
		var m Motif
		i := -1
		if json.Unmarshal(x[0], &m.Text) != nil || json.Unmarshal(x[1], &i) != nil || json.Unmarshal(x[2], &m.W) != nil || json.Unmarshal(x[3], &m.H) != nil || i < 0 || i >= len(in.Styles) {
			continue
		}
		m.Style = in.Styles[i]
		out[n] = m
	}
	return out
})

// MotifOf: was das Bild name zeigen soll.
func MotifOf(name string) (Motif, bool) {
	m, ok := motifs()[name]
	return m, ok
}

// Repaintable: name ist eingebaut und lässt sich neu malen. Bei Häusern
// sitzt die Tür für das Spiel an einer festen Stelle, sie bleiben.
func Repaintable(name string) bool {
	if !names[name] || strings.HasPrefix(name, "frei/land/bau_") {
		return false
	}
	_, ok := MotifOf(name)
	return ok
}

// Names: alle Bilder, die sich neu malen lassen, geordnet.
var Names = sync.OnceValue(func() []string {
	var out []string
	for n := range names {
		if Repaintable(n) {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return out
})

const fixed = "fest/"

// Fixed: Name des eingebauten Bilds, auch wenn ein neues davor liegt.
func Fixed(name string) string { return fixed + name }

var rev atomic.Uint64

// Rev zählt mit, wie oft ein schon gezeigtes Bild ausgetauscht wurde.
func Rev() uint64 { return rev.Load() }

// Swap legt die Datei vor das Bild name, "" holt das eingebaute zurück.
func Swap(name, file string) {
	mu.Lock()
	if file == "" {
		delete(disk, name)
	} else {
		disk[name] = file
	}
	mu.Unlock()
	rev.Add(1)
}

// Swapped: vor dem eingebauten Bild liegt ein neues.
func Swapped(name string) bool {
	mu.RLock()
	defer mu.RUnlock()
	return names[name] && disk[name] != ""
}

// Size: Maße des Bilds, 0 = gibt es nicht.
func Size(name string) (w, h int) {
	mu.RLock()
	file := disk[name]
	mu.RUnlock()
	if file != "" {
		if f, err := os.Open(file); err == nil {
			defer f.Close()
			if c, _, err := image.DecodeConfig(f); err == nil {
				return c.Width, c.Height
			}
		}
	}
	b, err := files.ReadFile("bilder/" + strings.TrimPrefix(name, fixed) + ".webp")
	if err != nil {
		return 0, 0
	}
	c, err := webp.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return 0, 0
	}
	return c.Width, c.Height
}

// Finish richtet ein frisch gemaltes Bild her wie die eingebauten: Figuren
// unter frei/ werden freigestellt, Böden nahtlos. false = der Grund ließ sich
// nicht abtrennen.
func Finish(name string, img image.Image) (*image.NRGBA, bool) {
	b := img.Bounds()
	src := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := range b.Dy() {
		for x := range b.Dx() {
			src.SetNRGBA(x, y, color.NRGBAModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA))
		}
	}
	edge := 1344
	switch {
	case strings.HasPrefix(name, "frei/"):
		var ok bool
		if src, ok = cutOut(src); !ok {
			return nil, false
		}
		edge = 704
	case strings.HasPrefix(name, "boden/"):
		src = tile(src)
		edge = 512
	}
	b = src.Bounds()
	if k := float64(edge) / float64(max(b.Dx(), b.Dy())); k < 1 {
		src = scale(src, b, max(int(float64(b.Dx())*k+0.5), 1), max(int(float64(b.Dy())*k+0.5), 1))
	}
	return src, true
}

// cutOut entfernt den einfarbigen Grund, soweit er vom Rand her erreichbar
// ist, und schneidet zu. Ist der Grund schon durchsichtig, wird nur zugeschnitten.
func cutOut(img *image.NRGBA) (*image.NRGBA, bool) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w < 16 || h < 16 {
		return nil, false
	}
	clear := 0
	var r, g, b []uint8
	rim := func(x, y int) {
		c := img.NRGBAAt(x, y)
		if c.A < 40 {
			clear++
		}
		r, g, b = append(r, c.R), append(g, c.G), append(b, c.B)
	}
	for x := range w {
		rim(x, 0)
		rim(x, h-1)
	}
	for y := range h {
		rim(0, y)
		rim(w-1, y)
	}
	if clear < len(r)/2 { // deckend: Farbe des Rands ist der Grund
		mid := func(v []uint8) int { slices.Sort(v); return int(v[len(v)/2]) }
		mr, mg, mb := mid(r), mid(g), mid(b)
		away := func(x, y int) int {
			c := img.NRGBAAt(x, y)
			return max(abs(int(c.R)-mr), abs(int(c.G)-mg), abs(int(c.B)-mb))
		}
		const near, far = 14, 42
		seen := make([]bool, w*h)
		var todo []int
		push := func(x, y int) {
			if x >= 0 && y >= 0 && x < w && y < h && !seen[y*w+x] && away(x, y) < far {
				seen[y*w+x] = true
				todo = append(todo, y*w+x)
			}
		}
		for x := range w {
			push(x, 0)
			push(x, h-1)
		}
		for y := range h {
			push(0, y)
			push(w-1, y)
		}
		for len(todo) > 0 {
			i := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			x, y := i%w, i/w
			push(x-1, y)
			push(x+1, y)
			push(x, y-1)
			push(x, y+1)
		}
		n := 0
		for i, s := range seen {
			if s {
				n++
				img.Pix[i*4+3] = uint8(min(255, max(0, away(i%w, i/w)-near)*255/(far-near)))
			}
		}
		if n < w*h/20 || n > w*h*98/100 { // kein einfarbiger Grund oder gar kein Motiv
			return nil, false
		}
	}
	box := image.Rectangle{Min: image.Pt(w, h)}
	for y := range h {
		for x := range w {
			if img.Pix[(y*w+x)*4+3] > 24 {
				box.Min.X, box.Min.Y = min(box.Min.X, x), min(box.Min.Y, y)
				box.Max.X, box.Max.Y = max(box.Max.X, x+1), max(box.Max.Y, y+1)
			}
		}
	}
	if box.Dx() < 8 || box.Dy() < 8 {
		return nil, false
	}
	return scale(img, box, box.Dx(), box.Dy()), true
}

// tile blendet gegenüberliegende Ränder ineinander, damit sich der Boden ohne
// Naht wiederholt.
func tile(img *image.NRGBA) *image.NRGBA {
	n := min(img.Bounds().Dx(), img.Bounds().Dy())
	r := n / 8
	m := n - r
	mix := func(a, b color.NRGBA, t float64) color.NRGBA {
		f := func(x, y uint8) uint8 { return uint8(math.Round(float64(x)*(1-t) + float64(y)*t)) }
		return color.NRGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), 255}
	}
	wide := image.NewNRGBA(image.Rect(0, 0, m, n))
	for y := range n {
		for x := range m {
			c := img.NRGBAAt(x, y)
			if x < r {
				c = mix(img.NRGBAAt(m+x, y), c, float64(x)/float64(r))
			}
			c.A = 255
			wide.SetNRGBA(x, y, c)
		}
	}
	out := image.NewNRGBA(image.Rect(0, 0, m, m))
	for y := range m {
		for x := range m {
			c := wide.NRGBAAt(x, y)
			if y < r {
				c = mix(wide.NRGBAAt(x, m+y), c, float64(y)/float64(r))
			}
			out.SetNRGBA(x, y, c)
		}
	}
	return out
}

func abs(v int) int { return max(v, -v) }
