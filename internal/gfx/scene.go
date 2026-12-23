package gfx

import (
	"image"
	"image/color"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

// Szenen: eine Fläche des Bildes, die das eigene Fenster als echte Grafik
// malt statt als Zeichen (Bewegung, Licht, Figuren). In den Zellen stehen
// Platzhalter mit Zeile und Spalte; liegt ein Popup darüber, verdeckt es die
// Szene ganz von selbst. Dieses Paket kennt nur Bilder und Zeichenbefehle,
// nicht, was sie darstellen.

// Op: ein Bild an einer Stelle. X, Y ist die Mitte in Bildpunkten der Szene.
type Op struct {
	Img  *image.NRGBA
	X, Y float64
	W, H float64 // Größe, auf die das Bild gezogen wird
	Rot  float64 // Drehung (Bogenmaß)
	A    float32 // Deckkraft
	Tint [3]float32
	Flip bool
	Add  bool // additiv (Licht)
}

// SceneText: Schrift in der Szene. X, Y ist die Mitte bzw. bei Left die
// linke Kante in halber Höhe.
type SceneText struct {
	X, Y  float64
	S     string
	Size  float64 // Schriftgröße im Verhältnis zur normalen Zelle
	C     color.RGBA
	A     float32
	Plate bool // dunkles Schild dahinter
	Left  bool
}

// Frame: ein fertiges Bild als Zeichenbefehle, von hinten nach vorn. Base
// wird mit dem Licht malgenommen (Ambient + Lights, dann Mask), Glow liegt
// ungedämpft darüber.
type Frame struct {
	Base    []Op
	Ambient [3]float32
	Lights  []Op
	Mask    *Op
	Glow    []Op
	Texts   []SceneText
	Clear   bool          // Grund bleibt durchsichtig, das Bild leuchtet selbst (ohne Licht)
	Next    time.Duration // nächstes Bild nach dieser Zeit, 0 = Bild steht
}

// View: Maße, in denen das Fenster die Szene malt.
type View struct {
	W, H         float64 // Fläche in Bildpunkten
	CellW, CellH float64
	Motion       int // 0 steht, 1 dezent, 2 voll
}

// Scene liefert Bilder. Compose läuft im Zeichentakt des Fensters.
type Scene interface {
	Compose(v View, now time.Time) *Frame
}

// Slot: Platzhalterfläche mit eigener Szene. 0 ist die große Spielfläche,
// höhere Nummern sind kleinere Bilder daneben.
const (
	sceneRune = 0x10E000
	MaxSlots  = 64
)

type slot struct {
	scene      Scene
	cols, rows int
}

var (
	sceneMu sync.Mutex
	scenes  [MaxSlots]slot
	sceneOn atomic.Bool
)

// SetScene: Szene für Platz n mit cols × rows Zellen (nil räumt ihn).
func SetScene(n int, s Scene, cols, rows int) {
	if n < 0 || n >= MaxSlots {
		return
	}
	sceneMu.Lock()
	defer sceneMu.Unlock()
	if o := scenes[n]; o.scene == s && o.cols == cols && o.rows == rows {
		return
	}
	scenes[n] = slot{s, cols, rows}
	on := false
	for _, x := range scenes {
		on = on || x.scene != nil
	}
	sceneOn.Store(on)
	gen.Add(1)
}

// GetScene: Szene auf Platz n.
func GetScene(n int) (s Scene, cols, rows int) {
	if n < 0 || n >= MaxSlots {
		return nil, 0, 0
	}
	sceneMu.Lock()
	defer sceneMu.Unlock()
	return scenes[n].scene, scenes[n].cols, scenes[n].rows
}

// HasScenes: ist überhaupt eine Szene gemeldet?
func HasScenes() bool { return sceneOn.Load() }

// Touch: die Szene hat sich geändert, das Fenster soll neu zeichnen.
func Touch() { gen.Add(1) }

// SceneCell: Platzhalter für Zeile row, Spalte col auf Platz n. marks sind
// die Akzente, die Zahlen tragen (termemu.KittyDiacritics).
func SceneCell(n, row, col int, marks []rune) string {
	if row < 0 || col < 0 || row >= len(marks) || col >= len(marks) {
		return " "
	}
	return string([]rune{rune(sceneRune + n), marks[row], marks[col]})
}

// SceneSlot: Platz aus dem ersten Zeichen einer Zelle.
func SceneSlot(content string) (n int, rest string, ok bool) {
	r, size := utf8.DecodeRuneInString(content)
	if r < sceneRune || r >= sceneRune+MaxSlots {
		return 0, "", false
	}
	return int(r - sceneRune), content[size:], true
}
