package game

import (
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// TestTravel: Reise zu einem entdeckten Ort; sie endet dort oder hält bei
// einem Ereignis, und die Zeit entspricht dem Gehen.
func TestTravel(t *testing.T) {
	arrived, stopped := 0, 0
	for _, sd := range []seed.Seed{s1, {Nature: 1, Figure: 2, Number: 9, Sky: 4}, {Nature: 5, Figure: 1, Number: 77, Sky: 2}} {
		g := newGame(t, sd, world.Small)
		g.S.Calm = 0
		// weiter weg gehen, damit es Ziele gibt
		for range 30 {
			g.Key("l")
			if g.S.Battle != nil {
				g.S.Battle = nil
			}
		}
		g.S.UI.Screen = ""
		ts := g.TravelTargets()
		if len(ts) == 0 {
			t.Fatalf("%v: keine Reiseziele", sd)
		}
		g.Key("m")
		g.Key("tab")
		g.Key("shift+tab")
		if g.S.UI.Sel != 0 {
			t.Fatalf("Auswahl %d", g.S.UI.Sel)
		}
		keys, mins := g.TravelPlan(ts[0])
		if keys == nil {
			continue
		}
		before := g.S.Minute
		g.Key("enter")
		if g.S.UI.Screen == ScrMap {
			t.Fatal("Übersicht bleibt nach der Reise offen")
		}
		if g.S.Pos == ts[0].P {
			arrived++
			if got := g.S.Minute - before; got < int64(mins) {
				t.Errorf("Reise kostete %d Min., Gehen %d", got, mins)
			}
		} else {
			stopped++
		}
	}
	if arrived+stopped == 0 {
		t.Fatal("keine Reise möglich")
	}
	t.Logf("angekommen %d, angehalten %d", arrived, stopped)
}

// TestPins: Wegmarken setzen, als Ziel nutzen, entfernen, Grenze.
func TestPins(t *testing.T) {
	g := newGame(t, s1, world.Small)
	g.Key("p")
	if g.PinAt(g.S.Pos.X, g.S.Pos.Y) != 1 {
		t.Fatal("keine Wegmarke")
	}
	g.Key("p")
	if len(g.S.World.Pins) != 0 {
		t.Fatal("Wegmarke bleibt")
	}
	for i := range MaxPins + 1 {
		g.S.Pos.X += 1
		_ = i
		g.Key("p")
	}
	if len(g.S.World.Pins) != MaxPins || g.S.Log[len(g.S.Log)-1].Kind != EvPinFull {
		t.Fatalf("%d Marken", len(g.S.World.Pins))
	}
	n := 0
	for _, tg := range g.TravelTargets() {
		if tg.Pin > 0 {
			n++
		}
	}
	if n != MaxPins { // der Held steht neben der letzten Marke
		t.Fatalf("%d Marken als Ziel", n)
	}
}

func TestDanger(t *testing.T) {
	g := newGame(t, s1, world.Small)
	g.S.Hero.Level = 5
	for _, c := range []struct {
		lvl  int
		boss bool
		want int
	}{{1, false, 0}, {3, false, 0}, {4, false, 1}, {5, false, 1}, {6, false, 2}, {7, false, 2}, {8, false, 3}, {5, true, 2}, {6, true, 3}} {
		if got := g.Danger(c.lvl, c.boss); got != c.want {
			t.Errorf("Stufe %d Herr %v: %d statt %d", c.lvl, c.boss, got, c.want)
		}
	}
}
