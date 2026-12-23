// Package paint hält die gemalten 2D-Bilder des Spiels (WebP, fest
// eingebaut): Helden, Gegner, Leute, Gegenstände, Zauber und Szenen. Sie
// wurden einmal mit einer Bild-KI gemalt; beim Spielen ist keine nötig.
package paint

import (
	"bytes"
	"embed"
	"image"
	"image/draw"
	_ "image/jpeg" // Bilder neben dem Spielstand
	_ "image/png"
	"io/fs"
	"math"
	"os"
	"path"
	"strings"
	"sync"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/webp"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

//go:embed all:bilder
var files embed.FS

var (
	mu    sync.RWMutex
	names map[string]bool
	extra = map[string]image.Image{} // Tests
	disk  = map[string]string{}      // Dateien neben dem Spielstand
)

func init() {
	names = map[string]bool{}
	_ = fs.WalkDir(files, "bilder", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && path.Ext(p) == ".webp" {
			names[strings.TrimSuffix(strings.TrimPrefix(p, "bilder/"), ".webp")] = true
		}
		return nil
	})
}

// Has: gibt es das Bild name (etwa "gegner/wolf")?
func Has(name string) bool {
	mu.RLock()
	defer mu.RUnlock()
	name = content.Kind(name)
	if n, ok := strings.CutPrefix(name, fixed); ok {
		return names[n]
	}
	return names[name] || extra[name] != nil || disk[name] != ""
}

// Put legt ein Bild zur Laufzeit dazu, nil nimmt es wieder weg.
func Put(name string, img image.Image) {
	mu.Lock()
	defer mu.Unlock()
	if img == nil {
		delete(extra, name)
		delete(disk, name)
		return
	}
	extra[name] = img
}

// PutFile meldet eine Bilddatei (JPEG, PNG) an; geöffnet wird sie erst beim Zeigen.
func PutFile(name, file string) {
	mu.Lock()
	defer mu.Unlock()
	disk[name] = file
}

// load: Bild name, mit Farbe dahinter (gegner/wolf~rot) umgefärbt.
func load(name string) image.Image {
	kind, tint := content.Form(name)
	img := read(kind)
	if img == nil || tint == "" {
		return img
	}
	return dyed(img, tint, !strings.HasPrefix(kind, "frei/"))
}

// dyed färbt ein Bild um. soft: nur zur Mitte hin, wo die Figur steht, damit
// der Hintergrund seine Farben behält.
func dyed(img image.Image, tint string, soft bool) image.Image {
	b := img.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	for y := range b.Dy() {
		for x := range b.Dx() {
			i, k := out.PixOffset(x, y), 1.0
			if soft {
				dx, dy := float64(2*x)/float64(b.Dx())-1, float64(2*y)/float64(b.Dy())-1
				k = min(1, max(0.12, 1.55-1.35*math.Hypot(dx*1.15, dy*0.9)))
			}
			p := out.Pix[i : i+4 : i+4]
			p[0], p[1], p[2] = content.Dye(tint, p[0], p[1], p[2], k)
		}
	}
	return out
}

func open(file string) image.Image {
	f, err := os.Open(file)
	if err != nil {
		return nil
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil
	}
	return img
}

func read(name string) image.Image {
	mu.RLock()
	img, file := extra[name], disk[name]
	mu.RUnlock()
	name = strings.TrimPrefix(name, fixed)
	if img != nil {
		return img
	}
	if file != "" {
		if img := open(file); img != nil {
			return img
		} // weg oder kaputt: das eingebaute zeigen
	}
	b, err := files.ReadFile("bilder/" + name + ".webp")
	if err != nil {
		return nil
	}
	img, err = webp.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	return img
}

// Cover: Bild so verkleinert und beschnitten, dass es w × h ganz füllt. fy
// sagt, welcher Teil bei zu hohem Bild bleibt (0 oben, 1 unten).
func Cover(name string, w, h int, fy float64) *image.NRGBA {
	img := load(name)
	if img == nil || w < 1 || h < 1 {
		return nil
	}
	b := img.Bounds()
	cw, ch := b.Dx(), b.Dx()*h/w
	if ch > b.Dy() {
		cw, ch = b.Dy()*w/h, b.Dy()
	}
	x0 := b.Min.X + (b.Dx()-cw)/2
	y0 := b.Min.Y + int(float64(b.Dy()-ch)*fy)
	return scale(img, image.Rect(x0, y0, x0+max(cw, 1), y0+max(ch, 1)), w, h)
}

// Fit: das ganze Bild, höchstens w × h groß.
func Fit(name string, w, h int) *image.NRGBA {
	img := load(name)
	if img == nil || w < 1 || h < 1 {
		return nil
	}
	b := img.Bounds()
	k := min(float64(w)/float64(b.Dx()), float64(h)/float64(b.Dy()))
	return scale(img, b, max(int(float64(b.Dx())*k+0.5), 1), max(int(float64(b.Dy())*k+0.5), 1))
}

// Stretch: ganzes Bild auf w × h gezogen.
func Stretch(name string, w, h int) *image.NRGBA {
	img := load(name)
	if img == nil || w < 1 || h < 1 {
		return nil
	}
	return scale(img, img.Bounds(), w, h)
}

func scale(img image.Image, src image.Rectangle, w, h int) *image.NRGBA {
	// über RGBA (vormultipliziert), damit freigestellte Ränder sauber bleiben
	t := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(t, t.Bounds(), img, src, draw.Src, nil)
	out := image.NewNRGBA(t.Bounds())
	draw.Draw(out, out.Bounds(), t, image.Point{}, draw.Src)
	return out
}

// Area: das ganze Bild auf etwa area Bildpunkte Fläche, keine Kante über edge.
func Area(name string, area, edge float64) *image.NRGBA {
	img := load(name)
	if img == nil || area < 1 {
		return nil
	}
	w, h := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	k := min(math.Sqrt(area/(w*h)), edge/max(w, h))
	return scale(img, img.Bounds(), max(int(w*k+0.5), 1), max(int(h*k+0.5), 1))
}

// Wide: Bild in der Breite w, die Höhe folgt mal tall.
func Wide(name string, w int, tall float64) *image.NRGBA {
	img := load(name)
	if img == nil || w < 1 {
		return nil
	}
	h := float64(img.Bounds().Dy()*w) / float64(max(img.Bounds().Dx(), 1))
	return scale(img, img.Bounds(), w, max(int(h*tall), 1))
}
