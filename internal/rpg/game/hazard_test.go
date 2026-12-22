package game

import (
	"math/rand/v2"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
)

// flat: Kampf gegen einen Wolf auf leerem Boden, Held bei (3,3).
func flat(t *testing.T) (*Game, *Battle) {
	g := classGame(t, "krieger", 6)
	g.S.Hero.Restore()
	e, _ := content.Get().Enemy("steinoger")
	g.battleWith("heide", e, 1)
	b := g.S.Battle
	for i := range b.Cells {
		b.Cells[i], b.Timer[i] = TFloor, 0
	}
	b.Units[0].X, b.Units[0].Y = 3, 3
	b.Units[1].X, b.Units[1].Y = 8, 3
	return g, b
}

func TestKeg(t *testing.T) {
	// rollt in den Gegner, tut weh und läuft aus
	g, b := flat(t)
	b.set(4, 3, TKeg, 0)
	hp := b.Units[1].HP
	g.rollKeg(Point{X: 4, Y: 3}, Point{X: 1})
	if b.Units[1].HP >= hp || b.At(8, 3) != TOil || b.At(4, 3) == TKeg {
		t.Fatalf("Fass wirkungslos: %d → %d, %v", hp, b.Units[1].HP, b.At(8, 3))
	}
	// Feuer in die Lache: alles brennt auf einmal
	g.element("fire", Point{X: 8, Y: 3}, true)
	if b.At(8, 3) != TFire || b.At(9, 3) != TFire || b.At(8, 4) != TFire {
		t.Error("Öl brennt nicht auf einen Schlag")
	}
	// Feuer neben einem Fass sprengt es, und das nächste gleich mit
	g, b = flat(t)
	b.set(9, 3, TKeg, 0)
	b.set(10, 3, TKeg, 0)
	hp, mine := b.Units[1].HP, g.S.Hero.HP
	g.element("fire", Point{X: 8, Y: 3}, true)
	if b.At(9, 3) == TKeg || b.At(10, 3) == TKeg || b.Units[1].HP >= hp || g.S.Hero.HP != mine {
		t.Error("Fässer nicht gesprengt")
	}
	// vor einer Wand bricht es
	g, b = flat(t)
	b.set(4, 3, TKeg, 0)
	b.set(5, 3, TRock, 0)
	g.Key("l")
	if b.At(4, 3) != TOil {
		t.Errorf("Fass vor der Wand: %v", b.At(4, 3))
	}
	// wer daneben steht, bekommt auch etwas ab
	g, b = flat(t)
	b.set(4, 3, TKeg, 0)
	mine = g.S.Hero.HP
	g.heat(Point{X: 5, Y: 3})
	if g.S.Hero.HP >= mine {
		t.Error("Explosion verschont den Helden")
	}
}

func TestSpores(t *testing.T) {
	g, b := flat(t)
	b.set(8, 3, TSpore, 0)
	b.set(3, 3, TSpore, 0)
	g.spores(0)
	g.spores(1)
	if !b.has(0, CondPoison) || !b.has(1, CondPoison) || b.At(8, 3) == TSpore {
		t.Error("Sporen wirken nicht")
	}
}

// TestHazardBalance: Fässer, Öl und Pilze machen Kämpfe bunter, nicht
// schwerer oder leichter. Der Testspieler nutzt sie nicht einmal aus.
func TestHazardBalance(t *testing.T) {
	if raceBuild {
		t.Skip("lange Simulation")
	}
	run := func(bk string, with bool) (pct, items int) {
		won, n := 0, 0
		for ci, cl := range content.Get().Classes {
			for r := range 10 {
				g := classGame(t, cl.ID, 5)
				gearHero(g, uint64(r))
				g.S.Turn = uint64(r*100 + ci)
				g.S.Hero.Restore()
				g.rng = rand.NewPCG(uint64(r), uint64(ci))
				var pool []content.Enemy
				for _, e := range g.candidates(bk) {
					if e.Level >= 3 {
						pool = append(pool, e)
					}
				}
				g.battleWith(bk, pool[r%len(pool)], 2)
				for k, c := range g.S.Battle.Cells {
					if c == TOil || c == TKeg || c == TSpore {
						items++
						if !with {
							g.S.Battle.Cells[k] = TFloor
						}
					}
				}
				for i := 0; g.S.Battle != nil && i < 300; i++ {
					bossBot(g)
				}
				n++
				if g.S.Battle == nil && g.S.Death == nil {
					won++
				}
			}
		}
		return won * 100 / n, items
	}
	for _, bk := range []string{"gruft", "moor", "sand"} {
		off, _ := run(bk, false)
		on, items := run(bk, true)
		t.Logf("%s: ohne %d %%, mit %d %% (%d Felder)", bk, off, on, items)
		if abs(on-off) > 12 || items == 0 {
			t.Errorf("%s: Umgebung verschiebt den Kampf zu stark: %d %% → %d %%", bk, off, on)
		}
	}
}
