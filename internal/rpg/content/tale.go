package content

import "strings"

// Wählbare Hauptgeschichten (Dominik 2026-12-22: „können wir auch verschiedene
// main stories anbieten“). Jede hat Akte, Enden und eine Bildtafel. „Das
// verlorene Salz“ steht in geschichte.json, die übrigen in geschichten.json.

// Größe einer Bildtafel in Pixeln.
const (
	PanelW = 44
	PanelH = 24
)

// TaleSalt: die erste Geschichte, Voreinstellung und Stand alter Spielstände.
const TaleSalt = "salz"

// TaleOwn: Geschichte aus einem eigenen Abenteuer. Ihre Texte stehen im
// Spielstand (game.Module), nicht in den Inhalten.
const TaleOwn = "eigen"

// Tale: eine Hauptgeschichte.
type Tale struct {
	ID      string   `json:"id"`
	Title   Text     `json:"title"`
	Hard    int      `json:"hard"` // 1 leicht … 3 schwer
	Lead    Text     `json:"lead"`
	Feel    Text     `json:"feel"`
	Length  Text     `json:"length"`
	Ask     Text     `json:"ask"`              // Frage an die Leute im Ort
	Locked  bool     `json:"locked,omitempty"` // erst nach dem ersten beendeten Lauf
	Acts    []Act    `json:"acts,omitempty"`
	Pages   []Text   `json:"pages,omitempty"` // Erinnerungen, Zettel (StoryPages Stück)
	Endings []Ending `json:"endings,omitempty"`
}

// Ending: ein Ende.
type Ending struct {
	ID    string `json:"id"`
	Title Text   `json:"title"`
	Text  Text   `json:"text"`
}

// Trait: Merkmal der Verdächtigen im Kriminalfall, mit einer Spur je Wert.
type Trait struct {
	ID     string `json:"id"`
	Name   Text   `json:"name"`
	Values []Text `json:"values"`
	Clues  []Text `json:"clues"`
}

// Crime: Bausteine für „Der Mörder von Eisbrück“.
type Crime struct {
	Traits  []Trait `json:"traits"`
	Alibis  []Text  `json:"alibis"`
	Victims []Text  `json:"victims"`
}

// Tales: Inhalt von geschichten.json.
type Tales struct {
	List  []Tale `json:"tales"`
	Crime Crime  `json:"crime"`
}

// Tale: Geschichte nach Kennung ("" = das verlorene Salz).
func (s *Set) Tale(id string) (Tale, bool) {
	if id == "" {
		id = TaleSalt
	}
	if id == TaleOwn {
		return Tale{ID: id, Title: Text{De: "Eigene Geschichte", En: "A story of its own"}, Hard: 2, Ask: Text{De: "Fragen, was los ist", En: "Ask what is going on"}}, true
	}
	for _, t := range s.Tales.List {
		if t.ID == id {
			return t, true
		}
	}
	return Tale{}, false
}

// TaleEnds: alle Enden einer Geschichte (bei der ersten die drei Seiten).
func (s *Set) TaleEnds(id string) []Ending {
	t, _ := s.Tale(id)
	if t.ID != TaleSalt {
		return t.Endings
	}
	out := make([]Ending, 0, len(s.Saga.Sides))
	for _, sd := range s.Saga.Sides {
		out = append(out, Ending{ID: sd.Faction, Title: sd.Ending, Text: sd.EndText})
	}
	return out
}

// EndingOf: Ende nach Kennung, mit der Geschichte, zu der es gehört.
func (s *Set) EndingOf(id string) (Ending, Tale, bool) {
	for _, t := range s.Tales.List {
		for _, e := range s.TaleEnds(t.ID) {
			if e.ID == id {
				return e, t, true
			}
		}
	}
	return Ending{}, Tale{}, false
}

// Panel: Bildtafel als Farben (nil: gibt es nicht).
func (s *Set) Panel(id string) [][]string {
	p, ok := s.Panels[id]
	if !ok {
		return nil
	}
	out := make([][]string, 0, len(p.Px))
	for _, row := range p.Px {
		line := make([]string, 0, PanelW)
		for _, ch := range strings.Split(row, "") {
			line = append(line, p.Pal[ch])
		}
		out = append(out, line)
	}
	return out
}
