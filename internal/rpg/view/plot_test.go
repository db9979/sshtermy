package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// TestPlotSteady: der Geschichten-Editor behält seine Größe in jeder Zeile,
// mit offenem Textfeld und langen Texten.
func TestPlotSteady(t *testing.T) {
	for _, size := range [][2]int{{190, 56}, {120, 36}, {80, 24}} {
		e := testEditor(t)
		e.Key("s")
		s := e.A.Story
		s.Steps[0].Text = strings.Repeat("Der Wind trägt Salz. ", 23)
		for range 9 {
			e.Key("n")
			e.PlotPick(true, 4)
			for range len(s.Steps) % 5 {
				e.Key("right")
			}
		}
		var outs []string
		shot := func() string {
			v := RenderEdit(e, size[0], size[1], Palette{}, Options{})
			for i, l := range strings.Split(v, "\n") {
				if ansi.StringWidth(l) > size[0] {
					t.Fatalf("Zeile %d zu breit", i)
				}
			}
			outs = append(outs, v)
			return ansi.Strip(v)
		}
		for row := range e.PlotRows() {
			e.PlotPick(false, row)
			if v := shot(); !strings.Contains(v, "▶") {
				t.Fatalf("%v: Zeile %d nicht zu sehen", size, row)
			}
			for i := range e.PlotFields() {
				e.PlotPick(true, i)
				if v := shot(); !strings.Contains(v, plotLabel(e, e.PlotFields()[i])) {
					t.Fatalf("%v: Angabe %d nicht zu sehen", size, i)
				}
			}
		}
		e.PlotPick(true, 0)
		e.Key("enter")
		shot()
		steadyCheck(t, "Geschichten-Editor", outs)
	}
}

// TestOwnScreens: Ziel, Entscheidung und Leute einer eigenen Geschichte
// stehen im Spiel, ohne Schlüssel oder leere Stellen.
func TestOwnScreens(t *testing.T) {
	e := testEditor(t)
	e.Key("s")
	s := e.A.Story
	s.Steps[0].Goal, s.Steps[0].Title = adventure.GoalChoose, "Am Brunnen"
	s.Steps[0].Text, s.Steps[0].Talk = "Der Krug ist leer.", "Frag am Brunnen."
	s.Steps[0].Options = []adventure.Option{{Text: "Trinken"}, {Text: "Warten"}}
	e.A.Title = "Der leere Krug"
	g, err := game.NewModule(e.Result(), game.Normal, roundNow)
	if err != nil {
		t.Fatal(err)
	}
	g.ChooseTale(game.TaleOwn, game.HardNormal)
	h, _ := game.NewHero("Ilsa", "zwerg", "krieger", "koehlerkind", [6]int{15, 13, 14, 8, 12, 10}, false)
	g.SetHero(h, game.Normal)
	g.S.UI.Screen = game.ScrStory
	for _, size := range [][2]int{{160, 48}, {80, 24}} {
		v := ansi.Strip(Render(g, size[0], size[1], Palette{}, Options{}))
		for _, want := range []string{"Der leere Krug", "Am Brunnen", "Trinken", "Warten"} {
			if !strings.Contains(v, want) {
				t.Errorf("%v: %q fehlt\n%s", size, want, v)
			}
		}
	}
	if ownTalk(g) != "Frag am Brunnen." || !strings.Contains(StoryGoalText(g), "Entscheide dich") {
		t.Error("Ziel oder Leute falsch")
	}
}
