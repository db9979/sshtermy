package game

import (
	"encoding/json"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/world"
)

// winFight: gewonnener Kampf mit Beute.
func winFight(t *testing.T, g *Game, loot ...Item) *Aftermath {
	t.Helper()
	b := arenaWith(t, g, "wolf", 2, 4)
	b.Tally = Tally{StartHP: g.S.Hero.HP, StartMP: g.S.Hero.MP, StartSP: g.S.Hero.SP}
	b.Loot = loot
	b.Units[1].HP = 1
	g.fx(1, 7, FxHit)
	g.fx(1, 0, FxMiss)
	g.fx(0, 3, FxHurt)
	g.kill(1)
	if g.S.Battle != nil || g.S.UI.Screen != ScrAfter || g.S.After == nil {
		t.Fatalf("nach dem Sieg kein Abschluss: %q", g.S.UI.Screen)
	}
	return g.S.After
}

// TestAfterBattle: Beute liegt da, bis man sie nimmt; Zahlen stimmen; v
// zeigt den letzten Kampf wieder.
func TestAfterBattle(t *testing.T) {
	g := newGame(t, s1, world.Small)
	h := &g.S.Hero
	inv := len(h.Inv)
	potion, scroll := newItem("grosser_heiltrank", 0, 1), newItem("eisphiole", 0, 1)
	extra := newItem("feuerflasche", 0, 1)
	a := winFight(t, g, potion, scroll, extra)
	base := len(a.Loot)
	if base < 3 || len(h.Inv) != inv {
		t.Fatalf("Beute %d, Gepäck %d statt %d", base, len(h.Inv), inv)
	}
	if a.Tally.Hits != 1 || a.Tally.Misses != 1 || a.Tally.Dealt != 7 || a.Tally.Taken != 3 || a.Tally.HitPct() != 50 || a.XP == 0 {
		t.Errorf("Zahlen: %+v", a)
	}
	if len(a.Foes) != 1 || a.Foes[0].Killed != 1 {
		t.Errorf("Gegner: %+v", a.Foes)
	}
	// einzeln aufnehmen
	g.Key("enter")
	if len(a.Loot) != base-1 || len(a.Taken) != 1 {
		t.Errorf("nach Enter: %d da, %d genommen", len(a.Loot), len(a.Taken))
	}
	// über Inventar zurück zur Beute, auch nach dem Speichern
	g.Key("i")
	g.Key("esc")
	if g.S.UI.Screen != ScrAfter {
		t.Error("Inventar führt nicht zurück")
	}
	raw, err := g.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	var s State
	if err := json.Unmarshal(raw, &s); err != nil || s.After == nil || len(s.After.Loot) != base-1 {
		t.Errorf("Beute nicht gespeichert: %v", err)
	}
	// Esc mit Beute fragt erst, eine andere Taste hebt die Frage auf
	g.Key("esc")
	if g.S.UI.Screen != ScrAfter {
		t.Fatal("Esc verliert Beute ohne Rückfrage")
	}
	g.Key("a")
	if len(a.Loot) != 0 || len(a.Taken) != base {
		t.Errorf("a lässt %d liegen", len(a.Loot))
	}
	g.Key("enter")
	if g.S.UI.Screen != "" {
		t.Error("Enter schließt nicht")
	}
	g.Key("v")
	if g.S.UI.Screen != ScrAfter || len(g.S.After.Taken) != base {
		t.Error("v zeigt den letzten Kampf nicht")
	}
	g.Key("esc")
	if g.S.UI.Screen != "" {
		t.Error("Esc schließt den letzten Kampf nicht")
	}
	// liegen lassen: zweimal Esc
	a = winFight(t, g, newItem("eisphiole", 0, 1))
	g.Key("esc")
	g.Key("esc")
	if g.S.UI.Screen == ScrRise { // zwei Wölfe reichen für Stufe 2
		g.Key("esc")
	}
	if g.S.UI.Screen != "" || len(a.Loot) != 0 || g.S.Log[len(g.S.Log)-1].Kind != EvLeftLoot {
		t.Error("zweimal Esc lässt die Beute nicht liegen")
	}
}

// TestAfterFull: volles Gepäck verliert nichts von selbst.
func TestAfterFull(t *testing.T) {
	g := newGame(t, s1, world.Small)
	h := &g.S.Hero
	h.Inv = nil
	for len(h.Inv) < MaxInv {
		h.Inv = append(h.Inv, newItem("dolch", 0, 1))
	}
	a := winFight(t, g, newItem("dolch", 0, 1))
	n := len(a.Loot)
	g.Key("a")
	if !a.Full || len(a.Loot) == 0 || len(a.Loot) > n {
		t.Fatalf("volles Gepäck: Full=%v, %d da", a.Full, len(a.Loot))
	}
	h.Inv = h.Inv[:10]
	g.Key("a")
	if a.Full || len(a.Loot) != 0 {
		t.Error("nach dem Aufräumen passt es immer noch nicht")
	}
}

// TestAfterFlee: auch nach der Flucht gibt es Zahlen, aber keine Beute.
func TestAfterFlee(t *testing.T) {
	g := newGame(t, s1, world.Small)
	b := arenaWith(t, g, "wolf", 9, 4)
	b.Units[0].X = 0
	g.Key("h")
	if a := g.S.After; a == nil || a.Won || len(a.Loot) != 0 || g.S.UI.Screen != ScrAfter {
		t.Fatalf("nach der Flucht: %+v", a)
	}
	g.Key("enter")
	if g.S.UI.Screen != "" {
		t.Error("Enter schließt nicht")
	}
}
