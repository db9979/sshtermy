package game

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// shrineGame: Held vor einem Schrein der Art id.
func shrineGame(t *testing.T, id string) *Game {
	for num := range 8 {
		if g := shrineIn(t, id, num); g != nil {
			return g
		}
	}
	t.Fatalf("kein Schrein %s in acht Welten", id)
	return nil
}

func shrineIn(t *testing.T, id string, num int) *Game {
	s := s1
	s.Number = num
	g := taleGame(t, s, TaleSalt, HardNormal)
	g.S.Hero.Level = 6
	for i := range g.W.Places {
		for f := range g.CryptDepth(i) {
			if g.shrineKind(i, f).ID != id || i == g.FinalTower() {
				continue
			}
			g.S.Crypt = &Crypt{Place: i, Fight: -1}
			g.newFloor(f, false)
			for k, c := range g.cryptCells() {
				if c != CShrine {
					continue
				}
				g.S.Crypt.Mobs = nil
				g.S.Crypt.Pos = Point{X: k % CryptW, Y: k / CryptW}
				g.S.Hero.Restore()
				g.S.Hero.Salt = 500
				return g
			}
		}
	}
	return nil
}

func TestShrines(t *testing.T) {
	c := content.Get()
	for _, s := range c.Marvels.Shrines {
		if s.Hidden {
			continue
		}
		g := shrineGame(t, s.ID)
		h := &g.S.Hero
		if s.Heal {
			h.HP = 1
		}
		hp, salt := h.HP, h.Salt
		if !g.Key("enter") || g.S.UI.Screen != ScrShrine {
			t.Fatalf("%s: kein Fenster", s.ID)
		}
		cost, price := g.ShrineCost(s)
		if !g.Key("enter") || !g.ShrineUsed() {
			t.Fatalf("%s: wirkt nicht", s.ID)
		}
		switch {
		case s.Heal:
			if h.HP != h.MaxHP() || h.Salt != salt-price {
				t.Errorf("%s: %d LP, %d Salz", s.ID, h.HP, h.Salt)
			}
		case s.Foe:
			if b := g.S.Battle; b == nil || len(b.Units[1].Traits) == 0 {
				t.Errorf("%s: kein Anführer", s.ID)
			}
			continue
		case s.Fights > 0:
			if h.Boon == nil || h.Boon.ID != s.ID || h.Boon.Left != s.Fights || h.HP != hp-cost {
				t.Errorf("%s: %+v, %d LP", s.ID, h.Boon, h.HP)
			}
		}
		if g.Key("enter") && g.S.UI.Screen == ScrShrine {
			t.Errorf("%s wirkt zweimal", s.ID)
		}
		g = reload(t, g)
		if s.Fights > 0 && (g.S.Hero.Boon == nil || !g.ShrineUsed()) {
			t.Errorf("%s: nach dem Laden weg", s.ID)
		}
		for range s.Fights {
			g.boonFight()
		}
		if s.Fights > 0 && g.S.Hero.Boon != nil {
			t.Errorf("%s endet nicht", s.ID)
		}
	}
	// zu wenig Leben: nichts passiert
	g := shrineGame(t, "blut")
	g.S.Hero.HP = 2
	g.openShrine()
	if g.Pray(); g.ShrineUsed() || g.S.Hero.HP != 2 {
		t.Error("Blutschrein tötet")
	}
	// Eigenschaften kommen höchstens einmal je Gruppe
	r := rand.NewPCG(1, 2)
	for range 200 {
		seen := map[string]bool{}
		for _, id := range rollTraits(r, 12, 5) {
			x, _ := c.LeadTrait(id)
			if x.Group != "" && seen[x.Group] {
				t.Fatal("zwei Eigenschaften einer Gruppe")
			}
			seen[x.Group] = true
		}
	}
}

// TestShrineOdds: in jeder Welt gibt es Schreine, aber nicht auf jeder Ebene.
func TestShrineOdds(t *testing.T) {
	n, floors := 0, 0
	for num := range 6 {
		s := s1
		s.Number = num
		g := taleGame(t, s, TaleSalt, HardNormal)
		for i := range g.W.Places {
			for f := range g.CryptDepth(i) {
				g.S.Crypt = &Crypt{Place: i, Floor: f, Fight: -1}
				floors++
				for _, c := range g.cryptCells() {
					if c == CShrine {
						n++
					}
				}
			}
		}
	}
	t.Logf("%d Schreine auf %d Ebenen", n, floors)
	if n*100 < floors*25 || n*100 > floors*55 {
		t.Errorf("%d Schreine auf %d Ebenen", n, floors)
	}
}

// TestShrineBalance: der Segen hilft spürbar, macht aber niemanden
// unbesiegbar, und der Preis zählt mit (Blut fehlt im ersten Kampf).
func TestShrineBalance(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	run := func(id string) (won, left int) {
		s, _ := content.Get().Shrine(id)
		n := 0
		for ci, cl := range content.Get().Classes {
			for r := range 8 {
				g := classGame(t, cl.ID, 7)
				gearHero(g, uint64(r))
				g.rng = rand.NewPCG(uint64(r), uint64(ci))
				h := &g.S.Hero
				h.Restore()
				if id != "" {
					h.HP -= h.MaxHP() * s.Blood / 100
					h.Boon = &Boon{ID: id, Left: s.Fights}
				}
				h.Inv = nil
				cs := g.candidates("gruft")
				g.leadNext = []string{"blut", "wucht"}
				slices.SortStableFunc(cs, func(a, b content.Enemy) int { return b.Level - a.Level })
				g.battleWith("gruft", cs[r%min(3, len(cs))], 1)
				for i := 0; g.S.Battle != nil && i < 300; i++ {
					bossBot(g)
				}
				n++
				if g.S.Battle == nil && g.S.Death == nil {
					won++
					left += h.HP * 100 / h.MaxHP()
				}
			}
		}
		return won * 100 / n, left / max(1, won)
	}
	base, bl := run("")
	t.Logf("ohne: %d %% (%d %% Leben übrig)", base, bl)
	for _, id := range []string{"blut", "stein", "schatten", "wissen", "fluch"} {
		p, l := run(id)
		t.Logf("%s: %d %% (%d %% Leben übrig)", id, p, l)
		if id != "fluch" && p < base-8 || p > base+25 || id == "fluch" && p > base+3 {
			t.Errorf("%s fällt aus dem Rahmen: %d statt %d %%", id, p, base)
		}
	}
}
