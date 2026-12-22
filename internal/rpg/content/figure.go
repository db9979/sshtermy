package content

import "strings"

// Heldenfigur (Dominik 2026-12-22: „die beiden Bilder gefallen mir nicht“):
// ein Bild aus Ebenen, 28×32 Pixel. Volk, Kleidung der Klasse, Kopfbedeckung,
// Waffe und Nebenhand liegen übereinander, die Figur trägt also, was der
// Held trägt.

// Größe der Figur in Pixeln.
const (
	FigureW = 28
	FigureH = 32
)

// skinColor: Platzhalter in Waffen für die Hand (Hautfarbe des Volks).
const skinColor = "SKIN"

// Figures: Ebenen (figuren.json). Kennungen: r/ Volk, rb/ dahinter (Flügel,
// Schweif), rf/ davor (Bart), c/ Kleidung, cb/ Umhang, h/ Kopf, w/ Waffe,
// o/ Nebenhand.
type Figures struct {
	Skin   map[string]string `json:"skin"`
	Short  []string          `json:"short"` // Völker mit kurzen Beinen
	Layers map[string]Sprite `json:"layers"`
}

// Look: was die Figur zeigt (Kennungen, leer = nichts).
type Look struct {
	Race, Class, Head, Weapon, Offhand string
	Muts                               []string // Mutationen, liegen zuoberst
	// Nur für die räumlichen Figuren (rpg/figure): was sonst noch getragen
	// wird. Worn = false: unbekannt, die Figur trägt das Kleid ihrer Klasse
	Worn              bool
	Body, Hands, Feet string
	Marks             [6]Mark // Seltenheit und Name der Stücke, siehe MarkWeapon …
}

// Mark: Seltenheit und einzigartige Kennung eines getragenen Stücks.
type Mark struct {
	Uniq string
	Rar  int
}

// Plätze in Look.Marks (wie game.EqWeapon …).
const (
	MarkWeapon = iota
	MarkOffhand
	MarkHead
	MarkBody
	MarkHands
	MarkFeet
)

// figWeapon: Zeichnung je Waffe.
var figWeapon = map[string]string{
	"dolch": "kurz", "sichel": "sichel", "kurzschwert": "kurz", "speer": "speer", "knueppel": "keule",
	"langschwert": "schwert", "streitaxt": "axt", "kriegshammer": "hammer", "morgenstern": "stern", "saebel": "saebel",
	"rapier": "degen", "bastardschwert": "schwert", "flegel": "flegel", "hellebarde": "hellebarde", "zweihaender": "gross",
	"grossaxt": "grossaxt", "kriegssense": "sense", "kampfstab": "stab", "runenstab": "runenstab", "sternenstab": "sternenstab",
	"schleuder": "schleuder", "kurzbogen": "bogen", "langbogen": "langbogen", "armbrust": "armbrust", "kompositbogen": "komposit",
}

// figHat: Kopfbedeckung der Klasse, solange kein Helm getragen wird.
var figHat = map[string]string{
	"magier": "spitzhut", "barde": "federhut", "druide": "kranz", "paktierer": "dunkelkapuze",
	"schurke": "schattenkapuze", "waldlaeufer": "waldkapuze",
}

// Figure: Farben der Figur, Zeile für Zeile („“ = durchsichtig).
func (s *Set) Figure(l Look) [][]string {
	f := s.Figures
	px := make([][]string, FigureH)
	for y := range px {
		px[y] = make([]string, FigureW)
	}
	head := l.Head
	if head == "" {
		head = figHat[l.Class]
	}
	weapon := "faust"
	if w := figWeapon[l.Weapon]; w != "" {
		weapon = w
	}
	layers := []Sprite{}
	for _, id := range []string{"rb/" + l.Race, "cb/" + l.Class, "r/" + l.Race, "c/" + l.Class, "rf/" + l.Race, "h/" + head, "o/" + l.Offhand, "w/" + weapon} {
		layers = append(layers, f.Layers[id])
	}
	for _, id := range l.Muts {
		m, _ := s.Mutation(id)
		layers = append(layers, m.Sprite)
	}
	for _, sp := range layers {
		for y, row := range sp.Px {
			for x := range len(row) {
				c, ok := sp.Pal[row[x:x+1]]
				if !ok {
					continue
				}
				if c == skinColor {
					c = f.Skin[l.Race]
				}
				px[y][x] = c
			}
		}
	}
	if strings.Contains(" "+strings.Join(f.Short, " ")+" ", " "+l.Race+" ") {
		// kurze Beine: drei Zeilen Bein fehlen, der Rest rückt nach unten
		const leg, cut = 23, 3
		copy(px[cut:leg+cut], append([][]string{}, px[:leg]...))
		for y := range cut {
			px[y] = make([]string, FigureW)
		}
	}
	return px
}
