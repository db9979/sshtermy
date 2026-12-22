package content

// Erfolge (erfolge.json): gelten über alle Helden und Welten und geben nur
// Ruhm, keine Werte. Bild: n/e_<ID>.

// Deed: ein Erfolg. Measure sagt, was game.deedCount dafür zählt.
type Deed struct {
	ID      string `json:"id"`
	Rank    int    `json:"rank"` // 1 Bronze, 2 Silber, 3 Gold, 4 Salz
	Measure string `json:"measure"`
	Goal    int    `json:"goal"`
	Name    Text   `json:"name"`
	Desc    Text   `json:"desc"`
}

// Deed: Erfolg nach Kennung.
func (s *Set) Deed(id string) (Deed, bool) {
	for _, d := range s.Deeds {
		if d.ID == id {
			return d, true
		}
	}
	return Deed{}, false
}
