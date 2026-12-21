package view

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

var pal = Palette{
	Bg: lipgloss.Color("#1a1b26"), Surface: lipgloss.Color("#1f2335"), Text: lipgloss.Color("#c0caf5"),
	Muted: lipgloss.Color("#7c83a8"), Accent: lipgloss.Color("#7aa2f7"), Gold: lipgloss.Color("#e0af68"),
	Danger: lipgloss.Color("#f7768e"), OK: lipgloss.Color("#9ece6a"), Border: lipgloss.Color("#3b4261"),
}

func testGame() *game.Game {
	g, err := game.New(context.Background(), seed.Seed{Nature: 3, Figure: 7, Number: 137, Sky: 11}, game.Iron, world.Small, time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC))
	if err != nil {
		panic(err)
	}
	h, err := game.NewHero("Ilsa Sturmfels", "elf", "magier", "klosterschueler", [6]int{8, 14, 13, 15, 12, 10}, false)
	if err != nil {
		panic(err)
	}
	g.SetHero(h, game.Iron)
	for _, k := range []string{"l", "l", "j", ".", "h", "k", "k"} {
		g.Key(k)
	}
	return g
}

// TestRenderSizes: genau h Zeilen, keine breiter als w, Rahmen geschlossen.
func TestRenderSizes(t *testing.T) {
	for _, sz := range [][2]int{{80, 22}, {80, 24}, {120, 40}, {200, 60}, {44, 12}, {19, 5}} {
		for _, help := range []bool{false, true} {
			for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
				for _, scr := range []string{"", game.ScrMap, game.ScrSheet, game.ScrTalents} {
					g := testGame()
					g.S.UI.Help = help
					g.S.UI.Screen = scr
					out := Render(g, sz[0], sz[1], pal, o)
					lines := strings.Split(out, "\n")
					if len(lines) != sz[1] {
						t.Fatalf("%v help=%v: %d Zeilen", sz, help, len(lines))
					}
					for i, l := range lines {
						if w := ansi.StringWidth(l); w > sz[0] {
							t.Fatalf("%v help=%v Zeile %d: %d Zellen > %d", sz, help, i, w, sz[0])
						}
					}
					plain := ansi.Strip(out)
					if o.Plain && strings.ContainsAny(plain, "╭╮╰╯─│┌┐└┘") {
						t.Fatalf("%v: Rahmenzeichen trotz Plain", sz)
					}
					if o.Square && strings.ContainsAny(plain, "╭╮╰╯") {
						t.Fatalf("%v: runde Ecken trotz Square", sz)
					}
				}
			}
		}
	}
}

// TestRenderContent: Modus steht als Text da (nicht nur Farbe), der Held
// ist zu sehen, und die Zahlen in der Statuszeile sind nicht abgeschnitten.
func TestRenderContent(t *testing.T) {
	g := testGame()
	out := ansi.Strip(Render(g, 120, 40, pal, Options{}))
	turn := fmt.Sprintf("Zug %d", g.S.Turn)
	for _, want := range []string{"DEIMELIS", "EISEN", "@", turn, g.S.Seed.Text(false)} {
		if !strings.Contains(out, want) {
			t.Errorf("%q fehlt", want)
		}
	}
	// schmal: Seed und Zug dürfen weichen, die Uhrzeit nicht
	out = ansi.Strip(Render(g, 44, 20, pal, Options{}))
	if !strings.Contains(strings.Split(out, "\n")[0], "Tag 1 ·") {
		t.Errorf("Zug abgeschnitten: %q", strings.Split(out, "\n")[0])
	}
	g.S.Desecrated = true
	if !strings.Contains(ansi.Strip(Render(g, 120, 40, pal, Options{})), "entweiht") {
		t.Error("Entweiht-Marke fehlt")
	}
}

// TestRenderSmallField: wenig Höhe zeigt einen Ausschnitt mit dem Helden.
func TestRenderSmallField(t *testing.T) {
	g := testGame()
	for h := 8; h <= 24; h++ {
		if !strings.Contains(ansi.Strip(Render(g, 80, h, pal, Options{})), "@") {
			t.Fatalf("Höhe %d: Held nicht zu sehen", h)
		}
	}
}

// TestOverviewShowsHeroAndStart: Übersicht zeigt Held und Startort.
func TestOverviewShowsHeroAndStart(t *testing.T) {
	g := testGame()
	g.S.UI.Screen = game.ScrMap
	for _, sz := range [][2]int{{80, 24}, {200, 60}} {
		out := ansi.Strip(Render(g, sz[0], sz[1], pal, Options{}))
		if !strings.Contains(out, "@") || !strings.Contains(out, "Übersicht") {
			t.Fatalf("%v: Held oder Titel fehlt", sz)
		}
	}
}

func TestSetupFits(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {60, 20}} {
		for _, s := range []Setup{{Seed: "moos-rabe-137-mond", Size: world.Huge, CanCancel: true}, {Seed: "x", Size: world.Small, Busy: true}, {Seed: "", Size: world.Medium, Err: "falsch"}} {
			out := RenderSetup(s, sz[0], sz[1], pal, Options{})
			lines := strings.Split(out, "\n")
			if len(lines) != sz[1] {
				t.Fatalf("%v: %d Zeilen", sz, len(lines))
			}
			for _, l := range lines {
				if ansi.StringWidth(l) > sz[0] {
					t.Fatalf("%v: zu breit", sz)
				}
			}
		}
	}
}

func BenchmarkRegion200x60(b *testing.B) {
	g := testGame()
	for b.Loop() {
		_ = Render(g, 200, 60, pal, Options{})
	}
}

func TestCreateFits(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {200, 60}} {
		for f := range CrCount {
			c := Create{Focus: f, Name: "Ilsa", Base: [6]int{15, 14, 13, 12, 10, 8}, Mode: 2, IronWarned: f%2 == 0, Hybrids: f%3 == 0}
			out := RenderCreate(c, sz[0], sz[1], pal, Options{})
			lines := strings.Split(out, "\n")
			if len(lines) != sz[1] {
				t.Fatalf("%v: %d Zeilen", sz, len(lines))
			}
			for _, l := range lines {
				if ansi.StringWidth(l) > sz[0] {
					t.Fatalf("%v Feld %d: zu breit (%d)", sz, f, ansi.StringWidth(l))
				}
			}
			if sz[0] >= 120 && !strings.Contains(ansi.Strip(out), "Held erschaffen") {
				t.Fatal("Titel fehlt")
			}
		}
	}
}

func TestSheetAndTalentsShowHero(t *testing.T) {
	g := testGame()
	g.S.UI.Screen = game.ScrSheet
	if out := ansi.Strip(Render(g, 120, 40, pal, Options{})); !strings.Contains(out, "Ilsa Sturmfels") || !strings.Contains(out, "Intelligenz") {
		t.Fatal("Heldenbogen unvollständig")
	}
	g.S.UI.Screen = game.ScrTalents
	if out := ansi.Strip(Render(g, 120, 40, pal, Options{})); !strings.Contains(out, "Elementar") || !strings.Contains(out, "Funkenflug") {
		t.Fatal("Talente unvollständig")
	}
}

// TestPortraits: Titelbild, Volk und Klasse beim Erschaffen, im Heldenbogen,
// Wappen beim Ruf und der Grabstein erscheinen, wenn Platz ist, und fallen
// bei kleinen Fenstern weg.
func TestPortraits(t *testing.T) {
	has := func(s string) bool { return strings.Contains(s, "▀") || strings.Contains(s, "▄") }
	c := Create{Focus: CrRace, Name: "Ilsa", Base: [6]int{15, 14, 13, 12, 10, 8}}
	if !has(RenderCreate(c, 120, 40, pal, Options{})) || has(RenderCreate(c, 80, 24, pal, Options{})) {
		t.Error("Erschaffen: Bilder bei 120×40, keine bei 80×24")
	}
	s := Setup{Seed: "moos", Size: world.Small}
	if !has(RenderSetup(s, 120, 40, pal, Options{})) || has(RenderSetup(s, 80, 24, pal, Options{})) {
		t.Error("Titelbild")
	}
	g := testGame()
	g.S.UI.Screen = game.ScrSheet
	if !has(Render(g, 120, 40, pal, Options{})) {
		t.Error("Heldenbogen ohne Bilder")
	}
	g.S.UI.Screen = game.ScrRep
	if !has(Render(g, 120, 40, pal, Options{})) {
		t.Error("Ruf ohne Wappen")
	}
}
