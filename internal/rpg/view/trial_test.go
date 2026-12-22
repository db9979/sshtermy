package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
)

// TestTrialSteady: das Probespiel behält seine Größe, vom ersten Bild ohne
// Ergebnis bis zum letzten Testspieler, und nennt, was auffällt.
func TestTrialSteady(t *testing.T) {
	for _, size := range [][2]int{{190, 56}, {120, 36}, {80, 24}} {
		e := testEditor(t)
		c := &Trial{Runs: make([]*game.Trial, len(game.TrialClasses))}
		var outs []string
		shot := func() string {
			v := RenderTrial(c, e, size[0], size[1], Palette{}, Options{})
			for i, l := range strings.Split(v, "\n") {
				if ansi.StringWidth(l) > size[0] {
					t.Fatalf("Zeile %d zu breit", i)
				}
			}
			outs = append(outs, v)
			return ansi.Strip(v)
		}
		if v := shot(); !strings.Contains(v, "noch unterwegs") || !strings.Contains(v, "noch offen") {
			t.Error("leerer Stand")
		}
		for i, cl := range game.TrialClasses {
			r := &game.Trial{Class: cl, Won: i > 0, Deaths: 3 * i, Fights: 40, Level: 12, Days: 9}
			for k, a := range []string{"spur", "siegel", "wahl", "finale"} {
				r.Parts = append(r.Parts, game.TrialPart{Act: a, Level: 3 * k, Need: 6 * k, Deaths: i * k / 2, Killer: "wolf"})
			}
			if i == 0 {
				r.Stuck = "Turm"
			}
			c.Runs[i], c.Sel = r, i
			shot()
		}
		c.Sel = 0
		v := shot()
		for _, want := range []string{"Was auffällt", "! „", "Verlauf", ClassName("barde"), "◆"} {
			if !strings.Contains(v, want) {
				t.Errorf("%v: %q fehlt\n%s", size, want, v)
			}
		}
		if strings.Contains(v, "siegel") {
			t.Error("Kennung statt Titel")
		}
		steadyCheck(t, "Probespiel", outs)
	}
}
