package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
)

// TestRPGDaily: der Tageslauf ist eine eigene Welt, die eigene bleibt
// unberührt, ein Versuch je Tag, danach geht es in der eigenen weiter.
func TestRPGDaily(t *testing.T) {
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r", ".", ".")
	own, turn := a.rpg.g.S.ID, a.rpg.g.S.Turn
	start := func() {
		t.Helper()
		a.rpgPress(t, "D")
		if a.rpg.daily == nil {
			t.Fatal("D öffnet nichts")
		}
		if out := ansi.Strip(a.View().Content); !strings.Contains(out, "Tageslauf") {
			t.Fatalf("Ansicht:\n%s", out)
		}
		if _, cmd := a.update(keyMsg("enter")); a.rpg.daily != nil && a.rpg.daily.Busy {
			a.update(cmd())
		}
	}
	start()
	day := game.DailyDate(time.Now())
	g := a.rpg.g
	if g.S.Daily != day || g.S.ID == own || a.rpg.daily != nil {
		t.Fatalf("kein Tageslauf: %q", g.S.Daily)
	}
	// Weltenwechsel hin und zurück: derselbe Lauf geht weiter
	id := g.S.ID
	a.rpgPress(t, "W", "down", "enter")
	if a.rpg.g.S.ID != own || a.rpg.g.S.Turn != turn {
		t.Fatal("eigene Welt verändert")
	}
	start()
	if a.rpg.g.S.ID != id {
		t.Fatal("zweiter Lauf statt Fortsetzung")
	}
	// Zeit um: Bericht, Bestenliste, eigene Welt
	a.rpg.g.S.Battle, a.rpg.g.S.Minute = nil, 1<<20
	a.rpgPress(t, "m")
	if d := a.rpg.g.S.Death; d == nil || d.End != game.EndDaily {
		t.Fatalf("Lauf nicht zu Ende: %+v", d)
	}
	a.rpgPress(t, "enter")
	if a.rpg.daily == nil || a.rpg.g == nil || a.rpg.g.S.ID != own {
		t.Fatal("nicht zurück in der eigenen Welt")
	}
	if r, ok := a.rpg.daily.Mine(); !ok || r.Daily != day || a.rpg.daily.CanStart() {
		t.Fatal("Lauf fehlt in der Bestenliste oder ließe sich wiederholen")
	}
	a.rpgPress(t, "enter", "esc", "W")
	if l := a.rpg.worlds.List; len(l) != 1 {
		t.Fatalf("Welt des Tages bleibt liegen: %d", len(l))
	}
	if _, ok := a.rpg.g.S.Finds["tag:"+day]; !ok {
		t.Error("Tageslauf fehlt im Buch")
	}
}

// TestRPGDailyQuit: einen angefangenen Lauf löschen zählt als Versuch.
func TestRPGDailyQuit(t *testing.T) {
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r", ".", "D")
	_, cmd := a.update(keyMsg("enter"))
	a.update(cmd())
	a.rpgPress(t, "W", "down", "enter", "W", "down", "d", "d")
	if len(a.rpg.worlds.List) != 1 {
		t.Fatal("nicht gelöscht")
	}
	a.rpgPress(t, "esc", "D")
	if a.rpg.daily.CanStart() {
		t.Error("nach dem Löschen noch ein Versuch")
	}
}
