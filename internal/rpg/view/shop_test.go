package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/adventure"
)

// TestShopSteady: die Werkstatt behält ihre Größe in jeder Zeile, mit langen
// Texten und offenem Textfeld, und zeigt jede Angabe.
func TestShopSteady(t *testing.T) {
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
		e.Key("w")
		if v := shot(); !strings.Contains(v, "noch keine") {
			t.Fatal("leere Werkstatt ohne Hinweis")
		}
		for range 7 {
			e.Key("n")
			e.Key("g")
		}
		e.A.Beasts[1].Lore = strings.Repeat("Er wartet. ", 21)
		e.A.Beasts[2].Homes = nil
		e.ShopPick(false, 3)
		e.ShopPick(true, 4) // Endgegner
		e.Key("right")
		for row := range e.ShopRows() {
			e.ShopPick(false, row)
			if v := shot(); !strings.Contains(v, "▶") {
				t.Fatalf("%v: Zeile %d nicht zu sehen", size, row)
			}
			for i, f := range e.ShopFields() {
				e.ShopPick(true, i)
				if v := shot(); !strings.Contains(v, shopLabel(e, f)) {
					t.Fatalf("%v: Angabe %d nicht zu sehen", size, i)
				}
			}
		}
		if v := shot(); !strings.Contains(v, "! Neue Figur hat") {
			t.Fatalf("%v: Mangel fehlt", size)
		}
		e.ShopPick(true, 0)
		e.Key("enter")
		shot()
		steadyCheck(t, "Werkstatt", outs)
	}
}

// TestShopNames: keine Kennung bleibt ohne Übersetzung stehen.
func TestShopNames(t *testing.T) {
	e := testEditor(t)
	for _, k := range []string{"w", "n", "g"} {
		e.Key(k)
	}
	for row := range e.ShopRows() {
		e.ShopPick(false, row)
		for i := 0; i < len(e.ShopFields()); i++ {
			for range 9 {
				e.ShopPick(true, i)
				f := e.ShopFields()[i]
				if v := shopValue(e, f); v == "" && f.ID != adventure.ShopText || strings.Contains(v, "~") || strings.Contains(v, "_") {
					t.Errorf("Angabe %+v: %q", f, v)
				}
				e.Key("right")
			}
		}
	}
}
