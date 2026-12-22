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

// riddleGame: Held vor einer Pforte der Art kind, mit ein paar Zügen.
func riddleGame(kind string) *game.Game {
	for num := range 8 {
		if g := riddleIn(kind, num); g != nil {
			return g
		}
	}
	return nil
}

func riddleIn(kind string, num int) *game.Game {
	g, _ := game.New(context.Background(), seed.Seed{Nature: 5, Number: num}, game.Normal, world.Medium, time.Unix(0, 0))
	h, _ := game.NewHero("Ilsa Sturmfels", "zwerg", "krieger", "koehlerkind", [6]int{15, 13, 14, 8, 12, 10}, false)
	g.SetHero(h, game.Normal)
	g.S.UI = game.UIState{}
	g.S.Calm, g.S.Hero.Level, g.S.Hero.Salt = 1<<30, 6, 300
	g.S.Hero.Restore()
	for i := range g.W.Places {
		if g.CryptDepth(i) == 0 || i == g.FinalTower() {
			continue
		}
		for f := range g.CryptDepth(i) {
			g.S.Crypt = &game.Crypt{Place: i, Floor: f, Fight: -1, Seen: make([]bool, game.CryptW*game.CryptH)}
			for y := range game.CryptH {
				for x := range game.CryptW {
					g.S.Crypt.Pos = game.Point{X: x, Y: y}
					if g.CryptAt(x, y) == game.CRiddle && g.Riddle() != nil && g.Riddle().Kind == kind {
						g.Key("enter")
						if g.S.UI.Screen != game.ScrRiddle {
							panic("Pforte zu")
						}
						return g
					}
				}
			}
		}
	}
	return nil
}

func TestRiddleScreens(t *testing.T) {
	for _, kind := range game.Riddles {
		if _, ok := content.Get().Sprite("n/r_" + kind); !ok {
			t.Errorf("%s ohne Bild", kind)
		}
		g := riddleGame(kind)
		for step := range 2 {
			for _, s := range taleSizes {
				img := Render(g, s[0], s[1], pal, Options{})
				checkFit(t, kind, img, s[0], s[1], Options{})
				if s[0] >= 80 && !strings.Contains(ansi.Strip(img), "später") {
					t.Errorf("%s %v: Tasten fehlen", kind, s)
				}
			}
			if step == 0 {
				g.Key("h")
				if kind == game.RiddleRunes {
					for _, k := range []string{"1", "2", "3", "enter", "2", "4", "5", "enter", "1"} {
						g.Key(k)
					}
				}
				if kind == game.RiddleScale {
					for _, k := range []string{"1", "2", "3", "4", "4", "5", "5", "6", "6", "w", "1"} {
						g.Key(k)
					}
				}
			}
		}
	}
}
