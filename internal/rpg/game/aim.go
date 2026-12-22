package game

import (
	"math"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
)

// Trefferschau: was der nächste Schlag bringt, bevor man ihn führt.
// Gerechnet wird mit genau den Würfeln, die der Kampf danach wirft
// (TestAimTrue prüft das gegen echte Würfe).

// Aim: Aussicht eines Angriffs.
type Aim struct {
	Hit      int     // Trefferchance in Prozent
	Min, Max int     // Schaden eines Treffers (ohne kritische)
	Avg      float64 // Ø Schaden eines Treffers
	Kill     int     // Chance in Prozent, dass genau dieser Angriff tötet
	Turns    int     // so viele Angriffe dauert es im Schnitt noch
}

// spread: Wahrscheinlichkeit je Augensumme von n Würfeln mit s Seiten.
func spread(n, s int) map[int]float64 {
	d := map[int]float64{0: 1}
	for range n {
		next := map[int]float64{}
		for v, p := range d {
			for f := 1; f <= s; f++ {
				next[v+f] += p / float64(s)
			}
		}
		d = next
	}
	return d
}

// shift: jeder Wert um b verschoben, mindestens 1.
func shift(d map[int]float64, b int) map[int]float64 {
	out := map[int]float64{}
	for v, p := range d {
		out[max(1, v+b)] += p
	}
	return out
}

func plus(a, b map[int]float64) map[int]float64 {
	out := map[int]float64{}
	for x, p := range a {
		for y, q := range b {
			out[x+y] += p * q
		}
	}
	return out
}

// faces: Wahrscheinlichkeit für Treffer und kritische Treffer, mit Vor-
// oder Nachteil und dem Glück der Glückspilze (eine 1 wird neu gewürfelt).
func faces(bonus, ac, critFrom int, adv dice.Adv, lucky bool) (hit, crit float64) {
	var p [21]float64
	for f := 1; f <= 20; f++ {
		switch adv {
		case dice.Advantage:
			p[f] = float64(2*f-1) / 400
		case dice.Disadvantage:
			p[f] = float64(41-2*f) / 400
		default:
			p[f] = 1.0 / 20
		}
	}
	if lucky {
		one := p[1]
		for f := 1; f <= 20; f++ {
			q := p[f]
			if f == 1 {
				q = 0
			}
			p[f] = q + one*p[f]
		}
	}
	for f := 2; f <= 20; f++ {
		if f != 20 && f+bonus < ac {
			continue
		}
		hit += p[f]
		if f >= critFrom {
			crit += p[f]
		}
	}
	return hit, crit
}

// aim: Aussicht aus Trefferteil, Schaden, kritischem Schaden, Wandlung
// (Talente, Widerstand, Schwäche), Lebenspunkten des Ziels und Schlägen je Zug.
func aim(hit, crit float64, norm, crits map[int]float64, conv func(int) int, hp, strikes int) Aim {
	a := Aim{Hit: int(math.Round(hit * 100)), Min: math.MaxInt}
	one := map[int]float64{0: 1 - hit}
	avg := 0.0
	for v, p := range norm {
		d := conv(v)
		a.Min, a.Max = min(a.Min, d), max(a.Max, d)
		one[d] += p * (hit - crit)
		avg += p * float64(d) * (hit - crit)
	}
	for v, p := range crits {
		d := conv(v)
		one[d] += p * crit
		avg += p * float64(d) * crit
	}
	if hit > 0 {
		a.Avg = avg / hit
	}
	all := one
	for range strikes - 1 {
		all = plus(all, one)
	}
	kill := 0.0
	for d, p := range all {
		if d >= hp {
			kill += p
		}
	}
	a.Kill = percent(kill)
	if avg > 0 {
		a.Turns = max(1, int(math.Ceil(float64(hp)/(avg*float64(strikes))-0.001)))
	}
	return a
}

// percent: gerundet, aber „nie“ und „sicher“ nur, wenn es stimmt.
func percent(p float64) int {
	switch {
	case p < 1e-9:
		return 0
	case p > 1-1e-9:
		return 100
	}
	return min(max(int(math.Round(p*100)), 1), 99)
}

func (g *Game) critFrom(via string) int {
	if b := g.S.Battle; b != nil && !b.Struck && g.S.Hero.Blessed("erstschlag") {
		return 2
	}
	return 20 - g.S.Hero.critSteps(via)
}

// heroFaces: Trefferteil eines Angriffs des Helden.
func (g *Game) heroFaces(bonus, ac int, via string, ranged bool) (hit, crit float64) {
	return faces(bonus, ac, g.critFrom(via), g.heroAdv(ranged), g.S.Hero.Effect("lucky") > 0)
}

// target: Gegner i, wenn er noch steht.
func (g *Game) target(i int) (Unit, bool) {
	b := g.S.Battle
	if b == nil || i <= 0 || i >= len(b.Units) || !b.Units[i].Alive() {
		return Unit{}, false
	}
	return b.Units[i], true
}

// AimMelee: der Nahkampfschlag gegen i.
func (g *Game) AimMelee(i int) (Aim, bool) {
	if _, ok := g.target(i); !ok {
		return Aim{}, false
	}
	return g.aimBlows(i, g.strikes()), true
}

// aimBlows: so viele Nahkampfschläge in einem Zug.
func (g *Game) aimBlows(i, strikes int) Aim {
	h := &g.S.Hero
	n, die, attr := g.MeleeDice()
	bonus := h.mod(attr) + h.Effect("dmg")
	hit, crit := g.heroFaces(g.MeleeBonus(), g.S.Battle.UnitAC(i, false), viaMelee, false)
	return aim(hit, crit, shift(spread(n, die), bonus), shift(spread(2*n, die), bonus),
		func(d int) int { return g.bonusDmg(i, d, "") }, g.S.Battle.Units[i].HP, strikes)
}

// AimRanged: Schuss oder Wurf (f) gegen i.
func (g *Game) AimRanged(i int) (Aim, bool) {
	if _, ok := g.target(i); !ok {
		return Aim{}, false
	}
	h := &g.S.Hero
	r := h.Ranged()
	bonus := h.mod(r.Attr)
	if r.Kind == "spell" {
		bonus += h.Effect("spell_dmg")
	} else {
		bonus += h.Effect("dmg")
	}
	via := viaBow
	if r.Kind == "spell" {
		via = viaSpell
	}
	hit, crit := g.heroFaces(g.RangedBonus(), g.S.Battle.UnitAC(i, true), via, true)
	return g.aimEl(r.Element, i, hit, crit, shift(spread(r.N, r.Die), bonus), shift(spread(2*r.N, r.Die), bonus)), true
}

// aimEl: Aussicht mit Element. „wild“ würfelt es erst beim Wirken: Mittel aus
// den drei Möglichkeiten.
func (g *Game) aimEl(el string, i int, hit, crit float64, norm, crits map[int]float64) Aim {
	u := g.S.Battle.Units[i]
	e := enemyOf(u)
	with := func(el string) Aim {
		return aim(hit, crit, norm, crits, func(d int) int { return scaled(g.bonusDmg(i, d, el), el, e) }, u.HP, 1)
	}
	if el != "wild" {
		return with(el)
	}
	var out Aim
	kill := 0
	for k, el := range []string{"fire", "cold", "lightning"} {
		a := with(el)
		if k == 0 {
			out = a
			out.Avg = 0
		}
		out.Min, out.Max = min(out.Min, a.Min), max(out.Max, a.Max)
		out.Avg += a.Avg / 3
		kill += a.Kill
	}
	out.Kill = (kill + 1) / 3
	if out.Avg > 0 && hit > 0 {
		out.Turns = max(1, int(math.Ceil(float64(u.HP)/(out.Avg*hit)-0.001)))
	}
	return out
}

// AimSpell: Zauber oder Kniff gegen i (false: macht keinen Schaden).
func (g *Game) AimSpell(sp content.Spell, i int) (Aim, bool) {
	_, ok := g.target(i)
	h := &g.S.Hero
	n, die, bonus := h.SpellDice(sp)
	if ok && sp.Kind == "flurry" && sp.Radius == 0 {
		return g.aimBlows(i, sp.Amount), true
	}
	if !ok || die == 0 || !sp.Targeted() {
		return Aim{}, false
	}
	norm := shift(spread(n, die), bonus)
	hit, crit := 1.0, 0.0
	crits := norm
	switch sp.Kind {
	case "area", "wall": // treffen sicher, nie kritisch
	case "push", "leap":
		hit, _ = g.heroFaces(h.SpellHit(sp)+g.condHit(), g.S.Battle.UnitAC(i, false), viaMelee, false)
	default:
		hit, crit = g.heroFaces(h.SpellHit(sp)+g.condHit(), g.S.Battle.UnitAC(i, true), viaOf(h, sp), true)
		if sp.Kind == "chain" {
			crit = 0
		} else {
			crits = plus(norm, norm)
		}
	}
	return g.aimEl(sp.Element, i, hit, crit, norm, crits), true
}

// AimNow: der Angriff, den die nächste Taste führt: Schlag, wenn der Gegner
// daneben steht, sonst f. Reichweite und Sicht prüft die Anzeige.
func (g *Game) AimNow(i int) (Aim, bool) {
	u, ok := g.target(i)
	if !ok {
		return Aim{}, false
	}
	if Dist(g.S.Battle.Units[0].pos(), u.pos()) <= 1 {
		return g.AimMelee(i)
	}
	if sp, ok := g.S.Hero.ActiveSpell(); ok {
		return g.AimSpell(sp, i)
	}
	return g.AimRanged(i)
}

// AimFoe: der Schlag des Gegners i gegen den Helden. Kill berücksichtigt,
// dass ein Treffer aus mehr als halbem Leben nie tötet.
func (g *Game) AimFoe(i int) (Aim, bool) {
	u, ok := g.target(i)
	if !ok {
		return Aim{}, false
	}
	h := &g.S.Hero
	ranged := Dist(u.pos(), g.S.Battle.Units[0].pos()) > 1
	e := g.S.Battle.foe(i, ranged)
	bonus := e.Hit
	if ranged {
		bonus -= g.battleWeatherHit()
	}
	hit, crit := faces(bonus, g.HeroAC(ranged), 20, g.enemyAdv(i, ranged), false)
	less := func(n int) {
		if n > 0 {
			k := 1 - float64(min(n, 40))/100
			hit, crit = hit*k, crit*k
		}
	}
	less(h.Effect("dodge"))
	if !ranged {
		less(h.Effect("block"))
	}
	conv := func(d int) int { return max(1, h.resist(d, e.Element)-h.Effect("dmg_reduce")) }
	a := aim(hit, crit, shift(spread(e.Dmg.N, e.Dmg.Die), e.Dmg.Bonus), shift(spread(2*e.Dmg.N, e.Dmg.Die), e.Dmg.Bonus), conv, h.HP, 1)
	if h.HP*2 > h.MaxHP() || g.S.Battle.has(0, CondWard) {
		a.Kill = 0
	}
	return a, true
}
