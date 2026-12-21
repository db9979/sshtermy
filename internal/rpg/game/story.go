package game

import (
	"math/rand/v2"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Hauptgeschichte „Das verlorene Salz“ (Dominik 2026-12-21). Der Akt ergibt
// sich aus dem Stand der Welt: besiegte Herren sind Siegel, vier öffnen den
// Turm des Salzlosen Königs, davor wählt man eine Seite, die das Ende
// bestimmt. Wer der König früher war, ist je Welt erwürfelt und steht auf
// Chronikseiten in Grüften und bei den Herren.

// Ereignisse der Geschichte.
const (
	EvAct      = "act"       // Arg: Akt
	EvPage     = "page"      // Arg: Seite (0 …)
	EvSide     = "side"      // Arg: Fraktion
	EvGateShut = "gate_shut" // Arg: Siegel, Arg2: nötig
	EvSeal     = "seal"      // Arg: Siegel, Arg2: nötig
)

// SealsNeeded: so viele Siegel öffnen den letzten Turm.
const SealsNeeded = 4

// StoryState: Fortschritt der Hauptgeschichte (gehört zur Welt).
type StoryState struct {
	Told  string `json:"told,omitempty"`  // zuletzt erzählter Akt
	Side  string `json:"side,omitempty"`  // Fraktion, der die Siegel gehören
	Pages []int  `json:"pages,omitempty"` // gefundene Chronikseiten
}

// Seals: Zahl der Siegel (besiegte Herren außer dem König).
func (g *Game) Seals() int {
	n := 0
	ft := g.FinalTower()
	for _, i := range g.S.World.Bosses {
		if i != ft {
			n++
		}
	}
	return n
}

// SealsTotal: Herren mit Siegel in dieser Welt.
func (g *Game) SealsTotal() int {
	n := 0
	for i := range g.W.Places {
		if i != g.FinalTower() && g.CryptDepth(i) > 0 {
			n++
		}
	}
	return n
}

// sealsNeeded: vier, in kleinen Welten höchstens alle vorhandenen.
func (g *Game) sealsNeeded() int { return min(SealsNeeded, g.SealsTotal()) }

// Act: aktueller Akt (Kennung aus geschichte.json).
func (g *Game) Act() string {
	switch {
	case g.BossDown(g.FinalTower()):
		return "ende"
	case g.S.World.Story.Side != "":
		return "finale"
	case g.Seals() >= g.sealsNeeded():
		return "wahl"
	case g.Seals() >= 2:
		return "siegel"
	case g.Seals() == 1:
		return "spur"
	}
	return "auftakt"
}

// StoryGoal: Ort des nächsten Ziels (−1: keiner). Im Auftakt die Gruft am
// nächsten zum Start, danach der nächste unbesiegte Herr vom Helden aus,
// im Finale der Turm des Königs.
func (g *Game) StoryGoal() int {
	switch g.Act() {
	case "finale":
		return g.FinalTower()
	case "wahl", "ende":
		return -1
	}
	from := g.S.Pos
	if g.Act() == "auftakt" {
		from = g.W.Start
	}
	best, bd := -1, 1<<30
	for i, pl := range g.W.Places {
		if i == g.FinalTower() || g.CryptDepth(i) == 0 || g.BossDown(i) {
			continue
		}
		if d := Dist(from, Point{X: pl.X, Y: pl.Y}); d < bd {
			best, bd = i, d
		}
	}
	return best
}

// Figure: wer der König einmal war (fest je Welt).
func (g *Game) Figure() content.Figure {
	fs := content.Get().Saga.Figures
	return fs[splitmix(g.S.Seed.Value()^0x5a17)%uint64(len(fs))]
}

// KingName: früherer Name des Königs; KingHome: Siedlung, aus der er stammt.
func (g *Game) KingName() string {
	r := rand.NewPCG(splitmix(g.S.Seed.Value()^0x6b1e), 7)
	return namePartsA[pick(r, len(namePartsA))] + " " + namePartsB[pick(r, len(namePartsB))]
}

func (g *Game) KingHome() string {
	var towns []string
	for _, pl := range g.W.Places {
		if pl.Kind == world.Town || pl.Kind == world.Village {
			towns = append(towns, pl.Name)
		}
	}
	if len(towns) == 0 {
		return g.W.Places[0].Name
	}
	return towns[splitmix(g.S.Seed.Value()^0x40e)%uint64(len(towns))]
}

// storyCheck: neuen Akt ins Protokoll (einmal je Akt).
func (g *Game) storyCheck() {
	if g.NeedsHero() {
		return
	}
	if a := g.Act(); a != g.S.World.Story.Told {
		g.S.World.Story.Told = a
		g.log(EvAct, a, "")
	}
}

// findPage: nächste Chronikseite (Truhen in Grüften, jeder Herr eine).
func (g *Game) findPage() {
	st := &g.S.World.Story
	if len(st.Pages) >= content.StoryPages {
		return
	}
	p := len(st.Pages)
	st.Pages = append(st.Pages, p)
	g.log(EvPage, strconv.Itoa(p), "")
}

// gateOpen: Turm des Königs zu betreten?
func (g *Game) gateOpen(i int) bool {
	if i != g.FinalTower() || g.Seals() >= g.sealsNeeded() {
		return true
	}
	g.log(EvGateShut, strconv.Itoa(g.Seals()), strconv.Itoa(g.sealsNeeded()))
	return false
}

// ChooseSide: Siegel einer Fraktion anvertrauen (nur im dritten Akt, für immer).
func (g *Game) ChooseSide(f string) bool {
	if g.Act() != "wahl" {
		return false
	}
	if _, ok := content.Get().Side(f); !ok {
		return false
	}
	g.S.World.Story.Side = f
	g.addRep(f, 25)
	for _, sd := range content.Get().Saga.Sides {
		if sd.Faction != f {
			g.addRep(sd.Faction, -10)
		}
	}
	g.log(EvSide, f, "")
	g.chronicle(EvSide, f, g.S.Hero.Name)
	g.storyCheck()
	return true
}

// storyKey: Tasten in der Geschichte (g). In der Wahl ↑↓ und zweimal Enter.
func (g *Game) storyKey(k string) bool {
	ui := &g.S.UI
	confirm := ui.Confirm
	ui.Confirm = ""
	sides := content.Get().Saga.Sides
	switch k {
	case "esc", "q", "g":
		ui.Screen = ""
		return true
	case "up", "k":
		ui.Sel = max(0, ui.Sel-1)
		return true
	case "down", "j":
		ui.Sel = min(len(sides)-1, ui.Sel+1)
		return true
	case "enter", "space":
		if g.Act() != "wahl" || ui.Sel < 0 || ui.Sel >= len(sides) {
			return false
		}
		if confirm != "side" {
			ui.Confirm = "side"
			return true
		}
		return g.ChooseSide(sides[ui.Sel].Faction)
	}
	return confirm != ""
}

// sanitizeStory: nach dem Laden.
func (g *Game) sanitizeStory() {
	st := &g.S.World.Story
	if _, ok := content.Get().Side(st.Side); !ok {
		st.Side = ""
	}
	var pages []int
	for i := range min(len(st.Pages), content.StoryPages) {
		pages = append(pages, i)
	}
	st.Pages = pages
	if _, ok := content.Get().Act(st.Told); !ok {
		st.Told = ""
	}
}
