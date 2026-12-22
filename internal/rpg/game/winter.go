package game

import (
	"math"
	"slices"
	"strconv"
)

// „Der lange Winter“: vom fernsten Turm aus kriecht der Frost über die Karte.
// Jeder besiegte Herr gibt einen Glutkern. In einer Siedlung entzündet, hält
// er den Frost dort für immer fern; behalten schwächt er die Frostkönigin.
// Eingefrorene Siedlungen sind stumm und machen sie stärker.

const (
	EvFrozen   = "frost"     // Arg: Siedlung, vom Frost verschluckt
	EvEmber    = "ember"     // Arg: Zahl der Glutkerne in der Hand
	EvEmberLit = "ember_lit" // Arg: Siedlung
	EvSilent   = "silent"    // Arg: eingefrorene Siedlung, niemand macht auf
	EvCold     = "cold"      // der Frost zehrt
	EvGateIce  = "gate_ice"  // Arg: Glutkerne bisher, Arg2: nötig

	winterGrace = 4  // Tage, bevor der Frost sich bewegt
	winterDays  = 42 // so lange braucht er bis zum letzten Ort
	emberGuard  = 5  // Felder um eine Siedlung mit Glut, die frei bleiben
	coldEvery   = 120
)

// frostDist: Entfernung wie auf dem Bildschirm (Zeichen sind doppelt so hoch).
func frostDist(ax, ay, bx, by int) float64 {
	dx, dy := float64(ax-bx), float64(2*(ay-by))
	return math.Sqrt(dx*dx + dy*dy)
}

// FrostReach: so weit reicht der Frost um den Turm zur Minute m.
func (g *Game) frostReach(m int64) float64 {
	t := g.FinalTower()
	if g.Tale() != TaleWinter || g.NeedsHero() || t < 0 || g.BossDown(t) {
		return -1
	}
	far := 0.0
	for _, i := range g.settlements() {
		far = max(far, frostDist(g.W.Places[i].X, g.W.Places[i].Y, g.W.Places[t].X, g.W.Places[t].Y))
	}
	days := float64(m)/(24*60) + 1 - float64(g.S.World.Story.Day) - winterGrace
	return far * min(max(days/winterDays, 0.02), 1.05)
}

func (g *Game) frozenAt(x, y int, m int64) bool { return g.frostAt(m)(x, y) }

// frostAt: der Frost zur Minute m als Funktion der Felder.
func (g *Game) frostAt(m int64) func(x, y int) bool {
	reach := g.frostReach(m)
	if reach < 0 {
		return func(int, int) bool { return false }
	}
	t := g.W.Places[g.FinalTower()]
	return func(x, y int) bool {
		// ausgefranster Rand
		edge := float64(splitmix(g.S.Seed.Value()^uint64(x/3)<<32^uint64(y/2))%7) - 3
		if frostDist(x, y, t.X, t.Y) > reach+edge {
			return false
		}
		for _, i := range g.S.World.Story.Saved {
			if frostDist(x, y, g.W.Places[i].X, g.W.Places[i].Y) <= emberGuard {
				return false
			}
		}
		return true
	}
}

// FrostMap: der Frost jetzt, für Karten (viele Felder auf einmal).
func (g *Game) FrostMap() func(x, y int) bool { return g.frostAt(g.S.Minute) }

// FrostList: entdeckte Siedlungen, die gefährdetste zuerst, dann die
// geretteten, zuletzt die verstummten.
func (g *Game) FrostList() []int {
	var out []int
	rank := map[int]int{}
	for _, i := range g.settlements() {
		if !g.Found(i) {
			continue
		}
		out = append(out, i)
		switch d := g.FrostDay(i); {
		case d > 0:
			rank[i] = d
		case d == 0:
			rank[i] = 1 << 20
		default:
			rank[i] = 1 << 21
		}
	}
	slices.SortStableFunc(out, func(a, b int) int { return rank[a] - rank[b] })
	return out
}

// CanLight: steht der Held in einer Siedlung, die einen Glutkern annimmt?
func (g *Game) CanLight() bool {
	i := g.settlementHere()
	return i >= 0 && g.Embers() > 0 && !slices.Contains(g.S.World.Story.Saved, i)
}

// Frozen: liegt das Feld im Frost?
func (g *Game) Frozen(x, y int) bool { return g.frozenAt(x, y, g.S.Minute) }

// FrozenPlace: ist die Siedlung verstummt?
func (g *Game) FrozenPlace(i int) bool {
	return i >= 0 && i < len(g.W.Places) && g.Frozen(g.W.Places[i].X, g.W.Places[i].Y)
}

// FrostDay: an diesem Tag erreicht der Frost den Ort (0: nie, −1: schon da).
func (g *Game) FrostDay(i int) int {
	if g.Tale() != TaleWinter || slices.Contains(g.S.World.Story.Saved, i) {
		return 0
	}
	if g.FrozenPlace(i) {
		return -1
	}
	for d := range winterGrace + winterDays + 4 {
		m := g.S.Minute + int64(d)*24*60
		if g.frozenAt(g.W.Places[i].X, g.W.Places[i].Y, m) {
			return int(m/(24*60)) + 1
		}
	}
	return 0
}

// Warmth: warme, gerettete und eingefrorene Siedlungen.
func (g *Game) Warmth() (warm, saved, frozen int) {
	for _, i := range g.settlements() {
		switch {
		case slices.Contains(g.S.World.Story.Saved, i):
			saved++
		case g.FrozenPlace(i):
			frozen++
		default:
			warm++
		}
	}
	return
}

// Embers: Glutkerne in der Hand.
func (g *Game) Embers() int {
	if g.Tale() != TaleWinter {
		return 0
	}
	return max(0, g.Seals()-len(g.S.World.Story.Saved))
}

// QueenPct: Lebenspunkte der Frostkönigin in Prozent mehr oder weniger.
func (g *Game) QueenPct() int {
	_, _, frozen := g.Warmth()
	n := len(g.settlements())
	return min(30, 60*frozen/max(1, n)) - min(40, 8*g.Embers())
}

func (g *Game) winterAct() string {
	switch {
	case g.BossDown(g.FinalTower()):
		return "w_ende"
	case g.Seals() >= g.NeedSeals():
		return "w_finale"
	case g.Seals() > 0:
		return "w_glut"
	}
	return "w_auftakt"
}

// LightEmber: Glutkern in der Siedlung entzünden, in der man steht.
func (g *Game) LightEmber() bool {
	if !g.CanLight() {
		return false
	}
	i := g.settlementHere()
	g.S.World.Story.Saved = append(g.S.World.Story.Saved, i)
	name := g.W.Places[i].Name
	g.log(EvEmberLit, name, "")
	g.chronicle(EvEmberLit, name, g.S.Hero.Name)
	g.addRep(g.PlaceFaction(i), 15)
	g.S.Hero.Restore()
	g.xp(int64(40+20*g.S.Hero.Level), "ember")
	return true
}

// settlementHere: Siedlung unter dem Helden, auch eine stumme (−1: keine).
func (g *Game) settlementHere() int {
	i := g.W.PlaceAt(g.S.Pos.X, g.S.Pos.Y)
	if slices.Contains(g.settlements(), i) {
		return i
	}
	return -1
}

// winterPass: Siedlungen verstummen, und wer ohne Fackel im Frost
// unterwegs ist, verliert Kraft (nie unter ein Viertel).
func (g *Game) winterPass(before int64) {
	if before/60 == g.S.Minute/60 {
		return
	}
	for _, i := range g.settlements() {
		pl := g.W.Places[i]
		if g.frozenAt(pl.X, pl.Y, g.S.Minute) && !g.frozenAt(pl.X, pl.Y, before) && g.Found(i) {
			g.log(EvFrozen, pl.Name, "")
		}
	}
	h := &g.S.Hero
	if before/coldEvery == g.S.Minute/coldEvery || g.InCrypt() || g.S.Town != nil || g.S.Battle != nil || g.S.Light > 0 {
		return
	}
	if h.HP > max(1, h.MaxHP()/4) && h.Effect("cold_res") <= 0 && g.Frozen(g.S.Pos.X, g.S.Pos.Y) {
		h.HP--
		if last := len(g.S.Log) - 1; last < 0 || g.S.Log[last].Kind != EvCold {
			g.log(EvCold, "", "")
		}
	}
}

func (g *Game) winterEnding() string {
	warm, saved, frozen := g.Warmth0()
	switch n := warm + saved + frozen; {
	case (warm+saved)*10 >= n*6:
		return "w_frueh"
	case (warm+saved)*4 >= n:
		return "w_halb"
	}
	return "w_still"
}

// Warmth0: wie Warmth, aber auch noch nach dem Sieg (dann ist der Frost weg
// und nur der Stand davor zählt).
func (g *Game) Warmth0() (warm, saved, frozen int) {
	bosses := g.S.World.Bosses
	t := g.FinalTower()
	g.S.World.Bosses = slices.DeleteFunc(slices.Clone(bosses), func(i int) bool { return i == t })
	defer func() { g.S.World.Bosses = bosses }()
	return g.Warmth()
}

// winterKey: Enter in der Geschichte entzündet einen Glutkern.
func (g *Game) winterKey(k string) bool {
	if k != "enter" && k != "space" {
		return false
	}
	return g.LightEmber()
}

// silent: Siedlung im Frost, niemand macht auf (mit Eintrag).
func (g *Game) silent(i int) bool {
	if !g.FrozenPlace(i) {
		return false
	}
	g.log(EvSilent, g.W.Places[i].Name, "")
	return true
}

// gotSeal: Eintrag für das, was ein Herr hinterlässt.
func (g *Game) gotSeal() {
	switch g.Tale() {
	case TaleWinter:
		g.log(EvEmber, strconv.Itoa(g.Embers()), "")
	case TaleCrime, TaleBlood, TaleWar: // steht schon im Protokoll
	default:
		g.log(EvSeal, strconv.Itoa(g.Seals()), strconv.Itoa(g.NeedSeals()))
	}
}
