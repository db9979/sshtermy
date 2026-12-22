package content

// Kochen (kueche.json, Generator kueche-gen.py): Zutaten aus der Gegend und
// von Tieren, Gerichte wirken einige Kämpfe lang. Die Gerichte sind die
// Leibspeisen der Siedlungen aus orte.json, in derselben Reihenfolge.

// Food: Zutat. „kraut“ liegt als Werkstoff im Beutel, der Rest im Vorrat.
type Food struct {
	ID   string `json:"id"`
	Name Text   `json:"name"`
	From Text   `json:"from"`
}

// Dish: Gericht mit einem Wert bis Stufe 6 und einem ab Stufe 7.
type Dish struct {
	ID      string            `json:"id"`
	Name    Text              `json:"name"`
	In      map[string]int    `json:"in"`
	Effects map[string][2]int `json:"effects"`
	Start   bool              `json:"start"` // kennt jeder
	Lore    Text              `json:"lore"`
}

// Kitchen: Inhalt von kueche.json.
type Kitchen struct {
	Foods  []Food                    `json:"foods"`
	Dishes []Dish                    `json:"dishes"`
	Forage map[string][]string       `json:"forage"` // Gelände → Zutaten beim Rasten
	Kills  map[string]map[string]int `json:"kills"`
}

// Dish: nach Kennung.
func (s *Set) Dish(id string) (Dish, bool) {
	for _, d := range s.Kitchen.Dishes {
		if d.ID == id {
			return d, true
		}
	}
	return Dish{}, false
}
