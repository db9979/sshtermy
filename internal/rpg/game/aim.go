package game

import (
	"math"

	"github.com/db9979/sshtermy/internal/rpg/content"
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

// faces: wie viele der 20 Augenzahlen treffen, und wie viele davon kritisch.
func faces(bonus, ac, critFrom int) (hit, crit float64) {
	for f := 1; f <= 20; f++ {
		if f == 1 || f != 20 && f+bonus < ac {
			continue
		}
		hit++
		if f >= critFrom {
			crit++
		}
	}
	return hit / 20, crit / 20
}

// aim: Aussicht aus Trefferteil, Schaden, kritischem Schaden, Wandlung
// (Widerstand, Schwäche) und Lebenspunkten des Ziels.
func aim(hit, crit float64, norm, crits map[int]float64, conv func(int) int, hp int) Aim {
	a := Aim{Hit: int(math.Round(hit * 100)), Min: math.MaxInt}
	kill, avg := 0.0, 0.0
	for v, p := range norm {
		d := conv(v)
		a.Min, a.Max = min(a.Min, d), max(a.Max, d)
		avg += p * float64(d) * (hit - crit)
		if d >= hp {
			kill += p * (hit - crit)
		}
	}
	for v, p := range crits {
		d := conv(v)
		avg += p * float64(d) * crit
		if d >= hp {
			kill += p * crit
		}
	}
	if hit > 0 {
		a.Avg = avg / hit
	}
	a.Kill = percent(kill)
	if avg > 0 {
		a.Turns = max(1, int(math.Ceil(float64(hp)/avg-0.001)))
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

func (g *Game) critFrom() int {
	if b := g.S.Battle; b != nil && !b.Struck && g.S.Hero.Blessed("erstschlag") {
		return 2
	}
	return 20 - min(g.S.Hero.Effect("crit"), maxCrit)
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
	u, ok := g.target(i)
	if !ok {
		return Aim{}, false
	}
	h := &g.S.Hero
	n, die, attr := h.MeleeDice()
	bonus := h.mod(attr) + h.Effect("dmg")
	hit, crit := faces(g.MeleeBonus(), g.S.Battle.UnitAC(i, false), g.critFrom())
	return aim(hit, crit, shift(spread(n, die), bonus), shift(spread(2*n, die), bonus), func(d int) int { return d }, u.HP), true
}

// AimRanged: Schuss oder Wurf (f) gegen i.
func (g *Game) AimRanged(i int) (Aim, bool) {
	u, ok := g.target(i)
	if !ok {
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
	hit, crit := faces(g.RangedBonus(), g.S.Battle.UnitAC(i, true), g.critFrom())
	return aimEl(r.Element, u, hit, crit, shift(spread(r.N, r.Die), bonus), shift(spread(2*r.N, r.Die), bonus)), true
}

// aimEl: Aussicht mit Element. „wild“ würfelt es erst beim Wirken: Mittel aus
// den drei Möglichkeiten.
func aimEl(el string, u Unit, hit, crit float64, norm, crits map[int]float64) Aim {
	e := enemyOf(u)
	with := func(el string) Aim {
		return aim(hit, crit, norm, crits, func(d int) int { return scaled(d, el, e) }, u.HP)
	}
	if el != "wild" {
		return with(el)
	}
	var out Aim
	kill := 0
	for i, el := range []string{"fire", "cold", "lightning"} {
		a := with(el)
		if i == 0 {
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
	u, ok := g.target(i)
	h := &g.S.Hero
	n, die, bonus := h.SpellDice(sp)
	if !ok || die == 0 || !sp.Targeted() {
		return Aim{}, false
	}
	norm := shift(spread(n, die), bonus)
	hit, crit := 1.0, 0.0
	crits := norm
	if sp.Kind != "area" { // Flächen treffen sicher, nie kritisch
		hit, crit = faces(h.SpellHit(sp), g.S.Battle.UnitAC(i, true), g.critFrom())
		if sp.Kind == "chain" {
			crit = 0
		} else {
			crits = plus(norm, norm)
		}
	}
	return aimEl(sp.Element, u, hit, crit, norm, crits), true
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
	e := enemyOf(u)
	ranged := Dist(u.pos(), g.S.Battle.Units[0].pos()) > 1
	bonus := e.Hit
	if ranged {
		bonus -= g.battleWeatherHit()
	}
	hit, crit := faces(bonus, g.HeroAC(ranged), 20)
	if dg := h.Effect("dodge"); dg > 0 {
		k := 1 - float64(min(dg, 40))/100
		hit, crit = hit*k, crit*k
	}
	conv := func(d int) int {
		if e.Element != "" && h.Effect(e.Element+"_res") > 0 {
			d = max(1, d/2)
		}
		return max(1, d-h.Effect("dmg_reduce"))
	}
	a := aim(hit, crit, shift(spread(e.Dmg.N, e.Dmg.Die), e.Dmg.Bonus), shift(spread(2*e.Dmg.N, e.Dmg.Die), e.Dmg.Bonus), conv, h.HP)
	if h.HP*2 > h.MaxHP() {
		a.Kill = 0
	}
	return a, true
}
