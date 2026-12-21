package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
)

// craftGame: Held mit vollem Beutel, ein paar Rezepten und einem Schwert
// mit Sockeln.
func craftGame() *game.Game {
	g := lootGame()
	h := &g.S.Hero
	h.Mats = map[string]int{"eisen": 7, "holz": 3, "leder": 2, "kraut": 5, "runenstaub": 4, "essenz": 1, "rubin_1": 4, "saphir_2": 1, "smaragd_3": 1}
	h.Recipes = []string{"klinge", "manatrank", "ruestung", "feuerflasche"}
	for i := range h.Inv {
		if h.Inv[i].Base == "kurzschwert" {
			h.Inv[i].Sock, h.Inv[i].Gems = 2, []string{"rubin_2"}
		}
	}
	h.Salt = 140
	return g
}

func TestCraftScreen(t *testing.T) {
	g := craftGame()
	g.Key("w")
	if g.S.UI.Screen != game.ScrCraft {
		t.Fatal("w öffnet die Werkbank nicht")
	}
	for side := range 3 {
		g.S.UI.Side = side
		for _, sz := range [][2]int{{80, 22}, {80, 24}, {120, 40}, {200, 60}, {44, 12}, {19, 5}} {
			for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
				var outs []string
				for sel := range 12 {
					g.S.UI.Sel = sel
					out := Render(g, sz[0], sz[1], pal, o)
					checkFit(t, "werkbank", out, sz[0], sz[1], o)
					outs = append(outs, out)
				}
				if sz[0] >= 80 {
					steadyCheck(t, "Werkbank", outs)
				}
			}
		}
	}
	want := [][]string{
		{"Werkbank", "Rezepte", "Heiltrank", "Zutaten", "2 Heilkraut (5 da)", "✓", "Klinge schmieden"},
		{"Sockel und Amboss", "■□", "Rubin", "Sockel bohren", "Umschmieden", "Aufwerten", "Rubinsplitter"},
		{"Beutel", "Eisenschrott", "Werkstoff", "Seltenheit 1 von 5", "Hartholz"},
	}
	for side, ws := range want {
		g.S.UI.Side, g.S.UI.Sel = side, 0
		if side == 1 {
			for i, r := range g.GearRows() {
				if r.Idx >= 0 && g.S.Hero.Inv[r.Idx].Base == "kurzschwert" {
					g.S.UI.Sel = i
				}
			}
		}
		out := ansi.Strip(Render(g, 132, 40, pal, Options{}))
		for _, w := range ws {
			if !strings.Contains(out, w) {
				t.Errorf("Seite %d: %q fehlt\n%s", side, w, out)
			}
		}
	}
	// Steine im Inventar sichtbar, Zerlegen fragt nach
	g.S.UI.Screen, g.S.UI.Sel = game.ScrInv, 0
	for i, r := range g.InvRows() {
		if r.Idx >= 0 && g.S.Hero.Inv[r.Idx].Base == "kurzschwert" {
			g.S.UI.Sel = i
		}
	}
	out := flat(ansi.Strip(Render(g, 132, 40, pal, Options{})))
	if !strings.Contains(out, "Sockel: ■ Rubin") || !strings.Contains(out, "x zerlegen") {
		t.Errorf("Inventar ohne Sockel\n%s", out)
	}
	g.Key("x")
	if out := ansi.Strip(Render(g, 132, 40, pal, Options{})); !strings.Contains(out, "Noch einmal x") {
		t.Errorf("Zerlegen fragt nicht\n%s", out)
	}
	g.Key("x")
	if e := g.S.Log[len(g.S.Log)-1]; e.Kind != game.EvSalvage || !strings.Contains(entryText(e), "Kurzschwert") {
		t.Errorf("Protokoll ohne Zerlegen: %+v", e)
	}
}

func TestCraftEntries(t *testing.T) {
	for _, e := range []game.Entry{
		{Kind: game.EvSalvage, Arg: game.Item{Base: "dolch", Lvl: 1}.Key(), Arg2: "eisen:1,runenstaub:1"},
		{Kind: game.EvRecipe, Arg: "klinge"},
		{Kind: game.EvCraft, Arg: "rubin_2", Arg2: "rubin_2"},
		{Kind: game.EvCraft, Arg: "heiltrank", Arg2: game.Item{Base: "heiltrank", Lvl: 1, N: 1}.Key()},
		{Kind: game.EvCraftNo, Arg: "mats"},
		{Kind: game.EvGather, Arg: "kraut"},
		{Kind: game.EvMats, Arg: "knochen:2"},
		{Kind: game.EvSocket, Arg: game.Item{Base: "dolch", Lvl: 1}.Key()},
		{Kind: game.EvGemSet, Arg: "rubin_1", Arg2: game.Item{Base: "dolch", Lvl: 1}.Key()},
		{Kind: game.EvGemOut, Arg: game.Item{Base: "dolch", Lvl: 1}.Key(), Arg2: "2"},
		{Kind: game.EvReforge, Arg: game.Item{Base: "dolch", Lvl: 1}.Key()},
		{Kind: game.EvUpgrade, Arg: game.Item{Base: "dolch", Lvl: 1}.Key()},
	} {
		if s := entryText(e); s == "…" || strings.Contains(s, "?") || s == "" {
			t.Errorf("%s: %q", e.Kind, s)
		}
	}
}
