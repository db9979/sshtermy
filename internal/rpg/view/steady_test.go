package view

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// shape: Lage aller Rahmenecken (Zeile, Spalte). Bleibt sie gleich, wackelt
// kein Fenster.
func shape(out string) string {
	var b strings.Builder
	for y, l := range strings.Split(ansi.Strip(out), "\n") {
		for x, r := range []rune(l) {
			if strings.ContainsRune("╭╮╰╯", r) {
				fmt.Fprintf(&b, "%d:%d%c ", y, x, r)
			}
		}
	}
	return b.String()
}

// outer: nur die Zeilen mit dem oberen und unteren Rand des Fensters.
func outer(out string) string {
	lines := strings.Split(ansi.Strip(out), "\n")
	first, last := -1, -1
	for y, l := range lines {
		if strings.ContainsAny(l, "╭╰") {
			if first < 0 {
				first = y
			}
			last = y
		}
	}
	for y := range lines {
		if y != first && y != last {
			lines[y] = ""
		}
	}
	return strings.Join(lines, "\n")
}

// steadyCheck: alle Bilder haben dieselben Rahmen.
func steadyCheck(t *testing.T, name string, outs []string) {
	t.Helper()
	for i := 1; i < len(outs); i++ {
		if a, b := shape(outs[0]), shape(outs[i]); a != b {
			t.Errorf("%s: Fenster springt (Bild %d)\n%s\n%s\n%s", name, i, a, b, ansi.Strip(outs[i]))
			return
		}
	}
}

// TestWindowsSteady: Rahmen bleiben stehen, egal was gewählt ist (Dominik:
// „Fenster wackeln im Spiel“).
func TestWindowsSteady(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {200, 60}} {
		w, h := sz[0], sz[1]
		name := func(s string) string { return fmt.Sprintf("%s %d×%d", s, w, h) }

		var outs []string
		for f := range CrCount {
			for cls := range 4 {
				c := Create{Focus: f, Class: cls, Race: cls, Background: cls, Name: strings.Repeat("a", f), Base: [6]int{15, 14, 13, 12, 10, 8}, Mode: f % 3, IronWarned: f%2 == 0}
				outs = append(outs, RenderCreate(c, w, h, pal, Options{}))
			}
		}
		steadyCheck(t, name("Held erschaffen"), outs)

		outs = nil
		for _, s := range []Setup{{Seed: "moos-rabe-137-mond", Size: world.Huge, CanCancel: true}, {Seed: "x", Size: world.Small, Busy: true}, {Seed: "", Size: world.Medium, Err: "falsch"}} {
			outs = append(outs, RenderSetup(s, w, h, pal, Options{}))
		}
		steadyCheck(t, name("Neue Welt"), outs)

		g := lootGame()
		g.S.UI.Screen = game.ScrInv
		outs = nil
		for sel := range 14 {
			g.S.UI.Sel = sel
			for f := range game.NumFilters {
				g.S.UI.Filter = f
				outs = append(outs, Render(g, w, h, pal, Options{}))
			}
		}
		if w < 170 {
			// hier wechselt der rechte Bereich zwischen Figur und Vergleich:
			// nur das Fenster selbst muss stehen
			for i, x := range outs {
				outs[i] = outer(x)
			}
		}
		steadyCheck(t, name("Inventar"), outs)

		for _, scr := range []string{game.ScrSheet, game.ScrTalents} {
			g.S.UI.Screen, g.S.UI.Filter = scr, 0
			outs = nil
			for sel := range 6 {
				g.S.UI.Sel, g.S.UI.Tree = sel, sel%2
				outs = append(outs, Render(g, w, h, pal, Options{}))
			}
			steadyCheck(t, name(scr), outs)
		}

		hs := Halls{List: []game.Report{testReport(game.EndDeath, game.Iron), testReport(game.EndRetire, game.Normal), {Name: "Kurz"}}}
		outs = nil
		for sel := range hs.List {
			hs.Sel = sel
			outs = append(outs, RenderHalls(hs, w, h, pal, Options{}))
		}
		steadyCheck(t, name("Hallen"), outs)

		// Gegend: unterwegs bleiben Karte, Held und „Hier“ stehen
		g = testGame()
		g.S.UI.Screen = ""
		outs = nil
		for _, k := range []string{"l", "l", "j", "j", "h", "k", "l", "l", "l", "j"} {
			g.Key(k)
			if g.S.Battle != nil || g.S.UI.Screen != "" {
				break
			}
			outs = append(outs, Render(g, w, h, pal, Options{}))
		}
		g.S.Hero.TalentPts, g.S.Hero.AttrPts, g.S.Hero.Scars = 1, 1, 1
		outs = append(outs, Render(g, w, h, pal, Options{}))
		steadyCheck(t, name("Gegend"), outs)

		// Kampf: Zielwechsel ändert die Seitenspalte, nicht die Rahmen
		g = testGame()
		if !g.Fight() {
			t.Fatal("kein Kampf")
		}
		outs = []string{Render(g, w, h, pal, Options{})}
		for range 3 {
			g.Key("tab")
			outs = append(outs, Render(g, w, h, pal, Options{}))
		}
		steadyCheck(t, name("Kampf"), outs)
	}
}
