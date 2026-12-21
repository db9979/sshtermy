package content

// Zauberbuch (Dominik 2026-12-21: „viel viel mehr Zauber zum Erlernen und
// Finden“). Zauberklassen lernen Zauber ihrer Schulen, die anderen Klassen
// Kniffe (kosten Ausdauer). Werte entstehen im Generator aus einer
// Budget-Formel je Stufe; TestSpellBalance prüft sie.

// School: Schule der Magie.
type School struct {
	ID      string `json:"id"`
	Name    Text   `json:"name"`
	Element string `json:"element"`
}

// Spell: ein Zauber oder Kniff.
//
// Arten: bolt (Einzelziel, Trefferwurf), area (alle um das Ziel), chain
// (springt weiter), drain (Schaden, halb als Heilung), heal, shield
// (Rüstung für Runden), hold (Ziel setzt aus), weaken (Rüstung des Ziels
// sinkt), light (Licht in Grüften), reveal (Land erkunden), home (zurück
// in die Siedlung), calm (unterwegs keine Begegnungen).
type Spell struct {
	ID      string `json:"id"`
	School  string `json:"school"`
	Kind    string `json:"kind"`
	Level   int    `json:"level"`
	Name    Text   `json:"name"`
	Desc    Text   `json:"desc"`
	Die     int    `json:"die,omitempty"`
	N       int    `json:"n,omitempty"`
	Element string `json:"element,omitempty"`
	Radius  int    `json:"radius,omitempty"`
	Jumps   int    `json:"jumps,omitempty"`
	Turns   int    `json:"turns,omitempty"`
	Amount  int    `json:"amount,omitempty"`
	Cool    int    `json:"cool,omitempty"`
	Cost    int    `json:"cost"`
	Range   int    `json:"range"`
	Field   bool   `json:"field,omitempty"` // auch außerhalb des Kampfes
	Attr    string `json:"attr,omitempty"`  // Kniffe: Attribut (sonst das der Klasse)
	Class   string `json:"class,omitempty"` // nur diese Klasse lernt ihn (Grundzauber)
}

// Arten, die ein Ziel im Kampf brauchen.
func (sp Spell) Targeted() bool {
	switch sp.Kind {
	case "bolt", "area", "chain", "drain", "hold", "weaken":
		return true
	}
	return false
}

// InBattle: im Kampf wirkbar.
func (sp Spell) InBattle() bool {
	switch sp.Kind {
	case "light", "reveal", "home", "calm":
		return false
	}
	return true
}

// Trick: Kniff (Ausdauer statt Mana).
func (sp Spell) Trick() bool { return sp.School == "kniffe" }

// Spells: Inhalt von zauber.json.
type Spells struct {
	Schools []School            `json:"schools"`
	Classes map[string][]string `json:"classes"`
	Start   map[string][]string `json:"start"`
	List    []Spell             `json:"spells"`
}

// Spell: Zauber nach Kennung.
func (s *Set) Spell(id string) (Spell, bool) {
	for _, sp := range s.Spells.List {
		if sp.ID == id {
			return sp, true
		}
	}
	return Spell{}, false
}

// School: Schule nach Kennung.
func (s *Set) School(id string) (School, bool) {
	for _, sc := range s.Spells.Schools {
		if sc.ID == id {
			return sc, true
		}
	}
	return School{}, false
}

// ClassSpells: alle Zauber, die eine Klasse lernen kann (Schule, dann Stufe).
func (s *Set) ClassSpells(class string) []Spell {
	var out []Spell
	for _, sc := range s.Spells.Classes[class] {
		for _, sp := range s.Spells.List {
			if sp.School == sc && (sp.Class == "" || sp.Class == class) {
				out = append(out, sp)
			}
		}
	}
	return out
}

// CanLearn: Klasse hat Zugang zur Schule des Zaubers.
func (s *Set) CanLearn(class, spell string) bool {
	sp, ok := s.Spell(spell)
	if !ok {
		return false
	}
	if sp.Class != "" && sp.Class != class {
		return false
	}
	for _, sc := range s.Spells.Classes[class] {
		if sc == sp.School {
			return true
		}
	}
	return false
}
