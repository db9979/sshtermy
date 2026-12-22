package game

import (
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func TestBestiary(t *testing.T) {
	g := classGame(t, "krieger", 9)
	ac := func() int {
		e, _ := content.Get().Enemy("wolf")
		if !g.battleWith("wiese", e, 1) {
			t.Fatal("kein Kampf")
		}
		g.Key(".")
		b := g.S.Battle
		if b == nil {
			t.Fatal("Kampf schon vorbei")
		}
		b.Units[1].X, b.Units[1].Y = 1, 1
		b.Cells[ArenaW+1] = TFloor
		return b.UnitAC(1, false)
	}
	before := ac()
	if f, ok := g.Beast("wolf"); !ok || f.N != 0 || f.Hero != g.S.Hero.Name {
		t.Fatalf("Begegnung nicht vermerkt: %+v", f)
	}
	g.S.Battle = nil
	for range BeastMaster {
		g.beast("wolf", 1)
	}
	if !g.Mastered("wolf") || ac() != before-1 {
		t.Fatal("Kenner findet keine Lücke")
	}
	g.S.Battle = nil
	g = reload(t, g)
	n := classGame(t, "magier", 1)
	n.beast("wolf", 1)
	n.KeepFinds(g.S.Finds)
	if f, _ := n.Beast("wolf"); f.N != BeastMaster {
		t.Errorf("Bestiarium nicht mitgenommen: %+v", f)
	}
	rows, _, _ := n.Beasts()
	for _, r := range rows {
		if r.Enemy.Tale != "" && !r.Known {
			t.Errorf("%s verraten", r.Enemy.ID)
		}
	}
}

func TestLife(t *testing.T) {
	g := newGame(t, s1, world.Small)
	h := &g.S.Hero
	if len(h.Life) == 0 || h.Life[0].Kind != EvHero {
		t.Fatalf("Aufbruch fehlt: %+v", h.Life)
	}
	n := len(h.Life)
	g.log(EvWait, "", "")
	g.log(EvBossDown, "rattenkoenig", "x")
	if len(h.Life) != n+1 {
		t.Error("falsche Augenblicke")
	}
	for range 3 * maxLife {
		g.log(EvLevel, "2", "")
	}
	if len(h.Life) != maxLife || h.Life[0].Kind != EvHero {
		t.Error("Lebenslauf nicht begrenzt")
	}
	g = reload(t, g)
	if len(g.S.Hero.Life) != maxLife {
		t.Error("Lebenslauf nach dem Laden weg")
	}
}
