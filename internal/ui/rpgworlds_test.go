package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/syncx"
)

// newWorld: über „Welten“ eine neue Welt mit Held anlegen.
func (a *App) newWorldForTest(t *testing.T) {
	t.Helper()
	a.rpgPress(t, "W", "n")
	if a.rpg.setup == nil {
		t.Fatal("n öffnet keine neue Welt")
	}
	_, cmd := a.update(keyMsg("enter"))
	a.update(cmd())
	a.rpgPress(t, "enter", "enter")
	if a.rpg.g == nil || a.rpg.g.NeedsHero() {
		t.Fatal("keine neue Welt")
	}
	a.rpgPress(t, "esc") // Erbtruhe
}

// TestRPGWorlds: eine neue Welt verdrängt die alte nicht, man wechselt hin
// und her, jede behält ihren Stand, und Löschen fragt nach.
func TestRPGWorlds(t *testing.T) {
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r", ".", ".")
	first, turn := a.rpg.g.S.ID, a.rpg.g.S.Turn
	a.newWorldForTest(t)
	second := a.rpg.g.S.ID
	if second == first {
		t.Fatal("keine andere Welt")
	}
	a.rpgPress(t, ".", "W")
	if l := a.rpg.worlds.List; len(l) != 2 || !l[0].Active || l[0].Meta.ID != second || l[1].Meta.ID != first || l[1].Meta.Turn != turn {
		t.Fatalf("Welten: %+v", l)
	}
	if out := ansi.Strip(a.View().Content); !strings.Contains(out, "Welten") || !strings.Contains(out, "Ilsa") {
		t.Fatalf("Ansicht:\n%s", out)
	}
	a.rpgPress(t, "d", "d") // die laufende Welt lässt sich nicht löschen
	if len(a.rpg.worlds.List) != 2 {
		t.Fatal("laufende Welt gelöscht")
	}
	a.rpgPress(t, "down", "enter")
	if a.rpg.worlds != nil || a.rpg.g.S.ID != first || a.rpg.g.S.Turn != turn {
		t.Fatal("Wechsel zur ersten Welt")
	}
	if g := rpgSaved(t, a); g.S.ID != first {
		t.Fatal("laufender Stand auf der Platte ist die falsche Welt")
	}
	a.rpgPress(t, "f10")
	a.rpg.parkedAt = time.Time{}
	a.rpgPress(t, "alt+r", "W", "down", "d", "up", "down", "d")
	if len(a.rpg.worlds.List) != 2 || !a.rpg.worlds.Confirm {
		t.Fatal("Löschen ohne Rückfrage")
	}
	a.rpgPress(t, "d")
	if l := a.rpg.worlds.List; len(l) != 1 || l[0].Meta.ID != first {
		t.Fatalf("nach dem Löschen: %+v", l)
	}
	a.rpgPress(t, "esc")
	if a.rpg.worlds != nil || a.rpg.g.S.ID != first {
		t.Fatal("Esc")
	}
}

// TestRPGWorldsWithoutHero: fällt der Held, kommt man aus der Geschichtenwahl
// zu den anderen Welten und wieder zurück.
func TestRPGWorldsWithoutHero(t *testing.T) {
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r")
	first := a.rpg.g.S.ID
	a.newWorldForTest(t)
	a.rpg.g.S.Mode = game.Iron
	rpgDie(t, a)
	a.rpgPress(t, "enter")
	if a.rpg.next == nil || len(a.rpg.next.List) != 3 {
		t.Fatal("keine Auswahl nach dem Tod")
	}
	a.rpgPress(t, "h")
	if a.rpg.tales == nil || !a.rpg.tales.Back {
		t.Fatal("keine Geschichtenwahl")
	}
	a.rpgPress(t, "esc")
	if a.rpg.next == nil || a.rpg.tales != nil {
		t.Fatal("Esc führt nicht zur Auswahl")
	}
	a.rpgPress(t, "W")
	if a.rpg.worlds == nil {
		t.Fatal("Esc führt nicht zu den Welten")
	}
	a.rpgPress(t, "n", "esc") // neue Welt doch nicht
	if a.rpg.setup != nil || a.rpg.pending == nil || a.rpg.next == nil {
		t.Fatal("Esc aus „Neue Welt“ ohne Held")
	}
	a.rpgPress(t, "W", "down", "enter")
	if a.rpg.g == nil || a.rpg.g.S.ID != first || a.rpg.tales != nil || a.rpg.create != nil {
		t.Fatal("Wechsel ohne Held")
	}
	if l := rpgWorldList(a.rpg.st); len(l) != 2 {
		t.Fatalf("Welt ohne Held verloren: %+v", l)
	}
}

// TestRPGWorldsSync: kommt vom anderen Rechner eine andere Welt, bleibt die
// hiesige im Regal, und ein späterer Zug im Regal geht nie verloren.
func TestRPGWorldsSync(t *testing.T) {
	a := rpgTestApp(t)
	b := vulnTestApp(t)
	b.scr = scrManager
	t.Cleanup(func() { b.parkRPG() })
	k, _ := syncx.NewKey([]byte("sync-passwort-lang-genug"))
	be := syncx.Folder{Dir: t.TempDir()}
	ctx := context.Background()
	sync := func(x *App) { x.rpgSyncIn(runRPGSync(ctx, be, k, x.st.Dir)) }
	sync(a)
	sync(b)
	first := rpgSaved(t, a).S.ID
	a.rpgPress(t, "alt+r")
	a.newWorldForTest(t)
	second := a.rpg.g.S.ID
	a.rpgPress(t, "f10")
	sync(a)
	sync(b)
	if g := rpgSaved(t, b); g.S.ID != second {
		t.Fatal("neue Welt kommt nicht an")
	}
	b.rpgPress(t, "alt+r", "W")
	if l := b.rpg.worlds.List; len(l) != 2 || l[1].Meta.ID != first {
		t.Fatalf("alte Welt auf B weg: %+v", l)
	}
	// B spielt in der alten Welt weiter und geht zurück; A schickt sie alt
	b.rpgPress(t, "down", "enter", ".", ".", ".")
	turn := b.rpg.g.S.Turn
	b.rpgPress(t, "W", "down", "enter", "f10")
	a.rpgPress(t, "alt+r", "W", "down", "enter", "f10")
	sync(a)
	sync(b)
	if g := rpgSaved(t, b); g.S.ID != first || g.S.Turn != turn {
		t.Fatalf("B: Welt %s Zug %d, erwartet %s Zug %d", g.S.ID, g.S.Turn, first, turn)
	}
}

// TestRPGNewGameAfterDeath: nach dem Tod führt der Weg zu einem neuen Spiel
// mit neuer Welt, nie ungefragt in die letzte.
func TestRPGNewGameAfterDeath(t *testing.T) {
	for _, mode := range []game.Mode{game.Normal, game.Iron} {
		a := rpgTestApp(t)
		a.rpgPress(t, "alt+r")
		first := a.rpg.g.S.ID
		a.rpg.g.S.Mode = mode
		rpgDie(t, a)
		if out := ansi.Strip(a.View().Content); !strings.Contains(out, "neues Spiel") {
			t.Fatalf("%v: der Bericht nennt kein neues Spiel:\n%s", mode, out)
		}
		if mode == game.Iron {
			a.rpgPress(t, "enter", "f10")
			a.rpg.parkedAt = time.Time{}
			a.rpgPress(t, "alt+r") // auch nach dem Fortsetzen erst die Auswahl
			if a.rpg.next == nil {
				t.Fatal("Fortsetzen ohne Auswahl")
			}
			if out := ansi.Strip(a.View().Content); !strings.Contains(out, "Neues Spiel") || !strings.Contains(out, "gleiche Welt") {
				t.Fatalf("Auswahl:\n%s", out)
			}
			a.rpgPress(t, "enter")
		} else {
			a.rpgPress(t, "n", "esc")
			if a.rpg.setup != nil || a.rpg.g == nil || a.rpg.g.S.Death == nil {
				t.Fatal("Esc führt nicht zum Bericht zurück")
			}
			a.rpgPress(t, "n")
		}
		if a.rpg.setup == nil {
			t.Fatalf("%v: kein neues Spiel", mode)
		}
		_, cmd := a.update(keyMsg("enter"))
		a.update(cmd())
		a.rpgPress(t, "enter", "enter")
		if a.rpg.g == nil || a.rpg.g.NeedsHero() || a.rpg.g.S.ID == first {
			t.Fatalf("%v: keine neue Welt", mode)
		}
		if err := a.rpgFlush(); err != nil {
			t.Fatal(err)
		}
		if l := rpgWorldList(a.rpg.st); len(l) != 2 {
			t.Fatalf("%v: die alte Welt ist weg: %+v", mode, l)
		}
	}
}
