package content

// Mutation: was das Salz eines Herrn aus dem Körper macht (mutationen.json,
// Generator mutationen-gen.py). Immer Gewinn und Preis, je mit einem Wert bis
// Stufe 6 und einem ab Stufe 7. Das Bild liegt als Ebene über der Heldenfigur.
type Mutation struct {
	ID    string            `json:"id"`
	Name  Text              `json:"name"`
	Lore  Text              `json:"lore"`
	Plus  map[string][2]int `json:"plus"`
	Minus map[string][2]int `json:"minus"`
	Sprite
}

// Mutation: nach Kennung.
func (s *Set) Mutation(id string) (Mutation, bool) {
	for _, m := range s.Mutations {
		if m.ID == id {
			return m, true
		}
	}
	return Mutation{}, false
}
