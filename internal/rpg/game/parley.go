package game

import (
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Mit fast allem reden (a): Im Kampf lassen sich Gegner einmal je Kampf
// überreden abzuziehen. Das bringt halbe Erfahrung und keine Beute, ein
// Fehlschlag kostet den Zug. Sonst antwortet, was gerade in der Nähe ist:
// Brunnen, Bäume, Knochen, das Moor. Manchmal fällt dabei ein Geheimnis ab.

const (
	EvPersuade    = "persuade"     // Arg: Gegner (was er sagt)
	EvPersuadeYes = "persuade_yes" // Arg: Fraktion, Arg2: Erfahrung
	EvPersuadeNo  = "persuade_no"  // Arg: Fraktion oder herr
	EvPersuadeOne = "persuade_one" // schon versucht
	EvThing       = "thing"        // Arg: Ding, Arg2: Nummer des Spruchs

	parleyMeat  = 15 // Fleisch für Tiere
	parleyBribe = 15 // Salz für Leute
	thingOdds   = 5  // 1 zu 5: ein Geheimnis
	parleyOdds  = 35 // Prozent: ein Geheimnis zum Abschied
)

// noTalk: mit Herren, Erzfeinden, Anführern und Besatzungen ist nicht zu reden.
func noTalk(u Unit) bool {
	e := enemyOf(u)
	return e.Boss || u.Guard || u.Nem > 0 || u.Lvl > 0 || u.Echo > 0 || len(u.Traits) > 0
}

// PersuadeGift: was der Held dafür hergibt: "fleisch", "salz" oder "".
func (g *Game) PersuadeGift() (kind string, n int) {
	b := g.S.Battle
	if b == nil {
		return "", 0
	}
	h := &g.S.Hero
	switch content.Get().EnemyFaction(b.Units[b.Target].Enemy) {
	case "wildnis":
		if h.Food["fleisch"] > 0 {
			return "fleisch", 1
		}
	case "rabenkult":
	default:
		if n := 3 * h.Level; h.Salt >= n {
			return "salz", n
		}
	}
	return "", 0
}

// PersuadeChance: Aussicht in Prozent, die Gegner zum Abzug zu bewegen.
func (g *Game) PersuadeChance() int {
	b := g.S.Battle
	if b == nil || b.Talked {
		return 0
	}
	h := &g.S.Hero
	p := 25 + 5*h.talk()
	top := 0
	for _, u := range b.Units[1:] {
		if !u.Alive() {
			continue
		}
		if noTalk(u) {
			return 0
		}
		e := enemyOf(u)
		if top > 0 {
			p -= 5 // auf mehrere einzureden ist schwerer
		}
		top = max(top, e.Level)
	}
	p += 4*(h.Level-top) + g.Rep(content.Get().EnemyFaction(b.Units[b.Target].Enemy))/5
	switch k, _ := g.PersuadeGift(); k {
	case "fleisch":
		p += parleyMeat
	case "salz":
		p += parleyBribe
	}
	return min(max(p, 5), 60)
}

// parley: a im Kampf.
func (g *Game) persuade() bool {
	b := g.S.Battle
	if b.Talked {
		g.log(EvPersuadeOne, "", "")
		return true
	}
	u := b.Units[b.Target]
	f := content.Get().EnemyFaction(u.Enemy)
	if _, ok := content.Get().Parley.Foes[content.Kind(u.Enemy)]; ok {
		g.log(EvPersuade, u.Enemy, "")
	}
	if slices.ContainsFunc(b.Units[1:], func(u Unit) bool { return u.Alive() && noTalk(u) }) {
		g.log(EvPersuadeNo, "herr", "")
		return true // kostet nichts: das hätte man sich denken können
	}
	p := g.PersuadeChance()
	h := &g.S.Hero
	switch k, n := g.PersuadeGift(); k {
	case "fleisch":
		if h.Food[k] -= n; h.Food[k] <= 0 {
			delete(h.Food, k)
		}
	case "salz":
		h.Salt -= n
	}
	b.Talked = true
	r := g.leadRng(0x7a1b)
	if pick(r, 100) >= p {
		g.log(EvPersuadeNo, f, "")
		g.endHeroTurn()
		return true
	}
	xp := int64(0)
	for i := 1; i < len(b.Units); i++ {
		if u := &b.Units[i]; u.Alive() {
			xp += enemyOf(*u).XP / 2
			u.HP, u.Wind, u.Area = 0, false, nil
		}
	}
	b.XP += xp
	g.log(EvPersuadeYes, f, strconv.FormatInt(xp, 10))
	if pick(r, 100) < parleyOdds {
		g.learnSecret(r)
	}
	g.endBattle(true)
	return true
}

// thingNear: womit man hier reden kann.
func (g *Game) thingNear() (kind string, at Point) {
	around := func(p Point, f func(x, y int) string) (string, Point) {
		best, bp := "", p
		for _, d := range append([]Point{{}}, dirs4[:]...) {
			q := Point{X: p.X + d.X, Y: p.Y + d.Y}
			if k := f(q.X, q.Y); k != "" && (best == "" || best == "wand") {
				best, bp = k, q
			}
		}
		return best, bp
	}
	switch {
	case g.S.Town != nil:
		p := g.TownPlanNow()
		if p == nil {
			return "", g.S.Pos
		}
		k, at := around(Point{X: g.S.Town.X, Y: g.S.Town.Y}, func(x, y int) string {
			return map[TTile]string{OWell: "brunnen", OTree: "baum", ODoor: "tuer", OWall: "wand"}[p.At(x, y)]
		})
		if k == "" {
			k = "wiese"
		}
		return k, at
	case g.S.Crypt != nil:
		k, at := around(g.S.Crypt.Pos, func(x, y int) string {
			return map[CTile]string{CBones: "knochen", CShrine: "schrein", CWall: "wand"}[g.CryptAt(x, y)]
		})
		if k == "" {
			k = "dunkel"
		}
		return k, at
	}
	k := biomeKey(g.W.At(g.S.Pos.X, g.S.Pos.Y).Biome)
	if len(content.Get().Parley.Things[k]) == 0 {
		k = "wiese"
	}
	return k, g.S.Pos
}

// speak: a außerhalb eines Kampfs. Jedes Ding verrät höchstens einmal am Tag
// etwas, und je Tag gibt es so höchstens ein Geheimnis.
func (g *Game) speak() bool {
	k, at := g.thingNear()
	lines := content.Get().Parley.Things[k]
	if len(lines) == 0 {
		return false
	}
	g.S.Turn++
	g.pass(1)
	r := g.talkRng(0xa11)
	g.log(EvThing, k, strconv.Itoa(pick(r, len(lines))))
	key := "d:" + k + strconv.Itoa(at.X*1000+at.Y)
	if d, ok := g.S.World.Talked[key]; ok && d == g.Day() || g.S.World.Talked["d:heute"] == g.Day() {
		return true
	}
	g.talked(key, g.Day())
	if pick(r, thingOdds) == 0 && g.learnSecret(r) {
		g.talked("d:heute", g.Day())
	}
	return true
}
