package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/save"
	"github.com/db9979/sshtermy/internal/rpg/seed"
)

func rpgTestApp(t *testing.T) *App {
	t.Helper()
	t.Setenv(rpgEnvOn, "1")
	t.Setenv(rpgEnvOff, "")
	a := vulnTestApp(t)
	a.scr = scrManager
	// feste Welt, damit Züge sicher zählen (Seed ohne Steine um den Start)
	st, err := save.Open(a.st.Dir)
	if err != nil {
		t.Fatal(err)
	}
	g := game.New(seed.Seed{Nature: 1, Figure: 2, Number: 3, Sky: 4}, game.Normal, time.Now())
	g.S.Pos = game.Point{X: 20, Y: 7}
	data, _ := g.Marshal()
	if err := st.Write(data, time.Now()); err != nil {
		t.Fatal(err)
	}
	return a
}

func (a *App) rpgPress(t *testing.T, keys ...string) {
	t.Helper()
	for _, k := range keys {
		a.update(keyMsg(k))
	}
}

func rpgSaved(t *testing.T, a *App) *game.Game {
	t.Helper()
	st, err := save.Open(a.st.Dir)
	if err != nil {
		t.Fatal(err)
	}
	data, tampered, err := st.Load()
	if err != nil || tampered {
		t.Fatalf("Spielstand: %v tampered=%v", err, tampered)
	}
	g, err := game.Load(data, false)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func lockExists(a *App) bool {
	_, err := os.Stat(filepath.Join(a.st.Dir, save.SubDir, "deimelis.lock"))
	return err == nil
}

// TestRPGHidden: ohne Freischaltung gibt es Deimelis nicht, und
// SSHTERMY_NO_RPG gewinnt immer.
func TestRPGHidden(t *testing.T) {
	a := vulnTestApp(t)
	a.scr = scrManager
	t.Setenv(rpgEnvOn, "")
	a.rpgPress(t, "alt+r")
	if a.scr == scrRPG || a.rpg != nil {
		t.Fatal("verborgenes Spiel geöffnet")
	}
	t.Setenv(rpgEnvOn, "1")
	t.Setenv(rpgEnvOff, "1")
	a.rpgPress(t, "alt+r")
	if a.scr == scrRPG {
		t.Fatal("SSHTERMY_NO_RPG übergangen")
	}
	if _, err := os.Stat(filepath.Join(a.st.Dir, save.SubDir)); !os.IsNotExist(err) {
		t.Fatal("Ordner angelegt, obwohl das Spiel aus ist")
	}
}

// TestRPGParkResume: Alt+R öffnet, Züge landen auf der Platte, F10 parkt
// zurück in den Manager, Alt+R setzt genau dort fort.
func TestRPGParkResume(t *testing.T) {
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r")
	if a.scr != scrRPG || a.rpg == nil || !lockExists(a) {
		t.Fatalf("nicht geöffnet: scr=%v", a.scr)
	}
	start := a.rpg.g.S.Pos
	a.rpgPress(t, "l", "j", ".", "f1")
	turn := a.rpg.g.S.Turn
	if turn == 0 || !a.rpg.g.S.UI.Help {
		t.Fatalf("Züge/Hilfe nicht angekommen: %d", turn)
	}
	a.rpgPress(t, "esc") // schließt nur die Hilfe
	if a.scr != scrRPG || a.rpg.g.S.UI.Help {
		t.Fatal("Esc verließ das Spiel")
	}
	view := ansi.Strip(a.View().Content)
	if !strings.Contains(view, "DEIMELIS") || !strings.Contains(view, "Deimelis") {
		t.Fatal("Spielbild oder Marke fehlt")
	}
	a.rpgPress(t, "f10")
	if a.scr != scrManager || a.rpg == nil || a.rpg.active || lockExists(a) {
		t.Fatalf("nicht geparkt: scr=%v", a.scr)
	}
	if g := rpgSaved(t, a); g.S.Turn != turn {
		t.Fatalf("gespeichert Zug %d, gespielt %d", g.S.Turn, turn)
	}
	if !strings.Contains(ansi.Strip(a.View().Content), "◌ Deimelis") {
		t.Fatal("geparkt-Marke fehlt in der Kopfzeile")
	}
	a.rpg.parkedAt = time.Now().Add(-time.Second) // kein Doppel-F10
	a.rpgPress(t, "alt+r")
	if a.scr != scrRPG || a.rpg.g.S.Turn != turn || a.rpg.g.S.Pos == start {
		t.Fatal("nicht fortgesetzt")
	}
	// Doppel-F10 schließt und gibt frei, F10 wechselt dabei nicht noch einmal
	a.rpgPress(t, "f10", "f10")
	if a.rpg != nil || a.scr != scrManager {
		t.Fatalf("nicht geschlossen: rpg=%v scr=%v", a.rpg != nil, a.scr)
	}
	if lockExists(a) {
		t.Fatal("Sperre bleibt nach dem Schließen")
	}
}

// TestRPGParksWhenLeft: Wechselt etwas anderes die Ansicht (Klick auf
// einen Tab, Sperre), wird geparkt; Beenden speichert und gibt frei.
func TestRPGParksWhenLeft(t *testing.T) {
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r", "l")
	a.scr = scrTerminal // wie Klick auf einen Tab
	a.update(tea.WindowSizeMsg{Width: 150, Height: 40})
	if a.rpg.active || lockExists(a) {
		t.Fatal("nicht geparkt nach Ansichtswechsel")
	}
	a.scr = scrManager
	a.rpg.parkedAt = time.Time{}
	a.rpgPress(t, "alt+r", "h")
	turn := a.rpg.g.S.Turn
	a.quit()
	if lockExists(a) || a.rpg.active {
		t.Fatal("Beenden hat nicht geparkt")
	}
	if g := rpgSaved(t, a); g.S.Turn != turn {
		t.Fatalf("Beenden: Zug %d statt %d", g.S.Turn, turn)
	}
}

// TestRPGSecondWindow: Ein zweites Fenster fragt, bevor es übernimmt, und
// das erste schreibt danach nichts mehr.
func TestRPGSecondWindow(t *testing.T) {
	a := rpgTestApp(t)
	other, _ := save.Open(a.st.Dir)
	if err := other.Lock(false, time.Now()); err != nil {
		t.Fatal(err)
	}
	a.rpgPress(t, "alt+r")
	if a.scr == scrRPG || a.modal == nil {
		t.Fatal("fremde Sperre übergangen")
	}
	a.modal.onYes()
	a.modal = nil
	if a.scr != scrRPG {
		t.Fatal("Übernehmen ging nicht")
	}
	_ = other.Lock(true, time.Now()) // das andere holt es sich zurück
	a.rpgPress(t, "l")
	if a.rpg.w != nil { // kann schon geparkt sein, wenn der Schreiber schneller war
		_ = a.rpg.w.Flush()
	}
	a.update(tea.WindowSizeMsg{Width: 150, Height: 40})
	if a.scr == scrRPG {
		t.Fatal("übernommenes Spiel läuft hier weiter")
	}
}

// TestRPGCycles: 200-mal parken und fortsetzen ohne wachsende Goroutinen,
// und keine Taste erreicht eine Sitzung.
func TestRPGCycles(t *testing.T) {
	a := rpgTestApp(t)
	runtime.GC()
	before := runtime.NumGoroutine()
	for i := range 200 {
		a.rpgPress(t, "alt+r", "l", "h")
		if a.scr != scrRPG {
			t.Fatalf("Runde %d: nicht geöffnet", i)
		}
		a.rpgPress(t, "f10")
		a.rpg.parkedAt = time.Time{}
	}
	time.Sleep(50 * time.Millisecond)
	if after := runtime.NumGoroutine(); after > before+2 {
		t.Fatalf("Goroutinen: %d → %d", before, after)
	}
	if g := rpgSaved(t, a); g.S.Turn != 400 {
		t.Fatalf("Züge: %d", g.S.Turn)
	}
}

// TestRPGSizes: Spielbild passt in kleine und große Fenster.
func TestRPGSizes(t *testing.T) {
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r")
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {200, 60}, {60, 16}} {
		a.w, a.h = sz[0], sz[1]
		lines := strings.Split(a.View().Content, "\n")
		if len(lines) != sz[1] {
			t.Fatalf("%v: %d Zeilen", sz, len(lines))
		}
		for i, l := range lines {
			if w := ansi.StringWidth(l); w > sz[0] {
				t.Fatalf("%v Zeile %d: %d Zellen", sz, i, w)
			}
		}
	}
}
