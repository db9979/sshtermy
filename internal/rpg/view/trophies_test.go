package view

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

func trophyGame() *game.Game {
	g := lootGame()
	g.S.Finds = map[string]game.Find{}
	for i, d := range content.Get().Deeds {
		if i%3 != 1 {
			g.S.Finds["erfolg:"+d.ID] = game.Find{Hero: "Ilsa Sturmfels", Day: i + 1, Lvl: 3}
		}
	}
	g.S.Hero.Stats.Quests, g.S.Hero.Stats.Steps = 7, 1200
	g.S.UI.Screen = game.ScrTrophy
	return g
}

// TestTrophyScreen: jedes Abzeichen hat ein Bild, das Fenster steht still und
// passt, Offenes zeigt Namen und Stand.
func TestTrophyScreen(t *testing.T) {
	g := trophyGame()
	rows, _ := g.Trophies()
	for _, r := range rows {
		if _, ok := content.Get().Sprite("n/e_" + r.Deed.ID); !ok {
			t.Error("kein Bild: ", r.Deed.ID)
		}
		for _, n := range []string{r.Deed.Name.De, r.Deed.Name.En} {
			if len([]rune(n)) > SpriteCols {
				t.Errorf("%q passt nicht unter das Bild", n)
			}
		}
	}
	for _, sz := range taleSizes {
		for _, o := range []Options{{}, {Square: true, English: true}} {
			var outs []string
			for i, r := range rows {
				g.S.UI.Sel = i
				out := Render(g, sz[0], sz[1], pal, o)
				checkFit(t, "Erfolge", out, sz[0], sz[1], o)
				if p := ansi.Strip(out); sz[0] >= 80 && !strings.Contains(p, r.Deed.Name.S()) {
					t.Errorf("%v: %s fehlt\n%s", sz, r.Deed.ID, p)
				}
				outs = append(outs, out)
			}
			steadyCheck(t, fmt.Sprint("Erfolge ", sz), outs)
		}
	}
	g.S.UI.Sel = 1
	for _, k := range []string{"right", "down", "left", "up", "E"} {
		if !g.Key(k) {
			t.Error("Taste ", k)
		}
	}
	if g.S.UI.Screen != "" {
		t.Error("E schließt nicht")
	}
}

func testDaily() Daily {
	at := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	d := Daily{Today: "2026-12-22", Halls: []game.Report{
		{Daily: "2026-12-22", Score: 640, Player: "Mara", End: game.EndDaily, Day: 6, At: at},
		{Daily: "2026-12-22", Score: 410, Player: "Jonas", End: game.EndDeath, Day: 3, At: at},
		{Daily: "2026-12-21", Score: 520, End: game.EndDaily, Day: 6, Level: 6, Place: "Graufurt", At: at},
		{Daily: "2026-12-20", Score: 90, End: game.EndDeath, Day: 2, Level: 3, At: at},
		{Daily: "2026-12-18", Score: 300, End: game.EndRetire, Day: 4, Level: 5, At: at},
	}}
	return d
}

func TestDailyScreen(t *testing.T) {
	for _, sz := range taleSizes {
		for _, o := range []Options{{}, {Plain: true}, {Square: true, English: true}} {
			var outs []string
			for back := range 4 {
				d := testDaily()
				d.Back, d.Running, d.Busy = back, back == 1, back == 2
				out := RenderDaily(d, sz[0], sz[1], pal, o)
				checkFit(t, "Tageslauf", out, sz[0], sz[1], o)
				outs = append(outs, out)
			}
			if !o.Plain {
				steadyCheck(t, fmt.Sprint("Tageslauf ", sz), outs)
			}
		}
	}
	d := testDaily()
	p := ansi.Strip(RenderDaily(d, 132, 40, pal, Options{}))
	for _, s := range []string{game.DailyOf(d.Today).Name, "Mara", "640", "† Tag 3", "aufbrechen", "Deine letzte Woche", "22.12.2026", "ein Versuch"} {
		if !strings.Contains(p, s) {
			t.Errorf("%q fehlt\n%s", s, p)
		}
	}
	d.Back = 1
	if d.CanStart() || strings.Contains(ansi.Strip(RenderDaily(d, 132, 40, pal, Options{})), "aufbrechen") {
		t.Error("gestern lässt sich nicht nachholen")
	}
}
