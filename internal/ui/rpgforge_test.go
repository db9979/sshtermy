package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/view"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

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
	a.rpgEditClick(view.Grid{Plane: view.PlaneEdit, X0: e.X + 9, Y0: e.Y, Scale: 1}, 1, 0)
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
