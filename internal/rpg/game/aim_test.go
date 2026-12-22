package game

import (
	"math"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// mended: Ausrüstung heil, damit Abnutzung die Messung nicht verschiebt.
func mended(g *Game) {
	for _, it := range g.S.Hero.Equip {
		if it != nil {
			it.Dur = it.MaxDur
		}
	}
}

// TestAimTrue: die Trefferschau sagt genau das voraus, was der Kampf würfelt:
// Treffer, Schaden und Todesstoß, für alle Klassen im Nah- und Fernkampf.
func TestAimTrue(t *testing.T) {
	const rounds = 1500
	g := newGame(t, s1, world.Small)
	for _, c := range content.Get().Classes {
		classHero(t, g, c.ID)
		for _, dist := range []int{2, 3} { // daneben bzw. zwei Felder weg
			var hits, kills, n int
			var want Aim
			lo, hi := math.MaxInt, 0
			for range rounds {
				g.S.Hero.Restore()
				mended(g)
				g.S.Hero.Level, g.S.Hero.XP = 1, 0
				b := arenaWith(t, g, "wolf", dist, 4)
				b.Units[0].X, b.Units[0].Y = 1, 4
				b.Units[1].X, b.Units[1].Y = dist, 4
				b.Units[1].HP = 6
				b.Target, b.Struck = 1, true
				a, ok := g.AimNow(1)
				if !ok {
					break // Zauber ohne Schaden
				}
				want = a

				n0 := len(g.S.Log)
				if dist == 2 {
					g.heroMelee(1)
				} else {
					g.Key("f")
				}
				n++
				for _, e := range g.S.Log[min(n0, len(g.S.Log)):] {
					if e.Kind == EvKill {
						kills++
					}
				}
				if f := b.Fx; len(f) > 0 && f[0].Unit == 1 && f[0].Kind == FxHit {
					hits++
					lo, hi = min(lo, f[0].Dmg), max(hi, f[0].Dmg)
				}
				g.S.Battle, g.S.After, g.S.UI.Screen, g.S.Death = nil, nil, "", nil
				g.S.Log = g.S.Log[:0]
			}
			if n == 0 {
				continue
			}
			p, q := float64(hits)*100/float64(n), float64(kills)*100/float64(n)
			if math.Abs(p-float64(want.Hit)) > 5 || math.Abs(q-float64(want.Kill)) > 5 || lo < want.Min {
				t.Errorf("%s Abstand %d: %.0f %% Treffer (%d), %.0f %% tödlich (%d), Schaden %d–%d (%d–%d)", c.ID, dist, p, want.Hit, q, want.Kill, lo, hi, want.Min, want.Max)
			}
		}
	}
}

// TestAimFoe: der Gegenschlag stimmt ebenso, und aus mehr als halbem Leben
// droht nie der Tod.
func TestAimFoe(t *testing.T) {
	g := newGame(t, s1, world.Small)
	h := &g.S.Hero
	b := arenaWith(t, g, "wolf", 2, 4)
	b.Units[0].X, b.Units[0].Y, b.Units[1].X, b.Units[1].Y = 1, 4, 2, 4
	if a, _ := g.AimFoe(1); a.Kill != 0 || a.Hit <= 0 || a.Min < 1 || a.Max < a.Min {
		t.Fatalf("volles Leben: %+v", a)
	}
	h.HP = 1
	a, _ := g.AimFoe(1)
	if a.Kill != a.Hit {
		t.Fatalf("ein Lebenspunkt: %+v", a)
	}
	hits := 0
	for range 2000 {
		h.HP = h.MaxHP()
		mended(g)

		b.Fx = nil
		g.enemyAttack(1)
		if len(b.Fx) > 0 && b.Fx[0].Kind == FxHurt {
			hits++
		}
	}
	if p := float64(hits) / 20; math.Abs(p-float64(a.Hit)) > 4 {
		t.Errorf("Gegner trifft zu %.0f %%, angesagt %d %%", p, a.Hit)
	}
}
