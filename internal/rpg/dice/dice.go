// Package dice: W20-Proben von Deimelis. Jede Probe kennt vorher ihre
// Chance in Prozent, damit das Spiel sie anzeigen kann, bevor gewürfelt
// wird. Eine natürliche 20 gelingt immer, eine natürliche 1 misslingt immer.
package dice

import "math/rand/v2"

// Adv: Vorteil (+1), nichts (0) oder Nachteil (−1).
type Adv int

const (
	Disadvantage Adv = -1
	Plain        Adv = 0
	Advantage    Adv = 1
)

// Mod: Modifikator eines Attributwerts (10 → 0, 14 → +2, 7 → −2).
func Mod(attr int) int {
	if attr >= 10 {
		return (attr - 10) / 2
	}
	return -((11 - attr) / 2)
}

// single: Chance eines Wurfs in 1/20.
func single(bonus, dc int) int {
	need := dc - bonus // Augenzahl, die mindestens fallen muss
	need = min(max(need, 2), 20)
	return 21 - need // 2 … 20 gelingt → 19 … 1 Treffer
}

// Chance: Wahrscheinlichkeit in Prozent (ganzzahlig gerundet), dass
// W20 + bonus mindestens dc erreicht.
func Chance(bonus, dc int, adv Adv) int {
	p := single(bonus, dc) // von 20
	var num, den int
	switch adv {
	case Advantage:
		num, den = 400-(20-p)*(20-p), 400
	case Disadvantage:
		num, den = p*p, 400
	default:
		num, den = p, 20
	}
	return (num*100 + den/2) / den
}

// Result: ein gewürfelter Wurf.
type Result struct {
	Die   int // gewerteter Würfel
	Other int // zweiter Würfel bei Vor-/Nachteil (sonst 0)
	Bonus int
	DC    int
	OK    bool
}

// Total: Würfel plus Bonus.
func (r Result) Total() int { return r.Die + r.Bonus }

// D: Würfel mit n Seiten (1 … n). Nur PCG.Uint64: festgelegt über
// Go-Versionen hinweg.
func D(r *rand.PCG, n int) int { return int(r.Uint64()%uint64(n)) + 1 }

// Check: W20-Probe.
func Check(r *rand.PCG, bonus, dc int, adv Adv) Result {
	a := D(r, 20)
	res := Result{Die: a, Bonus: bonus, DC: dc}
	if adv != Plain {
		b := D(r, 20)
		res.Other = b
		if adv == Advantage && b > a || adv == Disadvantage && b < a {
			res.Die, res.Other = b, a
		}
	}
	switch res.Die {
	case 20:
		res.OK = true
	case 1:
		res.OK = false
	default:
		res.OK = res.Die+bonus >= dc
	}
	return res
}

// Roll: n Würfel mit s Seiten.
func Roll(r *rand.PCG, n, s int) int {
	t := 0
	for range n {
		t += D(r, s)
	}
	return t
}
