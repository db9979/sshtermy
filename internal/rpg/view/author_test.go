package view

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func draftIn(t *testing.T, e *adventure.Editor) *adventure.Story {
	t.Helper()
	s, err := adventure.NewDraft(e.W, e.A.Cast, rand.New(rand.NewPCG(1, 2)), func(world.Point) int { return 5 })
	if err != nil {
		t.Fatal(err)
	}
	for i := range s.Rows() {
		s.SetLines(i, DraftLines(e, s, i))
	}
	return s
}

// TestParseRow: Antworten der KI, ordentlich und unordentlich.
func TestParseRow(t *testing.T) {
	l := ParseRow("**Titel:** „Der kalte Brunnen“.\n- Text: Du hörst Wasser.\nEs klingt falsch.\n\nGerede: Trink da nicht.\nAntwort 1: Ich trinke.\nAntwort 2: Ich gehe.")
	want := adventure.Lines{Title: "Der kalte Brunnen", Text: "Du hörst Wasser. Es klingt falsch.", Talk: "Trink da nicht.", Options: []string{"Ich trinke.", "Ich gehe."}}
	if got, exp := fmt.Sprintf("%q", l), fmt.Sprintf("%q", want); got != exp {
		t.Errorf("%s statt %s", got, exp)
	}
	if l := ParseRow("Das kann ich leider nicht."); l.Title != "" || l.Text != "" {
		t.Errorf("%q", l)
	}
}

// TestDraftLines: der Entwurf hat ohne KI in jeder Zeile Worte, keine Lücken
// und keine Mängel.
func TestDraftLines(t *testing.T) {
	e := testEditor(t)
	e.Key("s")
	s := draftIn(t, e)
	e.SetStory(s)
	if len(e.Found) > 0 {
		t.Errorf("Mängel: %v", e.Found)
	}
	for i := range s.Rows() {
		title, text := rowWords(s, i)
		if title == "" || text == "" || strings.Contains(title+text, "%") || strings.Contains(title+text, "?") {
			t.Errorf("Zeile %d: %q %q", i, title, text)
		}
		for j := i; j < len(s.Steps); j = len(s.Steps) {
			for _, o := range s.Steps[j].Options {
				if o.Text == "" {
					t.Errorf("Zeile %d: Antwort ohne Text", i)
				}
			}
		}
	}
	e.Key("z")
	if len(e.A.Story.Steps) != 1 {
		t.Error("z holt die alte Geschichte nicht zurück")
	}
}

// TestFieldPrompt: jedes Textfeld außer Verfasser und Einfall bekommt einen
// Auftrag, ohne den Namen des Verfassers; Vorschläge passen immer hinein.
func TestFieldPrompt(t *testing.T) {
	e := testEditor(t)
	e.A.Author = "Geheimname"
	check := func(name string) {
		t.Helper()
		if e.Field == adventure.NoField {
			return
		}
		p, ok := FieldPrompt(e, []string{"Altes"})
		if !ok || strings.Contains(p.System+p.User, "Geheimname") || !strings.Contains(p.User, "Altes") {
			t.Errorf("%s: %v %q", name, ok, p.User)
		}
		e.Suggest(strings.Repeat("Salzwind ", 90))
		if n := len([]rune(e.Text)); n == 0 || n > e.Limit() || strings.HasSuffix(e.Text, "Salzw") {
			t.Errorf("%s: Vorschlag %q", name, e.Text)
		}
		e.Key("esc")
	}
	e.Key("s")
	e.SetStory(draftIn(t, e))
	n := 0
	for row := range e.PlotRows() {
		e.PlotPick(false, row)
		for i := range e.PlotFields() {
			e.PlotPick(true, i)
			f := e.PlotFields()[i].ID
			switch f {
			case adventure.PlotTitle, adventure.PlotText, adventure.PlotTalk, adventure.PlotOption:
				e.Key("enter")
				if e.Field == adventure.NoField {
					t.Errorf("Zeile %d, Feld %d ging nicht auf", row, i)
				}
				n++
				check("Geschichte")
			}
		}
	}
	if n < 15 {
		t.Errorf("nur %d Felder geprüft", n)
	}
	for i := range e.A.Story.Rows() {
		if p := RowPrompt(e, e.A.Story, "Ein Dieb stiehlt den Schnee", i); strings.Contains(p.User, "Geheimname") || strings.Count(p.User, "DIESE ZEILE)") != 1 || !strings.Contains(p.User, "Schnee") {
			t.Errorf("Zeile %d: %s", i, p.User)
		}
	}
}

// TestMuseSteady: der Editor behält seine Größe, was der Mitautor auch tut.
func TestMuseSteady(t *testing.T) {
	for _, size := range [][2]int{{190, 56}, {120, 36}, {80, 24}} {
		e := testEditor(t)
		e.Key("s")
		e.SetStory(draftIn(t, e))
		var outs []string
		shot := func(want string) {
			t.Helper()
			v := RenderEdit(e, size[0], size[1], Palette{}, Options{})
			if s := strings.Join(strings.Fields(ansi.Strip(v)), " "); !strings.Contains(s, want) {
				t.Errorf("%v: %q fehlt\n%s", size, want, ansi.Strip(v))
			}
			outs = append(outs, v)
		}
		shot("Entwurf")
		e.Muse = adventure.Muse{On: true, Done: 2, All: 9}
		shot("3 von")
		e.Key("i")
		shot("Worum")
		e.Key("esc")
		e.PlotPick(true, 1)
		e.Key("enter")
		for _, m := range []adventure.Muse{{}, {On: true}, {On: true, Busy: true}, {On: true, Failed: true}} {
			e.Muse = m
			shot("Mitautor")
		}
		steadyCheck(t, "Mitautor", outs)
	}
}
