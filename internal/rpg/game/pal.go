package game

import (
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/dice"
)

// Ein Gefährte (C): in der Taverne angeworben, mit eigenem Platz im Kampf.
// Er kostet Handgeld und Lohn, nimmt sich einen Teil der Erfahrung, und
// Herren stellen sich auf zwei Gegner ein. Wer fällt, ist verletzt oder tot.

const (
	ScrPal = "pal"

	EvPalJoin  = "pal_join"  // Arg: Name, Arg2: Art
	EvPalLeave = "pal_leave" // Arg: Name, Arg2: wage oder "" (entlassen)
	EvPalHit   = "pal_hit"   // Arg: Name, Arg2: Gegner|Schaden
	EvPalMiss  = "pal_miss"  // Arg: Name, Arg2: Gegner
	EvPalHurt  = "pal_hurt"  // Arg: Name, Arg2: Gegner|Schaden
	EvPalHeal  = "pal_heal"  // Arg: Name, Arg2: Punkte
	EvPalDown  = "pal_down"  // Arg: Name, Arg2: Gegner; verletzt
	EvPalDead  = "pal_dead"  // Arg: Name, Arg2: Gegner; tot
	EvPalTrust = "pal_trust" // Arg: Name, Arg2: Vertrauen
	EvPalMode  = "pal_mode"  // Arg: Name, Arg2: Befehl

	PalXP     = 20 // Prozent der Erfahrung, die der Gefährte bekommt
	PalLords  = 20 // Prozent mehr Leben für Herren
	palRest   = 24 * 60
	palDeath  = 3 // einer von so vielen Stürzen ist der letzte
	TrustMax  = 5
	trustEach = 6 // Siege je Stufe Vertrauen
	palReach  = 6 // Felder, über die der Feldscher hilft
	palTry    = 3 // so viele Sorten Leute je Woche und Taverne
)

// Befehle an den Gefährten.
const (
	PalAttack = ""      // greift das Ziel des Helden an
	PalGuard  = "guard" // bleibt beim Helden und schlägt, wer ihn bedrängt
	PalStay   = "stay"  // hält sich aus dem Kampf heraus
)

// PalModes: Befehle in der Reihenfolge der Taste.
var PalModes = []string{PalAttack, PalGuard, PalStay}

// Pal: Gefährte des Helden.
type Pal struct {
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	HP    int    `json:"hp"`
	Paid  int    `json:"paid,omitempty"` // Tag, bis zu dem der Lohn bezahlt ist
	Wins  int    `json:"wins,omitempty"` // gemeinsame Siege
	Mode  string `json:"mode,omitempty"`
	Until int64  `json:"until,omitempty"` // verletzt bis zu dieser Minute
	Heal  int    `json:"heal,omitempty"`  // Minuten seit dem letzten Punkt
}

// PalUnit: Platz des Gefährten im Kampf.
type PalUnit struct {
	X    int `json:"x"`
	Y    int `json:"y"`
	Cool int `json:"cool,omitempty"`
}

func (p PalUnit) pos() Point { return Point{X: p.X, Y: p.Y} }

// Trust: Vertrauen 0 … TrustMax.
func (p Pal) Trust() int { return min(p.Wins/trustEach, TrustMax) }

// PalLevel: Stufe des Gefährten, immer eine unter dem Helden.
func (g *Game) PalLevel() int { return max(1, g.S.Hero.Level-1) }

// PalStats: Werte eines Gefährten auf der jetzigen Stufe.
type PalStats struct {
	HP, AC, Hit, Bonus int
	Dice               [2]int
}

// PalStats: Werte von p.
func (g *Game) PalStats(p Pal) PalStats {
	c, _ := content.Get().Pal(p.Kind)
	l, t := g.PalLevel(), p.Trust()
	return PalStats{HP: c.HP[0] + c.HP[1]*(l-1) + 2*t, AC: c.AC + l/4, Hit: c.Hit + l/3 + t/2, Bonus: l/3 + t/2, Dice: c.Dmg}
}

// PalWage: Lohn je Tag.
func (g *Game) PalWage(kind string) int {
	c, _ := content.Get().Pal(kind)
	return g.dearer(c.Wage + c.Wage*(g.S.Hero.Level-1)/6)
}

// PalHire: Handgeld.
func (g *Game) PalHire(kind string) int {
	c, _ := content.Get().Pal(kind)
	return g.dearer(c.Hire + c.Hire*(g.S.Hero.Level-1)/5)
}

// PalReady: ist der Gefährte gesund genug für einen Kampf?
func (g *Game) PalReady() bool {
	p := g.S.Hero.Pal
	return p != nil && g.S.Minute >= p.Until && p.HP > 0
}

// PalOffers: wer diese Woche in dieser Taverne Arbeit sucht.
func (g *Game) PalOffers() []Pal {
	t := g.S.Town
	if t == nil {
		return nil
	}
	r := g.cryptRand(t.Place, 0x9a1+g.Day()/7)
	all := append([]content.Pal(nil), content.Get().Pals...)
	names := append([]string(nil), content.Get().Towns.First...)
	var out []Pal
	for len(out) < palTry && len(all) > 0 {
		k := pick(r, len(all))
		n := pick(r, len(names))
		p := Pal{Kind: all[k].ID, Name: names[n]}
		names = append(names[:n], names[n+1:]...) // jeder Name nur einmal
		p.HP = g.PalStats(p).HP
		all = append(all[:k], all[k+1:]...)
		out = append(out, p)
	}
	return out
}

// hirePal: Handgeld zahlen und losziehen. Ein früherer Gefährte geht.
func (g *Game) hirePal(i int) bool {
	of := g.PalOffers()
	if i < 0 || i >= len(of) || g.S.Hero.Pal != nil {
		return false
	}
	p := of[i]
	cost := g.PalHire(p.Kind)
	if g.S.Hero.Salt < cost {
		g.log(EvNoSalt, strconv.Itoa(cost), "")
		return true
	}
	g.S.Hero.Salt -= cost
	p.Paid = g.Day()
	g.S.Hero.Pal = &p
	g.S.UI.Sel = 0
	g.log(EvPalJoin, p.Name, p.Kind)
	return true
}

func (g *Game) losePal(kind, why string) {
	p := g.S.Hero.Pal
	g.S.Hero.Pal = nil
	if b := g.S.Battle; b != nil {
		b.Pal = nil
	}
	g.log(kind, p.Name, why)
}

const confirmPal = "pal"

// palKey: Bildschirm „Gefährte“.
func (g *Game) palKey(k, confirm string) bool {
	p := g.S.Hero.Pal
	ui := &g.S.UI
	switch k {
	case "enter", "space":
		if p == nil {
			return g.hirePal(ui.Sel)
		}
		p.Mode = PalModes[min(max(ui.Sel, 0), len(PalModes)-1)]
		return true
	case "x":
		if p == nil {
			return false
		}
		if confirm != confirmPal {
			ui.Confirm = confirmPal
			return true
		}
		g.losePal(EvPalLeave, "")
		ui.Sel = 0
		return true
	}
	n := len(PalModes)
	if p == nil {
		n = len(g.PalOffers())
	}
	return g.listKey(k, "C", max(1, n))
}

// palMode: Befehl im Kampf wechseln (kostet keinen Zug).
func (g *Game) palMode() bool {
	p := g.S.Hero.Pal
	if p == nil || g.S.Battle == nil || g.S.Battle.Pal == nil {
		return false
	}
	if p.Mode == PalGuard {
		p.Mode = PalAttack
	} else {
		p.Mode = PalGuard
	}
	g.log(EvPalMode, p.Name, p.Mode)
	return true
}

// palPass: Lohn und Genesung, während die Zeit vergeht.
func (g *Game) palPass(minutes int) {
	p := g.S.Hero.Pal
	if p == nil || g.S.Battle != nil {
		return
	}
	for p.Paid < g.Day() {
		w := g.PalWage(p.Kind)
		if g.S.Hero.Salt < w {
			g.losePal(EvPalLeave, "wage")
			return
		}
		g.S.Hero.Salt -= w
		p.Paid++
	}
	full := g.PalStats(*p).HP
	if g.S.Minute < p.Until {
		return
	}
	p.HP = max(p.HP, 1)
	each := max(1, 8*60/full) // über Nacht ist er wieder auf den Beinen
	p.Heal += minutes
	p.HP = min(full, p.HP+p.Heal/each)
	p.Heal %= each
}

// joinBattle: der Gefährte stellt sich neben den Helden.
func (g *Game) joinBattle(b *Battle) {
	if !g.PalReady() || g.S.Hero.Pal.Mode == PalStay || b.Units[1].Echo > 0 {
		return // einen Zweikampf trägt der Held allein aus
	}
	h := b.Units[0].pos()
	for _, d := range []Point{{Y: 1}, {Y: -1}, {X: -1}, {X: -1, Y: 1}, {X: -1, Y: -1}, {X: 1, Y: 1}, {X: 1, Y: -1}, {X: 1}} {
		p := Point{X: h.X + d.X, Y: h.Y + d.Y}
		if p.X >= 0 && p.Y >= 0 && p.X < ArenaW && p.Y < ArenaH && Passable(b.At(p.X, p.Y)) && b.UnitAt(p.X, p.Y) < 0 {
			b.Pal = &PalUnit{X: p.X, Y: p.Y}
			return
		}
	}
}

// PalAt: steht der Gefährte auf dem Feld?
func (b *Battle) PalAt(x, y int) bool { return b.Pal != nil && b.Pal.X == x && b.Pal.Y == y }

// busy: Feld von irgendwem besetzt?
func (b *Battle) busy(x, y int) bool { return b.UnitAt(x, y) >= 0 || b.PalAt(x, y) }

// palTurn: der Gefährte zieht nach dem Helden.
func (g *Game) palTurn() {
	b, p := g.S.Battle, g.S.Hero.Pal
	if b == nil || b.Pal == nil || p == nil {
		return
	}
	c, _ := content.Get().Pal(p.Kind)
	st := g.PalStats(*p)
	u, h := b.Pal, &g.S.Hero
	hero := b.Units[0].pos()
	if u.Cool > 0 {
		u.Cool--
	}
	if p.Kind == "heiler" && u.Cool == 0 && h.HP*10 < h.MaxHP()*6 && Dist(u.pos(), hero) <= palReach {
		n := min(h.MaxHP()-h.HP, dice.D(g.rng, 6)+g.PalLevel()/2+p.Trust())
		h.HP += n
		u.Cool = 3
		g.act(Act{By: ByPal, To: hero, Kind: ActMend})
		g.fx(0, n, FxHeal)
		g.log(EvPalHeal, p.Name, strconv.Itoa(n))
		return
	}
	// Ziel: das des Helden oder, beim Beschützen, wer ihm am nächsten ist
	i, bd := b.Target, 1<<30
	if p.Mode == PalGuard || i <= 0 || i >= len(b.Units) || !b.Units[i].Alive() {
		for j := 1; j < len(b.Units); j++ {
			if d := Dist(b.Units[j].pos(), hero); b.Units[j].Alive() && d < bd {
				i, bd = j, d
			}
		}
	}
	if i <= 0 || i >= len(b.Units) || !b.Units[i].Alive() {
		return
	}
	at := b.Units[i].pos()
	reach := func() bool {
		d := Dist(u.pos(), at)
		return d <= c.Range && (d <= 1 || b.Sight(u.pos(), at))
	}
	if !reach() {
		if p.Mode == PalGuard && Dist(at, hero) > 2 {
			at = hero // beim Helden bleiben
			if Dist(u.pos(), hero) <= 1 {
				return
			}
		}
		for range c.Speed {
			n, ok := b.stepToward(Unit{X: u.X, Y: u.Y}, at, false)
			if !ok {
				break
			}
			u.X, u.Y = n.X, n.Y
			if reach() {
				break
			}
		}
		if c.Speed < 3 || at == hero || !reach() {
			return
		}
	}
	if p.Kind == "funke" {
		if u.Cool > 0 {
			return
		}
		u.Cool = 2
	}
	ranged := Dist(u.pos(), at) > 1
	foe := b.Units[i].Enemy
	how := ActMelee
	switch {
	case p.Kind == "funke":
		how = ActBolt
	case ranged:
		how = ActShot
	}
	g.act(Act{By: ByPal, To: at, Kind: how, El: map[bool]string{true: "fire"}[p.Kind == "funke"]})
	if r := dice.Check(g.rng, st.Hit, b.UnitAC(i, ranged), 0); !r.OK {
		g.fx(i, 0, FxMiss)
		g.log(EvPalMiss, p.Name, foe)
		return
	}
	dmg := dice.Roll(g.rng, st.Dice[0], st.Dice[1]) + st.Bonus
	if p.Kind == "dieb" && Dist(hero, at) <= 1 {
		dmg += dice.D(g.rng, 6)
	}
	el := ""
	if p.Kind == "funke" {
		el = "fire"
	}
	g.log(EvPalHit, p.Name, foe+"|"+strconv.Itoa(dmg))
	if g.hurtUnit(i, dmg, el) && el != "" {
		g.element(el, at, true)
	}
}

// foePal: greift Gegner i den Gefährten an statt den Helden? true: Zug
// verbraucht.
func (g *Game) foePal(i int, e content.Enemy) bool {
	b, p := g.S.Battle, g.S.Hero.Pal
	if b.Pal == nil || p == nil {
		return false
	}
	u := &b.Units[i]
	dp, dh := Dist(u.pos(), b.Pal.pos()), Dist(u.pos(), b.Units[0].pos())
	switch {
	case p.Kind == "schild" && dp <= 2: // sie drängt sich vor
	case dp < dh:
	case dp == dh && pick(g.rng, 2) == 0:
	default:
		return false
	}
	if dp <= e.Range && (dp <= 1 || b.Sight(u.pos(), b.Pal.pos())) {
		e = b.foe(i, dp > 1)
		u.Struck = true
		if r := dice.Check(g.rng, e.Hit, g.PalStats(*p).AC, 0); !r.OK {
			return true
		}
		g.hurtPal(max(1, dice.Roll(g.rng, e.Dmg.N, e.Dmg.Die)+e.Dmg.Bonus), u.Enemy)
		return true
	}
	return false // auf dem Weg zum Helden kommt er ohnehin vorbei
}

// hurtPal: der Gefährte wird getroffen.
func (g *Game) hurtPal(dmg int, by string) {
	p := g.S.Hero.Pal
	p.HP -= dmg
	g.log(EvPalHurt, p.Name, by+"|"+strconv.Itoa(dmg))
	if p.HP > 0 {
		return
	}
	p.HP = 0
	if pick(g.rng, palDeath) == 0 {
		g.chronicle(EvPalDead, p.Name, by)
		g.losePal(EvPalDead, by)
		return
	}
	g.S.Battle.Pal = nil
	p.Until = g.S.Minute + palRest
	g.log(EvPalDown, p.Name, by)
}

// palWon: gemeinsamer Sieg: Vertrauen, Anteil an der Erfahrung.
func (g *Game) palWon(b *Battle) {
	p := g.S.Hero.Pal
	if p == nil || b.Pal == nil {
		return
	}
	b.XP = b.XP * (100 - PalXP) / 100
	if p.Kind == "dieb" {
		b.Salt += b.Salt / 4
	}
	was := p.Trust()
	p.Wins++
	if t := p.Trust(); t > was {
		g.log(EvPalTrust, p.Name, strconv.Itoa(t))
	}
}

// sanitizePal: nach dem Laden.
func (g *Game) sanitizePal() {
	if p := g.S.Hero.Pal; p != nil {
		if _, ok := content.Get().Pal(p.Kind); !ok || p.Name == "" {
			g.S.Hero.Pal = nil
		} else {
			p.HP = min(max(p.HP, 0), g.PalStats(*p).HP)
		}
	}
	if b := g.S.Battle; b != nil && b.Pal != nil {
		if q := *b.Pal; g.S.Hero.Pal == nil || q.X < 0 || q.Y < 0 || q.X >= ArenaW || q.Y >= ArenaH {
			b.Pal = nil
		}
	}
}
