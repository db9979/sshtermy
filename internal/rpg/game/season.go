package game

import (
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Jahreszeiten: je zwei Wochen, jede mit einem Vorteil und einem Nachteil.
// Jede Welt beginnt im Herbst. In „Der lange Winter“ bleibt es Herbst, dort
// kommt der Winter als Frost über das Land.

const (
	Autumn = iota
	Winter
	Spring
	Summer
	NumSeasons

	EvSeason = "season" // Arg: Nummer der neuen Jahreszeit

	SeasonDays = 14
	snowSlow   = 25 // Prozent länger durch Schnee
	mudSlow    = 40 // … durch das Moor nach der Schmelze
	heatSlow   = 25 // … über Heide und Sand in der Hitze
	iceCost    = 12 // Minuten für ein Feld Eis
)

func (g *Game) seasonAt(minute int64) int {
	if g.Tale() == TaleWinter {
		return Autumn
	}
	return int(minute/(24*60)/SeasonDays) % NumSeasons
}

// Season: Jahreszeit jetzt.
func (g *Game) Season() int { return g.seasonAt(g.S.Minute) }

// SeasonLeft: Tage bis zur nächsten (0: sie wechselt nicht).
func (g *Game) SeasonLeft() int {
	if g.Tale() == TaleWinter {
		return 0
	}
	return SeasonDays - (g.Day()-1)%SeasonDays
}

// forageChance: Rasten bringt 1 zu n eine Zutat.
func (g *Game) forageChance() int {
	switch g.Season() {
	case Autumn:
		return forageOdds - 1
	case Winter:
		return 2 * forageOdds
	}
	return forageOdds
}

// seasonCost: Minuten eines Schritts in dieser Jahreszeit.
func (g *Game) seasonCost(b world.Biome, cost int) int {
	slow := 0
	switch s := g.Season(); {
	case s == Winter && b != world.Water:
		slow = snowSlow
	case s == Spring && b == world.Swamp:
		slow = mudSlow
	case s == Summer && (b == world.Steppe || b == world.Sand):
		slow = heatSlow
	}
	return cost * (100 + slow) / 100
}

// Ice: trägt das Wasser auf Feld x/y?
func (g *Game) Ice(x, y int) bool {
	return g.W.At(x, y).Biome == world.Water && (g.Season() == Winter || g.Frozen(x, y))
}

// seasonPass: Wechsel ins Protokoll.
func (g *Game) seasonPass(before int64) {
	if g.NeedsHero() || g.Deep() {
		return
	}
	if s := g.Season(); s != g.seasonAt(before) {
		g.log(EvSeason, strconv.Itoa(s), "")
	}
}

// deerOdds: Wild zieht im Frühling öfter vorbei, im Winter kaum.
func (g *Game) deerOdds() int {
	switch g.Season() {
	case Winter:
		return 5
	case Spring:
		return 2
	}
	return 3
}
