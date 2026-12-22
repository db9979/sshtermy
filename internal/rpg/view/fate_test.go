package view

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// fateGame: Entscheidung nach dem Auftrag story; opt ≥ 0: schon gewählt,
// later: die Folge ist da.
func fateGame(story string, opt int, later bool) *game.Game {
	g, _ := game.New(context.Background(), seed.Seed{Nature: 5}, game.Normal, world.Medium, time.Unix(0, 0))
	h, _ := game.NewHero("Ilsa Sturmfels", "zwerg", "krieger", "koehlerkind", [6]int{15, 13, 14, 8, 12, 10}, false)
	g.SetHero(h, game.Normal)
	g.S.UI = game.UIState{Screen: game.ScrFate}
	g.S.Hero.Level, g.S.Hero.Salt = 6, 300
	g.S.Hero.Restore()
	g.S.Picks = []string{story}
	if opt < 0 {
		return g
	}
	g.Key(string(rune('1' + opt)))
	g.Key("enter")
	if later {
		g.Key("enter")
		f := &g.S.Fates[0]
		f.Told = true
		if _, o, _ := f.Data(); o.Later.Item > 0 {
			for _, it := range g.S.Hero.Inv {
				f.Item = it.Key()
			}
		}
		g.S.UI.Screen = game.ScrEcho
	}
	return g
}

func fateListGame() *game.Game {
	g := fateGame("salz_der_toten", 1, true)
	g.Key("enter")
	for i, s := range []string{"kraeuter", "vollmond", "raubritter"} {
		g.S.Fates = append(g.S.Fates, game.Fate{Story: s, Opt: i % 2, Day: 3 + 2*i, Due: 7 + 2*i, Told: i < 2})
	}
	g.S.UI = game.UIState{Screen: game.ScrQuests, Side: 2, Sel: 2}
	return g
}

func TestFateScreens(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(ansi.Strip(s)), " ") }
	for _, f := range content.Get().Fates {
		if _, ok := content.Get().Sprite("n/w_" + f.Story); !ok {
			t.Errorf("%s ohne Bild", f.Story)
		}
		for _, s := range taleSizes {
			g := fateGame(f.Story, -1, false)
			img := Render(g, s[0], s[1], pal, Options{})
			checkFit(t, f.Story, img, s[0], s[1], Options{})
			if s[0] >= 80 && s[1] >= 24 {
				for _, o := range f.Opts {
					if !strings.Contains(flat(img), o.Name.S()) {
						t.Errorf("%s %v: Wahl %q fehlt", f.Story, s, o.Name.S())
					}
				}
				if !strings.Contains(flat(img), "gilt für immer") {
					t.Errorf("%s %v: Hinweis fehlt", f.Story, s)
				}
			}
			for i, o := range f.Opts {
				for _, later := range []bool{false, true} {
					g := fateGame(f.Story, i, later)
					img := Render(g, s[0], s[1], pal, Options{})
					checkFit(t, f.Story, img, s[0], s[1], Options{})
					want := o.Say.S()
					if later {
						want = o.Later.Text.S()
					}
					if ws := strings.Fields(want); s[0] >= 80 && s[1] >= 24 && !strings.Contains(flat(img), ws[len(ws)-1]) {
						t.Errorf("%s %v: Text abgeschnitten", f.Story, s)
					}
				}
			}
		}
	}
	for _, s := range taleSizes {
		checkFit(t, "Folgen", Render(fateListGame(), s[0], s[1], pal, Options{}), s[0], s[1], Options{})
	}
}
