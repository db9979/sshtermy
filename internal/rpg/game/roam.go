package game

import (
	"math/rand/v2"
	"slices"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// Wesen auf der Karte: in der Nähe des Helden ziehen Gegner und Wild umher.
// Jäger wittern ihn und kommen näher, Schwache nehmen Reißaus, die anderen
// gehen ihrer Wege. Wer einem Umherziehenden in den Rücken fällt, ist im Kampf
// zuerst am Zug. Dafür gibt es weniger Begegnungen aus dem Nichts.

// Roamer: ein Wesen auf der Karte.
type Roamer struct {
	ID   string `json:"id"` // Gegner oder Wild
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Mood int    `json:"mood,omitempty"`
	Left int    `json:"left,omitempty"` // Schritte, bis die Lust vergeht
}

const (
	MoodWander = 0
	MoodHunt   = 1
	MoodFlee   = 2

	Deer = "reh"
	Hare = "hase"

	EvRoamHunt  = "roam_hunt"  // Arg: Gegner, der den Helden gewittert hat
	EvRoamLost  = "roam_lost"  // Arg: Gegner, der die Spur verliert
	EvRoamCatch = "roam_catch" // Arg: Wild, Arg2: Fleisch
	EvSurprise  = "surprise"   // Arg: überraschter Gegner

	roamFoes  = 5  // so viele Gegner höchstens
	roamGame  = 2  // … und Wild
	roamNear  = 8  // Abstand, in dem Wesen auftauchen
	roamFar   = 18 // weiter weg: aus den Augen verloren
	roamSpawn = 26 // Prozent je Schritt
	roamHunt  = 12 // Schritte, die ein Jäger dranbleibt
	roamRest  = 10 // Schritte Ruhe danach

	// roamShare: so viel bleibt von den Begegnungen aus dem Nichts (Prozent).
	roamShare = 58
)

// Game: ist das Wesen Wild?
func (r Roamer) Game() bool { return r.ID == Deer || r.ID == Hare }

func (r Roamer) pos() Point { return Point{X: r.X, Y: r.Y} }

// RoamAt: Wesen auf Feld x/y (-1: keins).
func (g *Game) RoamAt(x, y int) int {
	return slices.IndexFunc(g.S.Roam, func(r Roamer) bool { return r.X == x && r.Y == y })
}

// roamFits: kann Wesen id auf Feld p stehen?
func (g *Game) roamFits(p Point) bool {
	if !g.W.In(p.X, p.Y) || g.W.PlaceAt(p.X, p.Y) >= 0 {
		return false
	}
	b := g.W.At(p.X, p.Y).Biome
	return world.Passable(b) && b != world.Mount
}

// roam: ein Schritt der Welt um den Helden. camp: er rastet, dann traut sich
// niemand ans Feuer.
func (g *Game) roam(camp bool) {
	if g.Deep() || g.InCrypt() || g.S.Battle != nil || g.NeedsHero() || g.S.Town != nil {
		return
	}
	r := g.leadRng(0x70a3)
	hero := g.S.Pos
	g.S.Roam = slices.DeleteFunc(g.S.Roam, func(m Roamer) bool {
		if e, ok := content.Get().Enemy(m.ID); ok && e.Night && !g.Night() {
			return true // mit dem Morgen verschwunden
		}
		return Dist(m.pos(), hero) > roamFar
	})
	for i := 0; i < len(g.S.Roam); i++ {
		g.roamMove(i, r, camp)
		if m := g.S.Roam[i]; m.pos() == hero {
			g.roamMeet(i, true)
			return
		}
	}
	g.roamSpawn(r)
}

// roamMove: Wesen i entscheidet sich und geht höchstens ein Feld.
func (g *Game) roamMove(i int, r *rand.PCG, camp bool) {
	m := &g.S.Roam[i]
	hero := g.S.Pos
	d := Dist(m.pos(), hero)
	h := &g.S.Hero
	notice := 5 - min(2, h.Effect("stealth"))
	if g.Night() {
		notice++
	}
	if m.Left > 0 {
		m.Left--
	}
	e, foe := content.Get().Enemy(m.ID)
	shy := !foe || e.Role == RoleCoward && h.Level >= e.Level || g.WildLevel(e, m.X, m.Y) <= h.Level-4
	switch {
	case m.Mood == MoodHunt && (m.Left == 0 || camp || g.S.Calm > 0 || g.Zone(m.X, m.Y) == ZoneSafe):
		m.Mood, m.Left = MoodWander, roamRest
		g.log(EvRoamLost, m.ID, "")
	case m.Mood == MoodFlee && d > notice+2:
		m.Mood = MoodWander
	case m.Mood != MoodWander || d > notice:
	case shy:
		m.Mood = MoodFlee
	case m.Left == 0 && !camp && g.S.Calm == 0 && g.Zone(m.X, m.Y) != ZoneSafe && g.Visible(m.X, m.Y):
		m.Mood, m.Left = MoodHunt, roamHunt
		g.log(EvRoamHunt, m.ID, "")
	}
	pace := 45 // Prozent
	if m.Mood != MoodWander {
		pace = 70 // wer geradeaus läuft, entkommt oder holt ein
	}
	if pick(r, 100) >= pace {
		return
	}
	best, score := m.pos(), 0
	if m.Mood == MoodWander {
		best = Point{X: m.X, Y: m.Y}
		s := dirs8[pick(r, len(dirs8))]
		if p := (Point{X: m.X + s.X, Y: m.Y + s.Y}); g.roamFree(p, i) && p != hero {
			best = p
		}
		m.X, m.Y = best.X, best.Y
		return
	}
	for k, s := range dirs8 {
		p := Point{X: m.X + s.X, Y: m.Y + s.Y}
		if !g.roamFree(p, i) || p == hero && m.Mood == MoodFlee {
			continue
		}
		// erst der Abstand, dann die Luftlinie, damit niemand auf der Stelle tanzt
		dx, dy := p.X-hero.X, p.Y-hero.Y
		v := Dist(p, hero)*1000 + dx*dx + dy*dy
		if m.Mood == MoodHunt {
			v = -v
		}
		if k == 0 || best == m.pos() || v > score {
			best, score = p, v
		}
	}
	m.X, m.Y = best.X, best.Y
}

// roamFree: Feld p für Wesen i frei? (Das Feld des Helden zählt als frei.)
func (g *Game) roamFree(p Point, i int) bool {
	if p != g.S.Pos && !g.roamFits(p) {
		return false
	}
	j := g.RoamAt(p.X, p.Y)
	return j < 0 || j == i
}

// roamSpawn: am Rand der Sicht taucht etwas Neues auf.
func (g *Game) roamSpawn(r *rand.PCG) {
	if pick(r, 100) >= roamSpawn {
		return
	}
	foes, deer := 0, 0
	for _, m := range g.S.Roam {
		if m.Game() {
			deer++
		} else {
			foes++
		}
	}
	reach := max(roamNear, g.SightRange()+1)
	for range 8 {
		p := Point{X: g.S.Pos.X + pick(r, 2*reach+1) - reach, Y: g.S.Pos.Y + pick(r, 2*reach+1) - reach}
		if Dist(p, g.S.Pos) < reach || !g.roamFits(p) || g.RoamAt(p.X, p.Y) >= 0 {
			continue
		}
		b, zone := g.W.At(p.X, p.Y).Biome, g.Zone(p.X, p.Y)
		if deer < roamGame && zone <= ZoneWild && pick(r, g.deerOdds()) == 0 {
			switch b {
			case world.Forest:
				g.S.Roam = append(g.S.Roam, Roamer{ID: Deer, X: p.X, Y: p.Y})
				return
			case world.Plain, world.Steppe:
				g.S.Roam = append(g.S.Roam, Roamer{ID: Hare, X: p.X, Y: p.Y})
				return
			}
		}
		if foes >= roamFoes || zone == ZoneSafe {
			return
		}
		if cs := g.candidatesIn(biomeKey(b), zone); len(cs) > 0 {
			g.S.Roam = append(g.S.Roam, Roamer{ID: cs[pick(r, len(cs))].ID, X: p.X, Y: p.Y})
		}
		return
	}
}

// roamMeet: Held und Wesen i treffen sich. caught: das Wesen kam zum Helden.
func (g *Game) roamMeet(i int, caught bool) {
	m := g.S.Roam[i]
	g.S.Roam = slices.Delete(g.S.Roam, i, i+1)
	if m.Game() {
		n := 1
		if m.ID == Deer {
			n = 2
		}
		g.S.Hero.addFood("fleisch", n)
		g.log(EvRoamCatch, m.ID, []string{"", "1", "2"}[n])
		return
	}
	e, ok := content.Get().Enemy(m.ID)
	if !ok {
		return
	}
	bk := wildKey(g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome)
	g.surpriseNext = !caught && m.Mood != MoodHunt
	g.wildBattle(bk, e, g.candidatesIn(bk, g.HeroZone()), caught)
}

// sanitizeRoam: nur bekannte Wesen auf begehbaren Feldern.
func (g *Game) sanitizeRoam() {
	g.S.Roam = slices.DeleteFunc(g.S.Roam, func(m Roamer) bool {
		e, ok := content.Get().Enemy(m.ID)
		return !m.Game() && (!ok || e.Boss) || m.Mood < 0 || m.Mood > MoodFlee || !g.roamFits(m.pos())
	})
	if len(g.S.Roam) > roamFoes+roamGame {
		g.S.Roam = g.S.Roam[:roamFoes+roamGame]
	}
	if len(g.S.Roam) == 0 {
		g.S.Roam = nil
	}
}
