package view

import (
	"context"
	"fmt"
	"github.com/db9979/sshtermy/internal/keytext"
	"regexp"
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

// flat: Bildschirmtext ohne den Rand der Tasten-Knöpfe („ x  zerlegen“ →
// „x zerlegen“, „( f )“ → „(f)“), damit Tests nach dem Wortlaut suchen.
func flat(s string) string {
	s = regexp.MustCompile(` {2,}`).ReplaceAllString(s, " ")
	return strings.NewReplacer("( ", "(", " )", ")").Replace(s)
}

// TestKeysAsButtons: auf keiner Ansicht steht eine drückbare Taste als
// bloßer Text (Dominik: „alle Tasten, die man drücken kann, hervorheben“).
// Knöpfe erkennt der Test am Grund der Tastenfarbe.
func TestKeysAsButtons(t *testing.T) {
	r, g, b, _ := pal.Surface.RGBA()
	chip := fmt.Sprintf("48;2;%d;%d;%d", r>>8, g>>8, b>>8)
	sgr := regexp.MustCompile("\x1b\\[([0-9;]*)m|[^\x1b]+")
	list := regexp.MustCompile(`(^|[│ ])(Tab|Enter|H|E|hjkl|yubn) [a-zäöü]`)
	for _, sh := range shots(t) {
		var sb strings.Builder
		on := false
		for _, m := range sgr.FindAllStringSubmatch(sh.out, -1) {
			switch {
			case strings.HasPrefix(m[0], "\x1b"):
				if p := m[1]; p == "" || p == "0" || p == "49" {
					on = false
				} else if strings.Contains(p, "48;") {
					on = strings.Contains(p, chip)
				}
			case on:
				sb.WriteString(regexp.MustCompile(`[^\n]`).ReplaceAllString(m[0], "§"))
			default:
				sb.WriteString(m[0])
			}
		}
		for n, l := range strings.Split(sb.String(), "\n") {
			var bad []string
			for _, sp := range keytext.Find(l) {
				k := l[sp.From:sp.To]
				if rest := l[sp.To:]; len(k) == 1 && k[0] >= 'A' && k[0] <= 'Z' && len(rest) > 1 && rest[1] >= 'A' && rest[1] <= 'Z' {
					continue // Zeichen vor einem Namen (Leute im Ortsplan), keine Taste
				}
				bad = append(bad, k)
			}
			if m := list.FindStringSubmatch(l); m != nil {
				bad = append(bad, m[2])
			}
			if len(bad) > 0 {
				t.Errorf("%s Zeile %d: Tasten %q ohne Knopf: %s", sh.name, n, bad, strings.TrimSpace(l))
			}
		}
	}
}

// TestZoomGrid: die Karte meldet für Mausklicks die Zeichen je Feld der
// Zoomstufe, das Gewölbe wird größer, wenn Platz ist.
func TestZoomGrid(t *testing.T) {
	g := testGame()
	for z := 0; z <= game.ZoomMax; z++ {
		g.S.UI.Zoom = z
		var got Grid
		rows := 0
		Render(g, 132, 40, Palette{}, Options{Cell: func(row string, gr Grid, r int) string {
			got = gr
			rows++
			return row
		}})
		cw, ch := mapZoom(z)
		if got.CW != cw || got.CH != ch || rows == 0 {
			t.Fatalf("Zoom %d: %+v, %d Zeilen", z, got, rows)
		}
		// der Held steht in der Mitte des Ausschnitts
		if hx := (g.S.Pos.X - got.X0) * cw; hx < 0 || hx > 132 {
			t.Fatalf("Zoom %d: Held außerhalb (%d)", z, hx)
		}
	}
	if cw, ch := fitZoom(game.CryptW, game.CryptH, 94, 30); cw != 2 || ch != 1 {
		t.Fatalf("Gewölbe im großen Fenster: %d×%d", cw, ch)
	}
	if cw, _ := fitZoom(game.CryptW, game.CryptH, 60, 20); cw != 1 {
		t.Fatal("Gewölbe im kleinen Fenster vergrößert")
	}
}

// TestFxShown: Schadenszahlen schweben über den Getroffenen, ein
// Hinterhalt steht oben im Kampfkasten.
func TestFxShown(t *testing.T) {
	g := testGame()
	g.S.Calm = 0
	if !g.Fight() {
		t.Skip("kein Kampf")
	}
	b := g.S.Battle
	b.Fx = []game.Fx{{Unit: 1, Dmg: 7, Kind: game.FxHit}, {Unit: 0, Kind: game.FxMiss}}
	b.Ambush, b.Round = true, 1
	out := ansi.Strip(Render(g, 132, 40, Palette{}, Options{Flash: true}))
	for _, want := range []string{"−7", "daneben", "Hinterhalt"} {
		if !strings.Contains(out, want) {
			t.Fatalf("%q fehlt im Kampfbild", want)
		}
	}
}

// TestTourCard: der Rundgang steht unten auf der Karte und verdeckt den
// Helden nicht; ohne Rundgang ist er weg.
func TestTourCard(t *testing.T) {
	g := testGame()
	g.S.UI.Tour = 1
	out := ansi.Strip(Render(g, 132, 40, Palette{}, Options{}))
	if !strings.Contains(out, "Erste Schritte 1/10") || !strings.Contains(out, "@") {
		t.Fatal("Rundgang oder Held fehlt")
	}
	g.S.UI.Tour = 0
	if strings.Contains(ansi.Strip(Render(g, 132, 40, Palette{}, Options{})), "Erste Schritte") {
		t.Fatal("Rundgang bleibt stehen")
	}
}
