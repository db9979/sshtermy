package game

import (
	"slices"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Gefahrenzonen: nahe Siedlungen ist es ruhig, weit draußen liegen Landstriche,
// in denen auch erfahrene Helden Gegner finden, die ihnen gewachsen sind.
// Dafür gibt es dort mehr zu holen. Fest aus dem Seed, nie gespeichert.

const (
	ZoneSafe  = 0 // Geleitland um die Siedlungen
	ZoneWild  = 1 // Wildnis
	ZoneBad   = 2 // Unland
	ZoneDead  = 3 // Totenland
	ZoneCount = 4

	EvZone = "zone" // Arg: Zone, die man betritt

	safeReach = 7  // Felder um eine Siedlung
	badFrom   = 26 // Abstand vom Weltanfang, ab dem Unland liegen kann
	deadFrom  = 48 // … und Totenland
	badPairs  = 30 // Prozent der Begegnungen im Unland sind zu zweit
	deadPairs = 45 // … im Totenland
	zoneGrid  = 20 // Maschenweite des Rauschens
)

// zoneChance: Häufigkeit zufälliger Begegnungen je Zone (Prozent).
var zoneChance = [ZoneCount]int{55, 100, 115, 130}

// ZoneLoot: zusätzliche Beutechance je Zone (Prozentpunkte).
var ZoneLoot = [ZoneCount]int{0, 0, 14, 30}

// Zone: Gefahrenzone des Feldes x/y.
func (g *Game) Zone(x, y int) int {
	if !g.W.In(x, y) {
		return ZoneWild
	}
	if g.zones == nil {
		g.zones = make([]uint8, g.W.W*g.W.H)
	}
	c := &g.zones[y*g.W.W+x]
	if *c == 0 {
		*c = uint8(g.zoneOf(x, y)) + 1
	}
	return int(*c) - 1
}

func (g *Game) zoneOf(x, y int) int {
	if b := g.W.At(x, y).Biome; b == world.Deep || b == world.Water {
		return ZoneWild
	}
	p := Point{X: x, Y: y}
	for _, pl := range g.W.Places {
		if (pl.Kind == world.Village || pl.Kind == world.Town) && Dist(p, Point{X: pl.X, Y: pl.Y}) <= safeReach {
			return ZoneSafe
		}
	}
	d := Dist(p, Point(g.S.World.Start))
	if d < badFrom {
		return ZoneWild
	}
	switch n := g.zoneNoise(x, y); {
	case n >= 700 && d >= deadFrom:
		return ZoneDead
	case n >= 560:
		return ZoneBad
	}
	return ZoneWild
}

// HeroZone: Zone, in der der Held steht.
func (g *Game) HeroZone() int { return g.Zone(g.S.Pos.X, g.S.Pos.Y) }

// zoneNoise: weiches Rauschen 0 … 999 (Festkomma).
func (g *Game) zoneNoise(x, y int) int {
	at := func(i, j int) int {
		return int(splitmix(g.S.Seed.Value()^uint64(i)<<12^uint64(j)<<36^0x2063) % 1000)
	}
	i, j, u, v := x/zoneGrid, y/zoneGrid, x%zoneGrid, y%zoneGrid
	top := at(i, j)*(zoneGrid-u) + at(i+1, j)*u
	low := at(i, j+1)*(zoneGrid-u) + at(i+1, j+1)*u
	return (top*(zoneGrid-v) + low*v) / (zoneGrid * zoneGrid)
}

// zoneLevels: tiefste und höchste Stufe der Gegner in einer Zone. Anfänger
// treffen nirgends auf etwas, das ihnen weit überlegen ist, ohne dass die
// Karte sie warnt.
func (g *Game) zoneLevels(zone int) (low, top int) {
	lvl := g.S.Hero.Level
	top = lvl + 1
	if lvl <= 2 || zone == ZoneSafe {
		top = lvl // die ersten Stufen: nichts Stärkeres als man selbst
	}
	switch zone {
	case ZoneBad:
		return lvl + 1, lvl + 2
	case ZoneDead:
		return lvl + 3, lvl + 3
	}
	return 1, top
}

// WildLevel: Stufe, auf der Gegner e auf Feld x/y dem Helden begegnet.
func (g *Game) WildLevel(e content.Enemy, x, y int) int {
	low, _ := g.zoneLevels(g.Zone(x, y))
	return max(e.Level, low)
}

// candidatesIn: Gegner, die im Gelände bk und in dieser Zone jetzt passen.
func (g *Game) candidatesIn(bk string, zone int) []content.Enemy {
	lvl := g.S.Hero.Level
	_, top := g.zoneLevels(zone)
	var out, all []content.Enemy
	hunted := ""
	if s := g.OwnStep(); s != nil && g.Tale() == TaleOwn && s.Goal == adventure.GoalHunt {
		hunted = s.Enemy
	}
	for _, e := range g.wildlife() {
		if !slices.Contains(e.Biomes, bk) || e.Night && !g.Night() || e.Level > top {
			continue
		}
		all = append(all, e)
		if e.Level >= lvl-5 || e.ID == hunted { // wen die Geschichte jagt, der bleibt zu finden
			out = append(out, e)
			if e.ID == hunted {
				out = append(out, e, e) // dreimal so oft wie andere, sonst wird die Suche lang
			}
		}
	}
	if len(out) == 0 && len(all) > 0 {
		// hier gibt es nichts Ebenbürtiges mehr: die Stärksten von hier
		slices.SortStableFunc(all, func(a, b content.Enemy) int { return b.Level - a.Level })
		for _, e := range all {
			if e.Level == all[0].Level {
				out = append(out, e)
			}
		}
	}
	return ownTwice(out)
}

// zoneStep: Zonenwechsel ins Protokoll (nur wenn es gefährlicher wird oder
// man die Gefahr hinter sich lässt).
func (g *Game) zoneStep(from Point) {
	a, b := g.Zone(from.X, from.Y), g.HeroZone()
	if a != b && (a >= ZoneBad || b >= ZoneBad) {
		g.log(EvZone, []string{"0", "1", "2", "3"}[b], "")
	}
}
