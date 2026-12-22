package view

import (
	"context"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func testEditor(t *testing.T) *adventure.Editor {
	t.Helper()
	s, err := seed.Parse("eiche-zwerg-137-blitz")
	if err != nil {
		t.Fatal(err)
	}
	w, err := world.Generate(context.Background(), s.Value(), world.Small)
	if err != nil {
		t.Fatal(err)
	}
	e, err := adventure.NewEditor(&adventure.Adventure{ID: "probe-1", Title: "Probe", Land: adventure.FromWorld(s, w)})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// TestEditSteady: der Editor behält seine Größe, auch mit offenem Textfeld,
// vielen Mängeln und in jedem Maßstab; kein Werkzeugname wird abgeschnitten.
func TestEditSteady(t *testing.T) {
	for _, size := range [][2]int{{190, 56}, {120, 36}, {80, 24}} {
		e := testEditor(t)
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
		first := shot()
		if size[0] >= 120 {
			for i := range adventure.ToolCount {
				if n := ToolName(adventure.Tool(i)); !strings.Contains(first, n) {
					t.Errorf("%v: Werkzeug %q fehlt", size, n)
				}
			}
		}
		e.Key("-")
		shot()
		e.Key("t")
		shot()
		e.Key("esc")
		e.Tool = adventure.Tool(world.Deep)
		e.Key("g")
		if v := shot(); !strings.Contains(v, "Prüfung") {
			t.Errorf("%v: Prüfung fehlt", size)
		}
		steadyCheck(t, "Welt-Editor", outs)
	}
}
