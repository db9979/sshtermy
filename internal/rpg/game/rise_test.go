package game

import (
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/world"
)

// TestRise: der Aufstieg zeigt vorher und nachher, wartet, bis andere
// Bildschirme zu sind, und lässt den Punkt gleich vergeben.
func TestRise(t *testing.T) {
	g := newGame(t, s1, world.Small)
	h := &g.S.Hero
	hp := h.MaxHP()
	g.S.UI.Screen = ScrQuests
	g.xp(XPToNext(1), "")
	g.xp(XPToNext(2)+XPToNext(3), "")
	r := g.S.Rise
	if r == nil || r.From != 1 || r.To != 4 || r.HP != [2]int{hp, h.MaxHP()} || h.AttrPts != 1 {
		t.Fatalf("Aufstieg: %+v", r)
	}
	if g.S.UI.Screen != ScrQuests {
		t.Fatal("Fenster drängt sich vor")
	}
	g.Key("esc")
	if g.S.UI.Screen != ScrRise {
		t.Fatalf("Fenster kommt nicht: %q", g.S.UI.Screen)
	}
	g.Key("t")
	g.Key("esc")
	if g.S.UI.Screen != ScrRise {
		t.Fatal("Esc aus den Talenten führt nicht zurück")
	}
	sum := h.Spent[g.S.UI.Sel]
	g.Key("enter")
	if h.AttrPts != 0 || h.Spent[g.S.UI.Sel] != sum+1 {
		t.Fatal("Punkt nicht vergeben")
	}
	g.Key("enter")
	if g.S.UI.Screen != "" || g.S.Rise != nil {
		t.Fatal("Enter schließt nicht")
	}
}
