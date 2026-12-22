package game

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// Rätselpforten: auf manchen Ebenen ist eine Kammer versiegelt. Wer das
// Rätsel löst, bekommt, was dahinter liegt; wer zu lange probiert, den trifft
// die Falle, und die Pforte bleibt zu. Vier Arten, jede mit Nachdenken lösbar:
//
// Runen: die Folge dreier Runen finden. Volle Marke = richtig, leere Marke =
// richtige Rune an falscher Stelle.
// Lichter: neun Platten, jeder Tritt schaltet auch die Nachbarn um.
// Statuen: vier Hebel, jeder dreht zwei Statuen; alle müssen nach Norden sehen.
// Waage: einer von sechs Salzsteinen ist schwerer, zweimal darf man wiegen.

const (
	ScrRiddle = "riddle"

	RiddleRunes   = "runen"
	RiddleLights  = "lichter"
	RiddleStatues = "statuen"
	RiddleScale   = "waage"

	EvRiddleSee  = "riddle_see"  // Arg: Art
	EvRiddleOpen = "riddle_open" // Arg: Salz
	EvRiddleTrap = "riddle_trap" // Arg: Schaden
	EvRiddleHint = "riddle_hint" // Arg: Salz

	riddleOdds = 40 // Prozent der Ebenen mit einer Pforte
	riddleTrap = 25 // Prozent der Lebenspunkte
	RuneKinds  = 5
	RuneLen    = 3
	Stones     = 6
)

// Riddles: alle Arten in fester Reihenfolge.
var Riddles = []string{RiddleRunes, RiddleLights, RiddleStatues, RiddleScale}

// RuneGuess: ein Versuch mit seinen Marken.
type RuneGuess struct {
	Runes []int `json:"runes"`
	Full  int   `json:"full,omitempty"`
	Half  int   `json:"half,omitempty"`
}

// Weighing: eine Wägung. Tip: −1 links schwerer, 0 gleich, 1 rechts schwerer.
type Weighing struct {
	Left  []int `json:"left"`
	Right []int `json:"right"`
	Tip   int   `json:"tip,omitempty"`
}

// Riddle: Stand eines Rätsels bei diesem Besuch.
type Riddle struct {
	Floor  int         `json:"floor"`
	Kind   string      `json:"kind"`
	Goal   []int       `json:"goal,omitempty"`   // Runen: Folge; Waage: der schwere Stein
	Now    []int       `json:"now,omitempty"`    // Runen: Eingabe; sonst Platten, Blickrichtungen, Schalen
	Left   int         `json:"left"`             // Versuche, Tritte, Züge oder Wägungen
	Tried  []RuneGuess `json:"tried,omitempty"`  // bisherige Versuche
	Weighs []Weighing  `json:"weighs,omitempty"` // bisherige Wägungen
	Hints  []int       `json:"hints,omitempty"`  // Runen: aufgedeckte Stellen; sonst die Taste für den nächsten Zug
}

// riddleKind: Art der Pforte auf dieser Ebene (fest je Welt).
func (g *Game) riddleKind(place, floor int) string {
	return Riddles[(int(g.S.Seed.Value()%4)+place+3*floor)%len(Riddles)]
}

// putRiddle: Pforte oben rechts in einen mittleren Raum.
func (g *Game) putRiddle(cells []CTile, rooms []room) {
	c := g.S.Crypt
	r := g.cryptRand(c.Place, c.Floor+300)
	if len(rooms) < 4 || g.InAbyss() || pick(r, 100) >= riddleOdds {
		return
	}
	rm := rooms[1+pick(r, len(rooms)-2)]
	if k := rm.Y*CryptW + rm.X + rm.W - 1; cells[k] == CFloor || cells[k] == CBones {
		cells[k] = CRiddle
	}
}

// RiddleDone: die Pforte dieser Ebene ist offen oder für immer zu.
func (g *Game) RiddleDone() bool {
	c := g.S.Crypt
	return c != nil && slices.Contains(g.S.World.Riddles, chestKey(c.Place, c.Floor))
}

// Riddle: das Rätsel unter den Füßen des Helden (nil: keines oder erledigt).
func (g *Game) Riddle() *Riddle {
	c := g.S.Crypt
	if c == nil || g.CryptAt(c.Pos.X, c.Pos.Y) != CRiddle || g.RiddleDone() {
		return nil
	}
	for i := range c.Riddles {
		if c.Riddles[i].Floor == c.Floor {
			return &c.Riddles[i]
		}
	}
	c.Riddles = append(c.Riddles, newRiddle(g.riddleKind(c.Place, c.Floor), c.Floor, g.leadRng(0x71d), g.S.Hero.mod("int")))
	return &c.Riddles[len(c.Riddles)-1]
}

// newRiddle: würfelt ein Rätsel; wer klug ist, darf einmal mehr probieren.
func newRiddle(kind string, floor int, r *rand.PCG, wit int) Riddle {
	extra := 0
	if wit >= 2 {
		extra = 1
	}
	p := Riddle{Floor: floor, Kind: kind}
	switch kind {
	case RiddleRunes:
		pool := []int{0, 1, 2, 3, 4}
		for range RuneLen {
			i := pick(r, len(pool))
			p.Goal = append(p.Goal, pool[i])
			pool = slices.Delete(pool, i, i+1)
		}
		p.Left = 5 + extra
	case RiddleLights:
		p.Now = []int{1, 1, 1, 1, 1, 1, 1, 1, 1}
		n := 3 + pick(r, 2)
		pool := []int{0, 1, 2, 3, 4, 5, 6, 7, 8}
		for range n {
			i := pick(r, len(pool))
			p.tread(pool[i])
			pool = slices.Delete(pool, i, i+1)
		}
		p.Left = n + 6 + 2*extra
	case RiddleStatues:
		p.Now = []int{0, 0, 0, 0}
		for p.solved() {
			for range 4 {
				p.pull(pick(r, 4))
			}
		}
		p.Left = len(p.path()) + 4 + 2*extra
	case RiddleScale:
		p.Goal = []int{pick(r, Stones)}
		p.Now = make([]int, Stones)
		p.Left = 2 + extra
	}
	return p
}

// tread: Platte i schaltet sich und ihre Nachbarn um.
func (p *Riddle) tread(i int) {
	x, y := i%3, i/3
	for _, d := range append([]Point{{}}, dirs4[:]...) {
		if a, b := x+d.X, y+d.Y; a >= 0 && b >= 0 && a < 3 && b < 3 {
			p.Now[b*3+a] ^= 1
		}
	}
}

// pull: Hebel i dreht Statue i und die nächste um ein Viertel.
func (p *Riddle) pull(i int) {
	p.Now[i] = (p.Now[i] + 1) % 4
	p.Now[(i+1)%4] = (p.Now[(i+1)%4] + 1) % 4
}

// solved: Lichter und Statuen am Ziel?
func (p *Riddle) solved() bool {
	switch p.Kind {
	case RiddleLights:
		return !slices.Contains(p.Now, 0)
	case RiddleStatues:
		return !slices.ContainsFunc(p.Now, func(v int) bool { return v != 0 })
	}
	return false
}

// path: kürzester Weg zum Ziel (Platten bzw. Hebel).
func (p *Riddle) path() []int {
	var best []int
	try := func(q Riddle, moves []int) {
		if q.solved() && (best == nil || len(moves) < len(best)) {
			best = moves
		}
	}
	switch p.Kind {
	case RiddleLights:
		for set := range 512 {
			q := Riddle{Kind: p.Kind, Now: slices.Clone(p.Now)}
			var moves []int
			for i := range 9 {
				if set>>i&1 == 1 {
					q.tread(i)
					moves = append(moves, i)
				}
			}
			try(q, moves)
		}
	case RiddleStatues:
		for n := range 256 {
			q := Riddle{Kind: p.Kind, Now: slices.Clone(p.Now)}
			var moves []int
			for i := range 4 {
				for range n >> (2 * i) & 3 {
					q.pull(i)
					moves = append(moves, i)
				}
			}
			try(q, moves)
		}
	}
	return best
}

// OneStone: genau ein Stein liegt links, rechts keiner: das ist die Wahl.
func (p *Riddle) OneStone() int {
	at := -1
	for i, v := range p.Now {
		switch {
		case v == 2, v == 1 && at >= 0:
			return -1
		case v == 1:
			at = i
		}
	}
	return at
}

// HintCost: Salz für einen Hinweis.
func (g *Game) HintCost() int { return 8 + 4*g.S.Hero.Level }

// CanHint: gibt es noch einen Hinweis?
func (p *Riddle) CanHint() bool {
	switch p.Kind {
	case RiddleRunes:
		return len(p.Hints) < RuneLen-1
	case RiddleScale:
		return len(p.Hints) == 0
	}
	return len(p.Hints) == 0
}

// openRiddle: vor die Pforte treten.
func (g *Game) openRiddle() bool {
	p := g.Riddle()
	if p == nil {
		return false
	}
	g.log(EvRiddleSee, p.Kind, "")
	g.S.UI.Screen, g.S.UI.Sel = ScrRiddle, 0
	return true
}

// riddleKey: Tasten vor der Pforte.
func (g *Game) riddleKey(k string) bool {
	p := g.Riddle()
	if p == nil || k == "esc" || k == "q" {
		g.S.UI.Screen = ""
		return true
	}
	if k == "h" {
		return g.riddleHint(p)
	}
	n := -1
	if len(k) == 1 && k[0] >= '1' && k[0] <= '9' {
		n = int(k[0] - '1')
	}
	switch p.Kind {
	case RiddleRunes:
		switch {
		case n >= 0 && n < RuneKinds && len(p.Now) < RuneLen && !slices.Contains(p.Now, n):
			p.Now = append(p.Now, n)
		case (k == "backspace" || k == "x") && len(p.Now) > 0:
			p.Now = p.Now[:len(p.Now)-1]
		case k == "enter" && len(p.Now) == RuneLen:
			t := RuneGuess{Runes: p.Now}
			for i, v := range p.Now {
				if p.Goal[i] == v {
					t.Full++
				} else if slices.Contains(p.Goal, v) {
					t.Half++
				}
			}
			p.Tried, p.Now = append(p.Tried, t), nil
			p.Left--
			g.riddleEnd(p, t.Full == RuneLen, p.Left == 0)
		default:
			return false
		}
	case RiddleLights, RiddleStatues:
		if n < 0 || n >= len(p.Now) {
			return false
		}
		if p.Kind == RiddleLights {
			p.tread(n)
		} else {
			p.pull(n)
		}
		p.Left--
		p.Hints = nil
		g.riddleEnd(p, p.solved(), p.Left == 0)
	case RiddleScale:
		switch {
		case n >= 0 && n < Stones:
			p.Now[n] = (p.Now[n] + 1) % 3
		case k == "enter" && p.OneStone() >= 0:
			g.riddleEnd(p, p.OneStone() == p.Goal[0], true)
		case k == "w" && p.Left > 0:
			w := Weighing{}
			for i, v := range p.Now {
				switch v {
				case 1:
					w.Left = append(w.Left, i)
				case 2:
					w.Right = append(w.Right, i)
				}
			}
			if len(w.Left) != len(w.Right) || len(w.Left) == 0 {
				return false // ungleich viele Steine verraten nichts
			}
			if slices.Contains(w.Left, p.Goal[0]) {
				w.Tip = -1
			} else if slices.Contains(w.Right, p.Goal[0]) {
				w.Tip = 1
			}
			p.Weighs, p.Now = append(p.Weighs, w), make([]int, Stones)
			p.Left--
		default:
			return false
		}
	}
	return true
}

// riddleHint: gegen Salz hilft eine Inschrift weiter.
func (g *Game) riddleHint(p *Riddle) bool {
	cost := g.HintCost()
	if !p.CanHint() || g.S.Hero.Salt < cost {
		return false
	}
	switch p.Kind {
	case RiddleRunes:
		p.Hints = append(p.Hints, len(p.Hints))
	case RiddleScale: // eine Wägung mehr
		p.Hints = []int{1}
		p.Left++
	default:
		way := p.path()
		if len(way) == 0 {
			return false
		}
		p.Hints = way[:1]
	}
	g.S.Hero.Salt -= cost
	g.log(EvRiddleHint, strconv.Itoa(cost), "")
	return true
}

// riddleEnd: gelöst oder verloren? (Beides nur einmal je Welt.)
func (g *Game) riddleEnd(p *Riddle, won, over bool) {
	if !won && !over {
		return
	}
	c, h := g.S.Crypt, &g.S.Hero
	g.S.World.Riddles = append(g.S.World.Riddles, chestKey(c.Place, c.Floor))
	g.S.UI.Screen = ""
	g.S.Turn++
	c.Riddles = slices.DeleteFunc(c.Riddles, func(r Riddle) bool { return r.Floor == c.Floor })
	if !won {
		dmg := min(max(1, h.MaxHP()*riddleTrap/100), h.HP-1) // die Falle tötet nicht
		h.HP -= dmg
		g.log(EvRiddleTrap, strconv.Itoa(dmg), "")
		return
	}
	r := g.leadRng(0x71e)
	salt := 15 + 8*h.Level
	h.Salt += salt
	h.Stats.Riddles++
	g.log(EvRiddleOpen, strconv.Itoa(salt), "")
	g.gain(rollItem(r, h.Level+1, content.RarRare, content.RarEpic))
	if pick(r, 2) == 0 {
		g.gain(scrollItem(r, h.Level+1, false, h.Class))
	}
	g.xp(int64(20+10*h.Level), "riddle")
}

// sanitizeRiddles: nach dem Laden.
func (g *Game) sanitizeRiddles() {
	c := g.S.Crypt
	if c != nil {
		c.Riddles = slices.DeleteFunc(c.Riddles, func(p Riddle) bool { return !p.valid() })
	}
	if g.S.UI.Screen == ScrRiddle && g.Riddle() == nil {
		g.S.UI.Screen = ""
	}
}

func (p *Riddle) valid() bool {
	in := func(xs []int, top int) bool {
		return !slices.ContainsFunc(xs, func(v int) bool { return v < 0 || v >= top })
	}
	if p.Left < 0 || p.Left > 40 {
		return false
	}
	switch p.Kind {
	case RiddleRunes:
		ok := len(p.Goal) == RuneLen && len(p.Now) <= RuneLen && in(p.Goal, RuneKinds) && in(p.Now, RuneKinds) && len(p.Hints) < RuneLen
		for _, t := range p.Tried {
			ok = ok && len(t.Runes) == RuneLen && in(t.Runes, RuneKinds)
		}
		return ok && p.Left > 0
	case RiddleLights:
		return len(p.Now) == 9 && in(p.Now, 2) && in(p.Hints, 9) && p.Left > 0
	case RiddleStatues:
		return len(p.Now) == 4 && in(p.Now, 4) && in(p.Hints, 4) && p.Left > 0
	case RiddleScale:
		ok := len(p.Goal) == 1 && in(p.Goal, Stones) && len(p.Now) == Stones && in(p.Now, 3)
		for _, w := range p.Weighs {
			ok = ok && in(w.Left, Stones) && in(w.Right, Stones)
		}
		return ok
	}
	return false
}
