package content

// Fraktionen und Aufträge (Meilenstein 7) aus fraktionen.json.

// Faction: Fraktion. Settled: hat Dörfer und Städte (Händler, Aufträge).
type Faction struct {
	ID      string   `json:"id"`
	Name    Text     `json:"name"`
	Desc    Text     `json:"desc"`
	Settled bool     `json:"settled"`
	Allies  []string `json:"allies"`
	Foes    []string `json:"foes"`
}

// QuestTpl: Art eines Auftrags (Kopfgeld, Jagd, Botengang …).
type QuestTpl struct {
	Name Text `json:"name"`
	Text Text `json:"text"` // Ziel mit Platzhaltern (je Art verschieden)
}

// Story: erzählter Auftrag, einmal je Welt.
type Story struct {
	ID      string `json:"id"`
	Faction string `json:"faction"` // Ziel-Fraktion (Kopfgeld)
	Giver   string `json:"giver"`   // Fraktion, die ihn vergibt
	Tpl     string `json:"tpl"`
	Target  string `json:"target"` // Gegner (Jagd)
	N       int    `json:"n"`
	Needs   string `json:"needs,omitempty"` // „Auftrag:Wahl“, erst nach dieser Folge
	Name    Text   `json:"name"`
	Intro   Text   `json:"intro"`
	Done    Text   `json:"done"`
}

// Quests: alles zu Fraktionen und Aufträgen.
type Quests struct {
	Factions      []Faction           `json:"factions"`
	EnemyFactions map[string]string   `json:"enemy_factions"`
	Templates     map[string]QuestTpl `json:"templates"`
	Stories       []Story             `json:"stories"`
}

// Faction: nach Kennung.
func (s *Set) Faction(id string) (Faction, bool) {
	for _, f := range s.Quests.Factions {
		if f.ID == id {
			return f, true
		}
	}
	return Faction{}, false
}

// EnemyFaction: Fraktion eines Gegners.
func (s *Set) EnemyFaction(id string) string { return s.Quests.EnemyFactions[Kind(id)] }

// Story: nach Kennung.
func (s *Set) Story(id string) (Story, bool) {
	for _, x := range s.Quests.Stories {
		if x.ID == id {
			return x, true
		}
	}
	return Story{}, false
}
