package game

import (
	"slices"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// TestVaults: jede Welt hat verschiedene Grüfte, die Art bleibt fest, und
// alles auf der Ebene steht auf freiem Boden.
func TestVaults(t *testing.T) {
	seen := map[string]bool{}
	for n := range 12 {
		g := newGame(t, seed.Seed{Nature: 3 + n, Figure: 7, Number: 137, Sky: 11}, world.Medium)
		kinds := map[string]bool{}
		count := 0
		for i, p := range g.W.Places {
			if p.Kind != world.Ruin && p.Kind != world.Tower {
				continue
			}
			k := g.VaultAt(i, 0)
			if !slices.Contains(VaultKinds, k) || k != g.VaultAt(i, 1) {
				t.Fatalf("Ort %d: Art %q", i, k)
			}
			kinds[k], seen[k] = true, true
			count++
			g.S.Crypt = &Crypt{Place: i, Fight: -1}
			for f := range g.CryptDepth(i) {
				g.newFloor(f, false)
				c := g.S.Crypt
				if g.CryptAt(c.Pos.X, c.Pos.Y) != CUp {
					t.Fatalf("%s: Held steht nicht auf der Treppe", k)
				}
				for _, m := range c.Mobs {
					if g.CryptAt(m.X, m.Y) == CWall {
						t.Fatalf("%s: %s steht in der Wand", k, m.Enemy)
					}
				}
			}
			g.S.Crypt = nil
		}
		if len(kinds) < min(4, count) {
			t.Errorf("Welt %d: nur %d Arten bei %d Grüften", n, len(kinds), count)
		}
	}
	for _, k := range VaultKinds {
		if !seen[k] {
			t.Errorf("%s kommt nie vor", k)
		}
	}
}

// TestVaultBands: in Schacht und Abgrund wechselt die Art mit der Tiefe.
func TestVaultBands(t *testing.T) {
	g := newGame(t, seed.Seed{Nature: 3, Figure: 7, Number: 137, Sky: 11}, world.Small)
	if a, b := g.VaultAt(0, AbyssBase), g.VaultAt(0, AbyssBase+abyssBand); a == b {
		t.Errorf("Abgrund bleibt %s", a)
	}
}

// TestMiniToggle: o klappt die Minikarte zu und wieder auf, ohne Zeit.
func TestMiniToggle(t *testing.T) {
	g := newGame(t, seed.Seed{Nature: 3, Figure: 7, Number: 137, Sky: 11}, world.Small)
	for i := range g.W.Places {
		if g.CryptDepth(i) > 0 {
			g.S.Crypt = &Crypt{Place: i, Fight: -1}
			g.newFloor(0, false)
			break
		}
	}
	turn := g.S.Turn
	g.Key("o")
	if !g.S.UI.NoMini || g.S.Turn != turn {
		t.Fatalf("zu: %v, Zug %d statt %d", g.S.UI.NoMini, g.S.Turn, turn)
	}
	if g.Key("o"); g.S.UI.NoMini {
		t.Error("bleibt zu")
	}
}
