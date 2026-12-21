package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
)

func testReport(end string, mode game.Mode) game.Report {
	return game.Report{Run: "w-1", Name: "Ilsa Sturmfels", Race: "elf", Class: "magier", Level: 3, Mode: mode, End: end,
		Cause: game.CauseFall, CauseArg: "fels", Roll: 4, DC: 12, Day: 3, Minute: 2*24*60 + 14*60 + 5, Place: "Graufurt",
		Home: "Moorwind", Deeds: []game.Deed{{Kind: game.DeedLevel, N: 3}, {Kind: game.DeedClimbs, N: 2}, {Kind: game.DeedDays, N: 3}},
		Epitaph: 8, LostSalt: 12, Last: []game.Entry{{Kind: game.EvClimbBad, Arg: "4", Arg2: "3"}, {Kind: game.EvDeath, Arg: game.CauseFall}},
		Device: "laptop"}
}

func checkFit(t *testing.T, name, out string, w, h int, o Options) {
	t.Helper()
	lines := strings.Split(out, "\n")
	if len(lines) != h {
		t.Fatalf("%s %dx%d: %d Zeilen", name, w, h, len(lines))
	}
	for i, l := range lines {
		if lw := ansi.StringWidth(l); lw > w {
			t.Fatalf("%s %dx%d Zeile %d: %d Zellen", name, w, h, i, lw)
		}
	}
	if o.Plain && strings.ContainsAny(ansi.Strip(out), "╭╮╰╯─│┌┐└┘") {
		t.Fatalf("%s: Rahmenzeichen trotz Plain", name)
	}
}

// TestDeathScreens: Bericht, Hallen, Rückblick und Sync-Auswahl passen in
// jede Größe und sagen das Wichtige als Text.
func TestDeathScreens(t *testing.T) {
	for _, sz := range [][2]int{{80, 22}, {120, 40}, {200, 60}, {44, 12}, {19, 5}} {
		for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
			for _, mode := range []game.Mode{game.Lenient, game.Normal, game.Iron} {
				for _, end := range []string{game.EndDeath, game.EndRetire} {
					g := testGame()
					r := testReport(end, mode)
					g.S.Death, g.S.UI.Screen = &r, game.ScrDeath
					checkFit(t, "Bericht", Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
				}
			}
			hs := Halls{List: []game.Report{testReport(game.EndDeath, game.Iron), testReport(game.EndRetire, game.Normal)}, Sel: 1}
			checkFit(t, "Hallen", RenderHalls(hs, sz[0], sz[1], pal, o), sz[0], sz[1], o)
			checkFit(t, "Hallen leer", RenderHalls(Halls{}, sz[0], sz[1], pal, o), sz[0], sz[1], o)
			g := testGame()
			data, _ := g.Marshal()
			m, _ := game.Peek(data)
			checkFit(t, "Rückblick", RenderRewind(Rewind{Items: []game.Meta{m, m}}, sz[0], sz[1], pal, o), sz[0], sz[1], o)
			checkFit(t, "Konflikt", RenderConflict(Conflict{Local: m, Remote: m, Device: "pc"}, sz[0], sz[1], pal, o), sz[0], sz[1], o)
		}
	}
	g := testGame()
	r := testReport(game.EndDeath, game.Normal)
	g.S.Death, g.S.UI.Screen = &r, game.ScrDeath
	out := ansi.Strip(Render(g, 120, 40, pal, Options{}))
	for _, want := range []string{"Todesbericht", "Hier ruht Ilsa Sturmfels", "Wurf 4 gegen 12", "Moorwind", "Salz (12)", "Stufe 3", "Die letzten Augenblicke", "Du stirbst."} {
		if !strings.Contains(out, want) {
			t.Errorf("Bericht: %q fehlt", want)
		}
	}
}

// TestBattleScreen: Kampfbild passt in jede Größe und nennt Ziel und Chance.
func TestBattleScreen(t *testing.T) {
	for _, sz := range [][2]int{{80, 22}, {80, 24}, {120, 40}, {200, 60}, {44, 12}, {19, 5}} {
		for _, o := range []Options{{}, {Plain: true}, {Square: true}} {
			g := testGame()
			if !g.Fight() {
				t.Fatal("kein Kampf")
			}
			checkFit(t, "Kampf", Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
		}
	}
	g := testGame()
	g.Fight()
	out := ansi.Strip(Render(g, 80, 24, pal, Options{}))
	for _, want := range []string{"Reihenfolge", "Kampf · Runde", "@", "Ziel", "%"} {
		if !strings.Contains(out, want) {
			t.Errorf("Kampf 80×24: %q fehlt\n%s", want, out)
		}
	}
}
