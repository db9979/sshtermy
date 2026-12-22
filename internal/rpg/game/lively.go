package game

import (
	"math/rand/v2"
	"slices"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Lebendige Welt, zweiter Teil (Meilenstein 10b): ein Erzfeind mit
// Gedächtnis, Wetter mit Wirkung und Fraktionskriege, die mit der Zeit
// nachgerechnet werden.

// Arten im Protokoll.
const (
	EvNemesis     = "nemesis"      // Arg: Gegner, Arg2: Name (ein Held fiel, der Feind steigt auf)
	EvNemesisSeen = "nemesis_seen" // Arg: Name
	EvNemesisDown = "nemesis_down" // Arg: Name
	EvWar         = "war"          // Arg: Sieger, Arg2: Verlierer
	maxNemesis    = 5              // höchster Rang des Erzfeinds
	nemesisOdds   = 5              // 1 zu 5: der Erzfeind statt einer Begegnung
	nemesisRest   = 3              // Tage Ruhe nach einem Auftritt
	maxPower      = 30             // Macht einer Fraktion (−30 … 30)
)

// Nemesis: wer einen Helden erschlug, bekommt einen Namen, steigt auf und
// taucht wieder auf. Die Welt merkt ihn sich über den Lauf hinaus.
type Nemesis struct {
	Enemy string `json:"enemy"`
	Name  string `json:"name"`
	Title int    `json:"title"`           // Beiname (Index)
	Rank  int    `json:"rank"`            // 1 … maxNemesis
	Kills int    `json:"kills"`           // erschlagene Helden
	Last  string `json:"last,omitempty"`  // letztes Opfer
	Day   int    `json:"day,omitempty"`   // letzter Auftritt
	Met   string `json:"met,omitempty"`   // letzte Begegnung (voice.go)
	Taunt string `json:"taunt,omitempty"` // Spruch für das nächste Treffen
}

var nemesisNames = []string{"Grimm", "Narbe", "Fahlzahn", "Kralle", "Schorf", "Asch", "Rotauge", "Knirsch", "Mork", "Hagel", "Dorn", "Splitter"}

// NemesisTitles: Beinamen (in der Ansicht übersetzt).
const NemesisTitles = 8

// boosted: Werte eines Erzfeinds vom Rang r.
func boosted(e content.Enemy, r int) content.Enemy {
	if r <= 0 {
		return e
	}
	e.HP = e.HP * (6 + r) / 4
	e.Hit += 1 + r
	e.AC++
	e.Dmg.Bonus += 1 + r
	e.Level += r
	e.XP *= int64(2 + r)
	e.Salt *= 2 + r
	return e
}

// nemesisRng: eigener Zufall (lässt Kampf- und Beutezufall in Ruhe).
func (g *Game) nemesisRng(salt uint64) *rand.PCG {
	return rand.NewPCG(splitmix(g.S.Seed.Value()^g.S.Turn<<20^uint64(g.S.Minute)<<36^salt), 0x4e3e)
}

// markNemesis: der Held fiel durch Gegner e (mit Erzfeind im Kampf: nem).
func (g *Game) markNemesis(enemy string, nem bool) {
	e, ok := content.Get().Enemy(enemy)
	if !ok || e.Boss {
		return
	}
	w := &g.S.World
	switch {
	case w.Nemesis != nil && nem:
		w.Nemesis.Rank = min(maxNemesis, w.Nemesis.Rank+1)
	case w.Nemesis == nil:
		r := g.nemesisRng(0x11)
		w.Nemesis = &Nemesis{Enemy: e.ID, Name: nemesisNames[pick(r, len(nemesisNames))], Title: pick(r, NemesisTitles), Rank: 1}
	default:
		return
	}
	w.Nemesis.Kills++
	w.Nemesis.Met, w.Nemesis.Taunt = MetKill, ""
	w.Nemesis.Last = g.S.Hero.Name
	w.Nemesis.Day = g.Day()
	g.log(EvNemesis, w.Nemesis.Enemy, w.Nemesis.Name)
	g.chronicle(EvNemesis, w.Nemesis.Name, g.S.Hero.Name)
}

// nemesisBattle: statt einer Begegnung kommt manchmal der Erzfeind.
func (g *Game) nemesisBattle(bk string) bool {
	n := g.S.World.Nemesis
	if n == nil || g.Day() < n.Day+nemesisRest || g.InCrypt() || pick(g.nemesisRng(0x22), nemesisOdds) != 0 {
		return false
	}
	e, ok := content.Get().Enemy(n.Enemy)
	if !ok {
		return false
	}
	n.Day = g.Day()
	if !g.battleWith(bk, e, 1) {
		return false
	}
	b := g.S.Battle
	b.Units[1].Nem = n.Rank
	b.Units[1].HP = enemyOf(b.Units[1]).HP
	g.log(EvNemesisSeen, n.Name, "")
	g.taunt()
	return true
}

// nemesisDown: der Erzfeind ist besiegt (Rache).
func (g *Game) nemesisDown() {
	n := g.S.World.Nemesis
	if n == nil {
		return
	}
	g.log(EvNemesisDown, n.Name, "")
	g.chronicle(EvNemesisDown, n.Name, g.S.Hero.Name)
	if b := g.S.Battle; b != nil {
		b.Loot = append(b.Loot, rollItem(g.nemesisRng(0x33), g.S.Hero.Level+n.Rank, content.RarRare, content.RarLegendary))
		if it, ok := g.mythic(mythNemesis, 0x35); ok {
			b.Loot = append(b.Loot, it)
		}
		if b.Mats == nil {
			b.Mats = map[string]int{}
		}
		b.Mats["seelensplitter"]++
	}
	g.S.World.Nemesis = nil
}

// sanitizeLively: nach dem Laden.
func (g *Game) sanitizeLively() {
	w := &g.S.World
	if n := w.Nemesis; n != nil {
		e, ok := content.Get().Enemy(n.Enemy)
		if !ok || e.Boss || n.Name == "" {
			w.Nemesis = nil
		} else {
			n.Rank = min(max(n.Rank, 1), maxNemesis)
			n.Title = min(max(n.Title, 0), NemesisTitles-1)
		}
	}
	for f, v := range w.Power {
		if _, ok := content.Get().Faction(f); !ok {
			delete(w.Power, f)
		} else {
			w.Power[f] = min(max(v, -maxPower), maxPower)
		}
	}
}

// ---------------------------------------------------------------- Wetter

// Wetterarten.
const (
	WClear = "klar"
	WRain  = "regen"
	WFog   = "nebel"
	WStorm = "sturm"
)

// Weather: Wetter jetzt. Wechselt alle sechs Stunden, fest aus Seed und
// Zeit, gilt für die ganze Gegend.
func (g *Game) Weather() string { return g.weatherAt(g.S.Minute) }

func (g *Game) weatherAt(minute int64) string {
	slot := uint64(minute / (6 * 60))
	x := splitmix(g.S.Seed.Value() ^ slot*0x9e3779b97f4a7c15 ^ 0x3e47)
	switch n := x % 20; {
	case n < 10:
		return WClear
	case n < 15:
		return WRain
	case n < 18:
		return WFog
	}
	return WStorm
}

// weatherHit: Trefferabzug für Fernangriffe bei diesem Wetter.
func weatherHit(w string) int {
	switch w {
	case WStorm:
		return 2
	case WFog:
		return 1
	}
	return 0
}

// ---------------------------------------------------------------- Fraktionskriege

// warTick: für jede neu angebrochene Woche einen Zusammenstoß zweier
// verfeindeter Fraktionen nachrechnen. Ruf beim Helden stärkt eine Seite.
func (g *Game) warTick() {
	w := &g.S.World
	week := (g.Day() - 1) / 7
	if week <= w.WarWeek {
		return
	}
	from := max(w.WarWeek+1, week-3) // lange Abwesenheit: höchstens vier Wochen
	w.WarWeek = week
	var pairs [][2]string
	for _, f := range content.Get().Quests.Factions {
		for _, o := range f.Foes {
			if f.ID < o {
				pairs = append(pairs, [2]string{f.ID, o})
			}
		}
	}
	if len(pairs) == 0 {
		return
	}
	if w.Power == nil {
		w.Power = map[string]int{}
	}
	for wk := from; wk <= week; wk++ {
		r := rand.NewPCG(splitmix(g.S.Seed.Value()^uint64(wk)<<8^0x3a7), 0x3a8)
		p := pairs[pick(r, len(pairs))]
		a, b := p[0], p[1]
		sa := 10 + w.Power[a] + g.Rep(a)/10 + pick(r, 20)
		sb := 10 + w.Power[b] + g.Rep(b)/10 + pick(r, 20)
		if sb > sa {
			a, b = b, a
		}
		w.Power[a] = min(maxPower, w.Power[a]+3)
		w.Power[b] = max(-maxPower, w.Power[b]-3)
		g.log(EvWar, a, b)
	}
}

// Power: Macht einer Fraktion (−30 … 30).
func (g *Game) Power(f string) int { return g.S.World.Power[f] }

// Strongest: mächtigste und schwächste Fraktion (für Gerüchte).
func (g *Game) Strongest() (string, string) {
	var ids []string
	for f := range g.S.World.Power {
		ids = append(ids, f)
	}
	if len(ids) == 0 {
		return "", ""
	}
	slices.Sort(ids)
	hi, lo := ids[0], ids[0]
	for _, f := range ids {
		if g.Power(f) > g.Power(hi) {
			hi = f
		}
		if g.Power(f) < g.Power(lo) {
			lo = f
		}
	}
	return hi, lo
}

// powerDeal: Preisvorteil in Siedlungen mächtiger Fraktionen (−3 … 3 %).
func (g *Game) powerDeal(f string) int { return g.Power(f) / 10 }

// EnemyOf: Werte des Gegners einer Figur (Erzfeind verstärkt).
func EnemyOf(u Unit) content.Enemy { return enemyOf(u) }

// WeatherHit: Abzug für Fernangriffe bei Wetter w (für die Anzeige).
func WeatherHit(w string) int { return weatherHit(w) }

// ---------------------------------------------------------------- Hinterhalt

// AmbushShift: so viele Felder näher stehen Gegner im Hinterhalt. Aus der
// Ferne hat man dann nur ein, zwei Schüsse, bevor sie heran sind; das nimmt
// den Zauberklassen den Vorsprung der ersten Stufen.
const AmbushShift = 6

// AmbushLevel: ab dieser Stufe gibt es Hinterhalte.
const AmbushLevel = 3

// rollAmbush: Hinterhalt in Gelände bk? Promille: 200 Grundwert, mehr bei
// Nacht, Nebel und dichtem Bewuchs (eigener Zufall).
func (g *Game) rollAmbush(bk string) bool {
	if g.S.Hero.Level < AmbushLevel {
		return false // Anfänger bekommen erst Luft
	}
	p := 200
	if g.Night() {
		p += 100
	}
	if g.Weather() == WFog {
		p += 150
	}
	switch bk {
	case "wald", "moor":
		p += 100
	}
	if h := &g.S.Hero; h.Effect("traps")+h.Effect("stealth") > 0 { // wachsame Spurenleser
		p /= 2
	}
	return int(g.nemesisRng(0xa3b).Uint64()%1000) < p
}
