package game

import (
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/dice"
)

// Umgebung im Kampf: Ölfässer, Öllachen und Giftpilze. Alles wirkt auf Held
// und Gegner gleich; wer das Feld liest, hat den Vorteil.
//
// Fass: geht man dagegen, rollt es. Trifft es jemanden, tut es weh und läuft
// aus. Feuer daneben sprengt es. Öl ist rutschig und brennt auf einen Schlag.
// Pilze vergiften, wer seinen Zug darauf beginnt.

const (
	EvKegRoll  = "keg_roll"
	EvKegHit   = "keg_hit"   // Arg: Gegner, Arg2: Schaden
	EvKegSpill = "keg_spill" // läuft aus
	EvKegBlast = "keg_blast" // Arg: Zahl der Getroffenen
	EvSpore    = "spore"     // Arg: Gegner ("" = Held)

	kegRoll = 5 // so weit rollt ein Fass
)

// furnish: Fässer, Öl und Pilze, passend zum Gelände. Eigener Würfel, damit
// sich sonst nichts verschiebt.
func (g *Game) furnish(b *Battle, bk string) {
	r := g.leadRng(0xfa55)
	free := func(p Point) bool {
		return p.X >= 3 && p.X < ArenaW && p.Y >= 0 && p.Y < ArenaH && Passable(b.At(p.X, p.Y)) && !b.busy(p.X, p.Y)
	}
	spot := func() Point { return Point{X: 3 + pick(r, ArenaW-4), Y: pick(r, ArenaH)} }
	patch := func(t Terrain, n int) {
		p := spot()
		for range n {
			if free(p) {
				b.set(p.X, p.Y, t, 0)
			}
			d := dirs4[pick(r, 4)]
			p = Point{X: p.X + d.X, Y: p.Y + d.Y}
		}
	}
	keg, oil, spore := 0, 0, 0 // Prozent
	switch bk {
	case "gruft":
		keg, oil, spore = 45, 35, 20
	case "huegel", "fels", "heide":
		keg, oil = 25, 10
	case "sand": // Tran von den Kuttern
		keg, oil = 25, 20
	case "wald":
		spore = 25
	case "moor":
		spore = 45
	}
	if pick(r, 100) < oil {
		patch(TOil, 9)
	}
	if pick(r, 100) < spore {
		patch(TSpore, 7)
	}
	if pick(r, 100) < keg {
		for range 1 + pick(r, 2) {
			// nicht in den Mittelgang, damit der Weg frei bleibt
			if p := spot(); p.Y != ArenaH/2 && free(p) {
				b.set(p.X, p.Y, TKeg, 0)
			}
		}
	}
}

// rollKeg: der Held tritt das Fass bei p in Richtung d.
func (g *Game) rollKeg(p, d Point) {
	b := g.S.Battle
	b.set(p.X, p.Y, TFloor, 0)
	g.log(EvKegRoll, "", "")
	for step := range kegRoll {
		n := Point{X: p.X + d.X, Y: p.Y + d.Y}
		if i := b.UnitAt(n.X, n.Y); i > 0 {
			dmg := dice.D(g.rng, 8) + g.S.Hero.Level/2
			u := &b.Units[i]
			dmg = scaled(dmg, "", enemyOf(*u))
			u.HP -= dmg
			g.fx(i, dmg, FxHit)
			g.log(EvKegHit, u.Enemy, strconv.Itoa(dmg))
			g.spill(n)
			if u.HP <= 0 {
				g.kill(i)
			} else {
				g.inflict(i, CondSlow, 2)
			}
			return
		}
		switch t := b.At(n.X, n.Y); {
		case t == TFire:
			g.blast(p)
			return
		case !Passable(t):
			if step == 0 { // es kann nicht weg und bricht
				g.spill(p)
				return
			}
			b.set(p.X, p.Y, TKeg, 0)
			return
		}
		p = n
	}
	b.set(p.X, p.Y, TKeg, 0)
}

// spill: Öl auf dem Feld und ringsum.
func (g *Game) spill(p Point) {
	b := g.S.Battle
	burn := false
	for _, d := range append([]Point{{}}, dirs4...) {
		n := Point{X: p.X + d.X, Y: p.Y + d.Y}
		switch t := b.At(n.X, n.Y); {
		case t == TFire:
			burn = true
		case Passable(t):
			b.set(n.X, n.Y, TOil, 0)
		}
	}
	g.log(EvKegSpill, "", "")
	if burn {
		g.igniteOil(p)
	}
}

// igniteOil: die ganze zusammenhängende Lache brennt auf einmal.
func (g *Game) igniteOil(p Point) {
	b := g.S.Battle
	q := []Point{p}
	any := false
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		if b.At(c.X, c.Y) != TOil {
			continue
		}
		b.set(c.X, c.Y, TFire, 4)
		any = true
		for _, d := range dirs4 {
			q = append(q, Point{X: c.X + d.X, Y: c.Y + d.Y})
		}
	}
	if any {
		g.log(EvIgnite, "", "")
	}
}

// heat: Feuer ist auf p entstanden: Öl daneben fängt an zu brennen, Fässer
// daneben fliegen in die Luft.
func (g *Game) heat(p Point) {
	for _, d := range append([]Point{{}}, dirs8...) {
		b := g.S.Battle
		if b == nil {
			return
		}
		n := Point{X: p.X + d.X, Y: p.Y + d.Y}
		switch b.At(n.X, n.Y) {
		case TOil:
			g.igniteOil(n)
		case TKeg:
			g.blast(n)
		}
	}
}

// blast: Explosion über drei mal drei Felder, 2W6 Feuer für jeden darin. Mit
// der Stufe wächst sie ein wenig, damit sie später noch zählt.
func (g *Game) blast(p Point) {
	b := g.S.Battle
	b.set(p.X, p.Y, TFire, 2)
	var more []Point
	for _, d := range dirs8 {
		n := Point{X: p.X + d.X, Y: p.Y + d.Y}
		switch t := b.At(n.X, n.Y); {
		case t == TKeg:
			more = append(more, n)
		case t == TOil:
			g.igniteOil(n)
		case t == TGrass || t == TTree || t == TSpore:
			b.set(n.X, n.Y, TFire, 3)
		}
	}
	dmg := dice.Roll(g.rng, 2, 6) + g.S.Hero.Level
	var hit []int
	for i, u := range b.Units {
		if u.Alive() && Dist(u.pos(), p) <= 1 {
			hit = append(hit, i)
		}
	}
	g.act(Act{To: p, Kind: ActBlast, El: "fire", Radius: 1})
	g.log(EvKegBlast, strconv.Itoa(len(hit)), "")
	slices.Reverse(hit) // Gegner vor dem Helden
	for _, i := range hit {
		if g.S.Battle != b {
			return
		}
		if i == 0 {
			g.hurtHero(dmg, "", "fire")
			continue
		}
		u := &b.Units[i]
		if !u.Alive() {
			continue
		}
		v := scaled(dmg, "fire", enemyOf(*u))
		u.HP -= v
		g.fx(i, v, FxHit)
		g.log(EvBurn, u.Enemy, strconv.Itoa(v))
		if u.HP <= 0 {
			g.kill(i)
		}
	}
	for _, m := range more {
		if g.S.Battle == b && b.At(m.X, m.Y) == TKeg {
			g.blast(m)
		}
	}
}

// spores: wer seinen Zug auf Pilzen beginnt, atmet ihr Gift.
func (g *Game) spores(i int) {
	b := g.S.Battle
	u := &b.Units[i]
	if b.At(u.X, u.Y) != TSpore {
		return
	}
	b.set(u.X, u.Y, TGrass, 0)
	g.log(EvSpore, u.Enemy, "")
	if i == 0 {
		u.setCond(CondPoison, 3)
		return
	}
	g.inflict(i, CondPoison, 3)
}
