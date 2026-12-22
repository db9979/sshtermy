package game

import (
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Rollen der Gegner im Kampf: jede verlangt eine andere Antwort. Dazu
// gemischte Gruppen und der Preis der Flucht.

const (
	RoleShield = "schild"     // schützt, wer neben ihm steht
	RolePack   = "rudel"      // trifft besser, wenn ein anderer den Helden bedrängt
	RoleArcher = "schuetze"   // sucht Abstand
	RoleHealer = "heiler"     // heilt Verletzte
	RoleSneak  = "schleicher" // der erste Schlag sitzt
	RoleBrute  = "brecher"    // stößt zurück
	RoleCoward = "feig"       // läuft davon, wenn es schlecht steht

	EvMend   = "mend"    // Arg: Heiler, Arg2: Punkte
	EvShove  = "shove"   // Arg: Gegner
	EvRanOff = "ran_off" // Arg: Gegner
	EvPanic  = "panic"   // Arg: Gegner, der jetzt flieht
	EvMate   = "mate"    // Arg: Gegner, der noch dabei ist
	EvFleePr = "flee_pr" // Arg: verlorenes Salz

	shieldAC   = 2
	packHit    = 1
	sneakHit   = 3
	sneakDmg   = 2
	mendEvery  = 3  // Runden zwischen zwei Heilungen
	mendReach  = 6  // Felder
	mendPct    = 25 // Prozent der Lebenspunkte
	mendLevel  = 3  // höchstens so viele je Stufe des Heilers
	mateChance = 45 // Prozent der Gruppen sind gemischt
)

// Roles: alle Rollen in fester Reihenfolge.
var Roles = []string{RoleShield, RolePack, RoleArcher, RoleHealer, RoleSneak, RoleBrute, RoleCoward}

func (b *Battle) role(i int) string {
	e, _ := content.Get().Enemy(b.Units[i].Enemy)
	return e.Role
}

// Guarded: steht neben Gegner i ein Schildträger, der ihn deckt?
func (b *Battle) Guarded(i int) bool {
	for j := 1; j < len(b.Units); j++ {
		if j != i && b.Units[j].Alive() && b.role(j) == RoleShield && b.Units[j].Frozen == 0 && !b.has(j, CondStun) &&
			Dist(b.Units[i].pos(), b.Units[j].pos()) <= 1 {
			return true
		}
	}
	return false
}

// Flanked: bedrängt außer i noch ein Gegner den Helden?
func (b *Battle) flanked(i int) bool {
	for j := 1; j < len(b.Units); j++ {
		if j != i && b.Units[j].Alive() && Dist(b.Units[0].pos(), b.Units[j].pos()) <= 1 {
			return true
		}
	}
	return false
}

// foe: Werte des Gegners i für seinen nächsten Angriff, samt Rolle.
func (b *Battle) foe(i int, ranged bool) content.Enemy {
	u := b.Units[i]
	e := enemyOf(u)
	switch {
	case ranged:
	case e.Role == RolePack && b.flanked(i):
		e.Hit += packHit
	case e.Role == RoleSneak && !u.Struck:
		e.Hit += sneakHit
		e.Dmg.Bonus += sneakDmg
	}
	return e
}

// roleTurn: eigener Zug einer Rolle (true: Zug verbraucht).
func (g *Game) roleTurn(i int, e content.Enemy) bool {
	b := g.S.Battle
	u := &b.Units[i]
	hero := b.Units[0].pos()
	switch e.Role {
	case RoleHealer:
		if u.Cool > 0 {
			return false
		}
		best, need := -1, 70
		for j := 1; j < len(b.Units); j++ {
			o := b.Units[j]
			if j == i || !o.Alive() || Dist(u.pos(), o.pos()) > mendReach {
				continue
			}
			if p := o.HP * 100 / max(1, enemyOf(o).HP); p < need {
				best, need = j, p
			}
		}
		if best < 0 {
			return false
		}
		o := &b.Units[best]
		full := enemyOf(*o).HP
		n := min(full-o.HP, max(1, full*mendPct/100), mendLevel*e.Level)
		o.HP += n
		u.Cool = mendEvery
		g.act(Act{By: i, To: o.pos(), Kind: ActMend})
		g.fx(best, n, FxHeal)
		g.log(EvMend, u.Enemy, strconv.Itoa(n)+"|"+o.Enemy)
		return true
	case RoleArcher:
		if Dist(u.pos(), hero) > 1 || u.Hard > 0 || pick(g.rng, 3) != 0 {
			return false // auf „Schwer“ weichen ohnehin alle Schützen aus
		}
		at := u.pos()
		g.stepAway(i, e)
		return u.pos() != at
	case RoleCoward:
		if u.HP*10 > e.HP*3 || u.Nem > 0 || u.Lvl > 0 || len(u.Traits) > 0 {
			return false
		}
		if !u.Panic {
			u.Panic = true
			g.log(EvPanic, u.Enemy, "")
		}
		if u.X == 0 || u.Y == 0 || u.X == ArenaW-1 || u.Y == ArenaH-1 {
			g.ranOff(i)
			return true
		}
		at := u.pos()
		g.stepAway(i, e)
		return u.pos() != at // in die Enge getrieben: er schlägt zu
	}
	return false
}

// ranOff: ein Gegner ist über den Rand entkommen: halbe Erfahrung, keine Beute.
func (g *Game) ranOff(i int) {
	b := g.S.Battle
	u := &b.Units[i]
	e := enemyOf(*u)
	u.HP, u.Wind, u.Area, u.Gone = 0, false, nil, true
	b.XP += e.XP / 2
	g.questKill(e)
	g.log(EvRanOff, u.Enemy, "")
	g.fallen()
}

// fallen: ein Gegner ist aus dem Kampf. Nächstes Ziel oder Sieg.
func (g *Game) fallen() {
	b := g.S.Battle
	for _, o := range b.Units[1:] {
		if o.Alive() {
			if !b.Units[b.Target].Alive() {
				g.retarget()
			}
			return
		}
	}
	g.endBattle(true)
}

// shove: ein Brecher stößt den Helden ein Feld zurück, wenn dort Platz ist.
func (g *Game) shove(i int) {
	b := g.S.Battle
	if b == nil || !b.Units[i].Alive() || b.role(i) != RoleBrute || pick(g.rng, 3) != 0 {
		return
	}
	u, h := b.Units[i].pos(), &b.Units[0]
	p := Point{X: h.X + sign(h.X-u.X), Y: h.Y + sign(h.Y-u.Y)}
	if p.X < 0 || p.Y < 0 || p.X >= ArenaW || p.Y >= ArenaH || !Passable(b.At(p.X, p.Y)) || b.busy(p.X, p.Y) {
		return
	}
	h.X, h.Y = p.X, p.Y
	g.log(EvShove, b.Units[i].Enemy, "")
}

// mateFor: ein Begleiter mit anderer Rolle, nicht stärker als e (leer: keiner).
func (g *Game) mateFor(e content.Enemy, pool []content.Enemy) string {
	r := g.leadRng(0x3a7e)
	if e.Boss || pick(r, 100) >= mateChance {
		return ""
	}
	var ids []string
	for _, c := range pool {
		if !c.Boss && c.ID != e.ID && c.Role != "" && c.Role != e.Role && c.Level <= e.Level && c.Level >= e.Level-3 {
			ids = append(ids, c.ID)
		}
	}
	if len(ids) == 0 {
		return ""
	}
	slices.Sort(ids)
	return ids[pick(r, len(ids))]
}

// FleePrice: was die Flucht jetzt kostet: Hiebe zum Abschied und Salz.
func (g *Game) FleePrice() (hits []int, salt int) {
	b := g.S.Battle
	if b == nil || g.S.Hero.Effect("disengage") > 0 {
		return nil, 0
	}
	hero := b.Units[0].pos()
	for i := 1; i < len(b.Units); i++ {
		u := b.Units[i]
		if !u.Alive() || u.Frozen > 0 || u.Panic || b.has(i, CondStun) || b.has(i, CondFear) {
			continue
		}
		e, d := enemyOf(u), Dist(u.pos(), hero)
		switch {
		case d <= 1, // steht daneben
			d <= e.Range && b.Sight(u.pos(), hero), // schießt hinterher
			e.Speed >= 2 && d <= e.Speed+1:         // holt ihn ein
			hits = append(hits, i)
		}
	}
	if s := g.S.Hero.Salt; s > 0 {
		salt = min(s, min(max(2, s/10), 20+10*g.S.Hero.Level))
	}
	return hits, salt
}

// payFlight: der Preis der Flucht (false: der Held hat sie nicht überlebt).
func (g *Game) payFlight() bool {
	b := g.S.Battle
	hits, salt := g.FleePrice()
	for _, i := range hits {
		if !b.Units[i].Alive() {
			continue
		}
		g.enemyAttack(i)
		if g.S.Battle == nil {
			return false
		}
	}
	if salt > 0 {
		g.S.Hero.Salt -= salt
		g.log(EvFleePr, strconv.Itoa(salt), "")
	}
	return true
}
