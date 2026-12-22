package content

// Pal: ein Gefährte, den man in der Taverne anwirbt (gefaehrten.json,
// Generator gefaehrten-gen.py). HP und Preise: Grundwert, Zuwachs je Stufe.
type Pal struct {
	ID    string `json:"id"`
	Name  Text   `json:"name"`
	Desc  Text   `json:"desc"`
	HP    [2]int `json:"hp"`
	AC    int    `json:"ac"`
	Hit   int    `json:"hit"`
	Dmg   [2]int `json:"dmg"` // Zahl und Art der Würfel
	Range int    `json:"range"`
	Speed int    `json:"speed"`
	Hire  int    `json:"hire"`
	Wage  int    `json:"wage"` // Salz je Tag
}

// Pal: nach Kennung.
func (s *Set) Pal(id string) (Pal, bool) {
	for _, p := range s.Pals {
		if p.ID == id {
			return p, true
		}
	}
	return Pal{}, false
}
