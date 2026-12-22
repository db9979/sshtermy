package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/cellar"
)

// TestDigSteady: der Gruft-Baukasten behält seine Größe bei jedem Werkzeug,
// Gegner und Mangel und zeigt alle Werkzeuge.
func TestDigSteady(t *testing.T) {
	for _, size := range [][2]int{{190, 56}, {120, 36}, {80, 24}} {
		e := testEditor(t)
		e.Key("u")
		if e.Dig == nil {
			t.Fatal("Baukasten nicht offen")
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
		last := e.Dig.Floor == len(e.DigPlan().Levels)-1
		for i := range adventure.DigTools {
			e.Dig.Tool = i
			if v := shot(); !strings.Contains(v, digToolName(i, last)) || !strings.Contains(v, "▶") {
				t.Errorf("%v: Werkzeug %d fehlt", size, i)
			}
		}
		for range e.A.Dwellers() {
			e.Key("n")
			shot()
		}
		for range e.A.Lords() {
			e.Key("m")
			e.Key("e")
			e.Dig.Tool = adventure.DigDown
			shot()
		}
		for _, k := range []string{"a", "a", "a", "e", "+", "+", "-", "p"} {
			e.Key(k)
			shot()
		}
		l := e.DigLevel()
		at, _ := l.Find(cellar.Down)
		e.DigGoto(at.X, at.Y)
		e.Dig.Tool, e.Dig.Brush = adventure.DigFloor, 0
		e.DigApply()
		if v := shot(); !strings.Contains(v, "! Kein Weg führt") {
			t.Errorf("%v: Mangel fehlt", size)
		}
		steadyCheck(t, "Baukasten", outs)
	}
}
