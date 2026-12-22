package game

import (
	"math"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
)

// Vergleichen auf einen Blick (Dominik 2026-12-22: „schnell entscheiden, ob
// sich das Anlegen lohnt“): Angriff und Schutz des Helden als je eine Zahl.
// Alle Werte der Ausrüstung fließen ein: Attribute, Treffer, Schaden,
// kritische Treffer, Rüstung, Lebenspunkte, Lebensraub.

// Power: Angriff (erwarteter Schaden je Zug) und Schutz (Lebenspunkte
// geteilt durch die Trefferchance eines ebenbürtigen Gegners).
type Power struct{ Attack, Guard float64 }

// expect: erwarteter Schaden eines Wurfs mit bonus gegen einen
// ebenbürtigen Gegner. dicePart sind die Würfel (kritisch noch einmal).
func (h *Hero) expect(bonus int, avg, dicePart float64, via string) float64 {
	p := float64(dice.Chance(bonus, 11+h.Level/2, dice.Plain)) / 100
	crit := float64(1+h.critSteps(via)) / 20
	return p*math.Max(1, avg) + crit*dicePart
}

// SpellPower: erwarteter Schaden je Zug eines Zaubers gegen ein Ziel (0:
// macht keinen Schaden).
func (h *Hero) SpellPower(sp content.Spell) float64 {
	n, die, _ := h.SpellDice(sp)
	if die == 0 || sp.Kind == "heal" {
		return 0
	}
	avg, dicePart := h.SpellAvg(sp), float64(n*(die+1))/2
	if sp.Kind == "area" {
		return math.Max(1, avg) // trifft sicher, nie kritisch
	}
	return h.expect(h.SpellHit(sp), avg, dicePart, viaOf(h, sp))
}

// Power: Kennzahlen mit der jetzigen Ausrüstung. Der Angriff ist der beste
// aus Nahkampf, Fernkampf und (Zauberklassen) dem stärksten Zauber.
func (h *Hero) Power() Power {
	n, die, attr := h.MeleeDice()
	atk := h.expect(h.prof()+h.mod(attr)+h.Effect("hit"), h.AvgMelee(), float64(n*(die+1))/2, viaMelee)
	if h.Effect("extra_attack") > 0 {
		atk *= 2
	}
	r := h.Ranged()
	atk = math.Max(atk, h.expect(h.prof()+h.mod(r.Attr)+h.Effect("hit")+h.Effect("hit_ranged"), h.AvgRanged(), float64(r.N*(r.Die+1))/2, viaBow))
	if h.IsCaster() {
		for _, sp := range h.KnownSpells() {
			if sp.Cost <= h.MaxMP() {
				atk = math.Max(atk, h.SpellPower(sp))
			}
		}
		// mehr Mana: länger auf voller Stärke
		atk *= 1 + 0.2*float64(h.MaxMP())/float64(20+4*h.Level)
	}
	// ein ebenbürtiger Gegner: Treffer +3 und die halbe Stufe
	hurt := float64(dice.Chance(3+h.Level/2, h.AC(), dice.Plain)) / 100
	foe := 4 + float64(h.Level)
	soak := math.Max(0.4, (foe-float64(h.Effect("dmg_reduce")))/foe)
	guard := (float64(h.MaxHP()) + 3*float64(h.Effect("leech"))) / math.Max(0.15, hurt) / soak
	for _, k := range []string{"fire_res", "cold_res", "lightning_res"} {
		if h.Effect(k) > 0 {
			guard *= 1.03
		}
	}
	guard *= 1 + 0.01*float64(h.Effect("initiative"))
	// mythische Kräfte, geschätzt aus den Testkämpfen (TestMythicBalance)
	for _, x := range []struct {
		k    string
		a, g float64
	}{{"sprung", 1.2, 1}, {"ernte", 1, 1.12}, {"phoenix", 1, 1.2}, {"spiegel", 1.04, 1}, {"erstschlag", 1.08, 1}, {"wind", 1.08, 1.05}} {
		if h.Blessed(x.k) {
			atk, guard = atk*x.a, guard*x.g
		}
	}
	if h.IsCaster() && h.Blessed("quell") {
		atk *= 1.15
	}
	return Power{atk, guard}
}

// AttrGain: was ein Punkt mehr im Attribut i ändert (vorher, nachher). Die
// Liste ist je Attribut immer gleich lang, auch wenn sich nichts ändert.
func (g *Game) AttrGain(i int) []Stat {
	h := g.S.Hero
	up := h
	up.Spent[i]++
	stats := func(x *Hero) []Stat {
		var out []Stat
		add := func(k string, v float64) { out = append(out, Stat{Key: k, Before: v}) }
		_, _, melee := x.MeleeDice()
		r := x.Ranged()
		a := content.Attrs[i]
		if a == "con" {
			add("hp", float64(x.MaxHP()))
			add("sp", float64(x.MaxSP()))
		}
		if a == "dex" {
			add("ac", float64(x.AC()))
			add("initiative", float64(x.mod("dex")+x.Effect("initiative")))
		}
		if a == melee {
			add("melee", x.AvgMelee())
			add("hit_melee", float64(x.prof()+x.mod(melee)+x.Effect("hit")))
		}
		if a == r.Attr && r.Kind != "spell" {
			add("ranged", x.AvgRanged())
			add("hit_far", float64(x.prof()+x.mod(r.Attr)+x.Effect("hit")+x.Effect("hit_ranged")))
		}
		if sp, ok := x.ActiveSpell(); ok && x.spellAttr(sp) == a {
			if x.SpellAvg(sp) > 0 {
				add("spell", x.SpellAvg(sp))
			}
			add("hit_spell", float64(x.SpellHit(sp)))
		}
		if p := x.class().Primary; x.MaxMP() > 0 && len(p) > 0 && p[0] == a {
			add("mp", float64(x.MaxMP()))
		}
		if a == "str" {
			add("carry", float64(x.Carry())/10)
			add("climb", float64(x.mod("str")+x.Effect("climb")))
		}
		if a == "cha" {
			add("buy", float64(-4*x.mod("cha")))
			add("sell", float64(3*x.mod("cha")))
			add("talk", float64(x.mod("cha")))
		}
		return out
	}
	a, b := stats(&h), stats(&up)
	for j := range a {
		// Geschick kann Stärke als Attribut der Waffe ablösen: nur Gleiches vergleichen
		a[j].After = a[j].Before
		for _, x := range b {
			if x.Key == a[j].Key {
				a[j].After = x.Before
			}
		}
	}
	return a
}

// TalentGain: welche Werte ein Talent ändert (vorher, nachher). Gelerntes
// zeigt rückwirkend, was es gebracht hat.
func (g *Game) TalentGain(t content.Talent) []Stat {
	with, without := g.S.Hero, g.S.Hero
	without.Talents = nil
	for _, id := range g.S.Hero.Talents {
		if id != t.ID {
			without.Talents = append(without.Talents, id)
		}
	}
	with.Talents = append(without.Talents[:len(without.Talents):len(without.Talents)], t.ID)
	stats := func(x *Hero) []Stat {
		_, _, melee := x.MeleeDice()
		r := x.Ranged()
		out := []Stat{
			{Key: "hp", Before: float64(x.MaxHP())},
			{Key: "mp", Before: float64(x.MaxMP())},
			{Key: "sp", Before: float64(x.MaxSP())},
			{Key: "ac", Before: float64(x.AC())},
			{Key: "melee", Before: x.AvgMelee()},
			{Key: "hit_melee", Before: float64(x.prof() + x.mod(melee) + x.Effect("hit"))},
		}
		if sp, ok := x.ActiveSpell(); ok && x.IsCaster() && x.SpellAvg(sp) > 0 {
			out = append(out, Stat{Key: "spell", Before: x.SpellAvg(sp)})
		} else if r.Kind != "spell" {
			out = append(out, Stat{Key: "ranged", Before: x.AvgRanged()},
				Stat{Key: "hit_far", Before: float64(x.prof() + x.mod(r.Attr) + x.Effect("hit") + x.Effect("hit_ranged"))})
		}
		return out
	}
	a, b := stats(&without), stats(&with)
	var out []Stat
	for i := range a {
		if i < len(b) && a[i].Key == b[i].Key && a[i].Before != b[i].Before {
			out = append(out, Stat{Key: a[i].Key, Before: a[i].Before, After: b[i].Before})
		}
	}
	return out
}

// KeyAttrs: die wichtigsten Attribute der Klasse (für die Empfehlung).
func (h *Hero) KeyAttrs() []string {
	p := h.class().Primary
	if !contains(p, "con") {
		p = append(p[:len(p):len(p)], "con") // Lebenspunkte braucht jeder
	}
	return p
}

// Verdict: Urteil über einen Tausch.
type Verdict struct {
	Attack, Guard int  // Änderung in Prozent
	Total         int  // beides zusammen in Prozent
	Guess         bool // unbekannte Kräfte: kann besser sein als gezeigt
}

// wearing: Held, der it angelegt hat (die Kopie ändert den Helden nicht).
func (h Hero) wearing(it Item) Hero {
	if it.Unknown {
		it.Unknown, it.Aff, it.Uniq = false, nil, ""
	}
	s := h.slotFor(it)
	h.Equip[s] = &it
	if s == EqWeapon && it.BaseOf().Two {
		h.Equip[EqOffhand] = nil
	}
	if s == EqOffhand && h.twoHanded() {
		h.Equip[EqWeapon] = nil
	}
	return h
}

func pct(before, after float64) int {
	if before <= 0 {
		return 0
	}
	return int(math.Round((after - before) * 100 / before))
}

// Judge: lohnt es sich, it anzulegen? false: nichts zum Anlegen.
func (g *Game) Judge(it Item) (Verdict, bool) {
	b := it.BaseOf()
	if b.IsUse() || g.S.Hero.slotFor(it) < 0 {
		return Verdict{}, false
	}
	h := g.S.Hero
	try := h.wearing(it)
	a, z := h.Power(), try.Power()
	return Verdict{
		Attack: pct(a.Attack, z.Attack), Guard: pct(a.Guard, z.Guard),
		Total: pct(math.Sqrt(a.Attack*a.Guard), math.Sqrt(z.Attack*z.Guard)),
		Guess: it.Unknown,
	}, true
}

// SpellStat: Vergleichswerte eines Schadenszaubers.
type SpellStat struct {
	Power   float64 // erwarteter Schaden je Zug
	PerCost float64 // derselbe je Punkt Mana bzw. Ausdauer
	Range   int
	Cost    int
}

// SpellStats: Werte eines Zaubers (ok: macht Schaden).
func (h *Hero) SpellStats(sp content.Spell) (SpellStat, bool) {
	p := h.SpellPower(sp)
	if p <= 0 {
		return SpellStat{}, false
	}
	return SpellStat{Power: p, PerCost: p / float64(max(1, sp.Cost)), Range: h.SpellRange(sp), Cost: sp.Cost}, true
}
