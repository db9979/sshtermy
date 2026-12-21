package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
)

func TestSpellbookScreen(t *testing.T) {
	g := lootGame()
	g.S.Hero.Inv = append(g.S.Hero.Inv, game.Item{Base: "zauberrolle", Lvl: 3, N: 1, Spell: "feuerball"})
	g.Key("z")
	if g.S.UI.Screen != game.ScrSpells {
		t.Fatal("z öffnet das Zauberbuch nicht")
	}
	rows := g.BookRows()
	for _, sz := range [][2]int{{80, 22}, {80, 24}, {120, 40}, {200, 60}, {44, 12}, {19, 5}} {
		for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
			for _, sel := range []int{0, len(rows) / 2, len(rows) - 1} {
				g.S.UI.Sel = sel
				checkFit(t, "zauberbuch", Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
			}
		}
	}
	g.S.UI.Sel = 0
	out := ansi.Strip(Render(g, 132, 40, pal, Options{}))
	sp := rows[0]
	for _, want := range []string{"Zauberbuch", "Bekannt", SpellName(sp.ID), "Reichweite", "Kosten", "Mana", "▶"} {
		if !strings.Contains(out, want) {
			t.Errorf("Zauberbuch: %q fehlt\n%s", want, out)
		}
	}
	// Fenster bleibt beim Blättern ruhig
	var first string
	for sel := range rows {
		g.S.UI.Sel = sel
		lines := strings.Split(ansi.Strip(Render(g, 132, 40, pal, Options{})), "\n")
		top := ""
		for _, l := range lines {
			if strings.Contains(l, "Zauberbuch") {
				top = l
				break
			}
		}
		if first == "" {
			first = top
		} else if top != first {
			t.Fatalf("Fenster springt bei Zeile %d:\n%q\n%q", sel, first, top)
		}
	}
	// Rolle im Inventar zeigt Zauber und Bild
	g.S.UI.Screen, g.S.UI.Sel = game.ScrInv, 0
	for i, r := range g.InvRows() {
		if r.Idx == len(g.S.Hero.Inv)-1 {
			g.S.UI.Sel = i
		}
	}
	out = ansi.Strip(Render(g, 132, 40, pal, Options{}))
	for _, want := range []string{"Zauberrolle: Feuerball", "Umkreis", "Schule"} {
		if !strings.Contains(out, want) {
			t.Errorf("Inventar: %q fehlt\n%s", want, out)
		}
	}
	// Kniffe für Kämpfer
	g.S.UI.Screen = ""
	for _, e := range g.S.Log {
		if entryText(e) == "…" {
			t.Errorf("kein Text für %q", e.Kind)
		}
	}
}

func TestSpellEntries(t *testing.T) {
	for _, e := range []game.Entry{
		{Kind: game.EvLearn, Arg: "feuerball", Arg2: "level"}, {Kind: game.EvLearn, Arg: "feuerball", Arg2: "scroll"},
		{Kind: game.EvLearn, Arg: "feuerball", Arg2: "book"}, {Kind: game.EvLearnFail, Arg: "feuerball", Arg2: "7/12"},
		{Kind: game.EvLearnNo, Arg: "feuerball", Arg2: "known"}, {Kind: game.EvLearnNo, Arg: "feuerball", Arg2: "level"},
		{Kind: game.EvLearnNo, Arg: "feuerball", Arg2: "school"}, {Kind: game.EvCast, Arg: "linderung", Arg2: "7"},
		{Kind: game.EvCast, Arg: "feuerball"}, {Kind: game.EvCast, Arg: "rindenhaut", Arg2: "2"},
		{Kind: game.EvCastNo, Arg: "feuerball", Arg2: "cost"}, {Kind: game.EvCastNo, Arg: "feuerball", Arg2: "cool"},
		{Kind: game.EvCastNo, Arg: "fackellicht", Arg2: "battle"}, {Kind: game.EvCastNo, Arg: "feuerball", Arg2: "field"},
		{Kind: game.EvCastNo, Arg: "heimkehrrune", Arg2: "crypt"}, {Kind: game.EvCastNo, Arg: "linderung", Arg2: "full"},
		{Kind: game.EvHeld, Arg: "wolf", Arg2: "2"}, {Kind: game.EvWeakened, Arg: "wolf", Arg2: "2"},
		{Kind: game.EvDrain, Arg2: "4"}, {Kind: game.EvRevealed, Arg2: "120"}, {Kind: game.EvGoneHome, Arg: "Tannbach"},
		{Kind: game.EvActive, Arg: "feuerball"}, {Kind: game.EvScrollCast, Arg: "feuerball"},
	} {
		if s := entryText(e); s == "…" || s == "" {
			t.Errorf("kein Text für %+v", e)
		}
	}
}
