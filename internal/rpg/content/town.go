package content

import (
	"slices"
	"strconv"
	"strings"
)

// Lebendige Welt (Meilenstein 10a): Leute in den Siedlungen, ihre
// Gespräche, Gerüchte und die Eigenheiten der Dörfer (orte.json).

// Role: Rolle einer Person in einer Siedlung.
type Role struct {
	ID       string `json:"id"`
	Name     Text   `json:"name"`
	Sex      string `json:"sex,omitempty"` // m, f, leer = offen (bestimmt den Vornamen)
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
	Women     []string          `json:"women"` // Frauennamen aus First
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
	Folk      []Text            `json:"folk"`   // was Leute auf der Straße sagen
	Looks     map[string]Text   `json:"looks"`  // was man über Dinge denkt
}

// FirstFor: Vorname an Stelle i, oder der nächste danach, der zu sex passt.
func (t *Towns) FirstFor(i int, sex string) string {
	for k := range t.First {
		n := t.First[(i+k)%len(t.First)]
		if sex == "" || slices.Contains(t.Women, n) == (sex == "f") {
			return n
		}
	}
	return t.First[i]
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

// Note: Satz zu einer Beobachtung im Ort („leute:3“, „tier:huhn“, „kamin“).
func (t *Towns) Note(note string) string {
	if n, ok := strings.CutPrefix(note, "leute:"); ok {
		if i, err := strconv.Atoi(n); err == nil && i >= 0 && i < len(t.Folk) {
			return t.Folk[i].S()
		}
		return ""
	}
	return t.Looks[note].S()
}
