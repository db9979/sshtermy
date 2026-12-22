package game

import (
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
)

// Talente mit Wirkung und Zustände im Kampf (Review 2026-12-22: 100 von 168
// Talenten taten nichts). Zustände hängen an der Figur (Unit.Cond, Runden);
// sie laufen am Ende des eigenen Zuges ab, Gift und Blutung wirken an seinem
// Anfang. Dauerhafte Talente fragt der Kampf über Hero.Effect ab,
// TestTalentsWired prüft, dass keine Wirkung ungelesen bleibt.

// Zustände.
const (
	CondPoison = "gift"
	CondBleed  = "blutung"
	CondStun   = "betaeubt"
	CondSteady = "gefasst" // nach einer Betäubung kurz sicher vor der nächsten
	CondFear   = "furcht"
	CondCurse  = "fluch"
	CondMark   = "gezeichnet"
	CondSlow   = "langsam"
	CondBless  = "segen"
	CondHidden = "unsichtbar"
	CondWard   = "schild"
	CondRage   = "wut"
	CondFrenzy = "rausch"
	CondFury   = "zorn"
	CondDark   = "dunkel"
	CondTime   = "zeit"
	CondAlly   = "gefaehrte"
	CondWolf   = "wolf"
	CondBear   = "baer"
	CondPrimal = "urgestalt"
	CondFreeze = "starr" // wird zu Unit.Frozen
)

// Conds: alle Zustände in fester Reihenfolge (Anzeige, Prüfung).
var Conds = []string{CondPoison, CondBleed, CondStun, CondFear, CondCurse, CondMark, CondSlow, CondBless, CondHidden, CondWard,
	CondRage, CondFrenzy, CondFury, CondDark, CondTime, CondAlly, CondWolf, CondBear, CondPrimal, CondSteady}

// CondForever: hält den ganzen Kampf.
const CondForever = 99

// Ereignisse der Zustände und Talente.
const (
	EvCond  = "cond"  // Arg: Gegner ("" = Held), Arg2: Zustand|Runden
	EvDot   = "dot"   // Arg: Gegner ("" = Held), Arg2: Zustand|Schaden
	EvSaved = "saved" // Rettungswurf geschafft. Arg: Zustand
	EvStuns = "stuns" // Held setzt aus
	EvProc  = "proc"  // Talent greift. Arg: Kennung, Arg2: Wert
	EvAlly  = "ally"  // Arg: Gegner, Arg2: Schaden
	EvPush  = "push"  // Arg: Gegner, Arg2: Felder
	EvBroke = "broke" // angesagter Schlag abgebrochen. Arg: Gegner
)

// restMinutes: so lange braucht ein großer Kniff bis zum nächsten Mal.
const restMinutes = 8 * 60

func undead(e content.Enemy) bool { return slices.Contains(e.Vuln, "radiant") }

func (u *Unit) setCond(c string, n int) {
	if u.Cond == nil {
		u.Cond = map[string]int{}
	}
	u.Cond[c] = max(u.Cond[c], n)
}

// has: Zustand der Figur i aktiv?
func (b *Battle) has(i int, c string) bool { return b.Units[i].Cond[c] > 0 }

// inflict: Zustand auf einen Gegner. Herren schütteln Betäubung jedes zweite
// Mal ab.
func (g *Game) inflict(i int, c string, n int) {
	b := g.S.Battle
	if b == nil || !b.Units[i].Alive() {
		return
	}
	u := &b.Units[i]
	e := enemyOf(*u)
	if e.Boss && (c == CondStun || c == CondFreeze) {
		if n > 1 {
			n /= 2
		} else if pick(g.rng, 2) == 0 {
			return
		}
	}
	if c == CondFreeze {
		u.Frozen = max(u.Frozen, n)
		g.log(EvHeld, u.Enemy, strconv.Itoa(n))
		return
	}
	if u.Cond[c] < n && c != CondMark {
		g.log(EvCond, u.Enemy, c+"|"+strconv.Itoa(n))
	}
	u.setCond(c, n)
}

// buff: Zustand auf den Helden.
func (g *Game) buff(c string, n int) {
	g.S.Battle.Units[0].setCond(c, n)
}

// tickCond: am Ende des Zuges laufen Zustände ab.
func (b *Battle) tickCond(i int) {
	u := &b.Units[i]
	for c, n := range u.Cond {
		switch {
		case n >= CondForever:
		case n <= 1:
			delete(u.Cond, c)
		default:
			u.Cond[c] = n - 1
		}
	}
	u.Moved = false
}

// dots: Gift und Blutung am Anfang des Zuges. false: Figur gefallen oder
// Kampf vorbei.
func (g *Game) dots(i int) bool {
	b := g.S.Battle
	for _, c := range []string{CondPoison, CondBleed} {
		if b.Units[i].Cond[c] <= 0 {
			continue
		}
		dmg := dice.D(g.rng, 4)
		if i == 0 { // am Anfang der Reise milder, da hat der Held kaum Leben
			dmg = 1 + (dmg-1)/2 + g.S.Hero.Level/4
		} else {
			dmg += g.S.Hero.Level / 3
		}
		if c == CondBleed && b.Units[i].Moved {
			dmg *= 2
		}
		if i > 0 {
			g.log(EvDot, b.Units[i].Enemy, c+"|"+strconv.Itoa(dmg))
			if !g.hurtUnit(i, dmg, "") {
				return false
			}
			continue
		}
		if c == CondPoison {
			dmg = g.S.Hero.resist(dmg, "poison")
		}
		g.hurtHero(dmg, "", c)
		if g.S.Battle == nil {
			return false
		}
	}
	return true
}

// hurtUnit: Schaden ohne Wurf (Gift, Dornen, Helfer). false: Gegner gefallen.
func (g *Game) hurtUnit(i, dmg int, el string) bool {
	b := g.S.Battle
	u := &b.Units[i]
	dmg = scaled(dmg, el, enemyOf(*u))
	u.HP -= dmg
	g.fx(i, dmg, FxHit)
	if u.HP <= 0 {
		g.kill(i)
		return false
	}
	return true
}

// resist: Schaden nach Schutz gegen ein Element. Ausrüstung zählt 1 (halber
// Schaden), Volk, Talente und Mutationen in Prozent.
func (h *Hero) resist(dmg int, el string) int {
	if el == "" {
		return dmg
	}
	var r int
	switch el { // ausgeschrieben, damit TestTalentsWired die Schlüssel findet
	case "poison":
		r = h.Effect("poison_res")
	case "fire":
		r = h.Effect("fire_res")
	default:
		r = h.Effect(el + "_res")
	}
	rest := (r%5 + 5) % 5 // Mutationen können den Schutz unter null drücken
	pct := r - rest
	if rest > 0 {
		pct += 50
	}
	if pct == 0 {
		return dmg
	}
	return max(1, dmg*(100-min(pct, 75))/100)
}

// SaveBonus: Bonus auf Rettungswürfe gegen Zustände.
func (h *Hero) SaveBonus() int {
	return h.prof() + h.mod("con") + h.Effect("save") + h.Effect("all_checks")
}

// afflict: Gegner i versucht, dem Helden einen Zustand anzuhängen.
func (g *Game) afflict(i int) {
	b := g.S.Battle
	if b == nil || !b.Units[i].Alive() {
		return
	}
	e := enemyOf(b.Units[i])
	in := e.Inflict
	if in == nil || pick(g.rng, 3) != 0 {
		return
	}
	h := &g.S.Hero
	switch {
	case in.Cond == CondStun && (h.Effect("no_push") > 0 || b.has(0, CondSteady)):
		return
	case in.Cond == CondFear && h.Effect("fear_immune") > 0:
		return
	}
	if r := g.check(h.SaveBonus(), 11+e.Level/2, dice.Plain); r.OK {
		g.log(EvSaved, in.Cond, "")
		return
	}
	g.buff(in.Cond, in.Turns)
	g.log(EvCond, "", in.Cond+"|"+strconv.Itoa(in.Turns))
}

// check: Wurf des Helden; Glückspilze würfeln eine 1 einmal neu.
func (g *Game) check(bonus, dc int, adv dice.Adv) dice.Result {
	r := dice.Check(g.rng, bonus, dc, adv)
	if r.Die == 1 && g.S.Hero.Effect("lucky") > 0 {
		r = dice.Check(g.rng, bonus, dc, adv)
	}
	return r
}

func advOf(n int) dice.Adv {
	switch {
	case n > 0:
		return dice.Advantage
	case n < 0:
		return dice.Disadvantage
	}
	return dice.Plain
}

// heroAdv: Vor- oder Nachteil des Helden beim Angriff.
func (g *Game) heroAdv(ranged bool) dice.Adv {
	b, n := g.S.Battle, 0
	if b.has(0, CondCurse) || b.has(0, CondFear) {
		n--
	}
	if b.has(0, CondHidden) {
		n++
	}
	if !ranged && g.S.Hero.Effect("reckless") > 0 {
		n++
	}
	return advOf(n)
}

// enemyAdv: Vor- oder Nachteil des Gegners i gegen den Helden.
func (g *Game) enemyAdv(i int, ranged bool) dice.Adv {
	b, n := g.S.Battle, 0
	if b.has(0, CondHidden) || b.has(0, CondDark) {
		n--
	}
	if b.has(i, CondCurse) || b.has(i, CondFear) {
		n--
	}
	if g.S.Hero.Effect("ward_undead") > 0 && undead(enemyOf(b.Units[i])) {
		n--
	}
	if !ranged && g.S.Hero.Effect("reckless") > 0 {
		n++
	}
	return advOf(n)
}

// condHit: Trefferbonus durch Zustände.
func (g *Game) condHit() int {
	b, n := g.S.Battle, 0
	if b == nil {
		return 0
	}
	if b.has(0, CondBless) {
		n += 2
	}
	if b.has(0, CondFrenzy) {
		n += 2
	}
	return n
}

// condAC: Rüstung durch Zustände.
func (b *Battle) condAC() int {
	n := 0
	if b.has(0, CondBless) {
		n++
	}
	if b.has(0, CondBear) || b.has(0, CondPrimal) {
		n += 3
	}
	return n
}

// InForm: Held in Tiergestalt.
func (g *Game) InForm() bool {
	b := g.S.Battle
	return b != nil && (b.has(0, CondWolf) || b.has(0, CondBear) || b.has(0, CondPrimal))
}

// MeleeDice: Nahkampfschaden im laufenden Kampf (Tiergestalt beißt mit
// eigenen Würfeln und dem Attribut der Klasse).
func (g *Game) MeleeDice() (n, die int, attr string) {
	h := &g.S.Hero
	if !g.InForm() {
		return h.MeleeDice()
	}
	b := g.S.Battle
	attr = h.class().Primary[0]
	switch {
	case b.has(0, CondPrimal):
		return 1 + h.Level/5, 8, attr
	case b.has(0, CondBear):
		return 1 + h.Level/4, 10, attr
	}
	return 1 + h.Level/6, 6, attr
}

// strikes: Schläge im Nahkampf je Zug.
func (g *Game) strikes() int {
	b := g.S.Battle
	if g.S.Hero.Effect("extra_attack") > 0 || b.has(0, CondWolf) || b.has(0, CondPrimal) {
		return 2
	}
	return 1
}

// bonusDmg: Schaden durch Talente und Zustände gegen Gegner i.
func (g *Game) bonusDmg(i, dmg int, el string) int {
	b := g.S.Battle
	h := &g.S.Hero
	u := b.Units[i]
	e := enemyOf(u)
	if s := h.Effect("sneak_dmg"); s > 0 && (b.Round <= 1 || u.Frozen > 0 || u.Cond[CondStun] > 0 || b.has(0, CondHidden)) {
		dmg += s
	}
	if h.HP*2 < h.MaxHP() {
		dmg += h.Effect("martyr")
	}
	if b.has(0, CondRage) {
		dmg += h.Effect("rage_dmg")
	}
	if undead(e) || e.Boss || u.Guard {
		dmg += h.Effect("smite_dmg")
	}
	if el == "radiant" {
		dmg += h.Effect("radiant")
	}
	if g.InForm() {
		dmg += h.Effect("claws")
	}
	if u.Cond[CondMark] > 0 {
		dmg += 2
	}
	if u.Cond[CondCurse] > 0 {
		dmg += 2
	}
	if b.has(0, CondFrenzy) {
		dmg += 4
	}
	if b.has(0, CondFury) {
		dmg *= 2
	}
	return dmg
}

// Arten eines Angriffs (für Treffertalente).
const (
	viaMelee = "melee"
	viaBow   = "bow"
	viaSpell = "spell"
)

// viaOf: womit ein Zauber oder Kniff trifft.
func viaOf(h *Hero, sp content.Spell) string {
	switch {
	case !sp.Trick():
		return viaSpell
	case h.SpellRange(sp) <= 1:
		return viaMelee
	}
	return viaBow
}

// critSteps: um so viele Augen sinkt die Schwelle für kritische Treffer.
func (h *Hero) critSteps(via string) int {
	n := h.Effect("crit")
	switch via {
	case viaBow:
		n += h.Effect("crit_ranged")
	case viaSpell:
		n += h.Effect("spell_crit")
	}
	return min(n, maxCrit)
}

// secondArrow: der Doppelpfeil, eigener Wurf und halber Schaden.
func (g *Game) secondArrow(i int, ra RangedAttack) {
	b := g.S.Battle
	h := &g.S.Hero
	if h.Effect("multishot") <= 0 || b == nil {
		return
	}
	if !b.Units[i].Alive() {
		if i = b.nearTo(i, 3); i < 0 {
			return
		}
	}
	ac := b.UnitAC(i, true)
	r := g.check(g.RangedBonus(), ac, g.heroAdv(true))
	if !r.OK {
		g.fx(i, 0, FxMiss)
		g.log(EvMiss, b.Units[i].Enemy, strconv.Itoa(r.Total())+"/"+strconv.Itoa(ac))
		return
	}
	dmg := dice.Roll(g.rng, ra.N, ra.Die) + h.mod(ra.Attr) + h.Effect("dmg")
	g.log(EvProc, "multishot", b.Units[i].Enemy)
	g.hurtUnit(i, max(1, dmg/2), "")
}

// stepAway: der Gegner weicht vor Furcht so weit zurück, wie er kann.
func (g *Game) stepAway(i int, e content.Enemy) {
	b := g.S.Battle
	u := &b.Units[i]
	hero := b.Units[0].pos()
	for range max(1, e.Speed) {
		best, bd := u.pos(), Dist(u.pos(), hero)
		for _, d := range dirs8 {
			p := Point{X: u.X + d.X, Y: u.Y + d.Y}
			if p.X < 0 || p.Y < 0 || p.X >= ArenaW || p.Y >= ArenaH || !passFor(b.At(p.X, p.Y), e.Swim) || b.At(p.X, p.Y) == TFire || b.UnitAt(p.X, p.Y) >= 0 {
				continue
			}
			if k := Dist(p, hero); k > bd {
				best, bd = p, k
			}
		}
		if best == u.pos() {
			return
		}
		u.X, u.Y, u.Moved = best.X, best.Y, true
	}
}

// loreXP: Belesene lernen aus jeder Erfahrung etwas mehr.
func (g *Game) loreXP(n int64) int64 { return n * int64(100+2*g.S.Hero.Effect("lore")) / 100 }

// onHit: Talente, die an einem Treffer hängen.
func (g *Game) onHit(i int, via string) {
	b := g.S.Battle
	if b == nil || !b.Units[i].Alive() {
		return
	}
	h := &g.S.Hero
	boss := enemyOf(b.Units[i]).Boss
	switch via {
	case viaMelee:
		if h.Effect("poison_hit") > 0 {
			g.inflict(i, CondPoison, 3)
		}
		if h.Effect("bleed") > 0 {
			g.inflict(i, CondBleed, 3)
		}
		odds := 5
		if boss {
			odds = 10
		}
		if h.Effect("stun") > 0 && pick(g.rng, odds) == 0 {
			b.Units[i].setCond(CondStun, 1)
			g.log(EvCond, b.Units[i].Enemy, CondStun+"|1")
		}
	case viaBow:
		if h.Effect("mark") > 0 {
			g.inflict(i, CondMark, CondForever)
		}
	case viaSpell:
		if h.Effect("blight") > 0 {
			g.inflict(i, CondPoison, 3)
		}
	}
	if h.Effect("fear") > 0 && pick(g.rng, 6) == 0 {
		g.inflict(i, CondFear, 2)
	}
}

// cleave: ein Nahkampftreffer streift Nachbarn des Helden.
func (g *Game) cleave(i, dmg int) {
	b := g.S.Battle
	n := g.S.Hero.Effect("cleave")
	if n <= 0 || b == nil {
		return
	}
	for j := 1; j < len(b.Units); j++ {
		if j == i || !b.Units[j].Alive() || Dist(b.Units[0].pos(), b.Units[j].pos()) > 1 {
			continue
		}
		g.log(EvProc, "cleave", b.Units[j].Enemy)
		g.hurtUnit(j, max(1, dmg/2), "")
		if g.S.Battle == nil || n == 1 {
			return
		}
	}
}

// riposte: Gegner i hat danebengeschlagen, einmal je Runde schlägt der Held
// zurück.
func (g *Game) riposte(i int) {
	b := g.S.Battle
	if g.S.Hero.Effect("riposte") <= 0 || b.Riposte == b.Round || b.has(0, CondStun) || Dist(b.Units[0].pos(), b.Units[i].pos()) > 1 {
		return
	}
	b.Riposte = b.Round
	g.log(EvProc, "riposte", b.Units[i].Enemy)
	g.heroMelee(i)
}

// nearTo: nächster anderer Gegner im Umkreis r um Gegner i (−1: keiner).
func (b *Battle) nearTo(i, r int) int {
	best, bd := -1, r+1
	for j := 1; j < len(b.Units); j++ {
		if j != i && b.Units[j].Alive() {
			if d := Dist(b.Units[j].pos(), b.Units[i].pos()); d < bd {
				best, bd = j, d
			}
		}
	}
	return best
}

// allyBite: der Helfer greift am Ende des Heldenzuges mit an.
func (g *Game) allyBite() {
	b := g.S.Battle
	if b == nil || !b.has(0, CondAlly) {
		return
	}
	sp, ok := spellOf(b.Ally)
	if !ok {
		return
	}
	if b.Target <= 0 || b.Target >= len(b.Units) || !b.Units[b.Target].Alive() {
		g.retarget()
	}
	i := b.Target
	n, die, _ := g.S.Hero.SpellDice(sp)
	if pick(g.rng, 4) == 0 {
		return // schnappt daneben
	}
	dmg := dice.Roll(g.rng, n, die) + 2
	g.log(EvAlly, b.Units[i].Enemy, strconv.Itoa(dmg))
	g.hurtUnit(i, dmg, sp.Element)
}

// deathDoor: Talente, die den Tod abwenden. true: der Held steht noch.
func (g *Game) deathDoor() bool {
	h := &g.S.Hero
	if h.Effect("last_stand") > 0 && g.RestLeft("last_stand") == 0 {
		g.useRest("last_stand")
		h.HP = 1
		g.log(EvProc, "last_stand", "")
		return true
	}
	if h.Effect("revive") > 0 && !h.Revived {
		h.Revived = true
		h.HP = max(1, h.MaxHP()/2)
		g.log(EvProc, "revive", "")
		return true
	}
	return false
}

// RestLeft: Minuten, bis ein großer Kniff wieder geht.
func (g *Game) RestLeft(id string) int {
	return int(max(0, g.S.Hero.Rests[id]-g.S.Minute))
}

func (g *Game) useRest(id string) {
	h := &g.S.Hero
	if h.Rests == nil {
		h.Rests = map[string]int64{}
	}
	h.Rests[id] = g.S.Minute + restMinutes
}

// battleTalents: was Talente zu Kampfbeginn tun.
func (g *Game) battleTalents() {
	b := g.S.Battle
	h := &g.S.Hero
	if h.Effect("ward") > 0 {
		g.buff(CondWard, CondForever)
	}
	if h.Effect("traps") > 0 {
		n := 2
		if enemyOf(b.Units[1]).Boss {
			n = 1
		}
		b.Units[1].Frozen = max(b.Units[1].Frozen, n)
		g.log(EvProc, "traps", b.Units[1].Enemy)
	}
	if h.Effect("debt") > 0 {
		if n := min(h.MaxHP()/10, h.HP-1); n > 0 {
			h.HP -= n
			g.log(EvProc, "debt", strconv.Itoa(n))
		}
	}
}

// ---------------------------------------------------------------- Kniffe aus Talenten

// grantSpells: Kniffe aus Talenten und Volk; was nicht (mehr) dazugehört,
// verschwindet.
func (h *Hero) grantSpells() {
	h.Spells = slices.DeleteFunc(h.Spells, func(id string) bool {
		sp, ok := spellOf(id)
		return ok && (sp.Talent != "" && !h.HasTalent(sp.Talent) || sp.Race != "" && sp.Race != h.Race)
	})
	for _, sp := range content.Get().Spells.List {
		if (sp.Talent != "" && h.HasTalent(sp.Talent) || sp.Race != "" && sp.Race == h.Race) && !h.Knows(sp.ID) {
			h.Spells = append(h.Spells, sp.ID)
		}
	}
}

// CanPay: reicht Mana bzw. Ausdauer (mit Blutpreis auch Lebenspunkte)?
func (h *Hero) CanPay(sp content.Spell) bool {
	miss := sp.Cost - *h.pool(sp)
	return miss <= 0 || !sp.Trick() && h.Effect("blood_mana") > 0 && h.HP > miss
}

func (h *Hero) pay(sp content.Spell) {
	p := h.pool(sp)
	*p -= sp.Cost
	if *p < 0 { // Blutpreis
		h.HP += *p
		*p = 0
	}
}

// castTalent: Arten, die nur Talente bringen. false: andere Art.
func (g *Game) castTalent(sp content.Spell, el string, roll func() int) bool {
	b := g.S.Battle
	h := &g.S.Hero
	hero := b.Units[0].pos()
	target := func() Point { return b.Units[b.Target].pos() }
	switch sp.Kind {
	case "buff":
		n := sp.Turns + 1 // der laufende Zug zählt nicht
		if sp.Cond == CondTime {
			n = sp.Turns
		}
		g.buff(sp.Cond, n)
		g.log(EvCast, sp.ID, "")
	case "ally":
		b.Ally = sp.ID
		g.buff(CondAlly, sp.Turns+1)
		g.log(EvCast, sp.ID, "")
	case "cleanse":
		for _, c := range []string{CondPoison, CondBleed, CondFear, CondCurse} {
			delete(b.Units[0].Cond, c)
		}
		v := roll()
		h.HP = min(h.MaxHP(), h.HP+v)
		g.log(EvCast, sp.ID, strconv.Itoa(v))
	case "rain":
		g.log(EvCast, sp.ID, "")
		b.Weather = WRain
		for k, t := range b.Cells {
			switch {
			case t == TFire:
				b.Cells[k], b.Timer[k] = TAsh, 0
			case t == TGrass && pick(g.rng, 5) == 0:
				b.Cells[k] = TMud
			}
		}
		for i := 1; i < len(b.Units); i++ {
			g.inflict(i, CondSlow, sp.Turns)
		}
	case "nova":
		g.log(EvCast, sp.ID, "")
		for i := 1; i < len(b.Units); i++ {
			if g.S.Battle == nil {
				return true
			}
			u := b.Units[i]
			if !u.Alive() || Dist(u.pos(), hero) > sp.Radius {
				continue
			}
			if sp.Die > 0 {
				dmg := roll()
				if t := b.At(u.X, u.Y); el == "lightning" && (t == TWater || t == TMud) {
					dmg *= 2
				}
				g.damageUnit(i, dmg, el, dice.Result{}, 0)
			}
			if g.S.Battle != nil && sp.Cond != "" {
				g.inflict(i, sp.Cond, sp.Turns)
			}
		}
	case "wall":
		g.log(EvCast, sp.ID, "")
		to := target()
		dx, dy := sign(to.X-hero.X), sign(to.Y-hero.Y)
		for k := -2; k <= 2; k++ {
			p := Point{X: to.X - dy*k, Y: to.Y + dx*k}
			if t := b.At(p.X, p.Y); Passable(t) && p != hero && p.X >= 0 && p.Y >= 0 && p.X < ArenaW && p.Y < ArenaH {
				b.set(p.X, p.Y, TFire, 4)
			}
		}
		g.damageUnit(b.Target, roll(), el, dice.Result{}, 0)
	case "blink":
		g.log(EvCast, sp.ID, "")
		best, bd := hero, -1
		r := h.SpellRange(sp)
		for y := range ArenaH {
			for x := range ArenaW {
				p := Point{X: x, Y: y}
				if Dist(p, hero) > r || !Passable(b.At(x, y)) || b.At(x, y) == TFire || b.UnitAt(x, y) >= 0 {
					continue
				}
				d := 1 << 30
				for _, u := range b.Units[1:] {
					if u.Alive() {
						d = min(d, Dist(u.pos(), p))
					}
				}
				if d > bd {
					best, bd = p, d
				}
			}
		}
		b.Units[0].X, b.Units[0].Y = best.X, best.Y
	case "counter":
		u := &b.Units[b.Target]
		u.Wind, u.Area, u.Cool = false, nil, 3
		g.log(EvBroke, u.Enemy, "")
		u.setCond(CondStun, 1)
	case "curse":
		g.log(EvCast, sp.ID, "")
		g.inflict(b.Target, sp.Cond, sp.Turns)
	case "push", "leap":
		g.log(EvCast, sp.ID, "")
		i := b.Target
		to := target()
		if sp.Kind == "leap" {
			if p, ok := b.landing(hero, to); ok {
				b.Units[0].X, b.Units[0].Y = p.X, p.Y
			}
		}
		ac := b.UnitAC(i, false)
		r := g.check(h.SpellHit(sp)+g.condHit(), ac, g.heroAdv(false))
		if !r.OK {
			g.fx(i, 0, FxMiss)
			g.log(EvMiss, b.Units[i].Enemy, strconv.Itoa(r.Total())+"/"+strconv.Itoa(ac))
			return true
		}
		g.damageUnit(i, roll(), el, r, ac)
		if g.S.Battle == nil || !b.Units[i].Alive() {
			return true
		}
		g.onHit(i, viaMelee)
		if sp.Kind == "push" {
			g.push(i, hero, 2)
		}
	case "flurry":
		g.log(EvCast, sp.ID, "")
		if sp.Radius > 0 { // jeder Gegner einmal
			for i := 1; i < len(b.Units) && g.S.Battle != nil; i++ {
				if b.Units[i].Alive() {
					g.heroMelee(i)
				}
			}
			return true
		}
		for range sp.Amount {
			if g.S.Battle == nil || !b.Units[b.Target].Alive() {
				break
			}
			g.heroMelee(b.Target)
		}
	default:
		return false
	}
	return true
}

// landing: freies Feld neben to, das from am nächsten liegt.
func (b *Battle) landing(from, to Point) (Point, bool) {
	if Dist(from, to) <= 1 {
		return from, true
	}
	best, bd := Point{}, 1<<30
	for _, d := range dirs8 {
		p := Point{X: to.X + d.X, Y: to.Y + d.Y}
		if p.X < 0 || p.Y < 0 || p.X >= ArenaW || p.Y >= ArenaH || !Passable(b.At(p.X, p.Y)) || b.At(p.X, p.Y) == TFire || b.UnitAt(p.X, p.Y) >= 0 {
			continue
		}
		if k := Dist(from, p); k < bd {
			best, bd = p, k
		}
	}
	return best, bd < 1<<30
}

// push: Gegner i n Felder von from wegstoßen; ein Hindernis betäubt ihn.
func (g *Game) push(i int, from Point, n int) {
	b := g.S.Battle
	u := &b.Units[i]
	dx, dy := sign(u.X-from.X), sign(u.Y-from.Y)
	done := 0
	for range n {
		x, y := u.X+dx, u.Y+dy
		if x < 0 || y < 0 || x >= ArenaW || y >= ArenaH || !Passable(b.At(x, y)) || b.UnitAt(x, y) >= 0 {
			g.inflict(i, CondStun, 1)
			break
		}
		u.X, u.Y = x, y
		done++
	}
	if u.Wind { // aus dem Ausholen gestoßen
		u.Wind, u.Area, u.Cool = false, nil, 3
		g.log(EvBroke, u.Enemy, "")
	}
	g.log(EvPush, u.Enemy, strconv.Itoa(done))
}

// afterCast: Talente, die an einem Zauber gegen ein Ziel hängen (Blitzkette,
// Verdoppeln, Wogen). dmg ist der angerichtete Schaden.
func (g *Game) afterCast(sp content.Spell, i, dmg int, el string) {
	b := g.S.Battle
	h := &g.S.Hero
	if b == nil || sp.Trick() {
		return
	}
	if dmg > 0 && (h.Effect("twin") > 0 || h.Effect("chain") > 0 && el == "lightning") {
		if j := b.nearTo(i, 4); j > 0 {
			g.log(EvProc, "twin", b.Units[j].Enemy)
			g.hurtUnit(j, max(1, dmg/2), el)
			if g.S.Battle == nil {
				return
			}
		}
	}
	if h.Effect("surge") > 0 && pick(g.rng, 4) == 0 {
		n := dice.D(g.rng, 6) + h.Level/2
		switch pick(g.rng, 3) {
		case 0:
			if !b.Units[i].Alive() {
				if i = b.nearTo(i, ArenaW); i < 0 {
					return
				}
			}
			g.log(EvProc, "surge_dmg", strconv.Itoa(n))
			g.hurtUnit(i, n, "")
		case 1:
			h.HP = min(h.MaxHP(), h.HP+n)
			g.log(EvProc, "surge_heal", strconv.Itoa(n))
		default:
			h.MP = min(h.MaxMP(), h.MP+sp.Cost)
			g.log(EvProc, "surge_mana", strconv.Itoa(sp.Cost))
		}
	}
}

// sanitizeConds: geladene Zustände prüfen.
func (u *Unit) sanitizeConds() {
	for c, n := range u.Cond {
		if !slices.Contains(Conds, c) || n <= 0 {
			delete(u.Cond, c)
		} else {
			u.Cond[c] = min(n, CondForever)
		}
	}
}
