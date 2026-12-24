package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/cellar"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/view"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// forgeTestSeed: feste Welt für die Abenteuer-Tests. Mit dem zufälligen Seed
// der Neuanlage fiel die Welt ab und zu durch die Spielbarkeits-Prüfung, dann
// kam statt der Geschichtenwahl nur eine Meldung und der Test schlug fehl.
var forgeTestSeed = seed.Seed{Nature: 1, Figure: 2, Number: 3, Sky: 4}.Text(false)

// TestRPGForge: neues Abenteuer anlegen, malen, speichern, wieder öffnen und
// darin spielen; die vorige Welt bleibt im Regal.
func TestRPGForge(t *testing.T) {
	a := rpgTestApp(t)
	press := func(ks ...string) { t.Helper(); a.rpgPress(t, ks...) }
	press("alt+r", ".")
	old := a.rpg.g.S.ID
	press("W", "e")
	if a.rpg.forge == nil || !strings.Contains(ansi.Strip(a.View().Content), "Noch kein eigenes Abenteuer") {
		t.Fatal("Liste der Abenteuer fehlt")
	}
	press("n")
	a.rpg.setup.Size = world.Small
	a.rpg.setup.Seed = forgeTestSeed
	_, cmd := a.update(keyMsg("enter"))
	a.update(cmd())
	e := a.rpg.edit
	if e == nil {
		t.Fatal("Editor offen erwartet")
	}
	e.Goto(e.X+4, e.Y)
	e.Tool = adventure.Tool(world.Snow)
	press("space", "t", "ctrl+u")
	for _, c := range "Eisland" {
		press(string(c))
	}
	press("enter")
	if v := ansi.Strip(a.View().Content); !strings.Contains(v, "Eisland") || !strings.Contains(v, "Welt-Editor") {
		t.Fatalf("Editor:\n%s", v)
	}
	// Klick: hingehen und anwenden
	n := e.Undos()
	x := (e.X + e.W.W/2) % e.W.W
	e.W.Draw(x, e.Y, world.Plain) // die Welt ist zufällig: hier liegt sicher kein Schnee
	a.rpgEditClick(view.Grid{Plane: view.PlaneEdit, X0: x - 1, Y0: e.Y, Scale: 1}, 1, 0)
	if e.Undos() != n+1 {
		t.Fatal("Klick malt nicht")
	}
	press("esc")
	if a.rpg.edit != nil || a.rpg.forge == nil || len(a.rpg.forge.List) != 1 || a.rpg.forge.List[0].A.Title != "Eisland" {
		t.Fatal("nicht gespeichert")
	}
	press("enter")
	if a.rpg.tales == nil {
		t.Fatal("Wahl der Geschichte erwartet")
	}
	press("esc")
	if a.rpg.forge == nil || a.rpg.pending != nil {
		t.Fatal("Esc führt nicht zurück zur Liste")
	}
	press("enter", "enter", "enter")
	g := a.rpg.g
	if g == nil || g.S.Module == nil || g.S.Module.Title != "Eisland" || g.NeedsHero() {
		t.Fatal("Abenteuer läuft nicht")
	}
	found := false
	for _, w := range rpgWorldList(a.rpg.st) {
		found = found || w.Meta.ID == old
	}
	if !found {
		t.Fatal("vorige Welt verloren")
	}
}

// TestRPGForgeStory: Geschichte schreiben, im Spiel nur diese wählen.
func TestRPGForgeStory(t *testing.T) {
	a := rpgTestApp(t)
	press := func(ks ...string) { t.Helper(); a.rpgPress(t, ks...) }
	press("alt+r", ".", "W", "e", "n")
	a.rpg.setup.Size = world.Small
	a.rpg.setup.Seed = forgeTestSeed
	_, cmd := a.update(keyMsg("enter"))
	a.update(cmd())
	press("s")
	e := a.rpg.edit
	if e.Plot == nil {
		t.Fatal("Geschichten-Editor erwartet")
	}
	press("tab", "enter", "ctrl+u")
	for _, c := range "Am Brunnen" {
		press(string(c))
	}
	press("enter", "esc", "esc")
	if a.rpg.edit == nil || e.Plot != nil || e.A.Story.Steps[0].Title != "Am Brunnen" {
		t.Fatal("Esc führt nicht zurück zur Karte")
	}
	press("enter")
	if c := a.rpg.tales; c == nil || c.Own == nil || c.Count() != 1 {
		t.Fatal("nur die eigene Geschichte erwartet")
	}
	press("enter", "enter")
	g := a.rpg.g
	if g == nil || g.Story() == nil || g.OwnTitle() != "Am Brunnen" || g.NeedsHero() {
		t.Fatal("Geschichte läuft nicht")
	}
	press("esc", "g")
	if v := ansi.Strip(a.View().Content); !strings.Contains(v, "Am Brunnen") {
		t.Fatalf("Geschichte:\n%s", v)
	}
}

// TestRPGForgeShop: eigene Figur und eigenen Gegenstand bauen, mit der Maus
// wählen, speichern und damit spielen.
func TestRPGForgeShop(t *testing.T) {
	a := rpgTestApp(t)
	press := func(ks ...string) { t.Helper(); a.rpgPress(t, ks...) }
	press("alt+r", ".", "W", "e", "n")
	a.rpg.setup.Size = world.Small
	a.rpg.setup.Seed = forgeTestSeed
	_, cmd := a.update(keyMsg("enter"))
	a.update(cmd())
	press("w", "n", "g")
	e := a.rpg.edit
	if e.Shop == nil || len(e.A.Beasts) != 1 || len(e.A.Relics) != 1 {
		t.Fatal("Werkstatt erwartet")
	}
	a.View()
	e.ShopPick(false, 0)
	press("enter", "enter", "ctrl+u")
	for _, c := range "Blutwolf" {
		press(string(c))
	}
	press("enter")
	if v := ansi.Strip(a.View().Content); !strings.Contains(v, "Blutwolf") || !strings.Contains(v, "Rudeltier") || !strings.Contains(v, "Leben ") {
		t.Fatalf("Werkstatt:\n%s", v)
	}
	press("esc", "esc", "enter")
	if a.rpg.tales == nil {
		t.Fatal("Spiel startet nicht")
	}
	press("enter", "enter")
	if g := a.rpg.g; g == nil || g.S.Module == nil || len(g.S.Module.Beasts) != 1 || g.S.Module.Beasts[0].Name != "Blutwolf" {
		t.Fatal("eigene Figur fehlt in der Welt")
	}
}

// TestRPGForgeDig: eine Gruft bauen, mit der Maus Werkzeug und Ebene wählen
// und auf dem Plan bauen.
func TestRPGForgeDig(t *testing.T) {
	a := rpgTestApp(t)
	press := func(ks ...string) { t.Helper(); a.rpgPress(t, ks...) }
	press("alt+r", ".", "W", "e", "n")
	a.rpg.setup.Size = world.Small
	a.rpg.setup.Seed = forgeTestSeed
	_, cmd := a.update(keyMsg("enter"))
	a.update(cmd())
	press("u")
	e := a.rpg.edit
	if e.Dig == nil {
		t.Fatal("Baukasten erwartet")
	}
	if v := ansi.Strip(a.View().Content); !strings.Contains(v, "Gruft-Baukasten") || !strings.Contains(v, "Rätselpforte") {
		t.Fatalf("Baukasten:\n%s", v)
	}
	e.DigPick(true, 1)
	e.DigPick(false, int(adventure.DigWall))
	if e.Dig.Floor != 1 || e.Dig.Tool != adventure.DigWall {
		t.Errorf("Wahl mit der Maus: %+v", e.Dig)
	}
	e.Dig.Tool = adventure.DigBones
	a.rpgDigClick(view.Grid{Plane: view.PlaneDig, CW: 2, CH: 1, X0: -3}, 2*(3+7)+1, 5)
	if e.Dig.X != 7 || e.Dig.Y != 5 || e.DigLevel().At(7, 5) != cellar.Bones {
		t.Errorf("Klick auf den Plan: %d/%d", e.Dig.X, e.Dig.Y)
	}
	a.rpgDigClick(view.Grid{Plane: view.PlaneDig, CW: 2, CH: 1}, 0, 0)
	if e.Dig.X != 7 {
		t.Error("Klick auf den Rand")
	}
	press("esc")
	if e.Dig != nil || a.rpg.edit == nil {
		t.Error("Esc führt zur Karte")
	}
}

// TestRPGTrial: Testspieler spielen das Abenteuer im Hintergrund, das Ergebnis
// gilt, bis sich etwas ändert.
func TestRPGTrial(t *testing.T) {
	a := rpgTestApp(t)
	press := func(ks ...string) { t.Helper(); a.rpgPress(t, ks...) }
	press("alt+r", ".", "W", "e", "n")
	a.rpg.setup.Size = world.Small
	a.rpg.setup.Seed = forgeTestSeed
	_, cmd := a.update(keyMsg("enter"))
	a.update(cmd())
	_ = a.rpgTrialOpen()
	c := a.rpg.trial
	if c == nil || !c.open || !strings.Contains(ansi.Strip(a.View().Content), "Probespiel") {
		t.Fatal("Probespiel nicht offen")
	}
	press("d") // noch nicht fertig
	if a.rpg.edit.A.Hard != 0 {
		t.Error("Schwierigkeit zu früh übernommen")
	}
	for i := range c.Runs {
		a.update(rpgTrialMsg{of: c, i: i, r: game.Trial{Won: true, Deaths: 9, Parts: []game.TrialPart{{Act: "finale"}}}})
	}
	press("down", "d", "esc")
	if a.rpg.edit.A.Hard != 3 || c.open || a.rpg.edit == nil {
		t.Fatalf("Schwierigkeit %d", a.rpg.edit.A.Hard)
	}
	if a.rpgTrialOpen() != nil || a.rpg.trial != c {
		t.Error("gleiches Abenteuer noch einmal gespielt")
	}
	press("esc", "f", "g") // Gelände malen
	if a.rpgTrialOpen() == nil || a.rpg.trial == c {
		t.Error("geändertes Abenteuer nicht neu gespielt")
	}
	now := a.rpg.trial
	a.update(rpgTrialMsg{of: c, i: 0, r: game.Trial{}})
	if now.Runs[0] != nil {
		t.Error("Ergebnis eines alten Laufs übernommen")
	}
	press("esc", "esc")
	if a.rpg.trial != nil {
		t.Error("Probespiel läuft nach dem Schließen weiter")
	}
}
