package game

import (
	"context"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// TestTour: der erste Held einer Welt bekommt den Rundgang; die Karten gehen
// weiter, sobald man tut, was sie zeigen, Esc beendet ihn.
func TestTour(t *testing.T) {
	g := newGame(t, s1, world.Small)
	if g.S.UI.Tour != TourWalk {
		t.Fatalf("Rundgang startet nicht: %d", g.S.UI.Tour)
	}
	for _, k := range []string{"l", "h", "l", "h"} {
		g.Key(k)
	}
	if g.S.UI.Tour != TourLook {
		t.Fatalf("nach drei Schritten Karte %d", g.S.UI.Tour)
	}
	g.Key("g")
	if g.S.UI.Tour != TourFight {
		t.Fatalf("nach der Geschichte Karte %d", g.S.UI.Tour)
	}
	g.Key("esc")
	g.Key("esc")
	if g.S.UI.Tour != 0 {
		t.Fatal("Esc beendet den Rundgang nicht")
	}
}

// TestTourFight: der Rundgang stellt den ersten Gegner selbst, einen leichten,
// und er trägt sicher etwas Brauchbares; danach folgt die Karte zur Beute.
func TestTourFight(t *testing.T) {
	g := newGame(t, s1, world.Small)
	g.S.UI.Tour, g.S.UI.TourAt = TourFight, g.S.Hero.Stats.Steps
	g.S.Calm = 0
	for i := 0; i < 60 && g.S.Battle == nil; i++ {
		for _, k := range []string{"h", "l", "k", "j"} {
			if g.Key(k); g.S.Battle != nil {
				break
			}
		}
	}
	b := g.S.Battle
	if b == nil || len(b.Units) != 2 || len(b.Loot) == 0 || b.Loot[0].Rar != content.RarUncommon {
		t.Fatalf("erster Kampf fehlt oder ist nicht leicht: %+v", b)
	}
	e, _ := content.Get().Enemy(b.Units[1].Enemy)
	if e.Level > 1 {
		t.Fatalf("erster Gegner zu stark: %s Stufe %d", e.ID, e.Level)
	}
	g.S.Hero.Stats.Kills, g.S.Battle = 1, nil
	g.tourCheck("")
	if g.S.UI.Tour != TourGear {
		t.Fatalf("nach dem Kampf Karte %d", g.S.UI.Tour)
	}
}

// TestTourStart: der erste Kampf ist für jede Klasse zu schaffen und kommt
// bald; danach geht der Rundgang wirklich weiter.
func TestTourStart(t *testing.T) {
	runs, lost, fought := 0, 0, 0
	for _, cl := range content.Get().Classes {
		for n := range 6 {
			sd := s1
			sd.Number = 100 + n
			g, err := New(context.Background(), sd, Lenient, world.Small, t0)
			if err != nil {
				t.Fatal(err)
			}
			p, err := newPilot(g, cl.ID, uint64(n))
			if err != nil {
				t.Fatal(err)
			}
			g.S.UI.Tour, g.S.UI.TourAt = TourFight, 0
			r := p.run(context.Background(), 200)
			runs++
			lost += r.killers[tourFoe]
			if g.S.UI.Tour != TourFight {
				fought++
			}
		}
	}
	t.Logf("%d Läufe, %d Tode gegen %s, %d weitergegangen", runs, lost, tourFoe, fought)
	if lost*50 > runs {
		t.Errorf("%d von %d Helden sterben am ersten Gegner", lost, runs)
	}
	if fought*10 < runs*9 {
		t.Errorf("nur %d von %d Läufen kommen über den ersten Kampf hinaus", fought, runs)
	}
}
