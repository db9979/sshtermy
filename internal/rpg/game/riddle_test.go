package game

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/world"
)

// runeSolver: ein Spieler, der nur Folgen probiert, die zu allen Marken passen.
func runeSolver(p *Riddle) []int {
	for a := range RuneKinds {
		for b := range RuneKinds {
			for c := range RuneKinds {
				if a == b || b == c || a == c {
					continue
				}
				try, ok := []int{a, b, c}, true
				for _, t := range p.Tried {
					full, half := 0, 0
					for i, v := range t.Runes {
						if try[i] == v {
							full++
						} else if slices.Contains(try, v) {
							half++
						}
					}
					ok = ok && full == t.Full && half == t.Half
				}
				if ok {
					return try
				}
			}
		}
	}
	return nil
}

// TestRiddlesSolvable: jede Art ist mit Nachdenken fast immer zu lösen, mit
// blindem Drücken fast nie.
func TestRiddlesSolvable(t *testing.T) {
	const n = 300
	for _, kind := range Riddles {
		smart, blind := 0, 0
		for i := range uint64(n) {
			p := newRiddle(kind, 0, rand.NewPCG(i, 1), 0)
			if !p.valid() || p.solved() {
				t.Fatalf("%s: ungültig %+v", kind, p)
			}
			r := rand.NewPCG(i, 2)
			switch kind {
			case RiddleRunes:
				for p.Left > 0 {
					try := runeSolver(&p)
					g := RuneGuess{Runes: try}
					for k, v := range try {
						if p.Goal[k] == v {
							g.Full++
						} else if slices.Contains(p.Goal, v) {
							g.Half++
						}
					}
					p.Tried = append(p.Tried, g)
					p.Left--
					if g.Full == RuneLen {
						smart++
						break
					}
				}
				if pick(r, 60) < 5 {
					blind++
				}
			case RiddleLights, RiddleStatues:
				if way := p.path(); len(way) > 0 && len(way) <= p.Left {
					smart++
				}
				for p.Left > 0 && !p.solved() {
					p.Left--
					if kind == RiddleLights {
						p.tread(pick(r, 9))
					} else {
						p.pull(pick(r, 4))
					}
				}
				if p.solved() {
					blind++
				}
			case RiddleScale: // 3 gegen 3, dann 1 gegen 1
				smart++
				if pick(r, Stones) == 0 {
					blind++
				}
			}
		}
		t.Logf("%s: mit Nachdenken %d %%, blind %d %%", kind, smart*100/n, blind*100/n)
		if smart*100 < 95*n || blind*100 > 30*n {
			t.Errorf("%s: aus dem Rahmen", kind)
		}
	}
}

// riddleGame: Held vor einer Pforte der Art kind.
func riddleGame(t *testing.T, kind string) *Game {
	t.Helper()
	g := newGame(t, s1, world.Medium)
	g.S.Calm = 1 << 30
	for i, pl := range g.W.Places {
		for f := range g.CryptDepth(i) {
			if g.riddleKind(i, f) != kind {
				continue
			}
			g.S.Pos = Point{X: pl.X, Y: pl.Y}
			g.S.Crypt = &Crypt{Place: i, Fight: -1}
			g.newFloor(f, false)
			for k, c := range g.cryptCells() {
				if c == CRiddle {
					g.S.Crypt.Mobs = nil
					g.S.Crypt.Pos = Point{X: k % CryptW, Y: k / CryptW}
					if !g.openRiddle() {
						t.Fatal("Pforte öffnet sich nicht")
					}
					return g
				}
			}
		}
	}
	t.Fatal("keine Pforte: ", kind)
	return nil
}

// TestRiddleKeys: lösen bringt Lohn, scheitern kostet, beides nur einmal;
// Hinweise kosten Salz; der Stand übersteht das Speichern.
func TestRiddleKeys(t *testing.T) {
	key := func(n int) string { return string(rune('1' + n)) }
	for _, kind := range Riddles {
		g := riddleGame(t, kind)
		g.S.Hero.Salt = 500
		if !g.Key("h") || g.S.Hero.Salt != 500-g.HintCost() {
			t.Errorf("%s: Hinweis", kind)
		}
		data, _ := g.Marshal()
		if h, err := Load(data, false); err != nil || h.S.UI.Screen != ScrRiddle || h.Riddle().Kind != kind {
			t.Fatalf("%s: nach dem Laden weg", kind)
		}
		salt, inv := g.S.Hero.Salt, len(g.S.Hero.Inv)
		p := g.Riddle()
		switch kind {
		case RiddleRunes:
			for _, v := range slices.Clone(p.Goal) {
				g.Key(key(v))
			}
			g.Key("enter")
		case RiddleScale:
			g.Key(key(p.Goal[0]))
			g.Key("enter")
		default:
			for _, m := range p.path() {
				g.Key(key(m))
			}
		}
		if !g.RiddleDone() || g.S.UI.Screen != "" || g.S.Hero.Salt <= salt || len(g.S.Hero.Inv) <= inv || g.S.Hero.Stats.Riddles != 1 {
			t.Errorf("%s: kein Lohn", kind)
		}
		if g.openRiddle() {
			t.Errorf("%s: zweimal", kind)
		}

		g = riddleGame(t, kind)
		g.S.Hero.HP = 2
		for k := 0; g.S.UI.Screen == ScrRiddle && k < 60; k++ {
			p := g.Riddle()
			switch kind {
			case RiddleRunes:
				for n := range 4 { // sicher falsch: erste Stelle nie richtig
					if v := (p.Goal[0] + 1 + n) % RuneKinds; len(p.Now) < RuneLen && v != p.Goal[0] {
						g.Key(key(v))
					}
				}
				g.Key("enter")
			case RiddleScale:
				g.Key(key((p.Goal[0] + 1) % Stones))
				g.Key("enter")
			default:
				g.Key(key(0))
			}
		}
		if !g.RiddleDone() || g.S.Hero.HP != 1 || g.S.Hero.Stats.Riddles != 0 {
			t.Errorf("%s: Falle: HP %d", kind, g.S.Hero.HP)
		}
	}
}
