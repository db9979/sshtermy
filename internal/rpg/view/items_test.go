package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/i18n"
	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

func TestItemNames(t *testing.T) {
	sword := game.Item{Base: "kurzschwert", Rar: content.RarRare, Lvl: 5, Aff: []game.Aff{{ID: "grausam", V: 2}, {ID: "baer", V: 1}}}
	axe := game.Item{Base: "streitaxt", Rar: content.RarUncommon, Lvl: 5, Aff: []game.Aff{{ID: "grausam", V: 2}}}
	boots := game.Item{Base: "lederstiefel", Rar: content.RarEpic, Lvl: 5, Unknown: true}
	ring := game.Item{Base: "ring", Rar: content.RarUnique, Uniq: "letzte_rast", Lvl: 7}
	potions := game.Item{Base: "heiltrank", N: 3}
	for it, want := range map[*game.Item]string{&sword: "Grausames Kurzschwert des Bären", &axe: "Grausame Streitaxt",
		&boots: "Unbekannte Lederstiefel", &ring: "Ring der letzten Rast", &potions: "3× Heiltrank"} {
		if got := ItemName(*it); got != want {
			t.Errorf("%q, erwartet %q", got, want)
		}
	}
	i18n.Set("en")
	defer i18n.Set("de")
	if got := ItemName(sword); got != "Cruel Shortsword of the Bear" {
		t.Errorf("englisch: %q", got)
	}
}

func lootGame() *game.Game {
	g := testGame()
	h := &g.S.Hero
	h.Inv = append(h.Inv,
		game.Item{Base: "kurzschwert", Rar: content.RarRare, Lvl: 5, Aff: []game.Aff{{ID: "grausam", V: 2}, {ID: "baer", V: 1}}, Dur: 3, MaxDur: 50},
		game.Item{Base: "lederstiefel", Rar: content.RarEpic, Lvl: 5, Unknown: true, Aff: []game.Aff{{ID: "wanderer", V: 9}}, Dur: 50, MaxDur: 50},
		game.Item{Base: "magierrobe", Rar: content.RarSet, Uniq: "ss_robe", Lvl: 6, Dur: 50, MaxDur: 50},
		game.Item{Base: "feuerflasche", N: 2})
	return g
}

// TestInventoryScreen: passt in jede Größe, zeigt Seltenheit als Wort und
// Zeichen, den Vergleich mit ▲▼ und den Überblick.
func TestInventoryScreen(t *testing.T) {
	for _, sz := range [][2]int{{80, 22}, {80, 24}, {120, 40}, {200, 60}, {44, 12}, {19, 5}} {
		for _, o := range []Options{{}, {Plain: true}, {Square: true}} {
			g := lootGame()
			g.S.UI.Screen = game.ScrInv
			for sel := range 14 {
				g.S.UI.Sel = sel
				checkFit(t, "Inventar", Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
			}
		}
	}
	g := lootGame()
	g.S.UI.Screen = game.ScrInv
	g.S.UI.Sel = game.NumEquip + 1 // Kurzschwert im Gepäck
	out := ansi.Strip(Render(g, 120, 40, pal, Options{}))
	for _, want := range []string{"Inventar", "◇ Grausames Kurzschwert des Bären", "selten", "Haltbarkeit 3/50", "Angelegt statt", "Nahkampf Ø", "Plätze", "Waffe", "— leer —", "Unbekannte Lederstiefel", "◈"} {
		if !strings.Contains(out, want) {
			t.Errorf("Inventar: %q fehlt\n%s", want, out)
		}
	}
	if !strings.ContainsAny(out, "▲▼") {
		t.Errorf("Vergleich ohne ▲▼\n%s", out)
	}
	g.S.UI.Sel = game.NumEquip + 3 // Set-Robe
	out = ansi.Strip(Render(g, 120, 40, pal, Options{}))
	if !strings.Contains(out, "Gewand der Sternseherin") {
		t.Errorf("Set fehlt\n%s", out)
	}
}

// TestShopScreen: Händler passt in jede Größe und nennt Preise.
func TestShopScreen(t *testing.T) {
	g := lootGame()
	for _, pl := range g.W.Places {
		if pl.Kind == world.Village || pl.Kind == world.Town {
			g.S.Pos = world.Point{X: pl.X, Y: pl.Y}
			break
		}
	}
	g.S.UI.Screen = ""
	g.Key("e")
	if g.S.UI.Screen != game.ScrShop {
		t.Fatal("kein Händler")
	}
	for _, sz := range [][2]int{{80, 22}, {80, 24}, {120, 40}, {200, 60}, {44, 12}, {19, 5}} {
		for _, o := range []Options{{}, {Plain: true}} {
			for _, side := range []int{0, 1} {
				g.S.UI.Side, g.S.UI.Sel = side, 2
				checkFit(t, "Händler", Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
			}
		}
	}
	g.S.UI.Side, g.S.UI.Sel = 0, 0
	out := flat(ansi.Strip(Render(g, 120, 40, pal, Options{})))
	for _, want := range []string{"Händler", "Ware von", "Dein Gepäck", "Feilschen (f)", "Salz", "reparieren"} {
		if !strings.Contains(out, want) {
			t.Errorf("Händler: %q fehlt\n%s", want, out)
		}
	}
}
