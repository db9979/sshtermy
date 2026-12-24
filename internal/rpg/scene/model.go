package scene

import (
	"image/color"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Model: was zu sehen ist, als reine Daten. Die Oberfläche baut es nach
// jedem Zug neu (build.go); die Bühne (stage.go) bewegt sich dann vom alten
// zum neuen Stand. Maße sind Felder, (0, 0) die Weltecke links oben.
type Model struct {
	Plane    string  // welt, gruft, ort, kampf
	Key      string  // andere Welt, Ebene oder anderer Kampf: hart umschalten
	X0, Y0   float64 // linke obere Ecke des Ausschnitts
	CW, CH   int     // Zeichen je Feld
	RX, RY   int     // Bereich der Bodendaten
	RW, RH   int
	Ground   []Mat
	Vis      []float32 // 0 unbekannt … 1 im Blick
	Props    []Prop
	Actors   []Actor
	Lamps    []Lamp
	Tiles    []Tile
	Labels   []Label
	Signs    []Sign
	Rugs     []Prop // liegen flach auf dem Boden
	Ambient  col
	Grid     bool // Feldlinien (Kampf)
	Outdoor  bool // Wind, Wolken, Wetter
	Weather  string
	Winter   bool
	Night    bool
	Seq      uint64 // Zug im Kampf
	Acts     []Act
	Hits     []Hit
	HeroGlow bool    // Schein und Ring um den Helden
	Banner   Banner  // Auftritt eines Herrn (banner.go)
	Slow     float64 // Zeitlupe: Aktionen laufen so viel langsamer (0 = normal)
	HeroLamp []Lamp  // Licht, das er trägt (X, Y ohne Bedeutung)

	board bool                                   // Zeichenansicht: jedes Ding steht auf seinem Feld
	hoard func(x, y int) (fig string, open bool) // Podeste der Schatzkammer
}

// Prop: unbewegtes Ding auf dem Boden, (X, Y) ist der Fußpunkt.
type Prop struct {
	Fig   string
	V     int
	X, Y  float64
	Size  float64
	Sway  bool    // bewegt sich im Wind
	Fire  float64 // Flamme dieser Größe darüber
	FireY float64 // Höhe der Flamme über dem Fuß (Felder)
	House *House
	Rug   *Rug
	Hang  bool // hängt an der Wand: kein Schatten am Boden
	Fade  bool // durchscheinend (der Held ist im Haus)
	Smoke bool
	Dim   float32 // verbraucht: dunkler
}

// House: Gebäude im Ortsplan.
type House struct {
	Kind  string
	W     int
	Door  float64
	Front bool
}

// Actor: Figur, die sich bewegen kann.
type Actor struct {
	ID     string // gleich geblieben = bewegt sich; leer = nach Nähe zuordnen
	Fig    string
	Look   *content.Look // Held
	X, Y   float64
	Size   float64
	HP     float64 // Anteil 0 … 1, < 0 = kein Balken
	Friend bool
	Target bool
	Boss   bool
	Frozen bool
	Wind   bool // holt zum großen Schlag aus
	Dead   bool
	Left   bool
	Hero   bool
	Bright bool // Gesprächspartner
	Name   string
}

// Lamp: ruhende Lichtquelle.
type Lamp struct {
	X, Y, R float64
	C       col
	A       float32
	Flicker bool
	Halo    float32
}

// Tile: gefärbtes Feld (Reichweite, Gefahr, Schusslinie, Spur).
type Tile struct {
	X, Y int
	C    col
	A    float32
	Kind int // tileFill, tileDot, tileTrack
	Warn bool
}

const (
	tileFill = iota
	tileDot
	tileTrack
)

// Label: Schrift in der Szene, Mitte unter bzw. über (X, Y).
type Label struct {
	X, Y  float64
	Text  string
	C     color.RGBA
	Small bool
}

// Sign: Ziel; liegt es außerhalb, steht am Rand ein Wegweiser.
type Sign struct {
	X, Y float64
	Mark string
	C    color.RGBA
	Dist int
}

// Act und Hit: Aktionen und Treffer eines Zuges, zum Abspielen.
type Act struct {
	By       string // Kennung der Figur
	From, To [2]float64
	Kind     string
	Style    string // Aussehen (fx.go)
	Radius   int
}

type Hit struct {
	Who  string
	X, Y float64
	Text string
	Kind string // hit, hurt, heal, miss
	Act  int    // Index in Acts, −1 = keiner
}

func (m *Model) at(x, y int) (Mat, bool) {
	x, y = x-m.RX, y-m.RY
	if x < 0 || y < 0 || x >= m.RW || y >= m.RH {
		return Mat{}, false
	}
	return m.Ground[y*m.RW+x], true
}

func (m *Model) vis(x, y int) float32 {
	x, y = x-m.RX, y-m.RY
	if x < 0 || y < 0 || x >= m.RW || y >= m.RH {
		return 0
	}
	return m.Vis[y*m.RW+x]
}
