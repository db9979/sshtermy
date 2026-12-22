package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/view"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// forgeApp: App mit offenem Welt-Editor.
func forgeApp(t *testing.T) *App {
	t.Helper()
	a := rpgTestApp(t)
	a.rpgPress(t, "alt+r", ".", "W", "e", "n")
	a.rpg.setup.Size = world.Small
	_, cmd := a.update(keyMsg("enter"))
	a.update(cmd())
	if a.rpg.edit == nil {
		t.Fatal("Editor nicht offen")
	}
	return a
}

// TestRPGMuseField: Tab führt erst zum Schalter, dann kommen Vorschläge; wer
// weiterschreibt, behält seinen Text.
func TestRPGMuseField(t *testing.T) {
	a := forgeApp(t)
	reply := "„Der stille **Brunnen**“"
	got := tellServer(t, a, &reply)
	e := a.rpg.edit
	e.A.Author = "Geheimname"
	a.rpgPress(t, "s", "tab", "enter", "tab")
	if a.rpg.tells == nil || a.rpg.tells.Sel != view.TellForge || len(got()) != 0 {
		t.Fatal("ausgeschaltet: Tab führt nicht zum Schalter")
	}
	a.rpgPress(t, "enter", "esc")
	if e.Field != adventure.FieldPlot {
		t.Fatal("Textfeld ist zu")
	}
	_, cmd := a.update(keyMsg("tab"))
	if out := ansi.Strip(a.View().Content); !strings.Contains(out, "denkt nach") {
		t.Error("Warten nicht gezeigt")
	}
	a.tellRun(t, cmd)
	if e.Text != "Der stille Brunnen" {
		t.Errorf("Vorschlag %q", e.Text)
	}
	_, cmd = a.update(keyMsg("tab"))
	a.tellRun(t, cmd)
	if q := got(); len(q) != 2 || !strings.Contains(q[1], "Der stille Brunnen") || strings.Contains(q[0]+q[1], "Geheimname") || strings.Contains(q[0], "geheim42") {
		t.Errorf("Anfragen %v", q)
	}
	_, cmd = a.update(keyMsg("tab"))
	a.rpgPress(t, "x")
	mine := e.Text
	reply = "Etwas anderes"
	a.tellRun(t, cmd)
	if e.Text != mine {
		t.Error("eigener Text überschrieben")
	}
	reply = ""
	_, cmd = a.update(keyMsg("tab"))
	a.tellRun(t, cmd)
	if out := ansi.Strip(a.View().Content); e.Text != mine || !strings.Contains(out, "gerade nichts ein") {
		t.Error("Fehler nicht gezeigt")
	}
	a.rpgPress(t, "enter")
	if e.A.Story.Steps[0].Title != mine {
		t.Errorf("nicht übernommen: %q", e.A.Story.Steps[0].Title)
	}
}

// TestRPGMuseDraft: der Entwurf steht sofort, der Mitautor schreibt Zeile für
// Zeile; selbst Geändertes bleibt, z holt die alte Geschichte zurück.
func TestRPGMuseDraft(t *testing.T) {
	a := forgeApp(t)
	reply := "Titel: Neu\nText: Von der KI.\nGerede: So sagt man.\nAntwort 1: Ja.\nAntwort 2: Nein."
	got := tellServer(t, a, &reply)
	e := a.rpg.edit
	a.rpgPress(t, "s", "i", "x")
	if _, cmd := a.update(keyMsg("enter")); cmd != nil && a.rpg.muse.draft != nil || len(got()) != 0 {
		t.Fatal("ausgeschaltet und trotzdem gefragt")
	}
	if e.A.Note != "x" {
		t.Errorf("Einfall verloren: %q", e.A.Note)
	}
	if len(e.A.Story.Steps) < 4 || e.A.Story.Steps[0].Text == "" {
		t.Fatal("kein Entwurf ohne KI")
	}
	a.rpg.tell.On[view.TellForge] = true
	a.rpgPress(t, "i", "D", "i", "e", "b")
	_, cmd := a.update(keyMsg("enter"))
	n := e.A.Story.Rows()
	a.rpgPress(t, "down", "tab", "enter", "ctrl+u", "M", "e", "i", "n", "enter") // Titel von Zeile 2
	for i := 0; a.rpg.muse.draft != nil; i++ {
		if cmd == nil || i > n {
			t.Fatal("Entwurf bleibt hängen")
		}
		_, cmd = a.update(cmd())
	}
	s := e.A.Story
	if s.Steps[0].Title != "Neu" || s.Steps[1].Title != "Mein" || s.Final.Title != "Neu" || s.Endings[1].Text != "Von der KI." {
		t.Errorf("Worte falsch verteilt: %+v", s)
	}
	if q := got(); len(q) != n-1 || !strings.Contains(q[0], "Dieb") {
		t.Errorf("%d Anfragen für %d Zeilen", len(q), n)
	}
	a.rpgPress(t, "tab")
	// Editor zu: späte Antwort stört nicht
	reply = "Titel: Spät"
	a.rpgPress(t, "i")
	_, cmd = a.update(keyMsg("enter"))
	a.rpg.edit = nil
	a.update(cmd())
	a.rpg.edit = e
	// KI fällt aus: feste Texte bleiben, es wird nicht weiter gefragt
	reply = ""
	a.rpgPress(t, "i")
	_, cmd = a.update(keyMsg("enter"))
	before := len(got())
	for a.rpg.muse.draft != nil && cmd != nil {
		_, cmd = a.update(cmd())
	}
	if len(got())-before > 2*rpgMuseMiss+2 || e.A.Story.Steps[0].Title == "" {
		t.Errorf("%d Anfragen ohne Antwort", len(got())-before)
	}
}
