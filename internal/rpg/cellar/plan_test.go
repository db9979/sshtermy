package cellar

import (
	"math/rand/v2"
	"testing"
)

// TestRoll: gewürfelte Ebenen sind immer gültig und zu schaffen.
func TestRoll(t *testing.T) {
	for seed := range uint64(400) {
		l := Roll(rand.NewPCG(seed, 7), int(seed%4))
		if !l.Valid() {
			t.Fatalf("%d: ungültig", seed)
		}
		r := l.Reach()
		for _, k := range []Tile{Up, Down} {
			if p, ok := l.Find(k); !ok || r == nil || !r[p.Y*W+p.X] {
				t.Fatalf("%d: Treppe %d fehlt oder ist zu", seed, k)
			}
		}
		for _, f := range l.Foes {
			if x := l.At(f.X, f.Y); x != Floor && x != Bones {
				t.Fatalf("%d: Gegner auf %d", seed, x)
			}
		}
	}
}

// TestLevelSet: der Rand bleibt Wand, Einmaliges zieht um, in der Wand steht
// niemand.
func TestLevelSet(t *testing.T) {
	l := Roll(rand.NewPCG(1, 2), 0)
	l.Set(0, 0, Floor)
	l.Set(W-1, 3, Floor)
	l.Set(5, 5, Chest)
	l.Set(9, 9, Chest)
	if !l.Valid() || l.At(5, 5) != Floor || l.At(9, 9) != Chest {
		t.Fatal("Truhe zieht nicht um")
	}
	c := l.Clone()
	c.Foes = append(c.Foes, Foe{X: 5, Y: 5})
	c.Set(5, 5, Wall)
	if c.FoeAt(5, 5) >= 0 || l.At(5, 5) != Floor {
		t.Error("Kopie nicht unabhängig oder Gegner in der Wand")
	}
	c.Rows[3] = "x" + c.Rows[3][1:]
	if c.Valid() {
		t.Error("unbekanntes Zeichen angenommen")
	}
}
