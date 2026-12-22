package view

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
	"github.com/db9979/sshtermy/internal/rpg/seed"
	"github.com/db9979/sshtermy/internal/rpg/world"
)

// shrineGame: Held der Stufe lvl auf einem Schrein der Art id.
func shrineGame(id string, lvl int) *game.Game {
	for num := range 8 {
		if g := shrineIn(id, lvl, num); g != nil {
			return g
		}
	}
	return nil
}

func shrineIn(id string, lvl, num int) *game.Game {
	g, _ := game.New(context.Background(), seed.Seed{Nature: 5, Number: num}, game.Normal, world.Medium, time.Unix(0, 0))
	h, _ := game.NewHero("Ilsa Sturmfels", "zwerg", "krieger", "koehlerkind", [6]int{15, 13, 14, 8, 12, 10}, false)
	g.SetHero(h, game.Normal)
	g.S.Calm = 1 << 30
	g.S.Hero.Level = lvl
	g.S.Hero.Restore()
	g.S.Hero.Salt = 200
	for i := range g.W.Places {
		if i == g.FinalTower() || g.CryptDepth(i) == 0 {
			continue
		}
		for f := range g.CryptDepth(i) {
			goTo(g, i)
			g.S.Crypt = nil
			g.Key(">")
			if g.S.Crypt == nil {
				break
			}
			c := g.S.Crypt
			c.Floor = f
			for y := range game.CryptH {
				for x := range game.CryptW {
					c.Pos = game.Point{X: x, Y: y}
					if s, used, ok := freshShrine(g, i, f); ok && !used && s.ID == id {
						g.S.Crypt.Pos = game.Point{X: x, Y: y}
						g.S.Crypt.Mobs = nil
						g.Key(".")
						return g
					}
				}
			}
		}
	}
	return nil
}

// freshShrine: Schrein auf Ebene f (die Felder entstehen dafür neu).
func freshShrine(g *game.Game, place, f int) (content.Shrine, bool, bool) {
	old := g.S.Crypt
	if old.Floor != 0 || f != 0 {
		c := *old
		g.S.Crypt = &game.Crypt{Place: place, Floor: f, Pos: c.Pos, Seen: c.Seen, Fight: -1}
	}
	return g.Shrine()
}

func TestShrineScreens(t *testing.T) {
	for _, s := range content.Get().Marvels.Shrines {
		if s.Hidden {
			continue
		}
		if content.Get().Panel("s_"+s.ID) == nil {
			t.Errorf("%s hat kein Bild", s.ID)
		}
		g := shrineGame(s.ID, 6)
		if g == nil {
			t.Errorf("%s steht nirgends", s.ID)
			continue
		}
		g.S.Hero.Boon = &game.Boon{ID: "stein", Left: 1}
		g.Key("enter")
		if g.S.UI.Screen != game.ScrShrine {
			t.Fatalf("%s: kein Fenster", s.ID)
		}
		for _, sz := range taleSizes {
			for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
				checkFit(t, s.ID, Render(g, sz[0], sz[1], pal, o), sz[0], sz[1], o)
			}
		}
		out := strings.Join(strings.Fields(ansi.Strip(Render(g, 80, 24, pal, Options{}))), " ")
		for _, want := range []string{"◆", "◇", "Enter beten"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s: %q fehlt\n%s", s.ID, want, out)
			}
		}
	}
	g := shrineGame("blut", 6)
	g.S.Hero.HP = 1
	g.Key("enter")
	if out := ansi.Strip(Render(g, 132, 40, pal, Options{})); !strings.Contains(out, "nicht überleben") || strings.Contains(out, "beten") {
		t.Error("tödlicher Preis wird angeboten")
	}
	for _, e := range []game.Entry{{Kind: game.EvShrineSee, Arg: "blut"}, {Kind: game.EvShrine, Arg: "blut"}, {Kind: game.EvShrine, Arg: "zufall"}, {Kind: game.EvShrineNo, Arg: "hp"}, {Kind: game.EvShrineNo, Arg: "salt"},
		{Kind: game.EvBoonEnd, Arg: "blut"}, {Kind: game.EvLeader, Arg: "wolf", Arg2: "flink,gift"}, {Kind: game.EvLeadDown, Arg: "wolf"}, {Kind: game.EvLeadBlink, Arg: "wolf"}, {Kind: game.EvLeadDrain, Arg: "wolf", Arg2: "3"},
		{Kind: game.EvLeadThorn, Arg: "wolf", Arg2: "3"}, {Kind: game.EvLeadRegen, Arg: "wolf", Arg2: "3"}} {
		if s := entryText(e); s == "…" || s == "" || strings.Contains(s, "%!") {
			t.Errorf("kein Text für %s: %s", fmt.Sprint(e), s)
		}
	}
}
