package view

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/seed"
)

var pal = Palette{
	Bg: lipgloss.Color("#1a1b26"), Surface: lipgloss.Color("#1f2335"), Text: lipgloss.Color("#c0caf5"),
	Muted: lipgloss.Color("#7c83a8"), Accent: lipgloss.Color("#7aa2f7"), Gold: lipgloss.Color("#e0af68"),
	Danger: lipgloss.Color("#f7768e"), OK: lipgloss.Color("#9ece6a"), Border: lipgloss.Color("#3b4261"),
}

func testGame() *game.Game {
	g := game.New(seed.Seed{Nature: 3, Figure: 7, Number: 137, Sky: 11}, game.Iron, time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC))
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
				g := testGame()
				g.S.UI.Help = help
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
	// schmal: Seed darf weichen, Zug nicht
	out = ansi.Strip(Render(g, 44, 20, pal, Options{}))
	if !strings.Contains(strings.Split(out, "\n")[0], turn) {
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
