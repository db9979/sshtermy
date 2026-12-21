package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
)

func TestStoryScreen(t *testing.T) {
	g := lootGame()
	check := func(name string) {
		t.Helper()
		for _, sz := range [][2]int{{80, 22}, {80, 24}, {120, 40}, {200, 60}, {44, 12}, {19, 5}} {
			for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
				checkFit(t, name, Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
			}
		}
	}
	g.Key("g")
	if g.S.UI.Screen != game.ScrStory {
		t.Fatal("g öffnet die Geschichte nicht")
	}
	check("auftakt")
	out := ansi.Strip(Render(g, 132, 40, pal, Options{}))
	for _, want := range []string{"Das verlorene Salz", "Auftakt", "◎", "Siegel", "Chronik", "Seite 1 fehlt"} {
		if !strings.Contains(out, want) {
			t.Errorf("Auftakt: %q fehlt\n%s", want, out)
		}
	}
	// vier Herren fallen: Wahl
	for g.Act() != "wahl" {
		g.S.World.Bosses = append(g.S.World.Bosses, g.StoryGoal())
		g.S.World.Story.Pages = append(g.S.World.Story.Pages, len(g.S.World.Story.Pages))
	}
	check("wahl")
	out = ansi.Strip(Render(g, 132, 40, pal, Options{}))
	for _, want := range []string{"Wem vertraust du die Siegel an?", "Salzgilde", "Grauer Orden", g.KingName()} {
		if !strings.Contains(out, want) {
			t.Errorf("Wahl: %q fehlt\n%s", want, out)
		}
	}
	g.Key("enter")
	g.Key("enter")
	check("finale")
	g.S.UI.Screen = ""
	out = ansi.Strip(Render(g, 160, 50, pal, Options{}))
	if !strings.Contains(out, "◎") {
		t.Errorf("Hauptziel fehlt in der Gegend\n%s", out)
	}
	for _, e := range g.S.Log {
		if entryText(e) == "…" {
			t.Errorf("kein Text für %q", e.Kind)
		}
	}
	for _, e := range []game.Entry{{Kind: game.EvPage, Arg: "0"}, {Kind: game.EvSide, Arg: "haintreue"}, {Kind: game.EvGateShut, Arg: "2", Arg2: "4"}, {Kind: game.EvSeal, Arg: "1", Arg2: "4"}, {Kind: game.EvAct, Arg: "wahl"}} {
		if s := entryText(e); s == "…" {
			t.Errorf("kein Text für %+v", e)
		}
	}
	// Siegbericht nennt das Ende
	r := testReport(game.EndVictory, game.Normal)
	r.Cause, r.CauseArg = "salzloser_koenig", "haintreue"
	g.S.Death, g.S.UI.Screen = &r, game.ScrDeath
	out = ansi.Strip(Render(g, 132, 40, pal, Options{}))
	if !strings.Contains(out, "Du erlöst den König") {
		t.Errorf("Ende fehlt\n%s", out)
	}
}
