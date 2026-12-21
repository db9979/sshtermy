package dice

import (
	"math/rand/v2"
	"testing"
)

func TestMod(t *testing.T) {
	for a, want := range map[int]int{1: -5, 3: -4, 7: -2, 8: -1, 9: -1, 10: 0, 11: 0, 14: 2, 15: 2, 20: 5} {
		if got := Mod(a); got != want {
			t.Errorf("Mod(%d) = %d, will %d", a, got, want)
		}
	}
}

// TestChanceMatchesDice: Die angezeigte Chance stimmt mit dem Würfeln überein.
func TestChanceMatchesDice(t *testing.T) {
	r := rand.NewPCG(1, 2)
	for _, c := range []struct{ bonus, dc int }{{0, 10}, {3, 15}, {-2, 5}, {5, 30}, {10, 2}} {
		for _, adv := range []Adv{Disadvantage, Plain, Advantage} {
			want := Chance(c.bonus, c.dc, adv)
			ok := 0
			const n = 40000
			for range n {
				if Check(r, c.bonus, c.dc, adv).OK {
					ok++
				}
			}
			got := ok * 100 / n
			if got < want-2 || got > want+2 {
				t.Errorf("bonus %d dc %d adv %d: Chance %d %%, gewürfelt %d %%", c.bonus, c.dc, adv, want, got)
			}
		}
	}
}

func TestNaturalLimits(t *testing.T) {
	if Chance(100, 5, Plain) != 95 || Chance(-100, 25, Plain) != 5 {
		t.Fatalf("natürliche 1/20: %d %d", Chance(100, 5, Plain), Chance(-100, 25, Plain))
	}
	if Chance(0, 11, Advantage) != 75 || Chance(0, 11, Disadvantage) != 25 {
		t.Fatalf("Vor-/Nachteil: %d %d", Chance(0, 11, Advantage), Chance(0, 11, Disadvantage))
	}
}
