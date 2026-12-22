package ui

import (
	"testing"

	"github.com/db9979/sshtermy/internal/gfx"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// TestRPGFinale: nach dem letzten Schlag ist der Kampf im Fenster noch kurz zu
// sehen; eine Taste überspringt das nur und tut sonst nichts. Ohne Bewegung
// gibt es kein Finale.
func TestRPGFinale(t *testing.T) {
	a := rpgTestApp(t)
	a.w, a.h = 140, 44
	a.rpgPress(t, "alt+r")
	g := a.rpg.g
	win := func() {
		g.S.UI.Tour = 0
		if !g.Fight() {
			t.Fatal("kein Kampf")
		}
		b := g.S.Battle
		for i := 1; i < len(b.Units); i++ {
			b.Units[i].HP = 1
			if i > 1 {
				b.Units[i].HP = 0
			}
		}
		g.S.Hero.Level, g.S.Hero.HP = 20, 200
		for range 80 {
			if g.S.Battle == nil {
				return
			}
			u, h := b.Units[1], b.Units[0]
			k := map[game.Point]string{{X: 1}: "l", {X: -1}: "h", {Y: 1}: "j", {Y: -1}: "k", {X: 1, Y: 1}: "n", {X: 1, Y: -1}: "u", {X: -1, Y: 1}: "b", {X: -1, Y: -1}: "y"}[game.Point{X: sgn(u.X - h.X), Y: sgn(u.Y - h.Y)}]
			a.rpgPress(t, k)
		}
		t.Fatal("Kampf endet nicht")
	}
	win()
	if a.rpg.finale != nil {
		t.Fatal("Finale im Terminal")
	}
	a.rpgPress(t, "esc")
	gfx.Enable()
	gfx.SetOff(false)
	gfx.SetMotion(2)
	t.Cleanup(gfx.Disable)
	win()
	if a.rpg.finale == nil {
		t.Fatal("kein Finale")
	}
	screen := g.S.UI.Screen
	a.rpgPress(t, "esc")
	if a.rpg.finale != nil || g.S.UI.Screen != screen || screen != game.ScrAfter {
		t.Fatalf("Taste überspringt nicht sauber: %q → %q", screen, g.S.UI.Screen)
	}
}

func sgn(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	}
	return 0
}
