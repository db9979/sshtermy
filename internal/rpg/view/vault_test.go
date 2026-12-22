package view

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// TestRainbow: jeder Buchstabe hat eine andere Farbe als sein Nachbar, der
// Text bleibt gleich, und auf dunklem wie hellem Grund ist er lesbar.
func TestRainbow(t *testing.T) {
	const s = "Der erste Zweig"
	for _, bg := range []rgb{{26, 27, 38}, {250, 250, 245}, {0, 0, 0}} {
		out := rainbow(s, bg)
		if ansi.Strip(out) != s {
			t.Fatalf("Text verändert: %q", ansi.Strip(out))
		}
		if n := strings.Count(out, "38;2;"); n != 13 {
			t.Errorf("%d gefärbte Buchstaben", n)
		}
		seen := map[rgb]bool{}
		for i := range 14 {
			c := legible(hue(float64(i)/14), bg)
			if k := contrast(c, bg); k < 4.5 {
				t.Errorf("Farbe %d auf %s: Kontrast %.1f", i, bg.hex(), k)
			}
			seen[c] = true
		}
		if len(seen) != 14 {
			t.Errorf("nur %d Farben", len(seen))
		}
	}
	st := styles(pal)
	it := game.Item{Base: "ring", Uniq: "siebter_ring", Rar: content.RarMythic, Lvl: 9}
	if l := itemLabel(it, st); strings.Count(l, "38;2;") < 10 {
		t.Errorf("mythischer Name nicht bunt: %q", l)
	}
	if l := itemLabel(game.Item{Base: "ring", Lvl: 1}, st); strings.Count(l, "38;2;") > 1 {
		t.Error("gewöhnlicher Name ist bunt")
	}
}

// TestVault: das Fundbuch zeigt Gefundenes mit Namen, Fehlendes nicht, steht
// bei jeder Auswahl still und passt in jedes Fenster.
func TestVault(t *testing.T) {
	g := lootGame()
	g.S.Finds = map[string]game.Find{"morgenrot": {Hero: "Ilsa", Day: 3}, "salzbrecher": {Hero: "Ilsa", Day: 5}}
	g.S.UI.Screen = game.ScrVault
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {200, 60}} {
		var outs []string
		for i := range g.Vault() {
			g.S.UI.Sel = i
			out := Render(g, sz[0], sz[1], pal, Options{})
			outs = append(outs, out)
			for y, l := range strings.Split(out, "\n") {
				if lipgloss.Width(l) > sz[0] {
					t.Fatalf("%v Zeile %d zu breit", sz, y)
				}
			}
		}
		steadyCheck(t, "Fundbuch", outs)
		p := ansi.Strip(outs[0])
		if !strings.Contains(p, "Morgenrot") || !strings.Contains(p, "gefunden von Ilsa, Tag 3") || !strings.Contains(p, "mythisch 1 von 14") {
			t.Errorf("%v: Morgenrot fehlt\n%s", sz, p)
		}
		if q := ansi.Strip(outs[1]); strings.Contains(q, "Weltenspalter") || !strings.Contains(q, "? ? ?") {
			t.Errorf("%v: ungefundenes Stück verraten\n%s", sz, q)
		}
	}
	for _, k := range []string{"right", "down", "left", "up", "esc"} {
		g.S.UI.Sel = 7
		g.S.UI.Screen = game.ScrVault
		if !g.Key(k) {
			t.Errorf("Taste %s tut nichts", k)
		}
	}
	if g.S.UI.Screen != "" {
		t.Error("Esc schließt nicht")
	}
}
