package adventure

import (
	"reflect"
	"testing"

	"github.com/db9979/sshtermy/internal/rpg/world"
)

func plotKeys(e *Editor, ks ...string) {
	for _, k := range ks {
		e.Key(k)
	}
}

// goalOf stellt das Ziel des gewählten Schritts ein.
func goalOf(t *testing.T, e *Editor, g Goal) {
	t.Helper()
	for i, f := range e.PlotFields() {
		if f.ID == PlotGoal {
			e.PlotPick(true, i)
		}
	}
	for range Goals {
		if p, _, _ := e.PlotRow(e.Plot.Row); p.Goal == g {
			return
		}
		e.Key("right")
	}
	t.Fatalf("Ziel %s nicht erreicht", g)
}

// TestPlot: Geschichte anlegen, jedes Ziel einstellen, Antworten und Enden
// verwalten, zurücknehmen; das Ergebnis übersteht Datei und Prüfung.
func TestPlot(t *testing.T) {
	e := newEditor(t)
	e.Key("s")
	if e.Plot == nil || !e.Playable() {
		t.Fatalf("neue Geschichte nicht spielbar: %+v", e.Found)
	}
	for _, g := range Goals {
		goalOf(t, e, g)
		if !e.Playable() {
			t.Fatalf("%s: %+v", g, e.Found)
		}
		for i := range e.PlotFields() { // jede Angabe lässt sich ändern
			e.PlotPick(true, i)
			plotKeys(e, "right", "left")
		}
		if !e.Playable() {
			t.Fatalf("%s nach Ändern: %+v", g, e.Found)
		}
	}
	plotKeys(e, "e", "e") // drei Enden
	e.PlotPick(false, 0)
	var ends []int
	for i, f := range e.PlotFields() {
		if f.ID == PlotEnd {
			ends = append(ends, i)
		}
	}
	e.PlotPick(true, ends[0])
	plotKeys(e, "right", "right")
	e.PlotPick(true, ends[1])
	plotKeys(e, "left")
	opts := e.A.Story.Steps[0].Options
	if opts[0].End != 2 || opts[1].End != 3 {
		t.Fatalf("Enden: %+v", opts)
	}
	e.PlotPick(false, 3) // zweites Ende weg: Nummern rücken nach
	e.Key("x")
	if opts = e.A.Story.Steps[0].Options; opts[0].End != 0 || opts[1].End != 2 || len(e.A.Story.Endings) != 2 {
		t.Fatalf("nach Entfernen: %+v", opts)
	}
	e.Key("z")
	if opts = e.A.Story.Steps[0].Options; opts[0].End != 2 || len(e.A.Story.Endings) != 3 || e.Plot == nil {
		t.Fatalf("nach Zurück: %+v", opts)
	}
	e.PlotPick(false, 0)
	plotKeys(e, "n", "enter", "ctrl+u")
	e.Type("Der Weg")
	e.Key("enter")
	if e.A.Story.Steps[1].Title != "Der Weg" {
		t.Fatalf("Titel: %+v", e.A.Story.Steps[1])
	}
	plotKeys(e, "K")
	if e.A.Story.Steps[0].Title != "Der Weg" || e.Plot.Row != 0 {
		t.Fatal("Schritt nicht verschoben")
	}
	for range 2 * MaxSteps {
		e.Key("n")
	}
	if len(e.A.Story.Steps) != MaxSteps {
		t.Fatalf("%d Schritte", len(e.A.Story.Steps))
	}
	a := e.Result()
	raw, err := a.Encode()
	if err != nil {
		t.Fatal(err)
	}
	b, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a.Story, b.Story) {
		t.Fatalf("Datei ändert die Geschichte:\n%+v\n%+v", a.Story, b.Story)
	}
	for e.PlotRows() > 0 && len(e.A.Story.Steps) > 0 {
		e.PlotPick(false, 0)
		e.Key("x")
	}
	if !e.Playable() {
		t.Fatalf("nur Finale: %+v", e.Found)
	}
}

// TestPlotPlaceGone: verschwindet der Ort eines Schritts, sagt es die Prüfung.
func TestPlotPlaceGone(t *testing.T) {
	e := newEditor(t)
	plotKeys(e, "s", "esc")
	at := e.A.Story.Final.At
	e.Goto(at.X, at.Y)
	e.Key("x")
	found := false
	for _, f := range e.Found {
		found = found || f.Kind == NoLair && f.Stops
	}
	if !found || e.Playable() {
		t.Fatalf("Mangel fehlt: %+v", e.Found)
	}
	e.Tool = ToolPlace
	for world.Kinds[e.Tool-ToolPlace] != world.Tower {
		e.Tool++
	}
	e.Apply()
	if !e.Playable() {
		t.Fatalf("Turm wieder da: %+v", e.Found)
	}
}
