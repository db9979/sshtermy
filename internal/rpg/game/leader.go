package game

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Anführer: gewöhnliche Gegner mit ein bis drei Eigenschaften. Sie sind
// zäher, dafür gibt es mehr Erfahrung und sicher ein seltenes Stück.

// EvLeader: Anführer im Kampf. Arg: Gegner, Arg2: Eigenschaften mit Komma.
// EvLeadDown: Anführer besiegt. Arg: Gegner.
// EvLeadBlink, EvLeadDrain, EvLeadThorn, EvLeadRegen: Eigenschaft wirkt. Arg: Gegner, Arg2: Wert.
const (
	EvLeader    = "leader"
	EvLeadDown  = "lead_down"
	EvLeadBlink = "lead_blink"
	EvLeadDrain = "lead_drain"
	EvLeadThorn = "lead_thorn"
	EvLeadRegen = "lead_regen"

	leadLevel  = 3 // vorher gibt es keine
	leadWild   = 8 // Prozent der Begegnungen im Freien
	leadCrypt  = 10
	leadMythic = 30 // Promille für ein mythisches Stück
	leadMax    = 3
)

// leadRng: eigener Zufall, damit Kämpfe und Beute sonst gleich bleiben.
func (g *Game) leadRng(salt uint64) *rand.PCG {
	return rand.NewPCG(splitmix(g.S.Seed.Value()^g.S.Turn<<16^uint64(g.S.Minute)<<40^salt), 0x1ead)
}

// rollTraits: Eigenschaften für einen Anführer der Stufe foe gegen einen
// Helden der Stufe lvl. Ebenbürtige bekommen eine weniger.
func rollTraits(r *rand.PCG, lvl, foe int) []string {
	n := 1
	if lvl >= 6 {
		n = 2
	}
	if lvl >= 11 {
		n = leadMax
	}
	if foe >= lvl {
		n = max(1, n-1)
	}
	pool := slices.Clone(content.Get().Marvels.Traits)
	var out []string
	for len(out) < n && len(pool) > 0 {
		t := pool[pick(r, len(pool))]
		out = append(out, t.ID)
		pool = slices.DeleteFunc(pool, func(x content.LeadTrait) bool {
			return x.ID == t.ID || t.Group != "" && x.Group == t.Group
		})
	}
	slices.Sort(out)
	return out
}

// wildLeader: führt diese Begegnung im Freien ein Anführer?
func (g *Game) wildLeader(foe int) []string {
	if g.S.Hero.Level < leadLevel {
		return nil
	}
	r := g.leadRng(0x51)
	if pick(r, 100) >= g.leadChance(leadWild) {
		return nil
	}
	return rollTraits(r, g.S.Hero.Level, foe)
}

// Is: hat die Figur Eigenschaft t?
func (u Unit) Is(t string) bool { return slices.Contains(u.Traits, t) }

// led: Werte eines Anführers.
func led(e content.Enemy, ts []string) content.Enemy {
	if len(ts) == 0 {
		return e
	}
	e.HP = e.HP * 3 / 2
	e.Hit++
	e.Level++
	e.XP = e.XP * int64(2+len(ts)) / 2
	e.Salt *= 2
	for _, t := range ts {
		switch t {
		case "zaeh":
			e.HP = e.HP * 3 / 2
		case "flink":
			e.Speed++
		case "panzer":
			e.AC += 2
		case "wucht":
			e.Dmg.Bonus += 1 + (e.Level-1)/3
		case "glut":
			e.Element = "fire"
			e.Dmg.Bonus++
			e.Resist = append(slices.Clone(e.Resist), "fire")
		case "frost":
			e.Inflict = &content.Inflict{Cond: CondSlow, Turns: 2}
			e.Resist = append(slices.Clone(e.Resist), "cold")
		case "gift":
			e.Inflict = &content.Inflict{Cond: CondPoison, Turns: 3}
		}
	}
	return e
}

// leadTurn: was ein Anführer am Anfang seines Zuges tut. true: Zug vorbei.
func (g *Game) leadTurn(i int, e content.Enemy) bool {
	b := g.S.Battle
	u := &b.Units[i]
	if u.Is("heil") && u.HP < e.HP && !b.has(i, CondPoison) {
		n := min(e.HP-u.HP, max(1, e.HP/20))
		u.HP += n
		g.log(EvLeadRegen, u.Enemy, strconv.Itoa(n))
	}
	hero := b.Units[0].pos()
	if u.Is("sprung") && !u.Wind && b.Round%3 == 0 && Dist(u.pos(), hero) > 2 {
		for _, d := range dirs8 {
			p := Point{X: hero.X + d.X, Y: hero.Y + d.Y}
			if p.X < 0 || p.Y < 0 || p.X >= ArenaW || p.Y >= ArenaH || !Passable(b.At(p.X, p.Y)) || b.At(p.X, p.Y) == TFire || b.UnitAt(p.X, p.Y) >= 0 {
				continue
			}
			u.X, u.Y, u.Moved = p.X, p.Y, true
			g.log(EvLeadBlink, u.Enemy, "")
			return true
		}
	}
	return false
}

// leadDrain: ein Treffer heilt den Blutsauger.
func (g *Game) leadDrain(i, dmg int) {
	b := g.S.Battle
	if b == nil || !b.Units[i].Alive() || !b.Units[i].Is("blut") {
		return
	}
	u := &b.Units[i]
	if n := min(enemyOf(*u).HP-u.HP, (dmg+1)/2); n > 0 {
		u.HP += n
		g.log(EvLeadDrain, u.Enemy, strconv.Itoa(n))
	}
}

// leadThorns: wer einen dornigen Anführer im Nahkampf trifft, sticht sich.
func (g *Game) leadThorns(i int) {
	b := g.S.Battle
	if b == nil || !b.Units[i].Is("dornen") || g.S.Hero.HP <= 0 {
		return
	}
	n := 1 + enemyOf(b.Units[i]).Level/4
	g.log(EvLeadThorn, b.Units[i].Enemy, strconv.Itoa(n))
	g.hurtHero(n, b.Units[i].Enemy, "")
}

// leadDown: ein besiegter Anführer lässt sicher etwas Gutes da.
func (g *Game) leadDown(u Unit) {
	if len(u.Traits) == 0 {
		return
	}
	g.log(EvLeadDown, u.Enemy, "")
	b := g.S.Battle
	top := content.RarEpic
	if len(u.Traits) > 1 {
		top = content.RarSet
	}
	b.Loot = append(b.Loot, rollItem(g.leadRng(0x52), g.S.Hero.Level+1, content.RarRare, top))
	if it, ok := g.mythic(leadMythic, 0x53); ok {
		b.Loot = append(b.Loot, it)
	}
}

// Traits: Eigenschaften eines Gruftgegners.
func (m Mob) Traits() []string {
	if m.Lead == "" {
		return nil
	}
	return strings.Split(m.Lead, ",")
}

// goodTraits: nur bekannte Eigenschaften (nach dem Laden).
func goodTraits(ts []string) []string {
	out := slices.DeleteFunc(slices.Clone(ts), func(t string) bool {
		_, ok := content.Get().LeadTrait(t)
		return !ok
	})
	if len(out) > leadMax {
		out = out[:leadMax]
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
