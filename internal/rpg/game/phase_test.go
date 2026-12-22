package game

import (
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// lordFight: Kampf gegen einen Herrn mit Phase kind, der Held steht dist
// Felder neben ihm und fällt nicht.
func lordFight(t *testing.T, kind string, dist int) (*Game, content.Enemy) {
	t.Helper()
	for _, e := range content.Get().Enemies {
		if e.Phase == nil || e.Phase.Kind != kind {
			continue
		}
		g := newGame(t, s1, world.Small)
		g.S.Hero.Level = 10
		g.S.Hero.Restore()
		if !g.battleWith("gruft", e, 1) || g.S.Battle == nil {
			t.Fatal("kein Kampf")
		}
		b := g.S.Battle
		for i := range b.Cells {
			b.Cells[i], b.Timer[i] = TFloor, 0
		}
		b.Units[1].X, b.Units[1].Y = 8, ArenaH/2
		b.Units[0].X, b.Units[0].Y = 8-dist, ArenaH/2
		return g, e
	}
	t.Fatalf("kein Herr mit Phase %q", kind)
	return nil, content.Enemy{}
}

// TestPhaseChange: jeder Herr hat eine Phase mit Ausruf; bei halbem Leben
// wechselt er einmal und verbraucht dafür seinen Zug.
func TestPhaseChange(t *testing.T) {
	for _, e := range content.Get().Enemies {
		if e.Boss && (e.Phase == nil || e.Phase.Shout.De == "" || e.Phase.Shout.En == "") {
			t.Errorf("%s ohne Phase", e.ID)
		}
	}
	g, e := lordFight(t, PhaseRage, 3)
	u := &g.S.Battle.Units[1]
	if g.phaseTurn(1, enemyOf(*u)) || u.Phase != 0 {
		t.Fatal("wechselt schon bei vollem Leben")
	}
	u.HP = e.HP / 2
	if !g.phaseTurn(1, enemyOf(*u)) || PhaseOf(*u) != PhaseRage || !hasLog(g, EvPhase) {
		t.Fatalf("wechselt nicht: %+v", u)
	}
	if x := enemyOf(*u); x.Speed <= e.Speed || x.AC >= e.AC || x.Dmg.Bonus <= e.Dmg.Bonus {
		t.Errorf("Raserei ohne Wirkung: %+v", x)
	}
}

// TestPhaseKinds: jede Art tut, was der Hinweis sagt.
func TestPhaseKinds(t *testing.T) {
	g, e := lordFight(t, PhaseWard, 3)
	u := &g.S.Battle.Units[1]
	u.Phase = 1
	if enemyOf(*u).AC <= e.AC || PhaseShield(*u) != wardTurns {
		t.Error("Panzer hält nicht")
	}
	u.Phase = wardTurns + 1
	if enemyOf(*u).AC >= e.AC || PhaseShield(*u) != 0 {
		t.Error("Panzer bricht nicht")
	}

	g, _ = lordFight(t, PhaseBlink, 1)
	u = &g.S.Battle.Units[1]
	u.Phase = 3
	if !g.phaseTurn(1, enemyOf(*u)) || Dist(u.pos(), g.S.Battle.Units[0].pos()) < 3 {
		t.Error("Nebel springt nicht weg")
	}

	for kind, want := range map[string]Terrain{PhaseFire: TFire, PhaseFrost: TIce} {
		g, _ = lordFight(t, kind, 3)
		b := g.S.Battle
		b.Units[1].Phase = 1
		g.phaseTurn(1, enemyOf(b.Units[1]))
		n := 0
		for y := range ArenaH {
			for x := range ArenaW {
				if b.At(x, y) == want {
					n++
					if Dist(Point{X: x, Y: y}, b.Units[1].pos()) != 2 {
						t.Errorf("%s: Ring an falscher Stelle", kind)
					}
				}
			}
		}
		if n == 0 {
			t.Errorf("%s: kein Ring", kind)
		}
	}

	g, _ = lordFight(t, PhasePull, 5)
	b := g.S.Battle
	b.Units[1].Phase = 2
	if !g.phaseTurn(1, enemyOf(b.Units[1])) || Dist(b.Units[0].pos(), b.Units[1].pos()) != 1 {
		t.Error("Sog zieht nicht")
	}
}
