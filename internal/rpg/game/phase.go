package game

import (
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Phasen der Herren: bei halben Lebenspunkten kämpft jeder anders weiter
// (Enemy.Phase in gegner.json). Der Wechsel kostet ihn einen Zug, und jede
// Phase hat eine Schwäche, die man sehen und nutzen kann.

const (
	EvPhase = "phase" // Arg: Herr, Arg2: Art der Phase
	EvPull  = "pull"  // Arg: Herr zieht den Helden heran
	EvBlink = "blink" // Arg: Herr steht plötzlich woanders
	EvLeech = "leech" // Arg: Herr, Arg2: geheilte Lebenspunkte

	PhaseRage  = "wut"    // schneller und härter, aber offen
	PhaseWard  = "panzer" // drei Runden kaum zu treffen, danach erschöpft
	PhaseBlink = "nebel"  // springt weg, wenn der Held neben ihm steht
	PhaseFire  = "feuer"  // jede zweite Runde brennt es um ihn
	PhaseFrost = "frost"  // jede zweite Runde vereist der Boden um ihn
	PhaseLeech = "blut"   // seine Treffer heilen ihn
	PhasePull  = "sog"    // zieht den Helden heran

	rageDmg   = 2
	rageOpen  = 2 // Rüstung weniger
	wardTurns = 3
	wardAC    = 4
	wardTired = 2 // Rüstung weniger nach dem Panzer
	pullReach = 6
)

// phased: Werte in der zweiten Phase.
func phased(e content.Enemy, u Unit) content.Enemy {
	if u.Phase == 0 || e.Phase == nil {
		return e
	}
	switch e.Phase.Kind {
	case PhaseRage:
		e.Speed++
		e.Dmg.Bonus += rageDmg
		e.AC -= rageOpen
	case PhaseWard:
		if u.Phase <= wardTurns {
			e.AC += wardAC
		} else {
			e.AC -= wardTired
		}
	}
	return e
}

// PhaseOf: Art der laufenden Phase ("": noch keine).
func PhaseOf(u Unit) string {
	if e, ok := content.Get().Enemy(u.Enemy); ok && e.Phase != nil && u.Phase > 0 {
		return e.Phase.Kind
	}
	return ""
}

// PhaseShield: Runden, die der Panzer noch hält.
func PhaseShield(u Unit) int { return max(0, wardTurns+1-u.Phase) }

// phaseTurn: Phasenwechsel oder besonderer Zug (true: Zug verbraucht).
func (g *Game) phaseTurn(i int, e content.Enemy) bool {
	b := g.S.Battle
	u := &b.Units[i]
	if e.Phase == nil {
		return false
	}
	if u.Phase == 0 {
		if u.HP*2 > e.HP {
			return false
		}
		u.Phase = 1
		u.Wind, u.Area = false, nil
		g.act(Act{By: i, To: u.pos(), Kind: ActWave, El: e.Element, Radius: 2})
		g.log(EvPhase, e.ID, e.Phase.Kind)
		if e.Summon != "" && !u.Called {
			g.summon(i, e)
		}
		return true
	}
	u.Phase++
	hero := b.Units[0].pos()
	d := Dist(u.pos(), hero)
	switch e.Phase.Kind {
	case PhaseBlink:
		if d > 1 || u.Phase%4 != 0 {
			return false
		}
		return g.blinkAway(i, e)
	case PhaseFire, PhaseFrost:
		if u.Phase%2 == 0 {
			g.ringOf(i, e.Phase.Kind)
		}
	case PhasePull:
		if u.Phase%3 != 0 || d < 2 || d > pullReach || g.S.Hero.Effect("no_push") > 0 {
			return false
		}
		h := &b.Units[0]
		for range d - 1 {
			next, ok := b.stepToward(*h, u.pos(), false)
			if !ok {
				break
			}
			h.X, h.Y = next.X, next.Y
		}
		g.log(EvPull, e.ID, "")
		return true
	}
	return false
}

// blinkAway: an die am weitesten entfernte Stelle mit Sicht auf den Helden.
func (g *Game) blinkAway(i int, e content.Enemy) bool {
	b := g.S.Battle
	hero, best, far := b.Units[0].pos(), Point{}, 2
	for y := range ArenaH {
		for x := range ArenaW {
			p := Point{X: x, Y: y}
			if d := Dist(p, hero); d > far && d <= 5 && Passable(b.At(x, y)) && b.At(x, y) != TFire && !b.busy(x, y) && b.Sight(p, hero) {
				best, far = p, d
			}
		}
	}
	if far == 2 {
		return false
	}
	b.Units[i].X, b.Units[i].Y = best.X, best.Y
	g.log(EvBlink, e.ID, "")
	return true
}

// ringOf: Feuer oder Eis auf jedem zweiten Feld im Abstand von zwei Feldern.
// Dazwischen kommt man hindurch.
func (g *Game) ringOf(i int, kind string) {
	b := g.S.Battle
	at := b.Units[i].pos()
	t, timer := TFire, uint8(3)
	if kind == PhaseFrost {
		t, timer = TIce, 4
	}
	for y := at.Y - 2; y <= at.Y+2; y++ {
		for x := at.X - 2; x <= at.X+2; x++ {
			if x < 0 || y < 0 || x >= ArenaW || y >= ArenaH || Dist(Point{X: x, Y: y}, at) != 2 || (x+y+b.Round)%2 != 0 {
				continue
			}
			if c := b.At(x, y); Passable(c) && c != TWater && !b.busy(x, y) {
				b.set(x, y, t, timer)
			}
		}
	}
}

// phaseLeech: in der Blutphase heilt jeder Treffer.
func (g *Game) phaseLeech(i, dmg int) {
	b := g.S.Battle
	if b == nil || !b.Units[i].Alive() || PhaseOf(b.Units[i]) != PhaseLeech {
		return
	}
	u := &b.Units[i]
	if n := min(enemyOf(*u).HP/2-u.HP, (dmg+1)/2); n > 0 { // nie über die Schwelle zurück
		u.HP += n
		g.fx(i, n, FxHeal)
		g.log(EvLeech, u.Enemy, strconv.Itoa(n))
	}
}
