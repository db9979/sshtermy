package game

import (
	"math/rand/v2"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// leadFights: Siegquote aller Klassen gegen einen Anführer auf ihrer Stufe.
func leadFights(t *testing.T, lvl int, traits func(r *rand.PCG) []string, prep ...func(g *Game)) int {
	won, n := 0, 0
	for ci, cl := range content.Get().Classes {
		for r := range 5 {
			g := classGame(t, cl.ID, lvl)
			gearHero(g, uint64(r))
			for _, f := range prep {
				f(g)
			}
			g.rng = rand.NewPCG(uint64(r), uint64(lvl*100+ci))
			g.S.Hero.Restore()
			pot := newItem("heiltrank", 0, 3)
			pot.N = 2
			g.S.Hero.Inv = []Item{pot}
			cs := g.candidates("gruft")
			var pool []content.Enemy
			for _, e := range cs {
				if e.Level >= lvl-2 && e.Level <= lvl {
					pool = append(pool, e)
				}
			}
			if len(pool) == 0 {
				pool = cs
			}
			g.leadNext = traits(g.rng)
			g.battleWith("gruft", pool[r%len(pool)], 1)
			for i := 0; g.S.Battle != nil && i < 300; i++ {
				bossBot(g)
			}
			n++
			if g.S.Battle == nil && g.S.Death == nil {
				won++
			}
		}
	}
	return won * 100 / n
}

// TestLeaderBalance: Anführer sind gefährlicher als ihresgleichen, aber zu
// schlagen, und keine Eigenschaft fällt aus dem Rahmen.
func TestLeaderBalance(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	for _, l := range []int{3, 5, 7, 9, 12} {
		plain := leadFights(t, l, func(*rand.PCG) []string { return nil })
		p := leadFights(t, l, func(r *rand.PCG) []string { return rollTraits(r, l, l-1) })
		t.Logf("Stufe %d: gewöhnlich %d %%, Anführer %d %%", l, plain, p)
		if p < 60 || p > 98 && l > 3 {
			t.Errorf("Anführer auf Stufe %d unausgewogen: %d %%", l, p)
		}
	}
	for _, x := range content.Get().Marvels.Traits {
		p := leadFights(t, 5, func(*rand.PCG) []string { return []string{x.ID} })
		t.Logf("%s: %d %%", x.ID, p)
		if p < 60 {
			t.Errorf("%s ist zu stark: %d %%", x.ID, p)
		}
	}
}
