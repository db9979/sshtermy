package ui

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/save"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func rpgTestApp(t *testing.T) *App {
	t.Helper()
	t.Setenv(rpgEnvOn, "1")
	t.Setenv(rpgEnvOff, "")
	a := vulnTestApp(t)
	a.scr = scrManager
	t.Cleanup(func() { a.parkRPG() }) // Schreiber schließen, bevor der Testordner verschwindet
	// feste Welt, damit Züge sicher zählen (Seed ohne Steine um den Start)
	st, err := save.Open(a.st.Dir)
	if err != nil {
		t.Fatal(err)
	}
	g, err := game.New(context.Background(), seed.Seed{Nature: 1, Figure: 2, Number: 3, Sky: 4}, game.Normal, world.Small, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	h, err := game.NewHero("Ilsa", "mensch", "krieger", "koehlerkind", [6]int{15, 14, 13, 12, 10, 8}, false)
	if err != nil || !g.SetHero(h, game.Normal) {
		t.Fatal("Held", err)
	}
	g.S.Calm = 1 << 30 // keine Begegnungen, die Züge sollen zählen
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

// TestRPGHidden: In den Einstellungen ausgeblendet gibt es Deimelis nicht,
// und SSHTERMY_NO_RPG gewinnt immer.
func TestRPGHidden(t *testing.T) {
	a := vulnTestApp(t)
	a.scr = scrManager
	t.Cleanup(func() { a.parkRPG() }) // Schreiber schließen, bevor der Testordner verschwindet
	a.toggleRPG()
	if !a.st.Settings().NoRPG || a.rpgOn() {
		t.Fatal("Ausblenden nicht gespeichert")
	}
	a.rpgPress(t, "alt+r")
	if a.scr == scrRPG || a.rpg != nil {
		t.Fatal("ausgeblendetes Spiel geöffnet")
	}
	a.toggleRPG()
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
	if a.scr != scrRPG || a.rpg.g.S.Turn != turn {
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
		a.rpgPress(t, "alt+r", ".", ".")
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

// TestRPGNewWorld: Ohne Spielstand kommt zuerst „Neue Welt“; Enter
// erschafft sie im Hintergrund, Strg+N bietet eine neue an, Esc bleibt.
func TestRPGNewWorld(t *testing.T) {
	t.Setenv(rpgEnvOn, "1")
	t.Setenv(rpgEnvOff, "")
	a := vulnTestApp(t)
	a.scr = scrManager
	t.Cleanup(func() { a.parkRPG() }) // Schreiber schließen, bevor der Testordner verschwindet
	a.rpgPress(t, "alt+r")
	if a.scr != scrRPG || a.rpg.setup == nil || a.rpg.g != nil {
		t.Fatal("Neue Welt fehlt")
	}
	if !strings.Contains(ansi.Strip(a.View().Content), "Neue Welt") {
		t.Fatal("Bildschirm Neue Welt nicht zu sehen")
	}
	a.rpgPress(t, "esc") // ohne Welt kein Zurück
	if a.rpg.setup == nil {
		t.Fatal("Esc ohne Welt")
	}
	a.rpg.setup.Seed = ""
	for _, k := range []string{"m", "o", "o", "s", "-", "r", "a", "b", "e", "-", "1", "3", "7", "-", "m", "o", "n", "d"} {
		a.update(keyMsg(k))
	}
	a.rpgPress(t, "left")
	if a.rpg.setup.Seed != "moos-rabe-137-mond" || a.rpg.setup.Size != world.Small {
		t.Fatalf("Eingabe: %q %s", a.rpg.setup.Seed, a.rpg.setup.Size)
	}
	_, cmd := a.update(keyMsg("enter"))
	if cmd == nil || !a.rpg.setup.Busy || a.rpg.create == nil {
		t.Fatal("Enter erschafft nichts")
	}
	// zuerst die Geschichte wählen, dann den Helden, während die Welt entsteht
	if a.rpg.tales == nil || !strings.Contains(ansi.Strip(a.View().Content), "Geschichte wählen") {
		t.Fatal("Geschichtenwahl fehlt")
	}
	a.rpgPress(t, "down", "right", "enter")
	if a.rpg.tales != nil || a.rpg.tale != game.TaleWinter || a.rpg.hard != game.HardHard {
		t.Fatalf("Geschichte: %q %d", a.rpg.tale, a.rpg.hard)
	}
	a.rpgPress(t, "esc") // zurück zur Geschichte, Auswahl und Held bleiben
	if a.rpg.tales == nil || a.rpg.tales.Sel != 1 || a.rpg.tales.Hard != game.HardHard {
		t.Fatal("Esc führt nicht zur Geschichte zurück")
	}
	a.rpgPress(t, "enter")
	a.rpg.create.Name = ""
	a.rpgPress(t, "enter")
	if a.rpg.create.Err == "" {
		t.Fatal("Held ohne Name angenommen")
	}
	a.rpgPress(t, "ctrl+r", "down", "right", "enter") // Name, Klasse wechseln, los
	if !a.rpg.create.Waiting || a.rpg.g != nil {
		t.Fatal("wartet nicht auf die Welt")
	}
	a.update(cmd())
	if a.rpg.g == nil || a.rpg.setup != nil || a.rpg.create != nil || a.rpg.g.W.Size != world.Small {
		t.Fatal("Welt nicht übernommen")
	}
	if a.rpg.g.NeedsHero() || a.rpg.g.S.Hero.Class == "krieger" {
		t.Fatalf("Held: %+v", a.rpg.g.S.Hero)
	}
	if a.rpg.g.Tale() != game.TaleWinter || a.rpg.g.S.Hard != game.HardHard {
		t.Fatalf("Geschichte nicht übernommen: %s %d", a.rpg.g.Tale(), a.rpg.g.S.Hard)
	}
	if a.rpg.g.S.Seed.Text(false) != "moos-rabe-137-mond" {
		t.Fatalf("Seed: %s", a.rpg.g.S.Seed.Text(false))
	}
	a.rpgPress(t, "ctrl+n")
	if a.rpg.setup == nil || !a.rpg.setup.CanCancel {
		t.Fatal("Strg+N")
	}
	_, cmd = a.update(keyMsg("enter"))
	a.rpgPress(t, "esc") // Geschichtenwahl → zurück zu Seed und Größe
	if a.rpg.create != nil || a.rpg.setup == nil || a.rpg.setup.Busy {
		t.Fatal("Esc aus der Erschaffung")
	}
	a.update(cmd()) // abgebrochene Welt kommt zu spät: verworfen
	a.rpgPress(t, "esc")
	if a.rpg.setup != nil || a.rpg.g == nil {
		t.Fatal("Esc bei laufender Welt")
	}
	// Parken während die Welt entsteht: abgebrochen, später verworfen
	a.rpgPress(t, "ctrl+n")
	_, cmd = a.update(keyMsg("enter"))
	a.rpgPress(t, "f10")
	a.update(cmd())
	a.rpg.parkedAt = time.Time{}
	a.rpgPress(t, "alt+r")
	if a.rpg.g.W.Size != world.Small {
		t.Fatal("abgebrochene Welt übernommen")
	}
}

// TestRPGOldWorldGetsHero: Spielstand mit Welt, aber ohne Held, bietet die
// Erschaffung an und spielt danach in derselben Welt weiter.
func TestRPGOldWorldGetsHero(t *testing.T) {
	t.Setenv(rpgEnvOn, "1")
	t.Setenv(rpgEnvOff, "")
	a := vulnTestApp(t)
	a.scr = scrManager
	t.Cleanup(func() { a.parkRPG() }) // Schreiber schließen, bevor der Testordner verschwindet
	st, _ := save.Open(a.st.Dir)
	g, _ := game.New(context.Background(), seed.Seed{Nature: 5}, game.Normal, world.Small, time.Now())
	data, _ := g.Marshal()
	_ = st.Write(data, time.Now())
	a.rpgPress(t, "alt+r", "h")
	if a.rpg.create == nil || a.rpg.pending == nil {
		t.Fatal("keine Erschaffung")
	}
	a.rpgPress(t, "enter", "enter")
	if a.rpg.g == nil || a.rpg.g.NeedsHero() || a.rpg.g.S.Seed != g.S.Seed {
		t.Fatal("Held nicht in der alten Welt")
	}
	a.rpgPress(t, "c", "t", "esc", "m", "esc")
	if a.rpg.g.S.UI.Screen != "" {
		t.Fatal("Bildschirme")
	}
}

// TestRPGSecret: Easter Egg. Solange niemand Alt+R gedrückt hat, verrät die
// Oberfläche nichts vom Spiel; danach findet es nur die Suche der Palette.
func TestRPGSecret(t *testing.T) {
	a := vulnTestApp(t)
	a.scr = scrManager
	a.w, a.h = 140, 50
	t.Cleanup(func() { a.parkRPG() })
	secret := func(where, s string) {
		t.Helper()
		if l := strings.ToLower(ansi.Strip(s)); strings.Contains(l, "deimelis") || strings.Contains(l, "rollenspiel") {
			t.Errorf("%s verrät das Spiel", where)
		}
	}
	palette := func() (listed, found bool) {
		has := func(q string) bool {
			a.openPalette()
			defer func() { a.pal = nil }()
			a.pal.in.SetValue(q)
			return slices.ContainsFunc(a.paletteItems(), func(it palItem) bool { return strings.Contains(it.label, "Deimelis") })
		}
		return has(""), has("deimelis")
	}
	if listed, found := palette(); listed || found {
		t.Error("Palette verrät das Spiel")
	}
	a.openKeys()
	secret("Tastenliste", a.View().Content)
	for _, sec := range helpSections {
		for _, r := range sec.rows {
			secret("F1-Hilfe", sec.title+r[0]+r[1])
		}
	}
	a.scr = scrManager
	for _, f := range a.freeAltKeys(26) {
		if f == "Alt+R" {
			t.Error("Alt+R wird als freie Taste angeboten")
		}
	}
	a.rpgPress(t, "alt+r")
	if a.scr != scrRPG {
		t.Fatal("Alt+R öffnet das Spiel nicht")
	}
	if listed, found := palette(); listed || !found {
		t.Errorf("nach dem Fund: gelistet=%v gefunden=%v", listed, found)
	}
	for _, p := range []string{"../../README.md", "../../README.de.md", "../../site/index.html", "../../site/de/index.html", "../../tools/handout/content.mjs"} {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		secret(p, string(b))
	}
}

// TestRPGBlood: „Das eigene Blut“ ist verschlossen, bis ein Held zu Ende ist;
// dann geht genau dieser um.
func TestRPGBlood(t *testing.T) {
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r")
	st := a.rpg.st
	if b := rpgBlood(st); b != nil {
		t.Fatalf("Wiedergänger ohne Vorgänger: %+v", b)
	}
	name := a.rpg.g.S.Hero.Name
	a.rpg.g.S.Hero.Scars = 1
	if err := a.rpgFlush(); err != nil {
		t.Fatal(err)
	}
	if b := rpgBlood(st); b == nil || b.Name != name || b.Class == "" {
		t.Fatalf("Held mit Narben zählt nicht: %+v", b)
	}
}
