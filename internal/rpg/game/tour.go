package game

import (
	"math/rand/v2"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Rundgang „Erste Schritte“: Karten, die den ersten Helden einer Welt einmal
// durch alles führen, was das Spiel ausmacht: gehen, Talent, Kampf, Beute,
// Ort, Leute, Gruft, Rast. Sie halten nichts auf; jede geht weiter, sobald
// man getan hat, was sie zeigt. Den ersten Kampf stellt der Rundgang selbst,
// mit einem leichten Gegner und sicherer Beute. Esc beendet ihn.

// Karten des Rundgangs.
const (
	TourWalk = 1 + iota
	TourLook
	TourFight
	TourGear
	TourTalent
	TourTown
	TourTalk
	TourCrypt
	TourDeep
	TourRest

	TourCards = TourRest // Zahl der Karten

	EvTour = "tour" // Rundgang geschafft. Arg: Salz

	tourAmbush = 5 // Schritte, bis sich der erste Gegner zeigt
	tourSalt   = 30
	tourFoe    = "ratte"
)

// tourCheck: nach jeder Eingabe die nächste Karte, wenn die jetzige erledigt ist.
func (g *Game) tourCheck(k string) {
	ui := &g.S.UI
	if ui.Tour <= 0 || g.NeedsHero() {
		return
	}
	h := &g.S.Hero
	done := false
	switch ui.Tour {
	case TourWalk:
		done = h.Stats.Steps >= 3
	case TourLook: // Hier-Kasten, Hauptziel, Spuren
		done = h.Stats.Steps >= 15 || ui.Screen == ScrStory || ui.Screen == ScrQuests
	case TourTalent:
		done = len(h.Talents) > 0
	case TourFight:
		if done = h.Stats.Kills > 0 && g.S.Battle == nil; !done {
			g.tourFight()
		}
	case TourGear:
		done = ui.Screen == ScrInv
	case TourTown:
		done = g.S.Town != nil
	case TourTalk:
		done = g.S.Town != nil && g.S.Town.NPC >= 0 || len(g.S.Quests) > 0
	case TourCrypt:
		done = g.InCrypt()
	case TourDeep:
		done = g.S.Crypt == nil || g.S.Crypt.Floor > 0
	case TourRest:
		done = g.S.Battle == nil && (k == "." || k == "5" || k == "space")
	}
	if !done {
		return
	}
	ui.Tour++
	ui.TourAt = h.Stats.Steps
	for ui.Tour <= TourCards && g.tourSkips(ui.Tour) {
		ui.Tour++
	}
	if ui.Tour > TourCards {
		ui.Tour, ui.TourAt = 0, 0
		g.tourReward()
	}
}

// tourSkips: Karte passt nicht zu dieser Geschichte oder ist schon erledigt.
func (g *Game) tourSkips(n int) bool {
	h := &g.S.Hero
	switch n {
	case TourTalent:
		return h.TalentPts <= 0
	case TourFight:
		return h.Stats.Kills > 0
	case TourTown:
		return g.S.Town != nil || g.TourPlace(TourTown) < 0
	case TourTalk:
		return g.TourPlace(TourTown) < 0
	case TourCrypt:
		return g.TourPlace(TourCrypt) < 0
	}
	return false
}

// TourPlace: der Ort, zu dem die Karte schickt (−1: keiner).
func (g *Game) TourPlace(n int) int {
	if g.Deep() {
		if n == TourCrypt {
			return g.Camp()
		}
		return -1
	}
	best, far := -1, 0
	for i, p := range g.W.Places {
		fits := p.Kind == world.Village || p.Kind == world.Town
		if n == TourCrypt {
			fits = p.Kind == world.Ruin
		}
		if d := Dist(Point{X: p.X, Y: p.Y}, g.S.Pos); fits && (best < 0 || d < far) {
			best, far = i, d
		}
	}
	return best
}

// tourFight: nach ein paar Schritten stellt sich ein leichter Gegner in den
// Weg und trägt etwas Brauchbares bei sich.
func (g *Game) tourFight() {
	h := &g.S.Hero
	if h.Stats.Steps < g.S.UI.TourAt+tourAmbush || g.Plane() != "welt" || g.S.UI.Screen != "" || g.S.Battle != nil ||
		g.S.Calm > 2*calmAfter || // ein Zauber hält alles fern
		g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y) >= 0 {
		return
	}
	e, ok := content.Get().Enemy(tourFoe)
	if !ok || !g.battleWith("wiese", e, 1) || g.S.Battle == nil {
		return
	}
	r := rand.NewPCG(1, g.W.Seed)
	g.S.Battle.Loot = append(g.S.Battle.Loot, rollItem(r, 1, content.RarUncommon, content.RarUncommon))
}

// tourReward: kleine Ausrüstung für den Weg.
func (g *Game) tourReward() {
	it := newItem("heiltrank", 0, 1)
	it.N = 2
	g.gain(it)
	g.S.Hero.Salt += tourSalt
	g.log(EvTour, "", "")
}
