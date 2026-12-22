package view

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// TestFigure: jede Kombination aus Volk und Klasse ergibt eine ganze Figur
// mit eigenem Aussehen, jede Waffe und jede Nebenhand ist zu sehen.
func TestFigure(t *testing.T) {
	c := content.Get()
	seen := map[string]string{}
	flat := func(l content.Look) (string, int) {
		n, s := 0, ""
		for _, row := range c.Figure(l) {
			for _, p := range row {
				if p != "" {
					n++
				}
			}
			s += strings.Join(row, ",") + "\n"
		}
		return s, n
	}
	for _, r := range c.Races {
		for _, k := range c.Classes {
			s, n := flat(content.Look{Race: r.ID, Class: k.ID})
			if n < 280 {
				t.Errorf("%s/%s: nur %d Pixel", r.ID, k.ID, n)
			}
			if o := seen[s]; o != "" {
				t.Errorf("%s/%s sieht aus wie %s", r.ID, k.ID, o)
			}
			seen[s] = r.ID + "/" + k.ID
			if f := faceLines(content.Look{Race: r.ID, Class: k.ID}, rgb{}); len(f) != SpriteRows || lipgloss.Width(f[0]) != SpriteCols {
				t.Errorf("%s: Gesicht %d Zeilen", r.ID, len(f))
			}
		}
	}
	bare, _ := flat(content.Look{Race: "mensch", Class: "krieger"})
	for _, b := range c.Items.Bases {
		l := content.Look{Race: "mensch", Class: "krieger"}
		switch b.Slot {
		case content.SlotWeapon:
			l.Weapon = b.ID
		case content.SlotOffhand:
			l.Offhand = b.ID
		case content.SlotHead:
			l.Head = b.ID
		default:
			continue
		}
		if s, _ := flat(l); s == bare {
			t.Errorf("%s ist an der Figur nicht zu sehen", b.ID)
		}
	}
}

// TestDollSlots: jeder Platz steht genau einmal neben der Figur, Getragenes
// mit Namen; der Platz des gewählten Stücks ist markiert.
func TestDollSlots(t *testing.T) {
	n := map[int]int{}
	for _, col := range dollSlots {
		for _, s := range col {
			n[s]++
		}
	}
	for s := range game.NumEquip {
		if n[s] != 1 {
			t.Errorf("Platz %s steht %d-mal im Diagramm", SlotName(s), n[s])
		}
	}
	g := lootGame()
	out := ansi.Strip(strings.Join(dollLines(g, game.EqBody, styles(pal), Options{}), "\n"))
	if !strings.Contains(out, "▶ Körper") {
		t.Errorf("Platz nicht markiert:\n%s", out)
	}
	for s, it := range g.S.Hero.Equip {
		if it != nil && !strings.Contains(out, shortName(*it, slotW-4)) {
			t.Errorf("%s fehlt:\n%s", SlotName(s), out)
		}
	}
	for i, l := range strings.Split(out, "\n") {
		if lipgloss.Width(l) > dollW {
			t.Errorf("Zeile %d ist %d breit", i, lipgloss.Width(l))
		}
	}
}

// TestSheetExplains: jedes Attribut sagt, wofür es gut ist und was ein
// Punkt mehr bringt, auf jeder Fenstergröße, ohne etwas abzuschneiden.
func TestSheetExplains(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {100, 30}, {132, 40}} {
		g := lootGame()
		g.S.Hero.AttrPts = 1
		g.S.UI.Screen = game.ScrSheet
		for i := range 6 {
			g.S.UI.Sel = i
			out := ansi.Strip(Render(g, sz[0], sz[1], pal, Options{}))
			for _, want := range []string{AttrName(i) + ": ein Punkt mehr", "Lebenspunkte", "wichtig für deine Klasse"} {
				if !strings.Contains(out, want) {
					t.Errorf("%v, Attribut %d: %q fehlt\n%s", sz, i, want, out)
				}
			}
			if !strings.Contains(out, "Bonus") {
				t.Errorf("%v, Attribut %d: kein Urteil\n%s", sz, i, out)
			}
			bg, _ := content.Get().Background(g.S.Hero.Background)
			if !strings.Contains(out, bg.Name.S()) || !strings.Contains(out, "Esc") {
				t.Errorf("%v: unten abgeschnitten\n%s", sz, out)
			}
		}
	}
}
