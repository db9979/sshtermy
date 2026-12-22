package game

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
)

// Zauberbuch: Zauberklassen kennen Zauber ihrer Schulen, die anderen Klassen
// Kniffe (Ausdauer). Neue kommen mit dem Stufenaufstieg, aus Zauberrollen
// (lernen mit Probe oder einmal wirken) und aus Zauberbüchern.

// Ereignisse des Zauberbuchs.
const (
	EvLearn      = "learn"       // Arg: Zauber, Arg2: Quelle (level, scroll, book)
	EvLearnFail  = "learn_fail"  // Arg: Zauber, Arg2: Wurf/SG
	EvLearnNo    = "learn_no"    // Arg: Zauber, Arg2: Grund (school, known, level)
	EvCast       = "cast"        // Arg: Zauber, Arg2: Wert (Heilung, Runden …)
	EvCastNo     = "cast_no"     // Arg: Zauber, Arg2: Grund (cost, cool, battle, field, crypt, target)
	EvHeld       = "held"        // Arg: Gegner, Arg2: Runden
	EvWeakened   = "weakened"    // Arg: Gegner, Arg2: Rüstung weniger
	EvDrain      = "drain"       // Arg2: geheilt
	EvRevealed   = "revealed"    // Arg2: Felder
	EvGoneHome   = "gone_home"   // Arg: Ort
	EvScrollCast = "scroll_cast" // Arg: Zauber
	EvActive     = "active"      // Arg: Zauber liegt jetzt auf f
)

// Licht in Grüften durch Fackellicht.
const lightBonus = 4

// IsCaster: Klasse mit Mana (lernt Zauber statt Kniffe).
func (h *Hero) IsCaster() bool { return h.class().Res == "ma" }

// Spell: bekannter Zauber nach Kennung.
func spellOf(id string) (content.Spell, bool) { return content.Get().Spell(id) }

// KnownSpells: alle bekannten Zauber in der Reihenfolge des Lernens.
func (h *Hero) KnownSpells() []content.Spell {
	var out []content.Spell
	for _, id := range h.Spells {
		if sp, ok := spellOf(id); ok {
			out = append(out, sp)
		}
	}
	return out
}

// Knows: Zauber bekannt?
func (h *Hero) Knows(id string) bool { return slices.Contains(h.Spells, id) }

// learnStart: Startzauber der Klasse (auch für Helden aus älteren Ständen).
func (h *Hero) learnStart() {
	for _, id := range content.Get().Spells.Start[h.Class] {
		if !h.Knows(id) {
			h.Spells = append(h.Spells, id)
		}
	}
	h.grantSpells()
	h.fixActive()
}

// fixActive: aktiver Zauber ist ein bekannter Kampfzauber. Wer kein Mana
// hat, greift mit f zur Waffe, bis er selbst einen Kniff darauf legt.
func (h *Hero) fixActive() {
	if !h.IsCaster() && !h.OnF {
		h.Active = ""
		return
	}
	if sp, ok := spellOf(h.Active); ok && h.Knows(h.Active) && sp.InBattle() {
		return
	}
	h.Active, h.OnF = "", false
	if !h.IsCaster() {
		return
	}
	for _, sp := range h.KnownSpells() {
		if sp.InBattle() {
			h.Active = sp.ID
			return
		}
	}
}

// sanitizeSpells: nach dem Laden.
func (h *Hero) sanitizeSpells() {
	kept := h.Spells[:0:0]
	for _, id := range h.Spells {
		if _, ok := spellOf(id); ok && !slices.Contains(kept, id) {
			kept = append(kept, id)
		}
	}
	h.Spells = kept
	if len(h.Spells) == 0 {
		h.learnStart()
	}
	h.grantSpells()
	h.fixActive()
	for id := range h.Rests {
		if sp, ok := spellOf(id); id != "last_stand" && (!ok || !sp.Rest) {
			delete(h.Rests, id)
		}
	}
}

// spellAttr: Attribut, mit dem der Held zaubert.
func (h *Hero) spellAttr(sp content.Spell) string {
	if sp.Attr != "" {
		return sp.Attr
	}
	if r := h.class().Attack.Ranged; r.Kind == "spell" {
		return r.Attr
	}
	return h.class().Primary[0]
}

// SpellDice: Würfel und Bonus eines Zaubers (Talente „school_<Schule>“ geben
// je Punkt einen Würfel mehr).
func (h *Hero) SpellDice(sp content.Spell) (n, die, bonus int) {
	n = sp.N + h.Effect("school_"+sp.School)
	if sp.Grow > 0 {
		n += h.Level / sp.Grow
	}
	bonus = h.mod(h.spellAttr(sp))
	if sp.Trick() {
		bonus += h.Effect("dmg")
	} else {
		bonus += h.Effect("spell_dmg")
	}
	if sp.Kind == "heal" || sp.Kind == "cleanse" {
		bonus = h.mod(h.spellAttr(sp)) + h.Effect("heal")
	}
	return n, sp.Die, bonus
}

// SpellAvg: Ø Schaden bzw. Heilung je Ziel.
func (h *Hero) SpellAvg(sp content.Spell) float64 {
	n, die, bonus := h.SpellDice(sp)
	if die == 0 {
		return 0
	}
	return float64(n*(die+1))/2 + float64(bonus)
}

// SpellHit: Trefferbonus für Zauber mit Ziel.
func (h *Hero) SpellHit(sp content.Spell) int {
	return h.prof() + h.mod(h.spellAttr(sp)) + h.Effect("hit") + h.Effect("hit_ranged")
}

// SpellRange: Reichweite mit Talenten.
func (h *Hero) SpellRange(sp content.Spell) int {
	if sp.Range == 0 {
		return 0
	}
	return sp.Range + h.Effect("range")
}

// pool: Mana bzw. Ausdauer für einen Zauber.
func (h *Hero) pool(sp content.Spell) *int {
	if sp.Trick() {
		return &h.SP
	}
	return &h.MP
}

// ActiveSpell: Zauber oder Kniff auf f (sonst schießt oder wirft f).
func (h *Hero) ActiveSpell() (content.Spell, bool) {
	if h.Active == "" {
		return content.Spell{}, false
	}
	return spellOf(h.Active)
}

// SpellCool: Restrunden bis der Zauber wieder geht (nur im Kampf).
func (g *Game) SpellCool(id string) int {
	if b := g.S.Battle; b != nil {
		return b.Cool[id]
	}
	return 0
}

// CycleSpell: nächster bekannte Kampfzauber wird aktiv (w).
func (g *Game) CycleSpell(step int) bool {
	h := &g.S.Hero
	var ids []string
	if !h.IsCaster() {
		ids = append(ids, "") // die Waffe
	}
	for _, sp := range h.KnownSpells() {
		if sp.InBattle() {
			ids = append(ids, sp.ID)
		}
	}
	if len(ids) == 0 {
		return false
	}
	i := slices.Index(ids, h.Active)
	h.setActive(ids[((i+step)%len(ids)+len(ids))%len(ids)])
	return true
}

// setActive: Zauber oder Kniff auf f legen ("" = Waffe).
func (h *Hero) setActive(id string) {
	h.Active = id
	h.OnF = id != "" && !h.IsCaster()
}

// Cast: bekannten Zauber wirken (Kosten zahlen).
func (g *Game) Cast(id string) bool {
	h := &g.S.Hero
	sp, ok := spellOf(id)
	if !ok || !h.Knows(id) {
		return false
	}
	free := g.free()
	if !h.CanPay(sp) && !free {
		g.log(EvCastNo, id, "cost")
		return true
	}
	if !g.castable(sp) {
		return true
	}
	if free {
		g.log(EvPower, "quell", "")
	} else {
		h.pay(sp)
	}
	if sp.Rest {
		g.useRest(sp.ID)
	}
	if g.S.Battle != nil {
		g.S.Battle.Casts++
	}
	g.cast(sp)
	return true
}

// castable: Zauber geht hier und jetzt (sonst Protokoll, warum nicht).
func (g *Game) castable(sp content.Spell) bool {
	b := g.S.Battle
	switch {
	case b != nil && !sp.InBattle():
		g.log(EvCastNo, sp.ID, "battle")
		return false
	case b == nil && !sp.Field:
		g.log(EvCastNo, sp.ID, "field")
		return false
	case b != nil && b.Cool[sp.ID] > 0:
		g.log(EvCastNo, sp.ID, "cool")
		return false
	case sp.Rest && g.RestLeft(sp.ID) > 0:
		g.log(EvCastNo, sp.ID, "rest")
		return false
	case sp.Kind == "home" && g.InCrypt():
		g.log(EvCastNo, sp.ID, "crypt")
		return false
	case sp.Kind == "heal" && g.S.Hero.HP >= g.S.Hero.MaxHP():
		g.log(EvCastNo, sp.ID, "full")
		return false
	}
	if b == nil || !sp.Targeted() {
		return true
	}
	i := b.Target
	if i <= 0 || i >= len(b.Units) || !b.Units[i].Alive() {
		g.log(EvNoTarget, "", "")
		return false
	}
	from, to := b.Units[0].pos(), b.Units[i].pos()
	if r := g.S.Hero.SpellRange(sp); Dist(from, to) > r {
		g.log(EvNoRange, strconv.Itoa(r), "")
		return false
	}
	if sp.Trick() && !b.Sight(from, to) || !sp.Trick() && !b.SpellSight(from, to) {
		g.log(EvNoSight, "", "")
		return false
	}
	if sp.Kind == "counter" && !b.Units[i].Wind {
		g.log(EvCastNo, sp.ID, "wind")
		return false
	}
	return true
}

// cast: Wirkung (Kosten sind schon bezahlt bzw. die Rolle verbraucht).
func (g *Game) cast(sp content.Spell) {
	h := &g.S.Hero
	b := g.S.Battle
	n, die, bonus := h.SpellDice(sp)
	roll := func() int { return max(1, dice.Roll(g.rng, n, die)+bonus) }
	el := sp.Element
	if el == "wild" {
		el = []string{"fire", "cold", "lightning"}[pick(g.rng, 3)]
	}
	if b != nil {
		a := Act{To: b.Units[0].pos(), Kind: sp.Kind, Spell: sp.ID, El: el, Radius: sp.Radius}
		if sp.Targeted() && b.Target > 0 && b.Target < len(b.Units) {
			a.To = b.Units[b.Target].pos()
		}
		g.act(a)
	}
	switch sp.Kind {
	case "heal":
		v := 0
		if sp.Pct > 0 {
			v = max(1, h.MaxHP()*sp.Pct/100+h.Effect("heal"))
		} else {
			v = roll()
		}
		h.HP = min(h.MaxHP(), h.HP+v)
		g.fx(0, v, FxHeal)
		g.log(EvCast, sp.ID, strconv.Itoa(v))
	case "light":
		g.S.Light = sp.Turns
		g.log(EvCast, sp.ID, strconv.Itoa(sp.Turns))
		if g.InCrypt() {
			g.cryptLook()
		}
	case "reveal":
		g.log(EvCast, sp.ID, "")
		g.log(EvRevealed, "", strconv.Itoa(g.reveal(sp.Amount)))
	case "home":
		g.S.Pos = g.S.Home
		g.pass(30)
		g.log(EvGoneHome, g.placeName(g.S.Pos), "")
		g.look()
	case "calm":
		g.S.Calm = max(g.S.Calm, sp.Amount)
		g.log(EvCast, sp.ID, strconv.Itoa(sp.Amount))
	case "shield":
		b.Shield, b.ShieldT = sp.Amount, sp.Turns
		g.log(EvCast, sp.ID, strconv.Itoa(sp.Amount))
	default:
		if !g.castTalent(sp, el, roll) {
			g.log(EvCast, sp.ID, "")
			g.castAt(sp, el, roll)
		}
	}
	if b != nil {
		if g.S.Battle != nil {
			if n := sp.Cool + 1; sp.Cool > 0 || sp.Once {
				if b.Cool == nil {
					b.Cool = map[string]int{}
				}
				if sp.Once {
					n = CondForever
				}
				b.Cool[sp.ID] = n // die laufende Runde zählt nicht
			}
			g.S.UI.Screen = ""
			g.endHeroTurn()
		}
		return
	}
	g.S.Turn++
	g.pass(1)
}

// castAt: Zauber mit Ziel im Kampf.
func (g *Game) castAt(sp content.Spell, el string, roll func() int) {
	b := g.S.Battle
	h := &g.S.Hero
	i := b.Target
	to := b.Units[i].pos()
	hit := func(i int) (dice.Result, int, bool) {
		ac := b.UnitAC(i, true)
		r := g.check(h.SpellHit(sp)+g.condHit(), ac, g.heroAdv(true))
		if !r.OK {
			g.fx(i, 0, FxMiss)
			g.log(EvMiss, b.Units[i].Enemy, strconv.Itoa(r.Total())+"/"+strconv.Itoa(ac))
		}
		return r, ac, r.OK
	}
	via := viaOf(h, sp)
	switch sp.Kind {
	case "bolt", "drain":
		r, ac, ok := hit(i)
		if ok {
			dmg := roll()
			if g.crit(r, via) {
				dmg += roll()
			}
			hp := b.Units[i].HP
			g.damageUnit(i, dmg, el, r, ac)
			g.onHit(i, via)
			g.afterCast(sp, i, dmg, el)
			if sp.Kind == "drain" && g.S.Battle != nil {
				v := max(1, min(dmg, hp)/2)
				h.HP = min(h.MaxHP(), h.HP+v)
				g.log(EvDrain, "", strconv.Itoa(v))
			}
		}
		if g.S.Battle != nil {
			g.element(el, to, ok)
		}
	case "area":
		var hits []int
		for j := 1; j < len(b.Units); j++ {
			if b.Units[j].Alive() && Dist(b.Units[j].pos(), to) <= sp.Radius {
				hits = append(hits, j)
			}
		}
		for _, j := range hits {
			if g.S.Battle == nil {
				return
			}
			if b.Units[j].Alive() {
				g.damageUnit(j, roll(), el, dice.Result{}, 0)
				g.onHit(j, via)
			}
		}
		if g.S.Battle != nil {
			g.element(el, to, true)
		}
	case "chain":
		r, ac, ok := hit(i)
		if !ok {
			return
		}
		done := []int{i}
		at := to
		dmg := roll()
		g.damageUnit(i, dmg, el, r, ac)
		for range sp.Jumps {
			if g.S.Battle == nil {
				return
			}
			next, nd := -1, 4
			for j := 1; j < len(b.Units); j++ {
				if b.Units[j].Alive() && !slices.Contains(done, j) {
					if d := Dist(b.Units[j].pos(), at); d < nd {
						next, nd = j, d
					}
				}
			}
			if next < 0 {
				return
			}
			dmg = max(1, dmg/2)
			done = append(done, next)
			at = b.Units[next].pos()
			g.damageUnit(next, dmg, el, dice.Result{}, 0)
		}
	case "hold":
		if _, _, ok := hit(i); ok {
			t := sp.Turns
			if enemyOf(b.Units[i]).Boss {
				t = max(1, t/2)
			}
			b.Units[i].Frozen = max(b.Units[i].Frozen, t)
			g.log(EvHeld, b.Units[i].Enemy, strconv.Itoa(t))
		}
	case "weaken":
		if _, _, ok := hit(i); ok {
			b.Units[i].Weak, b.Units[i].WeakT = sp.Amount, sp.Turns
			g.log(EvWeakened, b.Units[i].Enemy, strconv.Itoa(sp.Amount))
		}
	}
}

// reveal: Land im Umkreis r erkunden; gibt die Zahl neuer Felder zurück.
func (g *Game) reveal(r int) int {
	p := g.S.Pos
	n := 0
	for y := p.Y - r; y <= p.Y+r; y++ {
		for x := p.X - 2*r; x <= p.X+2*r; x++ {
			dx, dy := x-p.X, (y-p.Y)*2
			if g.W.In(x, y) && dx*dx+dy*dy <= r*r*4 && !g.Seen(x, y) {
				g.see(x, y)
				n++
			}
		}
	}
	for i, pl := range g.W.Places {
		dx, dy := pl.X-p.X, (pl.Y-p.Y)*2
		if !contains(g.S.World.Found, i) && dx*dx+dy*dy <= r*r*4 {
			g.S.World.Found = append(g.S.World.Found, i)
			g.S.Hero.Stats.Found++
			g.log(EvDiscover, pl.Name, string(pl.Kind))
		}
	}
	return n
}

// learnOnLevel: beim Stufenaufstieg ein neuer Zauber (Kniffe jede zweite Stufe).
func (g *Game) learnOnLevel() {
	h := &g.S.Hero
	if !h.IsCaster() && h.Level%2 != 0 {
		return
	}
	var cand []content.Spell
	for _, sp := range content.Get().ClassSpells(h.Class) {
		if sp.Level <= h.Level && !h.Knows(sp.ID) {
			cand = append(cand, sp)
		}
	}
	if len(cand) == 0 {
		return
	}
	// höhere Stufen etwas öfter, damit neue Zauber nicht ewig warten
	best := cand[pick(g.rng, len(cand))]
	if alt := cand[pick(g.rng, len(cand))]; alt.Level > best.Level {
		best = alt
	}
	g.learn(best, "level")
}

func (g *Game) learn(sp content.Spell, how string) {
	h := &g.S.Hero
	h.Spells = append(h.Spells, sp.ID)
	h.fixActive()
	g.log(EvLearn, sp.ID, how)
}

// readScroll: Zauberrolle (kind spell) oder Zauberbuch (kind learn) benutzen.
// Im Kampf wirkt eine Rolle einmal ohne Kosten. Außerhalb lernt man sie mit
// einer Probe (Zauberattribut gegen 10 + Stufe/2), wenn die Schule passt;
// fremde Rollen mit Wirkung unterwegs (Licht, Heimkehr …) werden gewirkt.
func (g *Game) readScroll(i int, book bool) bool {
	h := &g.S.Hero
	it := h.Inv[i]
	sp, ok := spellOf(it.Spell)
	if !ok {
		return false
	}
	own := content.Get().CanLearn(h.Class, sp.ID)
	if g.S.Battle != nil {
		if book || !sp.InBattle() {
			g.log(EvCastNo, sp.ID, "battle")
			return true
		}
		if !g.castable(sp) {
			return true
		}
		h.takeOne(i)
		g.log(EvScrollCast, sp.ID, "")
		g.cast(sp)
		return true
	}
	switch {
	case h.Knows(sp.ID):
		g.log(EvLearnNo, sp.ID, "known")
		return true
	case own && sp.Level > h.Level+2:
		g.log(EvLearnNo, sp.ID, "level")
		return true
	case own && book:
		h.takeOne(i)
		g.learn(sp, "book")
	case own:
		h.takeOne(i)
		dc := 10 + sp.Level/2
		r := g.check(h.mod(h.spellAttr(sp))+h.prof()+h.Effect("lore")+h.Effect("all_checks"), dc, dice.Plain)
		if !r.OK {
			g.log(EvLearnFail, sp.ID, strconv.Itoa(r.Total())+"/"+strconv.Itoa(dc))
			return true
		}
		g.learn(sp, "scroll")
	case !book && sp.Field:
		if !g.castable(sp) {
			return true
		}
		h.takeOne(i)
		g.log(EvScrollCast, sp.ID, "")
		g.cast(sp)
	default:
		g.log(EvLearnNo, sp.ID, "school")
	}
	return true
}

// spellFor: zufälliger Zauber bis Stufe lvl; prefer: Zauber dieser Klasse bevorzugt.
func spellFor(r *rand.PCG, lvl int, prefer string) content.Spell {
	c := content.Get()
	var cand []content.Spell
	if prefer != "" && pick(r, 3) > 0 {
		for _, sp := range c.ClassSpells(prefer) {
			if sp.Level <= lvl {
				cand = append(cand, sp)
			}
		}
	}
	if len(cand) == 0 {
		for _, sp := range c.Spells.List {
			if sp.Level <= lvl && !sp.Granted() {
				cand = append(cand, sp)
			}
		}
	}
	return cand[pick(r, len(cand))]
}

// scrollItem: Zauberrolle bzw. Zauberbuch mit Zauber.
func scrollItem(r *rand.PCG, lvl int, book bool, prefer string) Item {
	sp := spellFor(r, max(1, lvl), prefer)
	base := "zauberrolle"
	if book {
		base = "zauberfibel"
	}
	it := newItem(base, 0, sp.Level)
	it.Spell = sp.ID
	return it
}

// BookRows: Zeilen des Zauberbuchs: alles, was die Klasse lernen kann
// (Schule, dann Stufe); Unbekanntes zeigt die Ansicht verdeckt.
func (g *Game) BookRows() []content.Spell {
	c, h := content.Get(), &g.S.Hero
	return append(c.ClassSpells(h.Class), c.GrantedSpells(h.Class, h.Race)...)
}

// BookGroup: Abschnitt im Zauberbuch (Schule oder „talente“).
func BookGroup(sp content.Spell) string {
	if sp.Granted() {
		return "talente"
	}
	return sp.School
}

// activeIndex: Zeile des aktiven Zaubers im Zauberbuch.
func (g *Game) activeIndex() int {
	for i, sp := range g.BookRows() {
		if sp.ID == g.S.Hero.Active {
			return i
		}
	}
	for i, sp := range g.BookRows() {
		if g.S.Hero.Knows(sp.ID) {
			return i
		}
	}
	return 0
}

// bookKey: Tasten im Zauberbuch. Enter wirkt (im Kampf und unterwegs) bzw.
// legt einen Kampfzauber außerhalb des Kampfes auf f.
func (g *Game) bookKey(k string) bool {
	ui := &g.S.UI
	h := &g.S.Hero
	rows := g.BookRows()
	switch k {
	case "esc", "q", "z":
		ui.Screen = ""
		return true
	case "up", "k":
		ui.Sel = max(0, ui.Sel-1)
		return true
	case "down", "j":
		ui.Sel = min(len(rows)-1, ui.Sel+1)
		return true
	case "tab", "shift+tab":
		// zur nächsten Schule springen
		if len(rows) == 0 {
			return false
		}
		cur := BookGroup(rows[min(ui.Sel, len(rows)-1)])
		step := 1
		if k == "shift+tab" {
			step = -1
		}
		for i := ui.Sel + step; i >= 0 && i < len(rows); i += step {
			if BookGroup(rows[i]) != cur {
				for step < 0 && i > 0 && BookGroup(rows[i-1]) == BookGroup(rows[i]) {
					i--
				}
				ui.Sel = i
				return true
			}
		}
		return false
	case "enter", "space":
		if ui.Sel < 0 || ui.Sel >= len(rows) || !h.Knows(rows[ui.Sel].ID) {
			return false
		}
		sp := rows[ui.Sel]
		if g.S.Battle == nil && !sp.Field && !h.IsCaster() && h.Active == sp.ID {
			h.setActive("") // noch einmal: f greift wieder zur Waffe
			g.log(EvActive, "", "")
			ui.Screen = ""
			return true
		}
		if sp.InBattle() && (h.IsCaster() || g.S.Battle == nil && !sp.Field) {
			h.setActive(sp.ID)
		}
		if g.S.Battle == nil && !sp.Field {
			g.log(EvActive, sp.ID, "")
			ui.Screen = ""
			return true
		}
		return g.Cast(sp.ID)
	}
	return false
}
