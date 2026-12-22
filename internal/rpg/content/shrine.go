package content

// Schreine in den Grüften und Eigenschaften der Anführer (schreine.json).

// Shrine: ein Altar mit Segen und Preis.
type Shrine struct {
	ID      string         `json:"id"`
	Name    Text           `json:"name"`
	Lore    Text           `json:"lore"`
	Gain    Text           `json:"gain"`
	Price   Text           `json:"price"`
	Effects map[string]int `json:"effects,omitempty"` // Wirkung wie bei Ausrüstung
	Per     int            `json:"per,omitempty"`     // je so viele Stufen eins mehr (nur Gutes)
	Fights  int            `json:"fights,omitempty"`  // hält so viele Kämpfe
	Blood   int            `json:"blood,omitempty"`   // Preis: Prozent der Lebenspunkte
	Salt    int            `json:"salt,omitempty"`    // Preis: Salz je Stufe
	XP      int            `json:"xp,omitempty"`      // mehr Erfahrung in Prozent
	Heal    bool           `json:"heal,omitempty"`    // füllt alles auf
	Foe     bool           `json:"foe,omitempty"`     // ruft einen Anführer
	Random  bool           `json:"random,omitempty"`  // würfelt
	Hidden  bool           `json:"hidden,omitempty"`  // steht nirgends, nur Folge
}

// LeadTrait: Eigenschaft eines Anführers.
type LeadTrait struct {
	ID    string `json:"id"`
	Name  Text   `json:"name"`
	Desc  Text   `json:"desc"`
	Group string `json:"group,omitempty"` // höchstens eine je Gruppe
}

// Marvels: Inhalt von schreine.json.
type Marvels struct {
	Shrines []Shrine    `json:"shrines"`
	Traits  []LeadTrait `json:"traits"`
}

// Shrine: Schrein nach Kennung.
func (s *Set) Shrine(id string) (Shrine, bool) {
	for _, x := range s.Marvels.Shrines {
		if x.ID == id {
			return x, true
		}
	}
	return Shrine{}, false
}

// LeadTrait: Eigenschaft nach Kennung.
func (s *Set) LeadTrait(id string) (LeadTrait, bool) {
	for _, x := range s.Marvels.Traits {
		if x.ID == id {
			return x, true
		}
	}
	return LeadTrait{}, false
}
