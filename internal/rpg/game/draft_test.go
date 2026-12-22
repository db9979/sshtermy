package game

import (
	"context"
	"math/rand/v2"
	"sync/atomic"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
)

// TestDraftBalance: jeder Entwurf lässt sich spielen, wird unterwegs nicht
// leichter und kostet einen Testspieler nicht mehr Tode als die eingebauten
// Geschichten.
func TestDraftBalance(t *testing.T) {
	w := ownWorld(t)
	runs := 6
	if testing.Short() || raceBuild {
		runs = 1
	}
	var dead atomic.Int64
	t.Cleanup(func() { // im Schnitt höchstens so tödlich wie die eingebauten Geschichten
		if n := dead.Load(); !t.Failed() && n > int64(4*runs) {
			t.Errorf("%d Tode in %d Läufen", n, runs)
		}
	})
	for i := range runs {
		s, err := Draft(&adventure.Adventure{ID: "entwurf", Title: "Entwurf", Land: adventure.FromWorld(s1, w)}, rand.New(rand.NewPCG(uint64(i), 7)))
		if err != nil {
			t.Fatal(err)
		}
		for k := range s.Rows() {
			l := adventure.Lines{Title: "Titel", Text: "Ein Text.", Options: []string{"ja", "nein"}}
			s.SetLines(k, l)
		}
		list, err := adventure.CheckWorld(context.Background(), w, s, adventure.Cast{})
		if err != nil || len(list) > 0 {
			t.Fatalf("Entwurf %d: %v %v", i, list, err)
		}
		if len(s.Steps) < 5 {
			t.Errorf("Entwurf %d hat nur %d Schritte", i, len(s.Steps))
		}
		low := 0
		for _, p := range s.Steps {
			if p.Goal == adventure.GoalHunt {
				e, _ := (&adventure.Cast{}).Foe(p.Enemy)
				if e.Level < low {
					t.Errorf("Entwurf %d wird leichter: %s", i, p.Enemy)
				}
				low = e.Level
			}
		}
		a := &adventure.Adventure{ID: "entwurf", Title: "Entwurf", Land: adventure.FromWorld(s1, w), Story: s}
		t.Run("", func(t *testing.T) {
			t.Parallel()
			r, err := Try(context.Background(), a, TrialClasses[i%len(TrialClasses)])
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range r.Parts {
				t.Logf("%-10s Stufe %2d, Herr %2d: %d Tode, %d Tasten %s", p.Act, p.Level, p.Need, p.Deaths, p.Keys, p.Killer)
			}
			dead.Add(int64(r.Deaths))
			lords := 0
			for k, p := range s.Steps {
				if p.Goal == adventure.GoalLord {
					if r.Parts[k].Need < lords {
						t.Errorf("der zweite Herr ist schwächer: %d statt %d", r.Parts[k].Need, lords)
					}
					lords = r.Parts[k].Need
				}
			}
			if !r.Won || r.Stuck != "" || r.Deaths > 12 {
				t.Errorf("gewonnen %v, %d Tode, hängt: %s", r.Won, r.Deaths, r.Stuck)
			}
		})
	}
}
