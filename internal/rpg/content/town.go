package content

// Lebendige Welt (Meilenstein 10a): Leute in den Siedlungen, ihre
// Gespräche, Gerüchte und die Eigenheiten der Dörfer (orte.json).

// Role: Rolle einer Person in einer Siedlung.
type Role struct {
	ID       string `json:"id"`
	Name     Text   `json:"name"`
	Glyph    string `json:"glyph"`
	Building string `json:"building,omitempty"` // steht vor diesem Gebäude
	Town     bool   `json:"town,omitempty"`     // nur in Städten
	Act      string `json:"act"`                // eigene Handlung im Gespräch
	Greet    []Text `json:"greet"`              // freundlich, neutral, kühl
	About    Text   `json:"about"`
}

// Towns: Inhalt von orte.json.
type Towns struct {
	First     []string          `json:"first"`
	Last      []string          `json:"last"`
	Roles     []Role            `json:"roles"`
	Buildings map[string]Text   `json:"buildings"`
	Saints    []Text            `json:"saints"`
	Taboos    []Text            `json:"taboos"`
	Dishes    []Text            `json:"dishes"`
	Rumors    map[string][]Text `json:"rumors"`
	King      map[string]Text   `json:"king"`
	Acts      map[string]Text   `json:"acts"`
	Titles    []Text            `json:"titles"` // Beinamen der Erzfeinde
}

// Role: nach Kennung.
func (s *Set) Role(id string) (Role, bool) {
	for _, r := range s.Towns.Roles {
		if r.ID == id {
			return r, true
		}
	}
	return Role{}, false
}
