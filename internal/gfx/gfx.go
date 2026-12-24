// Package gfx: Grafik-Hinweise von der Oberfläche (internal/ui) an das eigene
// Fenster (internal/gui).
//
// Die Oberfläche zeichnet weiter Zeichen in Zellen, genau wie im Terminal.
// Das Fenster erkennt darin Rahmen, Balken und Braille-Kurven und malt sie
// als echte Grafik (runde Ecken, Schatten, glatte Kurven). Was sich aus den
// Zellen nicht ablesen lässt, meldet die Oberfläche hier: zu einer Kurve die
// genauen Messwerte und Farben. Der Schlüssel ist der Text der Kurve selbst;
// so passt ein Hinweis immer zu dem, was gerade in den Zellen steht, auch
// wenn ein Panel blättert, zwischengespeichert ist oder ein Bild später ankommt.
//
// Im Terminal ist nichts davon eingeschaltet; dort bleibt alles wie bisher.
package gfx

import (
	"image/color"
	"strings"
	"sync"
	"sync/atomic"
)

var (
	available atomic.Bool  // eigenes Fenster läuft
	off       atomic.Bool  // Einstellung „Grafik im Fenster“ aus
	proseWant atomic.Bool  // Einstellung „Menüschrift Inter“ an (Standard aus: eine Schrift)
	proseNo   atomic.Bool  // SSHTERMY_NO_PROSE: ganz aus, gleich was eingestellt ist
	motion    atomic.Int32 // Bewegung: 0 aus, 1 dezent, 2 voll (Einstellung)
	motionNo  atomic.Bool  // SSHTERMY_NO_MOTION
	gen       atomic.Uint64

	mu     sync.Mutex
	charts = map[string]*Chart{}
	order  []string
)

// maxCharts: so viele Kurven merkt sich das Register; ältere fallen weg.
const maxCharts = 256

// Enable: das eigene Fenster ist da (gui.Run).
func Enable() { available.Store(true); gen.Add(1) }

// Disable: Fenster wieder weg (Tests).
func Disable() { available.Store(false); gen.Add(1) }

// Available: Läuft das eigene Fenster? Nur dann lohnen Hinweise.
func Available() bool { return available.Load() }

// SetOff schaltet die Grafik aus (Einstellung) oder wieder ein.
func SetOff(v bool) {
	if off.Swap(v) != v {
		gen.Add(1)
	}
}

// SetProseOff: Menüs, Leisten und Texte der Oberfläche in Festbreitenschrift
// statt Inter (Einstellung).
func SetProseOff(v bool) {
	if proseWant.Swap(!v) != !v {
		gen.Add(1)
	}
}

// ProseOn: Texte der Oberfläche in Inter (Proportionalschrift).
func ProseOn() bool { return On() && proseWant.Load() && !proseNo.Load() }

// SetMotion meldet die Stufe aus Einstellungen › Bewegung (0 … 2).
func SetMotion(level int) { motion.Store(int32(level)) }

// DisableMotion schaltet die Bewegung im Fenster für diesen Lauf ab.
func DisableMotion() { motionNo.Store(true) }

// Motion: Stufe, mit der das Fenster bewegt (0 = gar nicht).
func Motion() int {
	if !On() || motionNo.Load() {
		return 0
	}
	return int(motion.Load())
}

// DisableProse schaltet die Menüschrift für diesen Lauf ab (SSHTERMY_NO_PROSE).
func DisableProse() { proseNo.Store(true) }

// On: Fenster da und Grafik nicht abgeschaltet.
func On() bool { return available.Load() && !off.Load() }

// Gen zählt jede Änderung; das Fenster zeichnet neu, wenn sie sich ändert.
func Gen() uint64 { return gen.Load() }

// Chart: Messwerte einer Kurve, wie sie in den Zellen als Braille steht.
type Chart struct {
	Vals   []float64    // 0 … 1, neueste rechts; fehlende Werte links = leer
	Slots  int          // Platz für so viele Werte (2 je Spalte)
	Lo, Hi color.RGBA   // Farbe unten und oben (Verlauf wie in den Zellen)
	Extra  [][]float64  // weitere Linien ohne Fläche (z. B. Netz gesendet)
	ExtraC []color.RGBA // Farben dazu
}

// Key: Schlüssel einer Kurve aus ihren Zeilen (nur die Braille-Zeichen).
func Key(lines []string) string { return strings.Join(lines, "\n") }

// PutChart merkt sich die Werte zu einer gezeichneten Kurve.
func PutChart(lines []string, c Chart) {
	if !On() || len(lines) == 0 {
		return
	}
	k := Key(lines)
	mu.Lock()
	defer mu.Unlock()
	if _, ok := charts[k]; !ok {
		order = append(order, k)
		if len(order) > maxCharts {
			delete(charts, order[0])
			order = order[1:]
		}
	}
	charts[k] = &c
}

// GetChart: Werte zu den Zeilen einer Kurve, nil = unbekannt.
func GetChart(lines []string) *Chart {
	mu.Lock()
	defer mu.Unlock()
	return charts[Key(lines)]
}

// RGBA wandelt eine beliebige Farbe (nil = durchsichtig).
func RGBA(c color.Color) color.RGBA {
	if c == nil {
		return color.RGBA{}
	}
	r, g, b, a := c.RGBA()
	return color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
}

// Rect: Zellen x … x+W-1, y … y+H-1.
type Rect struct{ X, Y, W, H int }

// Has: Zelle liegt im Rechteck.
func (r Rect) Has(x, y int) bool { return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H }

// Layout: Wo im Bild steht Ausgabe vom Server (Raw)? Dort malt das Fenster
// nichts um (htop, mc und Co. bleiben, wie sie sind), außer wo die
// Oberfläche etwas darüberlegt (Over: Palette, Meldungen, Karten).
type Layout struct {
	Raw, Over []Rect
	// Pop: das offene Popup (Palette, Dialog, Auswahl), W = 0: keins.
	// PopID wechselt, sobald ein anderes Popup aufgeht (Bewegung im Fenster).
	Pop   Rect
	PopID uint64
	// Tome: Rahmen und Knöpfe im Buchkleid (gui/tome.go)
	Tome bool
	// Ground: Grund zwischen den Rahmen, wenn die Ansicht einen eigenen hat
	// (A = 0: der des Farbschemas)
	Ground color.RGBA
}

var layout atomic.Pointer[Layout]

// SetLayout meldet die Flächen des aktuellen Bildes.
func SetLayout(l Layout) {
	if old := layout.Load(); old != nil && sameRects(old.Raw, l.Raw) && sameRects(old.Over, l.Over) && old.Pop == l.Pop && old.PopID == l.PopID && old.Tome == l.Tome && old.Ground == l.Ground {
		return
	}
	layout.Store(&l)
	gen.Add(1)
}

// CurrentLayout: zuletzt gemeldete Flächen (nie nil).
func CurrentLayout() *Layout {
	if l := layout.Load(); l != nil {
		return l
	}
	return &Layout{}
}

// IsRaw: Zelle zeigt Server-Ausgabe und liegt unter keinem Overlay.
func (l *Layout) IsRaw(x, y int) bool {
	for _, r := range l.Over {
		if r.Has(x, y) {
			return false
		}
	}
	for _, r := range l.Raw {
		if r.Has(x, y) {
			return true
		}
	}
	return false
}

func sameRects(a, b []Rect) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Tabellen: Zeilen, die das Fenster in Festbreitenschrift lässt (keine
// Inter-Schrift), damit eine Tabelle nicht halb Inter, halb Cascadia ist.
// Schlüssel ist der sichtbare Text der Zeile (ohne Farben, ohne Leerraum
// an den Enden); das Fenster sucht ihn in seinen Zellzeilen.
var (
	monoMu    sync.Mutex
	mono      = map[string]bool{}
	monoOrder []string
)

// maxMono: so viele Tabellenzeilen merkt sich das Register.
const maxMono = 128

// MonoLine meldet eine Tabellenzeile (Text ohne Farben).
func MonoLine(plain string) {
	if !ProseOn() {
		return
	}
	plain = strings.TrimSpace(plain)
	if len(plain) < 4 {
		return
	}
	monoMu.Lock()
	defer monoMu.Unlock()
	if mono[plain] {
		return
	}
	mono[plain] = true
	monoOrder = append(monoOrder, plain)
	if len(monoOrder) > maxMono {
		delete(mono, monoOrder[0])
		monoOrder = monoOrder[1:]
	}
	gen.Add(1)
}

// MonoLines: alle gemerkten Tabellenzeilen (neueste zuletzt).
func MonoLines() []string {
	monoMu.Lock()
	defer monoMu.Unlock()
	return append([]string(nil), monoOrder...)
}
