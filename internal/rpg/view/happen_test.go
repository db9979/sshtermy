package view

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/db9979/sshtermy/internal/rpg/content"
	"github.com/db9979/sshtermy/internal/rpg/game"
)

// wayGame: Ereignis id, step 0 wählen, 1 Ergebnis, 2 spätere Folge.
func wayGame(id string, opt, step int, good bool) *game.Game {
	g := testGame()
	g.S.UI = game.UIState{Screen: game.ScrWay, Sel: opt}
	g.S.Hero.Salt = 5
	if step == 0 {
		g.S.Way = id
		return g
	}
	w := game.WayDone{ID: id, Opt: opt, Good: good}
	if _, o, _, _ := w.Data(); step == 1 && good && o.Later != nil {
		w.Due = 9
	}
	g.S.Ways = []game.WayDone{w}
	if g.S.UI.Side = 1; step == 2 {
		g.S.UI.Screen, g.S.UI.Side = game.ScrWayEcho, 0
	}
	return g
}

// TestWayScreens: jedes Ereignis passt in jedes Fenster, zeigt Preis, Chance
// und Folgen, und das Fenster bleibt beim Wählen stehen.
func TestWayScreens(t *testing.T) {
	for _, w := range content.Get().Ways {
		for _, sz := range [][2]int{{80, 24}, {120, 40}, {200, 60}, {44, 12}} {
			var outs []string
			for i, op := range w.Opts {
				out := Render(wayGame(w.ID, i, 0, false), sz[0], sz[1], pal, Options{})
				checkFit(t, w.ID, out, sz[0], sz[1], Options{})
				outs = append(outs, out)
				plain := ansi.Strip(out)
				if op.Test != nil && !strings.Contains(plain, "Chance") || !strings.Contains(plain, "Esc") {
					t.Fatalf("%s %v: Chance oder Esc fehlt\n%s", w.ID, sz, plain)
				}
				for _, good := range []bool{true, false} {
					checkFit(t, w.ID, Render(wayGame(w.ID, i, 1, good), sz[0], sz[1], pal, Options{English: true}), sz[0], sz[1], Options{})
				}
				if op.Later != nil {
					checkFit(t, w.ID, Render(wayGame(w.ID, i, 2, true), sz[0], sz[1], pal, Options{}), sz[0], sz[1], Options{})
				}
			}
			if sz[0] >= 80 {
				steadyCheck(t, w.ID, outs)
			}
		}
		if waySprites[w.Pic] == "" || spriteLines(waySprites[w.Pic], rgb{}) == nil {
			t.Errorf("%s: kein Pixelbild für %s", w.ID, w.Pic)
		}
		for i := range w.Opts {
			for _, s := range []string{"+", "-"} {
				if entryText(game.Entry{Kind: game.EvWay, Arg: w.ID, Arg2: string(rune('0'+i)) + s}) == "" {
					t.Errorf("%s: kein Protokoll", w.ID)
				}
			}
		}
	}
	out := ansi.Strip(Render(wayGame("zoll", 0, 0, false), 132, 40, pal, Options{}))
	if !strings.Contains(out, "du hast nur 5") {
		t.Errorf("zu teuer ohne Hinweis\n%s", out)
	}
}
