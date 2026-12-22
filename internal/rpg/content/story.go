package content

// Hauptgeschichte „Das verlorene Salz“ (Dominik 2026-12-21): Akte, die drei
// Seiten mit ihren Enden und die erwürfelte Vorgeschichte des Königs.

// Act: ein Akt. Goal ist eine Vorlage mit Platzhaltern (siehe game.StoryGoal).
type Act struct {
	ID    string `json:"id"`
	Title Text   `json:"title"`
	Text  Text   `json:"text"`
	Goal  Text   `json:"goal"`
	Talk  Text   `json:"talk"` // was die Leute dazu sagen (nur geschichten.json)
}

// Side: eine Fraktion, der man die Siegel anvertrauen kann.
type Side struct {
	Faction string `json:"faction"`
	Pitch   Text   `json:"pitch"`
	Ending  Text   `json:"ending"`
	EndText Text   `json:"endtext"`
}

// Figure: wer der Salzlose König einmal war (je Welt erwürfelt), mit den
// Seiten der Chronik. Platzhalter: {name}, {home}, {tower}.
type Figure struct {
	ID    string `json:"id"`
	Title Text   `json:"title"`
	Sex   string `json:"sex,omitempty"` // m, f, leer = offen (bestimmt den Vornamen)
	Pages []Text `json:"pages"`
}

// Saga: Inhalt von geschichte.json.
type Saga struct {
	Acts    []Act    `json:"acts"`
	Sides   []Side   `json:"sides"`
	Figures []Figure `json:"figures"`
}

// Act: Akt nach Kennung.
func (s *Set) Act(id string) (Act, bool) {
	for _, a := range s.Saga.Acts {
		if a.ID == id {
			return a, true
		}
	}
	for _, t := range s.Tales.List {
		for _, a := range t.Acts {
			if a.ID == id {
				return a, true
			}
		}
	}
	return Act{}, false
}

// Side: Seite nach Fraktion.
func (s *Set) Side(faction string) (Side, bool) {
	for _, sd := range s.Saga.Sides {
		if sd.Faction == faction {
			return sd, true
		}
	}
	return Side{}, false
}

// StoryPages: Seiten der Chronik je Gestalt.
const StoryPages = 5
