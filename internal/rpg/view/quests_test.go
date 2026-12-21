package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// questGame: Held in einer Siedlung mit Anschlag, ein Auftrag angenommen.
func questGame(t *testing.T) *game.Game {
	t.Helper()
	g := lootGame()
	for i, pl := range g.W.Places {
		if (pl.Kind == world.Village || pl.Kind == world.Town) && g.PlaceFaction(i) != "" {
			g.S.Pos = world.Point{X: pl.X, Y: pl.Y}
			break
		}
	}
	g.S.UI.Screen = ""
	g.Key("q")
	if g.S.UI.Screen != game.ScrQuests || g.S.UI.Side != 1 {
		t.Fatalf("Anschlag nicht offen: %q %d", g.S.UI.Screen, g.S.UI.Side)
	}
	if b := g.CurrentBoard(); b == nil || len(b.Offers) == 0 {
		t.Fatal("Anschlag leer")
	}
	g.Key("enter")
	if len(g.S.Quests) != 1 {
		t.Fatal("kein Auftrag angenommen")
	}
	return g
}

func TestQuestScreens(t *testing.T) {
	g := questGame(t)
	for _, sz := range [][2]int{{80, 22}, {80, 24}, {120, 40}, {200, 60}, {44, 12}, {19, 5}} {
		for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
			for _, scr := range []string{game.ScrQuests, game.ScrRep} {
				for side := range 2 {
					g.S.UI.Screen, g.S.UI.Side, g.S.UI.Sel = scr, side, 0
					checkFit(t, scr, Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
				}
			}
		}
	}
	g.S.UI.Screen, g.S.UI.Side, g.S.UI.Sel = game.ScrQuests, 0, 0
	out := ansi.Strip(Render(g, 120, 40, pal, Options{}))
	q := g.S.Quests[0]
	for _, want := range []string{"Aufträge", "Angenommen 1/5", "Anschlag in", QuestName(g, q), "Lohn", "Erfahrung"} {
		if !strings.Contains(out, want) {
			t.Errorf("Aufträge: %q fehlt\n%s", want, out)
		}
	}
	g.S.UI.Screen = game.ScrRep
	out = ansi.Strip(Render(g, 120, 40, pal, Options{}))
	for _, want := range []string{"Ruf", "Salzgilde", "Rabenkult", "neutral", "Verbündet"} {
		if !strings.Contains(out, want) {
			t.Errorf("Ruf: %q fehlt\n%s", want, out)
		}
	}
	// Gegend zeigt Fraktion, Auftrag und Hinweise
	g.S.UI.Screen = ""
	out = flat(ansi.Strip(Render(g, 160, 50, pal, Options{})))
	for _, want := range []string{"q Aufträge", "! " + QuestName(g, q), "neutral"} {
		if !strings.Contains(out, want) {
			t.Errorf("Gegend: %q fehlt\n%s", want, out)
		}
	}
	// Protokoll hat für jedes Auftragsereignis einen Text
	for _, e := range g.S.Log {
		if entryText(e) == "…" {
			t.Errorf("kein Text für %q", e.Kind)
		}
	}
	// Fenster stehen still beim Blättern und Seitenwechsel
	var outs []string
	g.S.UI.Screen = game.ScrQuests
	for side := range 2 {
		for sel := range 4 {
			g.S.UI.Side, g.S.UI.Sel = side, sel
			outs = append(outs, Render(g, 120, 40, pal, Options{}))
		}
	}
	g.S.UI.Confirm = "abandon"
	outs = append(outs, Render(g, 120, 40, pal, Options{}))
	steadyCheck(t, "Aufträge", outs)
}

func TestQuestLogTexts(t *testing.T) {
	for _, e := range []game.Entry{
		{Kind: game.EvRitual, Arg: "salzgilde", Arg2: "7"},
		{Kind: game.EvRitualNo, Arg: "week"},
		{Kind: game.EvSecret, Arg: "Krähenfels", Arg2: "no|12"},
		{Kind: game.EvQuestTake, Arg: "t|hunt|wolf|"},
		{Kind: game.EvQuestStep, Arg: "t|bounty|rabenkult|", Arg2: "1/3"},
		{Kind: game.EvQuestReady, Arg: "t|courier||Tannbach"},
		{Kind: game.EvQuestDone, Arg: "s|salz_der_toten", Arg2: "90|20"},
		{Kind: game.EvQuestDrop, Arg: "t|explore||Alter Turm"},
		{Kind: game.EvQuestFull, Arg: "5"},
		{Kind: game.EvRelic, Arg: "t|fetch||Ruine", Arg2: "Ruine"},
		{Kind: game.EvShunned}, {Kind: game.EvNoRest},
	} {
		if s := entryText(e); s == "…" || strings.Contains(s, "%!") || strings.Contains(s, "|") {
			t.Errorf("%s: %q", e.Kind, s)
		}
	}
	if s := entryText(game.Entry{Kind: game.EvQuestDone, Arg: "s|salz_der_toten", Arg2: "90|20"}); !strings.Contains(s, "Das Salz der Toten") || !strings.Contains(s, "Vier weniger") {
		t.Errorf("Geschichte: %q", s)
	}
	if s := entryText(game.Entry{Kind: game.EvSecret, Arg: "X", Arg2: "no|12"}); !strings.Contains(s, "Nordosten") {
		t.Errorf("Richtung: %q", s)
	}
}
