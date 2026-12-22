package content

// Weichen aus folgen.json: Entscheidungen am Ende erzählter Aufträge.

// RepGain: Ruf bei einer Fraktion.
type RepGain struct {
	F string `json:"f"`
	N int    `json:"n"`
}

// Outcome: was eine Entscheidung bringt oder kostet, sofort oder Tage später.
type Outcome struct {
	Text   Text      `json:"text"`             // nur bei späteren Folgen
	Salt   int       `json:"salt,omitempty"`   // in Einheiten, wächst mit der Stufe
	Rep    []RepGain `json:"rep,omitempty"`    // Ruf
	Item   int       `json:"item,omitempty"`   // 1: ungewöhnlich oder besser
	Foes   string    `json:"foes,omitempty"`   // diese Fraktion lauert auf
	Secret bool      `json:"secret,omitempty"` // ein unbekannter Ort
	Quest  string    `json:"quest,omitempty"`  // neuer erzählter Auftrag
}

// FateOption: eine der zwei oder drei Möglichkeiten.
type FateOption struct {
	ID    string  `json:"id"`
	Name  Text    `json:"name"`
	Say   Text    `json:"say"` // was gleich danach geschieht
	Now   Outcome `json:"now"`
	Later Outcome `json:"later"`
}

// Fate: Entscheidung nach dem Auftrag Story.
type Fate struct {
	Story string       `json:"story"`
	Text  Text         `json:"text"`
	Opts  []FateOption `json:"opts"`
}

// Fate: Entscheidung zu einem erzählten Auftrag.
func (s *Set) Fate(story string) (Fate, bool) {
	for _, f := range s.Fates {
		if f.Story == story {
			return f, true
		}
	}
	return Fate{}, false
}
