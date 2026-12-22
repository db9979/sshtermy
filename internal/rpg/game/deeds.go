package game

import (
	"slices"
	"strings"
	"time"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Erfolge (E): eine Sammlung über alle Helden. Sie stehen wie Fundbuch und
// Bestiarium in State.Finds und wandern damit in jede neue Welt. Sie geben
// keine Werte, sonst wäre der zehnte Held stärker als der erste.

const (
	// EvTrophy: Arg: Erfolg
	EvTrophy = "trophy"

	trophyPrefix = "erfolg:"
	dayPrefix    = "tag:" // beendete Tagesläufe: tag:2026-12-22 (N: Punkte)
)

func isTrophy(key string) bool {
	id, ok := strings.CutPrefix(key, trophyPrefix)
	if ok {
		_, ok = content.Get().Deed(id)
	}
	return ok
}

func isDay(key string) bool {
	d, ok := strings.CutPrefix(key, dayPrefix)
	if ok {
		_, err := time.Parse(time.DateOnly, d)
		ok = err == nil
	}
	return ok
}

// tally: Zählstände, die sich aus den Finds ergeben (über alle Helden).
type tally struct {
	kills, lords, beasts, masters, uniques, mythic, words, dishes, daily, score int
}

func (g *Game) tally() (t tally) {
	c := content.Get()
	for key, f := range g.S.Finds { // nur Summen: die Reihenfolge ist gleich
		if id, ok := strings.CutPrefix(key, beastPrefix); ok {
			e, _ := c.Enemy(id)
			t.beasts++
			t.kills += f.N
			if e.Boss && f.N > 0 {
				t.lords++
			}
			if f.N >= BeastMaster {
				t.masters++
			}
			continue
		}
		switch {
		case isWord(key):
			t.words++
		case isDish(key):
			t.dishes++
		case isDay(key):
			t.daily++
			t.score = max(t.score, f.N)
		case !strings.Contains(key, ":"):
			if u, ok := c.Unique(key); ok {
				t.uniques++
				if u.Mythic {
					t.mythic++
				}
			}
		}
	}
	return t
}

// deedCount: Stand zu einem Maß.
func (g *Game) deedCount(measure string, t tally) int {
	h := &g.S.Hero
	yes := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	switch measure {
	case "kills":
		return t.kills
	case "lords":
		return t.lords
	case "beasts":
		return t.beasts
	case "masters":
		return t.masters
	case "uniques":
		return t.uniques
	case "mythic":
		return t.mythic
	case "words":
		return t.words
	case "dishes":
		return t.dishes
	case "daily":
		return t.daily
	case "score":
		return t.score
	case "level":
		return h.Level
	case "visited":
		return h.Stats.Visited
	case "steps":
		return int(h.Stats.Steps)
	case "climbs":
		return h.Stats.Climbs
	case "quests":
		return h.Stats.Quests
	case "riddles":
		return h.Stats.Riddles
	case "crafted":
		return h.Stats.Crafted
	case "gambles":
		return h.Stats.Gambles
	case "graves":
		return h.Stats.Graves
	case "salt":
		return h.Salt
	case "pal":
		return yes(h.Pal != nil)
	case "mount":
		return yes(h.Mount == "pferd")
	case "camp":
		if c := h.Camp; c != nil {
			return 1 + yes(c.Chest) + yes(c.Garden) + yes(c.Hearth)
		}
	case "fates":
		n := 0
		for _, f := range g.S.Fates {
			n += yes(f.Told)
		}
		return n
	case "won":
		return yes(g.Won())
	case "grade":
		return yes(g.Won() && g.Grade() > 0)
	case "abyss":
		return max(g.S.World.AbyssBest, func() int {
			if g.Won() {
				return g.S.World.Abyss.Best
			}
			return 0
		}())
	}
	return 0
}

// trophies: nach jeder Eingabe, was ist neu geschafft? Im Tageslauf zählt
// nur der Abschluss (sonst bekäme man dort alles noch einmal gemeldet).
func (g *Game) trophies() {
	if g.NeedsHero() || g.S.Daily != "" {
		return
	}
	g.awardTrophies()
}

func (g *Game) awardTrophies() {
	t := g.tally()
	for _, d := range content.Get().Deeds {
		key := trophyPrefix + d.ID
		if _, ok := g.S.Finds[key]; ok || g.deedCount(d.Measure, t) < d.Goal {
			continue
		}
		if g.S.Finds == nil {
			g.S.Finds = map[string]Find{}
		}
		g.S.Finds[key] = Find{Hero: g.S.Hero.Name, Day: g.Day(), Lvl: g.S.Hero.Level}
		g.log(EvTrophy, d.ID, "")
		g.fresh = append(g.fresh, d.ID)
	}
}

// TakeTrophies: gerade geschaffte Erfolge (für die Meldung), danach leer.
func (g *Game) TakeTrophies() []string {
	f := g.fresh
	g.fresh = nil
	return f
}

// TrophyRow: ein Erfolg mit Stand.
type TrophyRow struct {
	Deed content.Deed
	Find Find
	Done bool
	Have int // höchstens Deed.Goal
}

// Trophies: alle Erfolge in fester Reihenfolge und wie viele geschafft sind.
func (g *Game) Trophies() (rows []TrophyRow, done int) {
	t := g.tally()
	for _, d := range content.Get().Deeds {
		f, ok := g.S.Finds[trophyPrefix+d.ID]
		r := TrophyRow{Deed: d, Find: f, Done: ok, Have: min(g.deedCount(d.Measure, t), d.Goal)}
		if ok {
			r.Have = d.Goal
			done++
		}
		rows = append(rows, r)
	}
	return rows, done
}

// NextTrophies: die n offenen Erfolge, denen am wenigsten fehlt.
func NextTrophies(rows []TrophyRow, n int) []int {
	var open []int
	for i, r := range rows {
		if !r.Done && r.Have > 0 && r.Deed.Goal > 1 {
			open = append(open, i)
		}
	}
	slices.SortStableFunc(open, func(a, b int) int {
		return rows[b].Have*rows[a].Deed.Goal - rows[a].Have*rows[b].Deed.Goal
	})
	return open[:min(n, len(open))]
}

func (g *Game) trophyKey(k string) bool {
	rows, _ := g.Trophies()
	return g.gridKey(k, "E", len(rows))
}
