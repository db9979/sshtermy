package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// townGame: Held im Ortsplan der ersten Siedlung der Art, mittags.
func townGame(kind world.PlaceKind) *game.Game {
	g := testGame()
	for i, pl := range g.W.Places {
		if pl.Kind == kind {
			g.S.Pos = game.Point{X: pl.X, Y: pl.Y}
			_ = i
			break
		}
	}
	g.S.Minute = 12 * 60
	g.Key("enter")
	return g
}

// talk: Person mit der Rolle ansprechen.
func talk(g *game.Game, role string) {
	p := g.TownPlanNow()
	for i, n := range p.NPCs {
		if n.Role == role {
			g.S.Town.House, g.S.Town.X, g.S.Town.Y = n.House, n.X, n.Y
			g.S.Town.NPC, g.S.Town.Say, g.S.Town.Sel = i, "greet", 0
		}
	}
}

func TestTownScreen(t *testing.T) {
	for _, kind := range []world.PlaceKind{world.Village, world.Town} {
		g := townGame(kind)
		if !g.InTown() {
			t.Fatalf("%s: nicht im Ort", kind)
		}
		p := g.TownPlanNow()
		for _, sz := range [][2]int{{80, 22}, {80, 24}, {120, 40}, {200, 60}, {44, 12}, {19, 5}} {
			for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
				var outs []string
				for _, role := range []string{"", "wirt", "schmied", "wache"} {
					g.S.Town.NPC = -1
					if role != "" {
						talk(g, role)
					}
					out := Render(g, sz[0], sz[1], pal, o)
					checkFit(t, "ort", out, sz[0], sz[1], o)
					outs = append(outs, out)
				}
				if sz[0] >= 80 && sz[1] >= 24 {
					steadyCheck(t, "Ort", outs)
				}
			}
		}
		g.S.Town.NPC = -1
		out := ansi.Strip(Render(g, 132, 40, pal, Options{}))
		for _, want := range []string{g.W.Places[g.S.Town.Place].Name, "Leute", "Wirt", "Tabu:", "Leibgericht:", "@", "≡", p.NPCs[0].Name} {
			if !strings.Contains(out, want) {
				t.Errorf("%s: %q fehlt\n%s", kind, want, out)
			}
		}
		talk(g, "wirt")
		out = ansi.Strip(Render(g, 132, 40, pal, Options{}))
		for _, want := range []string{"Ein Zimmer für die Nacht (5 Salz)", "Was gibt es Neues?", "Leb wohl.", "▶", "„"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s Gespräch: %q fehlt\n%s", kind, want, out)
			}
		}
		for _, opt := range []string{"news", "king", "room", "dice", "news"} {
			g.Talk(opt)
			if s := SayText(g); s == "…" || s == "" || strings.Contains(s, "{") {
				t.Errorf("%s: Antwort %q auf %s", kind, s, opt)
			}
		}
	}
}

func TestTownEntries(t *testing.T) {
	for _, e := range []game.Entry{
		{Kind: game.EvTownIn, Arg: "Moorbach"},
		{Kind: game.EvTownOut, Arg: "Moorbach"},
		{Kind: game.EvRumor, Arg: "Krähenwacht", Arg2: "no|12"},
		{Kind: game.EvRoom, Arg: "5"},
		{Kind: game.EvDice, Arg: "win", Arg2: "10"},
		{Kind: game.EvDice, Arg: "lose", Arg2: "10"},
		{Kind: game.EvSong, Arg: "Ilsa"},
		{Kind: game.EvTeach, Arg: "feuerball", Arg2: "90"},
		{Kind: game.EvFence, Arg: "2", Arg2: "140"},
	} {
		if s := entryText(e); s == "…" || s == "" {
			t.Errorf("%s: %q", e.Kind, s)
		}
	}
}

func TestLivelyView(t *testing.T) {
	g := testGame()
	g.S.World.Nemesis = &game.Nemesis{Enemy: "wolf", Name: "Grimm", Title: 0, Rank: 2, Kills: 1, Last: "Ilsa"}
	if !g.Fight() {
		t.Fatal("kein Kampf")
	}
	g.S.Battle.Units[1].Enemy, g.S.Battle.Units[1].Nem = "wolf", 2
	g.S.Battle.Target = 1
	g.S.Battle.Weather = game.WStorm
	out := ansi.Strip(Render(g, 132, 40, pal, Options{}))
	for _, want := range []string{"Grimm der Knochenbrecher", "Rang 2", "Sturm: Fernkampf −2"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q fehlt\n%s", want, out)
		}
	}
	for _, e := range []game.Entry{
		{Kind: game.EvNemesis, Arg: "wolf", Arg2: "Grimm"},
		{Kind: game.EvNemesisSeen, Arg: "Grimm"},
		{Kind: game.EvNemesisDown, Arg: "Grimm"},
		{Kind: game.EvWar, Arg: "salzgilde", Arg2: "freie_klingen"},
	} {
		if s := entryText(e); s == "…" || s == "" {
			t.Errorf("%s: %q", e.Kind, s)
		}
	}
	tg := townGame(world.Village)
	tg.S.World.Nemesis = g.S.World.Nemesis
	talk(tg, "wirt")
	for _, say := range [][]string{{"nemesis", "Grimm", "wolf", "0", "Ilsa"}, {"war", "salzgilde", "haintreue"}} {
		tg.S.Town.Say, tg.S.Town.Args = say[0], say[1:]
		if s := SayText(tg); strings.Contains(s, "{") || !strings.Contains(s, "Grimm") && say[0] == "nemesis" {
			t.Errorf("%s: %q", say[0], s)
		}
	}
}
