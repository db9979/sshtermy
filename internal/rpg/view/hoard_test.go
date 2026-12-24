package view

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// hoardGame: Held der Klasse an einem Podest einer Schatzkammer.
func hoardGame(t *testing.T, class string) *game.Game {
	t.Helper()
	for num := range 12 {
		g, _ := game.New(context.Background(), seed.Seed{Nature: 5, Number: num}, game.Normal, world.Medium, time.Unix(0, 0))
		h, err := game.NewHero("Ilsa Sturmfels", "mensch", class, "koehlerkind", [6]int{15, 13, 14, 8, 12, 10}, false)
		if err != nil {
			t.Fatal(err)
		}
		g.SetHero(h, game.Normal)
		g.S.UI.Screen = ""
		g.S.Hero.Level = 7
		g.S.Hero.Restore()
		for i := range g.W.Places {
			for f := range g.CryptDepth(i) {
				g.S.Crypt = &game.Crypt{Place: i, Floor: f, Fight: -1, Seen: slices.Repeat([]bool{true}, game.CryptW*game.CryptH)}
				for y := range game.CryptH {
					for x := range game.CryptW {
						if g.CryptAt(x, y) == game.CPlinth {
							g.S.Crypt.Pos = game.Point{X: x, Y: y}
							return g
						}
					}
				}
			}
		}
	}
	t.Fatal("keine Schatzkammer")
	return nil
}

func TestHoardScreen(t *testing.T) {
	for _, class := range []string{"krieger", "magier", "schurke"} {
		g := hoardGame(t, class)
		if out := ansi.Strip(Render(g, 132, 40, pal, Options{})); !strings.Contains(out, "Schatzkammer") || !strings.Contains(out, "■") {
			t.Errorf("Podeste fehlen auf der Karte\n%s", out)
		}
		g.Key("enter")
		if g.S.UI.Screen != game.ScrHoard {
			t.Fatal("kein Fenster")
		}
		for _, sz := range taleSizes {
			for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
				var outs []string
				for i := range game.HoardSize {
					g.S.UI.Sel = i
					out := Render(g, sz[0], sz[1], pal, o)
					checkFit(t, "Schatzkammer "+class, out, sz[0], sz[1], o)
					outs = append(outs, out)
				}
				steadyCheck(t, "Schatzkammer "+class, outs)
			}
		}
		// auf einem üblichen Fenster ist alles ganz zu lesen
		for i, it := range g.Hoard().Items {
			g.S.UI.Sel = i
			out := strings.Join(strings.Fields(ansi.Strip(Render(g, 120, 40, pal, Options{}))), " ")
			for _, want := range []string{"Vier Schätze", "Enter diesen nehmen", "Gewicht", "▸ " + string(rune('1'+i)) + " ◂"} {
				if !strings.Contains(out, want) {
					t.Errorf("%s %d: %q fehlt\n%s", class, i, want, out)
				}
			}
			if it.Spell != "" {
				if sp, _ := content.Get().Spell(it.Spell); !strings.Contains(out, sp.Name.S()) {
					t.Errorf("Zauber %s fehlt", it.Spell)
				}
			}
		}
		if g.Key("enter"); !g.HoardDone() {
			t.Fatal("nichts genommen")
		}
		if out := strings.Join(strings.Fields(ansi.Strip(Render(g, 132, 40, pal, Options{}))), " "); !strings.Contains(out, "Käfige") {
			t.Errorf("nach dem Nehmen steht nichts da\n%s", out)
		}
	}
	for _, e := range []game.Entry{{Kind: game.EvHoardSee}, {Kind: game.EvHoardTake, Arg: "dolch"}} {
		if s := entryText(e); s == "…" || s == "" || strings.Contains(s, "%!") {
			t.Errorf("kein Text für %s: %s", e.Kind, s)
		}
	}
}
