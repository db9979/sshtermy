package content

import (
	"encoding/json"
	"strings"
)

// Handwerk (Meilenstein 9): Werkstoffe und Edelsteine im Beutel, Zerlegen,
// Rezepte und die Dienste am Amboss. Inhalt aus handwerk.json.

// Mat: Werkstoff. Stufe 1 … 5 sagt, wie selten er ist.
type Mat struct {
	ID   string `json:"id"`
	Name Text   `json:"name"`
	Tier int    `json:"tier"`
	Desc Text   `json:"desc"`
}

// GemEffect: Wirkung eines Steins in einer Platzgruppe, je Güte.
type GemEffect struct {
	Key string
	V   [3]int
}

// UnmarshalJSON: ["dmg", [1, 2, 3]].
func (e *GemEffect) UnmarshalJSON(b []byte) error {
	var raw [2]any
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	e.Key, _ = raw[0].(string)
	if vs, ok := raw[1].([]any); ok {
		for i := 0; i < len(vs) && i < 3; i++ {
			if f, ok := vs[i].(float64); ok {
				e.V[i] = int(f)
			}
		}
	}
	return nil
}

// Gem: Edelstein in drei Güten (Splitter, Stein, makellos). Effects nach
// Platzgruppe: w Waffe, a Rüstung und Nebenhand, j Schmuck.
type Gem struct {
	ID      string               `json:"id"`
	Names   []Text               `json:"names"`
	Effects map[string]GemEffect `json:"effects"`
}

// Güten eines Edelsteins.
const GemGrades = 3

// Recipe: Rezept. Kind make (Verbrauchsgut Out, N Stück), gear (Ausrüstung
// einer der Arten in Out, durch Komma getrennt, "armor:head" = Rüstung für
// den Kopf) oder gem (Stein Out aus drei der Güte darunter).
type Recipe struct {
	ID      string         `json:"id"`
	Kind    string         `json:"kind"`
	Name    Text           `json:"name,omitempty"`
	Pic     string         `json:"pic,omitempty"`
	Out     string         `json:"out"`
	N       int            `json:"n,omitempty"`
	In      map[string]int `json:"in"`
	Salt    int            `json:"salt,omitempty"`
	Station string         `json:"station,omitempty"` // schmiede: nur in Siedlungen
	Start   bool           `json:"start,omitempty"`   // kennt jeder von Anfang an
	From    []string       `json:"from,omitempty"`    // Zerlegen dieser Arten lehrt es
}

// Service: Dienst am Amboss.
type Service struct {
	Name Text           `json:"name"`
	In   map[string]int `json:"in"`
	Salt int            `json:"salt"`
}

// Craft: Inhalt von handwerk.json.
type Craft struct {
	Mats     []Mat                     `json:"mats"`
	Gems     []Gem                     `json:"gems"`
	Salvage  map[string]map[string]int `json:"salvage"`
	Drops    map[string]map[string]int `json:"drops"`
	Recipes  []Recipe                  `json:"recipes"`
	Services map[string]Service        `json:"services"`
	Words    []Word                    `json:"words"`
}

// Word: Runenwort. Alle Sockel eines Stücks tragen genau diese Steine in
// dieser Reihenfolge; die schwächste Güte bestimmt die Stärke.
type Word struct {
	ID      string           `json:"id"`
	Name    Text             `json:"name"`
	Lore    Text             `json:"lore"`
	Gems    []string         `json:"gems"`
	Group   string           `json:"group"`   // w Waffe, a Rüstung und Schild
	Effects map[string][]int `json:"effects"` // je Güte
}

// Word: Runenwort nach Kennung.
func (s *Set) Word(id string) (Word, bool) {
	for _, w := range s.Craft.Words {
		if w.ID == id {
			return w, true
		}
	}
	return Word{}, false
}

// Mat: Werkstoff nach Kennung.
func (s *Set) Mat(id string) (Mat, bool) {
	for _, m := range s.Craft.Mats {
		if m.ID == id {
			return m, true
		}
	}
	return Mat{}, false
}

// Gem: Edelstein nach Kennung ohne Güte ("rubin").
func (s *Set) Gem(id string) (Gem, bool) {
	for _, g := range s.Craft.Gems {
		if g.ID == id {
			return g, true
		}
	}
	return Gem{}, false
}

// GemOf: "rubin_2" → Stein und Güte (1 … 3).
func (s *Set) GemOf(id string) (Gem, int, bool) {
	i := strings.LastIndexByte(id, '_')
	if i < 0 || i+2 != len(id) || id[i+1] < '1' || id[i+1] > '0'+GemGrades {
		return Gem{}, 0, false
	}
	g, ok := s.Gem(id[:i])
	return g, int(id[i+1] - '0'), ok
}

// Pouch: gültige Kennung für den Beutel (Werkstoff oder Stein mit Güte)?
func (s *Set) Pouch(id string) bool {
	if _, ok := s.Mat(id); ok {
		return true
	}
	_, _, ok := s.GemOf(id)
	return ok
}

// Recipe: nach Kennung.
func (s *Set) Recipe(id string) (Recipe, bool) {
	for _, r := range s.Craft.Recipes {
		if r.ID == id {
			return r, true
		}
	}
	return Recipe{}, false
}

// GemGroup: Platzgruppe eines Ausrüstungsplatzes für Steine.
func GemGroup(slot string) string {
	switch slot {
	case SlotWeapon:
		return "w"
	case SlotNeck, SlotRing:
		return "j"
	}
	return "a"
}
