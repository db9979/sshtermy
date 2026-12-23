package game

import (
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Fraktionen und Aufträge (Meilenstein 7). Jede Siedlung gehört einer
// Fraktion; ihr Ruf bestimmt Preise, Herberge und Aufträge. Wer Mitglieder
// einer Fraktion erschlägt, verliert dort Ruf und gewinnt bei ihren
// Feinden. Salz teilen (s) bringt Ruf und ein Geheimnis. Der Ruf gehört
// der Welt: nach einem Lauf erinnert sie sich noch an die Hälfte.

// Ruf-Grenzen.
const (
	RepMin    = -100
	RepMax    = 100
	MaxQuests = 5
)

// Stufen des Rufs.
const (
	RepHated    = -2 // ≤ −60
	RepHostile  = -1 // ≤ −20: kein Handel, keine Herberge
	RepNeutral  = 0
	RepFriendly = 1 // ≥ 20
	RepHonored  = 2 // ≥ 50
	RepRevered  = 3 // ≥ 80
)

// RepTier: Stufe eines Rufwerts.
func RepTier(v int) int {
	switch {
	case v <= -60:
		return RepHated
	case v <= -20:
		return RepHostile
	case v >= 80:
		return RepRevered
	case v >= 50:
		return RepHonored
	case v >= 20:
		return RepFriendly
	}
	return RepNeutral
}

// Rep: Ruf bei einer Fraktion.
func (g *Game) Rep(f string) int { return g.S.World.Rep[f] }

// addRep: Ruf ändern; Verbündete ziehen zu einem Drittel mit, Feinde
// umgekehrt.
func (g *Game) addRep(f string, d int) {
	fac, ok := content.Get().Faction(f)
	if !ok || d == 0 {
		return
	}
	if g.S.World.Rep == nil {
		g.S.World.Rep = map[string]int{}
	}
	set := func(id string, v int) {
		g.S.World.Rep[id] = min(max(g.S.World.Rep[id]+v, RepMin), RepMax)
	}
	set(f, d)
	for _, a := range fac.Allies {
		set(a, d/3)
	}
	for _, o := range fac.Foes {
		set(o, -d/3)
	}
}

// famous: der Name eilt voraus, jede Fraktion hat schon Gutes gehört.
func (g *Game) famous() {
	if g.S.World.Rep == nil {
		g.S.World.Rep = map[string]int{}
	}
	for _, f := range content.Get().Quests.Factions {
		g.S.World.Rep[f.ID] = min(g.S.World.Rep[f.ID]+10, RepMax)
	}
}

// PlaceFaction: Fraktion einer Siedlung ("" für andere Orte). Hängt nur von
// der Welt ab: Städte gehören der Salzgilde, Dörfer am Wasser dem
// Küstenvolk, im Wald der Haintreue, im Moor den Moorschwestern, sonst dem
// Grauen Orden oder der Gilde.
func (g *Game) PlaceFaction(i int) string {
	if i < 0 || i >= len(g.W.Places) {
		return ""
	}
	if k := g.WarIndex(i); k >= 0 {
		return g.War().Own[k]
	}
	pl := g.W.Places[i]
	switch pl.Kind {
	case world.Town:
		return "salzgilde"
	case world.Village:
	default:
		return ""
	}
	var n [world.NumBiomes]int
	for dy := -3; dy <= 3; dy++ {
		for dx := -3; dx <= 3; dx++ {
			if g.W.In(pl.X+dx, pl.Y+dy) {
				n[g.W.At(pl.X+dx, pl.Y+dy).Biome]++
			}
		}
	}
	switch {
	case n[world.Swamp] >= 8:
		return "moorschwestern"
	case n[world.Water]+n[world.Deep]+n[world.Sand] >= 10:
		return "kuestenvolk"
	case n[world.Forest] >= 12:
		return "haintreue"
	case (pl.X+pl.Y)%3 == 0:
		return "salzgilde"
	}
	return "grauer_orden"
}

// Shunned: Siedlung i will nichts mit dem Helden zu tun haben.
func (g *Game) Shunned(i int) bool {
	f := g.PlaceFaction(i)
	return f != "" && RepTier(g.Rep(f)) <= RepHostile
}

// repDeal: Preisvorteil in Prozent durch den Ruf (−20 … +20).
func (g *Game) repDeal() int {
	if s := g.S.Shop; s != nil {
		f := g.PlaceFaction(s.Place)
		return RepPrice(g.Rep(f)) + g.powerDeal(f)
	}
	return 0
}

// killRep: ein besiegter Gegner verändert den Ruf (still, ohne Protokoll).
func (g *Game) killRep(e content.Enemy) {
	f := content.Get().EnemyFaction(e.ID)
	if f == "wildnis" {
		// Tiere: nur die Haintreue nimmt es übel, und auch das nur wenig
		if pick(g.rng, 3) == 0 {
			g.addRep("haintreue", -1)
		}
		return
	}
	g.addRep(f, -3)
}

// ---------------------------------------------------------------- Salz teilen

// RitualCost: Salz für das Teilen in einer Siedlung.
func (g *Game) RitualCost() int { return 5 + 2*g.S.Hero.Level }

// RitualDone: diese Woche hier schon Salz geteilt?
func (g *Game) RitualDone(i int) bool {
	w, ok := g.S.World.Rituals[strconv.Itoa(i)]
	return ok && w == (g.Day()-1)/7
}

// shareSalt: s in einer Siedlung. Bringt Ruf und ein Geheimnis: der Weg zu
// einem noch unbekannten Ort.
func (g *Game) shareSalt() bool {
	i := g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y)
	f := g.PlaceFaction(i)
	h := &g.S.Hero
	switch {
	case f == "":
		g.log(EvRitualNo, "place", "")
		return true
	case g.RitualDone(i):
		g.log(EvRitualNo, "week", "")
		return true
	case h.Salt < g.RitualCost():
		g.log(EvNoSalt, strconv.Itoa(g.RitualCost()), "")
		return true
	}
	h.Salt -= g.RitualCost()
	if g.S.World.Rituals == nil {
		g.S.World.Rituals = map[string]int{}
	}
	g.S.World.Rituals[strconv.Itoa(i)] = (g.Day() - 1) / 7
	g.addRep(f, 6+4*min(g.S.Hero.Effect("salt_rite"), 1))
	g.log(EvRitual, f, strconv.Itoa(g.RitualCost()))
	g.tellPlace()
	return true
}

// tellPlace: jemand verrät den nächsten noch unbekannten Ort.
func (g *Game) tellPlace() {
	best, bd := -1, 1<<30
	for j, pl := range g.W.Places {
		if g.Found(j) || g.Deep() {
			continue
		}
		if d := Dist(g.S.Pos, Point{X: pl.X, Y: pl.Y}); d < bd {
			best, bd = j, d
		}
	}
	if best >= 0 {
		pl := g.W.Places[best]
		g.S.World.Found = append(g.S.World.Found, best)
		g.see(pl.X, pl.Y)
		g.log(EvSecret, pl.Name, DirKey(pl.X-g.S.Pos.X, pl.Y-g.S.Pos.Y)+"|"+strconv.Itoa(bd))
	}
}

// DirKey: Himmelsrichtung als festes Kürzel (n, no, o, so, s, sw, w, nw).
func DirKey(dx, dy int) string {
	ns, ew := "", ""
	if dy*2 < -abs(dx) {
		ns = "n"
	} else if dy*2 > abs(dx) {
		ns = "s"
	}
	if dx*2 > abs(dy) {
		ew = "o"
	} else if dx*2 < -abs(dy) {
		ew = "w"
	}
	if ns+ew == "" {
		return "hier"
	}
	return ns + ew
}

// ---------------------------------------------------------------- Aufträge

// Quest: angenommener oder angebotener Auftrag.
type Quest struct {
	ID      string `json:"id"`
	Tpl     string `json:"tpl"`             // bounty, hunt, courier, explore, offering, fetch
	Story   string `json:"story,omitempty"` // erzählter Auftrag
	Giver   int    `json:"giver"`           // Siedlung (Index in Places)
	Faction string `json:"faction"`         // Fraktion des Gebers
	Target  string `json:"target,omitempty"`
	Place   int    `json:"place"` // Zielort (−1: keiner)
	N       int    `json:"n,omitempty"`
	Have    int    `json:"have,omitempty"`
	Stage   int    `json:"stage,omitempty"` // 1: zurück zum Geber
	XP      int64  `json:"xp"`
	Salt    int    `json:"salt"`
	Rep     int    `json:"rep"`
	Item    bool   `json:"item,omitempty"`
	Day     int    `json:"day,omitempty"`
}

// Board: Anschlag einer Siedlung in einer Woche.
type Board struct {
	Place  int     `json:"place"`
	Week   int     `json:"week"`
	Offers []Quest `json:"offers,omitempty"`
}

// tplsOf: welche Aufträge eine Fraktion vergibt (Art, Ziel).
var tplsOf = map[string][][2]string{
	"salzgilde":      {{"bounty", "freie_klingen"}, {"courier", ""}, {"fetch", ""}, {"explore", ""}},
	"grauer_orden":   {{"bounty", "rabenkult"}, {"bounty", "freie_klingen"}, {"explore", ""}, {"courier", ""}},
	"haintreue":      {{"hunt", "wolf"}, {"hunt", "keiler"}, {"offering", ""}, {"bounty", "rabenkult"}},
	"kuestenvolk":    {{"hunt", "kuestenkrebs"}, {"courier", ""}, {"fetch", ""}, {"explore", ""}},
	"moorschwestern": {{"courier", ""}, {"fetch", ""}, {"hunt", "moorschlinger"}, {"offering", ""}},
}

// board: Angebote einer Siedlung (fest aus Seed, Ort und Woche).
func (g *Game) board(i int) *Board {
	week := (g.Day() - 1) / 7
	if b := g.S.Board; b != nil && b.Place == i && b.Week == week {
		return b
	}
	b := &Board{Place: i, Week: week}
	f := g.PlaceFaction(i)
	if f == "" {
		return b
	}
	r := rand.NewPCG(splitmix(g.S.Seed.Value()^uint64(i)<<16^uint64(week)<<40), 0x9e57)
	// zuerst ein erzählter Auftrag dieser Fraktion, den es noch nicht gab;
	// was aus einer Entscheidung folgt, geht vor
	stories := slices.Clone(content.Get().Quests.Stories)
	slices.SortStableFunc(stories, func(a, b content.Story) int { return strings.Compare(b.Needs, a.Needs) })
	for _, s := range stories {
		if s.Giver != f || !g.chosen(s.Needs) || slices.Contains(g.S.StoryDone, s.ID) || g.questActive(s.ID) {
			continue
		}
		if q, ok := g.makeQuest(r, i, f, s.Tpl, s.Target, s.Faction, s.N); ok {
			q.Story = s.ID
			q.ID = "s-" + s.ID
			b.Offers = append(b.Offers, q)
			break
		}
	}
	tpls := tplsOf[f]
	for k := 0; len(b.Offers) < 3 && k < 8; k++ {
		t := tpls[pick(r, len(tpls))]
		target, fac := t[1], ""
		if t[0] == "bounty" {
			target, fac = "", t[1]
		}
		q, ok := g.makeQuest(r, i, f, t[0], target, fac, 0)
		if !ok {
			continue
		}
		q.ID = "q" + strconv.Itoa(i) + "-" + strconv.Itoa(week) + "-" + strconv.Itoa(k)
		if g.questActive(q.ID) {
			continue
		}
		b.Offers = append(b.Offers, q)
	}
	g.S.Board = b
	return b
}

func (g *Game) questActive(id string) bool {
	for _, q := range g.S.Quests {
		if q.ID == id || q.Story != "" && "s-"+q.Story == id || q.Story == id {
			return true
		}
	}
	return false
}

// makeQuest: Auftrag einer Art; false, wenn es in dieser Welt kein
// passendes Ziel gibt.
func (g *Game) makeQuest(r *rand.PCG, giver int, f, tpl, target, fac string, n int) (Quest, bool) {
	lvl := g.S.Hero.Level
	q := Quest{Tpl: tpl, Giver: giver, Faction: f, Place: -1, Rep: 8, Salt: 8 + 5*lvl, XP: int64(30 + 20*lvl)}
	from := Point{X: g.W.Places[giver].X, Y: g.W.Places[giver].Y}
	near := func(kinds ...world.PlaceKind) int {
		// ein Ort der Art in erreichbarer Ferne, bevorzugt noch nicht besucht
		best, bd := -1, 1<<30
		for j, pl := range g.W.Places {
			if j == giver || !slices.Contains(kinds, pl.Kind) {
				continue
			}
			d := Dist(from, Point{X: pl.X, Y: pl.Y}) + pick(r, 20)
			if slices.Contains(g.S.World.Visited, j) {
				d += 40
			}
			if d < bd {
				best, bd = j, d
			}
		}
		return best
	}
	switch tpl {
	case "bounty":
		q.Target, q.N = fac, max(n, 3+pick(r, 3))
		q.XP, q.Salt = int64(40+30*lvl), 10+6*lvl
	case "hunt":
		if _, ok := content.Get().Enemy(target); !ok {
			return q, false
		}
		q.Target, q.N = target, max(n, 2+pick(r, 3))
		q.XP, q.Salt = int64(40+30*lvl), 10+6*lvl
	case "courier":
		q.Place = near(world.Village, world.Town)
	case "explore":
		q.Place = near(world.Ruin, world.Tower, world.Shrine)
	case "offering":
		q.Place = near(world.Shrine)
		q.N = max(n, 10+5*lvl)
		q.Salt = 0
		q.Rep = 12
	case "fetch":
		q.Place = near(world.Ruin, world.Tower)
		q.XP = int64(40 + 30*lvl)
	default:
		return q, false
	}
	if q.Place < 0 && tpl != "bounty" && tpl != "hunt" {
		return q, false
	}
	q.Item = pick(r, 3) == 0
	return q, true
}

// takeQuest: Angebot o vom Anschlag annehmen.
func (g *Game) takeQuest(o int) bool {
	b := g.S.Board
	if b == nil || o < 0 || o >= len(b.Offers) {
		return false
	}
	if len(g.S.Quests) >= MaxQuests {
		g.log(EvQuestFull, strconv.Itoa(MaxQuests), "")
		return true
	}
	q := b.Offers[o]
	q.Day = g.Day()
	b.Offers = append(b.Offers[:o:o], b.Offers[o+1:]...)
	g.S.Quests = append(g.S.Quests, q)
	g.log(EvQuestTake, g.Label(q), "")
	if q.Tpl == "courier" && q.Place == q.Giver {
		g.completeQuest(len(g.S.Quests) - 1)
	}
	return true
}

// Label: Auftrag als festes Kürzel fürs Protokoll, das ohne Spielstand
// lesbar bleibt: "s|Geschichte" oder "t|Art|Ziel|Zielort".
func (g *Game) Label(q Quest) string {
	if q.Story != "" {
		return "s|" + q.Story
	}
	place := ""
	if p := q.QuestGoal(); p >= 0 && p < len(g.W.Places) {
		place = g.W.Places[p].Name
	}
	if q.Place >= 0 && q.Place < len(g.W.Places) && q.Stage == 0 {
		place = g.W.Places[q.Place].Name
	}
	return "t|" + q.Tpl + "|" + q.Target + "|" + place
}

// QuestByID: angenommener Auftrag (für Anzeige im Protokoll).
func (g *Game) QuestByID(id string) (Quest, bool) {
	for _, q := range g.S.Quests {
		if q.ID == id {
			return q, true
		}
	}
	for _, q := range g.S.QuestsDone {
		if q.ID == id {
			return q, true
		}
	}
	if b := g.S.Board; b != nil {
		for _, q := range b.Offers {
			if q.ID == id {
				return q, true
			}
		}
	}
	return Quest{}, false
}

// questKill: Fortschritt bei Kopfgeld und Jagd.
func (g *Game) questKill(e content.Enemy) {
	g.ownKill(e)
	f := content.Get().EnemyFaction(e.ID)
	for i := range g.S.Quests {
		q := &g.S.Quests[i]
		if q.Stage > 0 || !(q.Tpl == "bounty" && q.Target == f || q.Tpl == "hunt" && q.Target == e.ID) {
			continue
		}
		q.Have++
		if q.Have >= q.N {
			q.Stage = 1
			g.log(EvQuestReady, g.Label(*q), "")
		} else {
			g.log(EvQuestStep, g.Label(*q), strconv.Itoa(q.Have)+"/"+strconv.Itoa(q.N))
		}
	}
}

// questArrive: Ankunft an Ort i (Botengang, Erkundung, Opfer, Bergung, Rückkehr).
func (g *Game) questArrive(i int) {
	for k := 0; k < len(g.S.Quests); k++ {
		q := &g.S.Quests[k]
		done := false
		switch {
		case q.Stage == 1 && q.Giver == i:
			done = true
		case q.Stage == 0 && q.Place == i:
			switch q.Tpl {
			case "courier", "explore":
				done = true
			case "offering":
				if g.S.Hero.Salt < q.N {
					g.log(EvNoSalt, strconv.Itoa(q.N), "")
					continue
				}
				g.S.Hero.Salt -= q.N
				done = true
			case "fetch":
				q.Stage = 1
				g.log(EvRelic, g.Label(*q), g.W.Places[i].Name)
			}
		}
		if done {
			g.completeQuest(k)
			k--
		}
	}
}

// completeQuest: Belohnung, Ruf, erzählter Abschluss.
func (g *Game) completeQuest(k int) {
	q := g.S.Quests[k]
	g.S.Quests = append(g.S.Quests[:k:k], g.S.Quests[k+1:]...)
	h := &g.S.Hero
	h.Salt += q.Salt
	g.addRep(q.Faction, q.Rep)
	g.log(EvQuestDone, g.Label(q), strconv.FormatInt(q.XP, 10)+"|"+strconv.Itoa(q.Salt))
	if q.Story != "" && !slices.Contains(g.S.StoryDone, q.Story) {
		g.S.StoryDone = append(g.S.StoryDone, q.Story)
	}
	g.S.QuestsDone = append(g.S.QuestsDone, q)
	if len(g.S.QuestsDone) > 50 {
		g.S.QuestsDone = g.S.QuestsDone[len(g.S.QuestsDone)-50:]
	}
	h.Stats.Quests++
	if q.Item {
		g.gain(g.ownLoot(rollItem(g.rng, h.Level+1, content.RarUncommon, content.RarSet)))
	}
	g.xp(q.XP, "quest")
	if q.Story != "" {
		g.offerFate(q.Story)
	}
}

// abandonQuest: Auftrag aufgeben (kostet etwas Ruf beim Geber).
func (g *Game) abandonQuest(k int) {
	q := g.S.Quests[k]
	g.S.Quests = append(g.S.Quests[:k:k], g.S.Quests[k+1:]...)
	g.addRep(q.Faction, -2)
	g.log(EvQuestDrop, g.Label(q), "")
	g.S.QuestsDone = append(g.S.QuestsDone, q) // für den Namen im Protokoll
	if len(g.S.QuestsDone) > 50 {
		g.S.QuestsDone = g.S.QuestsDone[len(g.S.QuestsDone)-50:]
	}
}

// QuestGoal: Ort, zu dem der Auftrag gerade führt (−1: keiner, etwa Jagd).
func (q Quest) QuestGoal() int {
	if q.Stage == 1 {
		return q.Giver
	}
	return q.Place
}

// questKey: Tasten in der Auftragsliste. Seite 0 = angenommen, 1 = Anschlag.
func (g *Game) questKey(k string) bool {
	ui := &g.S.UI
	confirm := ui.Confirm
	ui.Confirm = ""
	var b *Board
	if i := g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y); g.PlaceFaction(i) != "" && !g.Shunned(i) {
		b = g.board(i)
	}
	n := len(g.S.Quests)
	if ui.Side == 1 {
		if b == nil {
			ui.Side = 0
		} else {
			n = len(b.Offers)
		}
	}
	if ui.Side == 2 {
		n = len(g.S.Fates)
	}
	switch k {
	case "esc", "q":
		ui.Screen, ui.Sel, ui.Side = "", 0, 0
		return true
	case "tab", "left", "right", "h", "l":
		for {
			ui.Side, ui.Sel = (ui.Side+1)%3, 0
			if ui.Side == 0 || ui.Side == 1 && b != nil || ui.Side == 2 && len(g.S.Fates) > 0 {
				return true
			}
		}
	case "up", "k":
		ui.Sel = max(0, ui.Sel-1)
		return true
	case "down", "j":
		ui.Sel = min(max(0, n-1), ui.Sel+1)
		return true
	case "enter", "space":
		if ui.Side == 1 && b != nil && ui.Sel < len(b.Offers) {
			g.takeQuest(ui.Sel)
			ui.Sel = min(ui.Sel, max(0, len(b.Offers)-1))
			return true
		}
		return confirm != ""
	case "d":
		if ui.Side != 0 || ui.Sel >= len(g.S.Quests) {
			return confirm != ""
		}
		if confirm != "abandon" {
			ui.Confirm = "abandon"
			return true
		}
		g.abandonQuest(ui.Sel)
		ui.Sel = min(ui.Sel, max(0, len(g.S.Quests)-1))
		return true
	}
	return confirm != ""
}

// CurrentBoard: Anschlag am Standort (nil: keiner oder man ist unerwünscht).
func (g *Game) CurrentBoard() *Board {
	if i := g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y); g.PlaceFaction(i) != "" && !g.Shunned(i) && !g.FrozenPlace(i) && !g.Deep() {
		return g.board(i)
	}
	return nil
}

// sanitizeQuests: nach dem Laden (Orte in Grenzen, Arten bekannt).
func (g *Game) sanitizeQuests() {
	ok := func(q Quest) bool {
		_, known := content.Get().Quests.Templates[q.Tpl]
		inPlace := func(i int) bool { return i >= -1 && i < len(g.W.Places) }
		return known && q.Giver >= 0 && q.Giver < len(g.W.Places) && inPlace(q.Place) && q.N >= 0 && q.Have >= 0
	}
	keep := func(qs []Quest, maxN int) []Quest {
		out := qs[:0:0]
		for _, q := range qs {
			if ok(q) && len(out) < maxN {
				out = append(out, q)
			}
		}
		return out
	}
	g.S.Quests = keep(g.S.Quests, MaxQuests)
	g.S.QuestsDone = keep(g.S.QuestsDone, 50)
	if b := g.S.Board; b != nil {
		if b.Place < 0 || b.Place >= len(g.W.Places) {
			g.S.Board = nil
		} else {
			b.Offers = keep(b.Offers, 6)
		}
	}
	for f, v := range g.S.World.Rep {
		if _, known := content.Get().Faction(f); !known {
			delete(g.S.World.Rep, f)
			continue
		}
		g.S.World.Rep[f] = min(max(v, RepMin), RepMax)
	}
}

// ---------------------------------------------------------------- Ruf-Fenster

// FactionRing: Platz der Fraktion i von n im Netz des Ruf-Fensters, als
// Anteil von Breite und Höhe. Oben beginnend, im Uhrzeigersinn.
func FactionRing(i, n int) (x, y float64) {
	a := 2*math.Pi*float64(i)/float64(max(n, 1)) - math.Pi/2
	return 0.5 + 0.37*math.Cos(a), 0.475 + 0.36*math.Sin(a)
}

// CrestShare: Höhe eines Wappens im Netz (Anteil der kürzeren Seite). In
// niedrigen Fenstern ist es kleiner, damit kein Name ein Wappen verdeckt.
func CrestShare(rows int, chosen bool) float64 {
	k := 0.175
	if rows < 17 {
		k = 0.145
	}
	if chosen {
		k *= 1.23
	}
	return k
}

// NextTier: der nächste höhere Rufwert, ab dem eine neue Stufe gilt.
func NextTier(v int) (need int, ok bool) {
	for _, s := range []int{-59, -19, 20, 50, 80} {
		if v < s {
			return s, true
		}
	}
	return 0, false
}

// RepPrice: Preisvorteil in Prozent bei Rufwert v (wie beim Händler).
func RepPrice(v int) int { return v / 5 }

// FactionPlaces: bekannte Siedlungen einer Fraktion.
func (g *Game) FactionPlaces(f string) (out []int) {
	for i := range g.W.Places {
		if g.Found(i) && g.PlaceFaction(i) == f {
			out = append(out, i)
		}
	}
	return out
}

// FactionFolk: schon begegnete Gegner, die zu einer Fraktion gehören.
func (g *Game) FactionFolk(f string) (out []content.Enemy) {
	rows, _, _ := g.Beasts()
	for _, r := range rows {
		if r.Known && content.Get().EnemyFaction(r.Enemy.ID) == f {
			out = append(out, r.Enemy)
		}
	}
	return out
}
