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
	EvGateSide = "gate_side" // noch keine Seite gewählt
	EvSeal     = "seal"      // Arg: Siegel, Arg2: nötig
)

// SealsNeeded: so viele Siegel öffnen den letzten Turm.
const SealsNeeded = 4

// StoryState: Fortschritt der Hauptgeschichte (gehört zur Welt).
type StoryState struct {
	ID    string `json:"id,omitempty"`    // Geschichte (leer: das verlorene Salz)
	Day   int    `json:"day,omitempty"`   // Tag, an dem sie anfing
	Roll  uint64 `json:"roll,omitempty"`  // Würfel dieses Laufs (Täter …)
	Saved []int  `json:"saved,omitempty"` // Winter: Siedlungen mit Glutkern
	Clues int    `json:"clues,omitempty"` // Mord: gefundene Spuren
	Asked []int  `json:"asked,omitempty"` // Mord: verhört
	Dead  []int  `json:"dead,omitempty"`  // Mord: weitere Opfer
	Wrong []int  `json:"wrong,omitempty"` // Mord: unschuldig angeklagt
	Den   int    `json:"den,omitempty"`   // Mord: Versteck des Täters
	Told  string `json:"told,omitempty"`  // zuletzt erzählter Akt
	Side  string `json:"side,omitempty"`  // Fraktion, der die Siegel gehören
	Pages []int  `json:"pages,omitempty"` // gefundene Chronikseiten, Erinnerungen, Zettel
	Best  int    `json:"best,omitempty"`  // Hinab: tiefste Ebene (ab 0)
	Downs []int  `json:"downs,omitempty"` // Hinab: Ebenen, deren Herr besiegt ist
	War   *War   `json:"war,omitempty"`   // Krieg der drei Banner
	Own   *Own   `json:"own,omitempty"`   // eigene Geschichte (own.go)
	Blood *Blood `json:"blood,omitempty"` // Das eigene Blut: der Wiedergänger
}

// Seals: Zahl der Siegel (besiegte Herren außer dem König und den Wächtern).
func (g *Game) Seals() int {
	n := 0
	for i := range g.W.Places {
		if g.lordDown(i) && g.SealPlace(i) {
			n++
		}
	}
	return n
}

// SealsTotal: Herren mit Siegel in dieser Welt.
func (g *Game) SealsTotal() int {
	n := 0
	for i := range g.W.Places {
		if g.SealPlace(i) {
			n++
		}
	}
	return n
}

// NeedSeals: vier, in kleinen Welten höchstens alle vorhandenen.
func (g *Game) NeedSeals() int { return min(SealsNeeded, g.SealsTotal()) }

// Act: aktueller Akt (Kennung aus geschichte.json).
func (g *Game) Act() string {
	switch g.Tale() {
	case TaleWinter:
		return g.winterAct()
	case TaleCrime:
		return g.crimeAct()
	case TaleDeep:
		return g.deepAct()
	case TaleBlood:
		return g.bloodAct()
	case TaleWar:
		return g.warAct()
	case TaleOwn:
		return g.ownAct()
	}
	switch {
	case g.BossDown(g.FinalTower()):
		return "ende"
	case g.S.World.Story.Side != "":
		return "finale"
	case g.Seals() >= g.NeedSeals():
		return "wahl"
	case g.Seals() >= 2:
		return "siegel"
	case g.Seals() == 1:
		return "spur"
	}
	return "auftakt"
}

// StoryGoal: Ort des nächsten Ziels (−1: keiner). Bis zur Wahl der schwächste
// unbesiegte Herr, bei gleicher Stufe der nähere zum Start, im Finale der Turm
// des Königs. So führt die Geschichte nie zuerst zu einem übermächtigen Herrn.
func (g *Game) StoryGoal() int {
	if g.Won() {
		return g.S.World.Abyss.Place
	}
	switch g.Tale() {
	case TaleCrime:
		return g.crimeGoal()
	case TaleBlood:
		return g.bloodGoal()
	case TaleWar:
		return g.warGoal()
	case TaleOwn:
		return g.ownGoal()
	case TaleDeep:
		return -1 // es geht nur hinab
	}
	switch g.Act() {
	case "finale", "w_finale":
		return g.FinalTower()
	case "wahl", "ende", "w_ende":
		return -1
	}
	return g.weakestLord()
}

// Figure: wer der König einmal war (fest je Welt).
func (g *Game) Figure() content.Figure {
	fs := content.Get().Saga.Figures
	return fs[splitmix(g.S.Seed.Value()^0x5a17)%uint64(len(fs))]
}

// KingName: früherer Name des Königs, passend zur Vorgeschichte; KingHome: Siedlung, aus der er stammt.
func (g *Game) KingName() string {
	r := rand.NewPCG(splitmix(g.S.Seed.Value()^0x6b1e), 7)
	first := namePartsA
	switch g.Figure().Sex {
	case "m":
		first = namesHe
	case "f":
		first = namesShe
	}
	return first[pick(r, len(first))] + " " + namePartsB[pick(r, len(namePartsB))]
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
		if g.Tale() == TaleOwn {
			g.log(EvChapter, g.OwnTitle(), "")
			return
		}
		g.log(EvAct, a, "")
	}
}

// findPage: nächste Chronikseite (Truhen in Grüften, jeder Herr eine).
func (g *Game) findPage() {
	switch g.Tale() {
	case TaleWinter, TaleWar, TaleOwn:
		return // hier gibt es keine Seiten
	case TaleCrime:
		g.findClue()
		return
	}
	st := &g.S.World.Story
	if len(st.Pages) >= content.StoryPages {
		return
	}
	p := len(st.Pages)
	st.Pages = append(st.Pages, p)
	kind := EvPage
	switch g.Tale() {
	case TaleBlood:
		kind = EvMemory
	case TaleDeep:
		kind = EvNote
	}
	g.log(kind, strconv.Itoa(p), "")
}

// gateOpen: Turm des Königs zu betreten? Erst mit den Siegeln und der Wahl,
// denn die gewählte Seite bestimmt das Ende.
func (g *Game) gateOpen(i int) bool {
	if w := g.War(); w != nil && i == g.FinalTower() {
		if !w.Open {
			g.log(EvGateWar, strconv.Itoa(g.Held(g.Banner())), strconv.Itoa(g.WarGoal()))
		}
		return w.Open
	}
	if g.Tale() == TaleOwn {
		if i == g.FinalTower() && !g.OwnFinal() {
			g.log(EvGateOwn, "", "")
			return false
		}
		return true
	}
	if i != g.FinalTower() || g.S.World.Story.Side != "" || g.Tale() == TaleCrime || g.Deep() {
		return true
	}
	if b := g.Echo(); b != nil {
		if b.Won < Duels {
			g.log(EvGateBlood, b.Name, "")
		}
		return b.Won >= Duels
	}
	if g.Tale() == TaleWinter && g.Seals() >= g.NeedSeals() {
		return true
	}
	if g.Seals() >= g.NeedSeals() {
		g.log(EvGateSide, "", "")
		return false
	}
	if g.Tale() == TaleWinter {
		g.log(EvGateIce, strconv.Itoa(g.Seals()), strconv.Itoa(g.NeedSeals()))
		return false
	}
	g.log(EvGateShut, strconv.Itoa(g.Seals()), strconv.Itoa(g.NeedSeals()))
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
	last := len(sides) - 1
	switch g.Tale() {
	case TaleWinter:
		last = max(0, len(g.FrostList())-1)
	case TaleCrime:
		last = Suspects - 1
	case TaleWar:
		last = len(g.WarPlaces()) - 1
		if g.Banner() == "" {
			last = len(Banners) - 1
		}
	case TaleOwn:
		last = max(0, len(g.OwnOptions())-1)
	case TaleBlood, TaleDeep:
		last = max(0, len(g.S.World.Story.Pages)-1)
	}
	switch k {
	case "esc", "q", "g":
		ui.Screen = ""
		return true
	case "up", "k":
		ui.Sel = max(0, ui.Sel-1)
		return true
	case "down", "j":
		ui.Sel = min(last, ui.Sel+1)
		return true
	}
	switch g.Tale() {
	case TaleWinter:
		return g.winterKey(k)
	case TaleCrime:
		return g.crimeKey(k, confirm)
	case TaleBlood:
		return (k == "enter" || k == "space") && g.Duel()
	case TaleWar:
		return g.warKey(k, confirm)
	case TaleOwn:
		return g.ownKey(k, confirm)
	case TaleDeep:
		return false
	}
	switch k {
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
	g.sanitizeTale()
	st := &g.S.World.Story
	if _, ok := content.Get().Side(st.Side); !ok && (g.Tale() != TaleCrime || st.Side != sideHunt) {
		st.Side = ""
	}
	var pages []int
	for i := range min(len(st.Pages), content.StoryPages) {
		pages = append(pages, i)
	}
	st.Pages = pages
	if _, ok := content.Get().Act(st.Told); !ok && g.Tale() != TaleOwn {
		st.Told = ""
	}
}
