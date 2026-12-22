package game

import (
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// „Hinab“: kein Land, nur ein Lager und darunter ein Schacht mit zwölf
// Ebenen. Auf jeder vierten sitzt ein Herr, der die Treppe versperrt. Ist er
// besiegt, führt von der Ebene dahinter ein Seil ins Lager und wieder
// zurück. Die Gegner richten sich nach der Tiefe, nicht nach dem Helden.

const (
	EvMist     = "mist"      // rings um das Lager ist nur Nebel
	EvDeepLord = "deep_lord" // Arg: Gegner, Arg2: Ebene; das Seil hängt
	EvNote     = "note"      // Arg: Zettel (0 …)

	// ShaftDepth: Ebenen des Schachts, RopeEvery: Abstand der Seile.
	ShaftDepth  = 12
	RopeEvery   = 4
	deepXP      = 85 // Prozent Erfahrung: im Schacht reiht sich Kampf an Kampf
	firstLordHP = 75 // Prozent Lebenspunkte des ersten Herrn
	campRange   = 3  // Felder um das Lager, die begehbar sind
	deepFast    = 21 // bis zu diesem Tag gilt der Abstieg als schnell
)

// Deep: läuft „Hinab“?
func (g *Game) Deep() bool { return g.Tale() == TaleDeep }

// Camp: Ort des Lagers.
func (g *Game) Camp() int { return g.W.PlaceAt(g.W.Start.X, g.W.Start.Y) }

// Anchor: Ebene, auf der das unterste Seil hängt (0: der Eingang).
func (g *Game) Anchor() int {
	n := 0
	for slices.Contains(g.S.World.Story.Downs, n+RopeEvery-1) {
		n += RopeEvery
	}
	return min(n, ShaftDepth-RopeEvery)
}

// DeepLord: Herr, der auf Ebene f (ab 0) die Treppe versperrt.
func (g *Game) DeepLord(f int) (content.Enemy, bool) {
	if (f+1)%RopeEvery != 0 || f+1 >= ShaftDepth {
		return content.Enemy{}, false
	}
	var pool []content.Enemy
	for _, e := range content.Get().Enemies {
		if e.Boss && !e.Final && e.Level >= f && e.Level <= f+2 {
			pool = append(pool, e)
		}
	}
	if len(pool) == 0 {
		return content.Enemy{}, false
	}
	return pool[(g.S.World.Story.Roll>>f)%uint64(len(pool))], true
}

// DeepLordDown: Herr auf Ebene f besiegt?
func (g *Game) DeepLordDown(f int) bool { return slices.Contains(g.S.World.Story.Downs, f) }

// deepLordFalls: der Weg ist frei, ab jetzt hängt hier ein Seil.
func (g *Game) deepLordFalls(e content.Enemy) {
	c := g.S.Crypt
	g.S.World.Story.Downs = append(g.S.World.Story.Downs, c.Floor)
	g.S.Hero.Stats.Bosses++
	g.log(EvDeepLord, e.ID, strconv.Itoa(c.Floor+1))
	g.chronicle(EvBossDown, e.ID, g.S.Hero.Name)
	g.lordLoot(e)
	g.findPage()
}

// deepLevel: Stufe der Gegner auf Ebene f.
func deepLevel(f int) int { return 1 + f*3/4 }

func (g *Game) deepAct() string {
	switch f := g.S.World.Story.Best; {
	case g.BossDown(g.FinalTower()):
		return "h_ende"
	case f >= 2*RopeEvery:
		return "h_grund"
	case f >= RopeEvery:
		return "h_mitte"
	}
	return "h_rand"
}

func (g *Game) deepEnding() string {
	switch {
	case g.S.Hero.Scars > 0:
		return "h_narben"
	case g.Day()-g.S.World.Story.Day <= deepFast:
		return "h_licht"
	}
	return "h_lang"
}

// inCamp: Feld nah genug am Lager (sonst Nebel).
func (g *Game) inCamp(p Point) bool { return Dist(p, g.W.Start) <= campRange }

// Mist: liegt das Feld im Nebel um das Lager?
func (g *Game) Mist(x, y int) bool { return g.Deep() && !g.inCamp(Point{X: x, Y: y}) }

// sanitizeDeep: nach dem Laden.
func (g *Game) sanitizeDeep() {
	st := &g.S.World.Story
	if !g.Deep() {
		st.Best, st.Downs = 0, nil
		return
	}
	st.Best = min(max(st.Best, 0), ShaftDepth-1)
	st.Downs = slices.DeleteFunc(st.Downs, func(f int) bool { return f < 0 || f >= ShaftDepth || (f+1)%RopeEvery != 0 })
}
