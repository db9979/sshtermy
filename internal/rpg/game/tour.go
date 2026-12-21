package game

// Rundgang „Erste Schritte“: vier Karten unten auf der Karte. Sie halten
// nichts auf; jede geht weiter, sobald man getan hat, was sie zeigt, Esc
// beendet den Rundgang.

// TourCards: Zahl der Karten.
const TourCards = 4

// tourCheck: nach jeder Eingabe die nächste Karte, wenn die jetzige erledigt ist.
func (g *Game) tourCheck(k string) {
	t := &g.S.UI.Tour
	if *t <= 0 || g.NeedsHero() {
		return
	}
	h := &g.S.Hero
	done := false
	switch *t {
	case 1: // gehen
		done = h.Stats.Steps >= 3
	case 2: // Hier-Kasten, Hauptziel, Spuren
		done = h.Stats.Steps >= 15 || g.S.UI.Screen == ScrStory || g.S.UI.Screen == ScrQuests
	case 3: // Kampf
		done = g.S.Battle != nil || h.Stats.Kills > 0
	case 4: // Held und Gepäck
		done = g.S.UI.Screen == ScrSheet || g.S.UI.Screen == ScrInv || g.S.UI.Screen == ScrTalents
	}
	if done {
		*t++
		if *t > TourCards {
			*t = 0
		}
	}
}
